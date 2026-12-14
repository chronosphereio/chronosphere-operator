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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	monitoringv1alpha1 "chronosphere.io/chronosphere-operator/api/v1alpha1"
)

var _ = Describe("ChronosphereResourcePools Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		chronosphereresourcepools := &monitoringv1alpha1.ChronosphereResourcePools{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind ChronosphereResourcePools")
			err := k8sClient.Get(ctx, typeNamespacedName, chronosphereresourcepools)
			if err != nil && errors.IsNotFound(err) {
				resource := &monitoringv1alpha1.ChronosphereResourcePools{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					// TODO(user): Specify other spec details if needed.
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &monitoringv1alpha1.ChronosphereResourcePools{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance ChronosphereResourcePools")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &ChronosphereResourcePoolsReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.
		})
	})

	Context("When the Config API rejects the change", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "rejected-resource-pools", Namespace: "default"}
		reconciler := func() *ChronosphereResourcePoolsReconciler {
			return &ChronosphereResourcePoolsReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		}
		status := func() monitoringv1alpha1.ChronosphereResourcePoolsStatus {
			var obj monitoringv1alpha1.ChronosphereResourcePools
			Expect(k8sClient.Get(ctx, key, &obj)).To(Succeed())
			return obj.Status
		}

		BeforeEach(func() {
			Expect(k8sClient.Create(ctx, &monitoringv1alpha1.ChronosphereResourcePools{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			})).To(Succeed())
		})

		AfterEach(func() {
			configAPI.clearReject()
			var obj monitoringv1alpha1.ChronosphereResourcePools
			if err := k8sClient.Get(ctx, key, &obj); err == nil {
				Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())
				_, err := reconciler().Reconcile(ctx, reconcile.Request{NamespacedName: key})
				Expect(err).NotTo(HaveOccurred())
			}
			Eventually(func() bool {
				return errors.IsNotFound(k8sClient.Get(ctx, key, &monitoringv1alpha1.ChronosphereResourcePools{}))
			}).Should(BeTrue())
		})

		It("reports a rejected update in the status", func() {
			configAPI.reject(http.StatusBadRequest, "invalid allocation")
			_, err := reconciler().Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).To(HaveOccurred())
			Expect(configAPI.lastRequest().Method).To(Equal(http.MethodPut))
			Expect(configAPI.lastRequest().Path).To(Equal("/api/v1/config/resource-pools"))
			Expect(status().State).To(Equal("Failed"))
			Expect(status().Message).To(ContainSubstring("invalid allocation"))
		})

		It("reports a rejected delete in the status", func() {
			_, err := reconciler().Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
			var obj monitoringv1alpha1.ChronosphereResourcePools
			Expect(k8sClient.Get(ctx, key, &obj)).To(Succeed())
			Expect(k8sClient.Delete(ctx, &obj)).To(Succeed())

			configAPI.reject(http.StatusBadRequest, "resource pools in use")
			_, err = reconciler().Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).To(HaveOccurred())
			Expect(configAPI.lastRequest().Method).To(Equal(http.MethodDelete))
			Expect(status().State).To(Equal("Failed"))
			Expect(status().Message).To(ContainSubstring("resource pools in use"))
		})
	})
})
