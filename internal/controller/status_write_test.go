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
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	monitoringv1alpha1 "chronosphere.io/chronosphere-operator/api/v1alpha1"
)

// staleReads answers Get from a snapshot, as a cache that has not yet seen
// the latest write would.
type staleReads struct {
	client.Client
	snapshot client.Object
}

func (c staleReads) Get(_ context.Context, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
	reflect.ValueOf(obj).Elem().Set(reflect.ValueOf(c.snapshot).Elem())
	return nil
}

var _ = Describe("Saving the status after a change is applied", func() {
	DescribeTable("retries when the status write conflicts",
		func(newObject func() client.Object, newReconciler func(client.Client) reconcile.Reconciler) {
			ctx := context.Background()
			key := client.ObjectKey{Namespace: "default", Name: "status-conflict"}
			reconcileWith := func(c client.Client) error {
				_, err := newReconciler(c).Reconcile(ctx, reconcile.Request{NamespacedName: key})
				return err
			}
			get := func() client.Object {
				obj := newObject()
				Expect(k8sClient.Get(ctx, key, obj)).To(Succeed())
				return obj
			}
			status := func(obj client.Object) (string, int64) {
				s := reflect.ValueOf(obj).Elem().FieldByName("Status")
				return s.FieldByName("State").String(), s.FieldByName("LastProcessedGeneration").Int()
			}

			obj := newObject()
			obj.SetNamespace(key.Namespace)
			obj.SetName(key.Name)
			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
			DeferCleanup(func() {
				configAPI.clearReject()
				Expect(k8sClient.Delete(ctx, get())).To(Succeed())
				Expect(reconcileWith(k8sClient)).To(Succeed())
				Eventually(func() bool { return apierrors.IsNotFound(k8sClient.Get(ctx, key, newObject())) }).Should(BeTrue())
			})

			configAPI.reject(http.StatusBadRequest, "rejected once")
			Expect(reconcileWith(k8sClient)).NotTo(Succeed())
			Expect(status(get())).To(Equal("Failed"))

			// The cache still holds the object as it was before this write.
			snapshot := get()
			touched := get()
			touched.SetAnnotations(map[string]string{"touched": "yes"})
			Expect(k8sClient.Update(ctx, touched)).To(Succeed())

			configAPI.clearReject()
			err := reconcileWith(staleReads{Client: k8sClient, snapshot: snapshot})
			Expect(apierrors.IsConflict(err)).To(BeTrue(), "the stale reconcile returned %v", err)

			Expect(reconcileWith(k8sClient)).To(Succeed())
			current := get()
			state, applied := status(current)
			Expect(state).To(Equal("Success"))
			Expect(applied).To(Equal(current.GetGeneration()))
		},
		Entry("ChronosphereClassicDashboard", func() client.Object { return &monitoringv1alpha1.ChronosphereClassicDashboard{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereClassicDashboardReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereCollection", func() client.Object { return &monitoringv1alpha1.ChronosphereCollection{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereCollectionReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereDashboard", func() client.Object { return &monitoringv1alpha1.ChronosphereDashboard{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereDashboardReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereDropRule", func() client.Object { return &monitoringv1alpha1.ChronosphereDropRule{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereDropRuleReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereMappingRule", func() client.Object { return &monitoringv1alpha1.ChronosphereMappingRule{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereMappingRuleReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereMonitor", func() client.Object { return &monitoringv1alpha1.ChronosphereMonitor{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereMonitorReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereNotificationPolicy", func() client.Object { return &monitoringv1alpha1.ChronosphereNotificationPolicy{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereNotificationPolicyReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereNotifier", func() client.Object { return &monitoringv1alpha1.ChronosphereNotifier{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereNotifierReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereRecordingRule", func() client.Object { return &monitoringv1alpha1.ChronosphereRecordingRule{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereRecordingRuleReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereResourcePools", func() client.Object { return &monitoringv1alpha1.ChronosphereResourcePools{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereResourcePoolsReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereRollupRule", func() client.Object { return &monitoringv1alpha1.ChronosphereRollupRule{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereRollupRuleReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereSLO", func() client.Object { return &monitoringv1alpha1.ChronosphereSLO{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereSLOReconciler{Client: c, Scheme: c.Scheme()}
			}),
		Entry("ChronosphereTeam", func() client.Object { return &monitoringv1alpha1.ChronosphereTeam{} },
			func(c client.Client) reconcile.Reconciler {
				return &ChronosphereTeamReconciler{Client: c, Scheme: c.Scheme()}
			}),
	)
})
