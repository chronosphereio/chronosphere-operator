/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	monitoringv1alpha1 "chronosphere.io/chronosphere-operator/api/v1alpha1"
)

type controllerSetup interface {
	SetupWithManager(ctrl.Manager) error
}

// startManager runs the reconcilers that newReconcilers returns in a manager
// that watches only namespace, until the spec ends.
func startManager(namespace string, newReconcilers func(client.Client, *runtime.Scheme) []controllerSetup) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)
	Expect(k8sClient.Create(ctx, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "v1",
		"kind":       "Namespace",
		"metadata":   map[string]any{"name": namespace},
	}})).To(Succeed())

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                 scheme.Scheme,
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		Cache:                  cache.Options{DefaultNamespaces: map[string]cache.Config{namespace: {}}},
	})
	Expect(err).NotTo(HaveOccurred())
	for _, r := range newReconcilers(mgr.GetClient(), mgr.GetScheme()) {
		Expect(r.SetupWithManager(mgr)).To(Succeed())
	}
	go func() {
		defer GinkgoRecover()
		Expect(mgr.Start(ctx)).To(Succeed())
	}()
	return ctx
}

var _ = Describe("Watching", func() {
	It("backs off instead of reacting to the controller's own status writes", func() {
		const namespace = "retries"
		ctx := startManager(namespace, func(c client.Client, s *runtime.Scheme) []controllerSetup {
			return []controllerSetup{
				&ChronosphereClassicDashboardReconciler{Client: c, Scheme: s},
				&ChronosphereCollectionReconciler{Client: c, Scheme: s},
				&ChronosphereDashboardReconciler{Client: c, Scheme: s},
				&ChronosphereDropRuleReconciler{Client: c, Scheme: s},
				&ChronosphereMappingRuleReconciler{Client: c, Scheme: s},
				&ChronosphereMonitorReconciler{Client: c, Scheme: s},
				&ChronosphereNotificationPolicyReconciler{Client: c, Scheme: s},
				&ChronosphereNotifierReconciler{Client: c, Scheme: s},
				&ChronosphereRecordingRuleReconciler{Client: c, Scheme: s},
				&ChronosphereResourcePoolsReconciler{Client: c, Scheme: s},
				&ChronosphereRollupRuleReconciler{Client: c, Scheme: s},
				&ChronosphereSLOReconciler{Client: c, Scheme: s},
				&ChronosphereTeamReconciler{Client: c, Scheme: s},
			}
		})

		// An HTML error page makes the client's error text, and so the status
		// message, differ on every attempt.
		configAPI.rejectWithHTML(http.StatusBadGateway)
		DeferCleanup(configAPI.clearReject)
		start := configAPI.requestCount()

		objects := []client.Object{
			&monitoringv1alpha1.ChronosphereClassicDashboard{},
			&monitoringv1alpha1.ChronosphereCollection{},
			&monitoringv1alpha1.ChronosphereDashboard{},
			&monitoringv1alpha1.ChronosphereDropRule{},
			&monitoringv1alpha1.ChronosphereMappingRule{},
			&monitoringv1alpha1.ChronosphereMonitor{},
			&monitoringv1alpha1.ChronosphereNotificationPolicy{},
			&monitoringv1alpha1.ChronosphereNotifier{},
			&monitoringv1alpha1.ChronosphereRecordingRule{},
			&monitoringv1alpha1.ChronosphereResourcePools{},
			&monitoringv1alpha1.ChronosphereRollupRule{},
			&monitoringv1alpha1.ChronosphereSLO{},
			&monitoringv1alpha1.ChronosphereTeam{},
		}
		for _, obj := range objects {
			obj.SetNamespace(namespace)
			obj.SetName("retried")
			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		}
		time.Sleep(3 * time.Second)

		calls := map[string]int{}
		for _, req := range configAPI.requestsSince(start) {
			calls[req.Path]++
		}
		Expect(calls).To(HaveLen(len(objects)))
		for path, n := range calls {
			Expect(n).To(BeNumerically(">=", 2), "%s was not retried", path)
			Expect(n).To(BeNumerically("<", 30), "%s was called %d times in 3s", path, n)
		}

		configAPI.clearReject()
		for _, obj := range objects {
			Expect(k8sClient.Delete(ctx, obj)).To(Succeed())
		}
		Eventually(func(g Gomega) {
			for _, obj := range objects {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), obj)).NotTo(Succeed())
			}
		}).WithTimeout(10 * time.Second).Should(Succeed())
	})

	It("reconciles spec edits, a removed finalizer and a delete", func() {
		const namespace = "watched"
		ctx := startManager(namespace, func(c client.Client, s *runtime.Scheme) []controllerSetup {
			return []controllerSetup{&ChronosphereMonitorReconciler{Client: c, Scheme: s}}
		})
		key := client.ObjectKey{Namespace: namespace, Name: "watched"}
		get := func(g Gomega) monitoringv1alpha1.ChronosphereMonitor {
			var obj monitoringv1alpha1.ChronosphereMonitor
			g.Expect(k8sClient.Get(ctx, key, &obj)).To(Succeed())
			return obj
		}
		update := func(change func(*monitoringv1alpha1.ChronosphereMonitor)) {
			Expect(retry.RetryOnConflict(retry.DefaultRetry, func() error {
				obj := get(Default)
				change(&obj)
				return k8sClient.Update(ctx, &obj)
			})).To(Succeed())
		}

		Expect(k8sClient.Create(ctx, &monitoringv1alpha1.ChronosphereMonitor{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: key.Name},
			Spec:       monitoringv1alpha1.ChronosphereMonitorSpec{Slug: "watched-monitor", Name: "Watched"},
		})).To(Succeed())
		Eventually(func(g Gomega) {
			obj := get(g)
			g.Expect(obj.Status.State).To(Equal("Success"))
			g.Expect(obj.Finalizers).NotTo(BeEmpty())
		}).Should(Succeed())

		update(func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Spec.Name = "Renamed" })
		Eventually(func(g Gomega) {
			req := configAPI.lastRequest()
			g.Expect(req.Method).To(Equal(http.MethodPut))
			g.Expect(req.Path).To(Equal("/api/v1/config/monitors/watched-monitor"))
			g.Expect(req.Body["monitor"]).To(HaveKeyWithValue("name", "Renamed"))
		}).Should(Succeed())

		update(func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Finalizers = nil })
		Eventually(func(g Gomega) {
			g.Expect(get(g).Finalizers).NotTo(BeEmpty())
		}).Should(Succeed())

		Expect(k8sClient.Delete(ctx, &monitoringv1alpha1.ChronosphereMonitor{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: key.Name},
		})).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, &monitoringv1alpha1.ChronosphereMonitor{})).NotTo(Succeed())
		}).Should(Succeed())
		Expect(configAPI.lastRequest().Method).To(Equal(http.MethodDelete))
		Expect(configAPI.lastRequest().Path).To(Equal("/api/v1/config/monitors/watched-monitor"))
	})

	DescribeTable("which updates start a reconcile",
		func(change func(*monitoringv1alpha1.ChronosphereMonitor), want bool) {
			object := func(resourceVersion string) *monitoringv1alpha1.ChronosphereMonitor {
				return &monitoringv1alpha1.ChronosphereMonitor{ObjectMeta: metav1.ObjectMeta{
					ResourceVersion: resourceVersion,
					Generation:      1,
					Finalizers:      []string{"finalizer.monitoring.chronosphere.io"},
					Labels:          map[string]string{"team": "a"},
					Annotations:     map[string]string{"note": "a"},
				}}
			}
			before, after := object("1"), object("2")
			change(after)
			Expect(reconcileOnUpdate(event.UpdateEvent{ObjectOld: before, ObjectNew: after})).To(Equal(want))
		},
		Entry("a status write", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Status.Message = "failed" }, false),
		Entry("a periodic resync", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.ResourceVersion = "1" }, true),
		Entry("a spec edit", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Generation = 2 }, true),
		Entry("a delete", func(obj *monitoringv1alpha1.ChronosphereMonitor) {
			now := metav1.Now()
			obj.DeletionTimestamp = &now
		}, true),
		Entry("a finalizer edit", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Finalizers = nil }, true),
		Entry("a label edit", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Labels["team"] = "b" }, true),
		Entry("an annotation edit", func(obj *monitoringv1alpha1.ChronosphereMonitor) { obj.Annotations = nil }, true),
	)
})
