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
	"encoding/json"
	"net/http"
	"os"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	monitoringv1alpha1 "chronosphere.io/chronosphere-operator/api/v1alpha1"
	"chronosphere.io/chronosphere-operator/models"
)

var _ = Describe("ChronosphereSLO Controller", func() {
	Context("When reconciling a resource", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "slo-object", Namespace: "default"}
		spec := monitoringv1alpha1.ChronosphereSLOSpec{
			Slug: "test-slo",
			Name: "Test SLO",
			CollectionRef: &models.Configv1CollectionReference{
				Slug: "test-collection",
				Type: models.Configv1CollectionReferenceTypeSIMPLE,
			},
			Sli: &models.Configv1SLI{
				CustomIndicator: &models.SLICustomIndicatorConfig{
					BadQueryTemplate:   `sum(rate(requests_total{code=~"5.."}[{{.Window}}]))`,
					TotalQueryTemplate: `sum(rate(requests_total[{{.Window}}]))`,
				},
			},
			Definition: &models.SLODefinition{
				Objective:  99.9,
				TimeWindow: &models.DefinitionTimeWindow{Duration: "28d"},
			},
		}
		reconcileSLO := func() error {
			r := &ChronosphereSLOReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			return err
		}
		get := func() monitoringv1alpha1.ChronosphereSLO {
			var obj monitoringv1alpha1.ChronosphereSLO
			Expect(k8sClient.Get(ctx, key, &obj)).To(Succeed())
			return obj
		}
		// holdAndDelete deletes the object while a second finalizer keeps it
		// around, so its status can be read after the controller is done.
		holdAndDelete := func() {
			obj := get()
			obj.Finalizers = append(obj.Finalizers, "test.chronosphere.io/hold")
			Expect(k8sClient.Update(ctx, &obj)).To(Succeed())
			Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())
		}
		release := func() {
			obj := get()
			obj.Finalizers = slices.DeleteFunc(obj.Finalizers, func(f string) bool { return f == "test.chronosphere.io/hold" })
			Expect(k8sClient.Update(ctx, &obj)).To(Succeed())
		}
		// withoutAPIToken reconciles with API_TOKEN unset, restoring it even if
		// the reconcile panics, so later specs still reach the API.
		withoutAPIToken := func() error {
			token := os.Getenv("API_TOKEN")
			Expect(os.Unsetenv("API_TOKEN")).To(Succeed())
			defer func() { _ = os.Setenv("API_TOKEN", token) }()
			return reconcileSLO()
		}
		asJSON := func(v any) map[string]any {
			b, err := json.Marshal(v)
			Expect(err).NotTo(HaveOccurred())
			var m map[string]any
			Expect(json.Unmarshal(b, &m)).To(Succeed())
			return m
		}

		BeforeEach(func() {
			Expect(k8sClient.Create(ctx, &monitoringv1alpha1.ChronosphereSLO{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
				Spec:       spec,
			})).To(Succeed())
		})

		AfterEach(func() {
			configAPI.clearReject()
			var obj monitoringv1alpha1.ChronosphereSLO
			if err := k8sClient.Get(ctx, key, &obj); err == nil {
				if slices.Contains(obj.Finalizers, "test.chronosphere.io/hold") {
					release()
				}
				Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())
				Expect(reconcileSLO()).To(Succeed())
			}
			Eventually(func() bool {
				return errors.IsNotFound(k8sClient.Get(ctx, key, &monitoringv1alpha1.ChronosphereSLO{}))
			}).Should(BeTrue())
		})

		It("upserts the SLO and records the generation it applied", func() {
			Expect(reconcileSLO()).To(Succeed())

			req := configAPI.lastRequest()
			Expect(req.Method).To(Equal("PUT"))
			Expect(req.Path).To(Equal("/api/v1/config/slos/test-slo"))
			Expect(req.Body).To(Equal(map[string]any{"create_if_missing": true, "slo": asJSON(spec)}))

			obj := get()
			Expect(obj.Finalizers).To(ContainElement("finalizer.monitoring.chronosphere.io"))
			Expect(obj.Status.State).To(Equal("Success"))
			Expect(obj.Status.LastProcessedGeneration).To(Equal(obj.Generation))
		})

		It("does not call the API again for an unchanged spec", func() {
			Expect(reconcileSLO()).To(Succeed())
			configAPI.reject(http.StatusBadRequest, "unexpected request")
			Expect(reconcileSLO()).To(Succeed())
			Expect(get().Status.State).To(Equal("Success"))
		})

		It("upserts the SLO again when the spec changes", func() {
			Expect(reconcileSLO()).To(Succeed())
			obj := get()
			obj.Spec.Definition.Objective = 99.5
			Expect(k8sClient.Update(ctx, &obj)).To(Succeed())

			Expect(reconcileSLO()).To(Succeed())
			req := configAPI.lastRequest()
			Expect(req.Method).To(Equal("PUT"))
			Expect(req.Body["slo"]).To(HaveKeyWithValue("definition", HaveKeyWithValue("objective", 99.5)))
			obj = get()
			Expect(obj.Generation).To(Equal(int64(2)))
			Expect(obj.Status.LastProcessedGeneration).To(Equal(obj.Generation))
		})

		It("deletes the SLO before removing the finalizer", func() {
			Expect(reconcileSLO()).To(Succeed())
			holdAndDelete()

			Expect(reconcileSLO()).To(Succeed())
			req := configAPI.lastRequest()
			Expect(req.Method).To(Equal("DELETE"))
			Expect(req.Path).To(Equal("/api/v1/config/slos/test-slo"))
			obj := get()
			Expect(obj.Finalizers).To(Equal([]string{"test.chronosphere.io/hold"}))
			Expect(obj.Status.State).To(Equal("Success"))
			Expect(obj.Status.Message).To(ContainSubstring("Successfully deleted"))

			release()
			Expect(errors.IsNotFound(k8sClient.Get(ctx, key, &monitoringv1alpha1.ChronosphereSLO{}))).To(BeTrue())
		})

		It("keeps the finalizer when the API rejects the delete", func() {
			Expect(reconcileSLO()).To(Succeed())
			obj := get()
			Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())

			configAPI.reject(http.StatusBadRequest, "slo in use")
			Expect(reconcileSLO()).NotTo(Succeed())
			obj = get()
			Expect(obj.Finalizers).To(ContainElement("finalizer.monitoring.chronosphere.io"))
			Expect(obj.Status.State).To(Equal("Failed"))
			Expect(obj.Status.Message).To(ContainSubstring("slo in use"))
		})

		It("releases the finalizer when the SLO is already gone", func() {
			Expect(reconcileSLO()).To(Succeed())
			holdAndDelete()

			configAPI.reject(http.StatusNotFound, "slo not found (category=INVALID_REQUEST_ERROR code=NOT_FOUND)")
			Expect(reconcileSLO()).To(Succeed())
			obj := get()
			Expect(obj.Finalizers).To(Equal([]string{"test.chronosphere.io/hold"}))
			Expect(obj.Status.State).To(Equal("Success"))
			Expect(obj.Status.Message).To(ContainSubstring("Already deleted"))

			release()
			Expect(errors.IsNotFound(k8sClient.Get(ctx, key, &monitoringv1alpha1.ChronosphereSLO{}))).To(BeTrue())
		})

		It("reports a rejected change in the status", func() {
			configAPI.reject(http.StatusBadRequest, "objective out of range")
			Expect(reconcileSLO()).NotTo(Succeed())
			Expect(get().Status.State).To(Equal("Failed"))
			Expect(get().Status.Message).To(ContainSubstring("objective out of range"))
		})

		It("reports a rejected edit in the status", func() {
			Expect(reconcileSLO()).To(Succeed())
			obj := get()
			obj.Spec.Definition.Objective = 99.5
			Expect(k8sClient.Update(ctx, &obj)).To(Succeed())

			configAPI.reject(http.StatusBadRequest, "objective out of range")
			Expect(reconcileSLO()).NotTo(Succeed())
			obj = get()
			Expect(obj.Status.State).To(Equal("Failed"))
			Expect(obj.Status.Message).To(ContainSubstring("objective out of range"))
			Expect(obj.Status.LastProcessedGeneration).NotTo(Equal(obj.Generation))
		})

		It("reports a missing API token in the status", func() {
			Expect(withoutAPIToken()).NotTo(Succeed())
			Expect(get().Status.State).To(Equal("Failed"))
			Expect(get().Status.Message).To(ContainSubstring("API_TOKEN is not set"))
		})

		It("keeps the finalizer when the API token is missing at delete", func() {
			Expect(reconcileSLO()).To(Succeed())
			obj := get()
			Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())

			Expect(withoutAPIToken()).NotTo(Succeed())
			obj = get()
			Expect(obj.Finalizers).To(ContainElement("finalizer.monitoring.chronosphere.io"))
			Expect(obj.Status.State).To(Equal("Failed"))
			Expect(obj.Status.Message).To(ContainSubstring("API_TOKEN is not set"))
		})

		It("ignores a ChronosphereSLO that no longer exists", func() {
			before := configAPI.lastRequest()
			r := &ChronosphereSLOReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: "absent", Namespace: "default"}})
			Expect(err).NotTo(HaveOccurred())
			Expect(configAPI.lastRequest()).To(Equal(before))
		})
	})
})
