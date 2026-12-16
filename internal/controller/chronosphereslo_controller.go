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
	"strings"

	"github.com/jinzhu/copier"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	monitoringv1alpha1 "chronosphere.io/chronosphere-operator/api/v1alpha1"
	"chronosphere.io/chronosphere-operator/chronosphere_client/s_l_o"
	"chronosphere.io/chronosphere-operator/models"
)

// ChronosphereSLOReconciler reconciles a ChronosphereSLO object
type ChronosphereSLOReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=monitoring.chronosphere.io,resources=chronosphereslos,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.chronosphere.io,resources=chronosphereslos/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.chronosphere.io,resources=chronosphereslos/finalizers,verbs=update

// Reconcile upserts the SLO through the Config API, and deletes it before
// releasing the finalizer.
func (r *ChronosphereSLOReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var obj monitoringv1alpha1.ChronosphereSLO
	if err := r.Get(ctx, req.NamespacedName, &obj); err != nil {
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to get ChronosphereSLO with name: " + req.Name + " in namespace: " + req.Namespace,
		}
		_ = r.Status().Update(ctx, &obj)
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	myFinalizerName := "finalizer.monitoring.chronosphere.io"
	if obj.ObjectMeta.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(&obj, myFinalizerName) {
			controllerutil.AddFinalizer(&obj, myFinalizerName)
			if err := r.Update(ctx, &obj); err != nil {
				return ctrl.Result{}, err
			}

			if err := r.createExternalDependency(&obj, ctx); err != nil {
				return ctrl.Result{}, err
			}
		} else {
			if err := r.createExternalDependency(&obj, ctx); err != nil {
				return ctrl.Result{}, err
			}
		}

	} else {
		if controllerutil.ContainsFinalizer(&obj, myFinalizerName) {
			if err := r.deleteExternalDependency(&obj, ctx); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(&obj, myFinalizerName)
			if err := r.Update(ctx, &obj); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ChronosphereSLOReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.ChronosphereSLO{}, ignoreStatusWrites).
		Complete(r)
}

func (r *ChronosphereSLOReconciler) deleteExternalDependency(obj *monitoringv1alpha1.ChronosphereSLO, ctx context.Context) error {
	logger := log.FromContext(ctx)

	params := s_l_o.DeleteSLOParams{
		Slug: obj.Spec.Slug,
	}

	chronosphereClient, err := GetChronosphereClient()
	if err != nil {
		logger.Info("Failed to get ChronosphereClient", "error", err)
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to get ChronosphereClient: " + err.Error(),
		}
		_ = r.Status().Update(ctx, obj)
		return err
	}
	resp, err := chronosphereClient.Slo.DeleteSLO(&params)
	if err != nil {
		if strings.Contains(err.Error(), "code=NOT_FOUND") {
			logger.Info("Already deleted ChronosphereSLO", "error", err, "response", resp)
			obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
				State:   "Success",
				Message: "Already deleted ChronosphereSLO with slug: " + obj.Spec.Slug,
			}
			_ = r.Status().Update(ctx, obj)
			return nil
		}
		logger.Info("Failed to delete ChronosphereSLO", "error", err, "response", resp)
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to delete ChronosphereSLO with slug: " + obj.Spec.Slug + " with error: " + err.Error(),
		}
		_ = r.Status().Update(ctx, obj)
		return err
	}

	logger.Info("Successfully deleted ChronosphereSLO", "response", resp)
	obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
		State:   "Success",
		Message: "Successfully deleted ChronosphereSLO with slug: " + obj.Spec.Slug,
	}
	_ = r.Status().Update(ctx, obj)

	return nil
}

func (r *ChronosphereSLOReconciler) createExternalDependency(obj *monitoringv1alpha1.ChronosphereSLO, ctx context.Context) error {
	logger := log.FromContext(ctx)

	if obj.Status.LastProcessedGeneration == obj.ObjectMeta.Generation {
		logger.Info("ChronosphereSLO Resource with slug: " + obj.Spec.Slug + " has not changed, skipping update")
		return nil
	}

	newObj := &models.Configv1SLO{}
	err := copier.Copy(&newObj, &obj.Spec)
	if err != nil {
		logger.Error(err, "Failed to copy ChronosphereSLO spec")
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to copy ChronosphereSLO spec with slug: " + obj.Spec.Slug,
		}
		_ = r.Status().Update(ctx, obj)
		return err
	}

	params := s_l_o.UpdateSLOParams{
		Body: &models.ConfigV1UpdateSLOBody{
			CreateIfMissing: true,
			DryRun:          false,
			Slo:             newObj,
		},
		Slug: obj.Spec.Slug,
	}

	chronosphereClient, err := GetChronosphereClient()
	if err != nil {
		logger.Info("Failed to get ChronosphereClient", "error", err)
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to get ChronosphereClient: " + err.Error(),
		}
		_ = r.Status().Update(ctx, obj)
		return err
	}
	resp, err := chronosphereClient.Slo.UpdateSLO(&params)
	if err != nil {
		logger.Info("Failed to apply ChronosphereSLO", "error", err, "response", resp)
		obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
			State:   "Failed",
			Message: "Failed to apply ChronosphereSLO with slug: " + obj.Spec.Slug + " with error: " + err.Error(),
		}
		_ = r.Status().Update(ctx, obj)
		return err
	}
	logger.Info("Successfully applied ChronosphereSLO", "response", resp)

	obj.Status = monitoringv1alpha1.ChronosphereSLOStatus{
		State:                   "Success",
		Message:                 "Successfully applied ChronosphereSLO with slug: " + obj.Spec.Slug,
		LastProcessedGeneration: obj.ObjectMeta.Generation,
	}
	if err := r.Status().Update(ctx, obj); err != nil {
		return err
	}

	return nil
}
