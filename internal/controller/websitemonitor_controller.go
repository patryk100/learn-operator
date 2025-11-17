/*
Copyright 2025.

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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	monitoringv1 "my.domain/website-monitor/api/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// WebsiteMonitorReconciler reconciles a WebsiteMonitor object
type WebsiteMonitorReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=monitoring.first.operator,resources=websitemonitors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.first.operator,resources=websitemonitors/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.first.operator,resources=websitemonitors/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the WebsiteMonitor object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.4/pkg/reconcile
func (r *WebsiteMonitorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	log.Info("Reconciler Called")

	var monitor monitoringv1.WebsiteMonitor
	if err := r.Get(ctx, req.NamespacedName, &monitor); err != nil {
		log.Error(err, "unable to fetchWebsiteMonitor")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	log.Info("Checking website", "url", monitor.Spec.URL)

	resp, err := http.Get(monitor.Spec.URL)

	if err != nil {
		log.Error(err, "HTTP GET failed")
		monitor.Status.HealthStatus = "Unhealthy"
		monitor.Status.HTTPStatusCode = 0 // No status code if request failed
	} else {
		log.Info("HTTP GET successful", "statusCode", resp.StatusCode)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			monitor.Status.HealthStatus = "Healthy"
		} else {
			monitor.Status.HealthStatus = "Unhealthy"
		}
		monitor.Status.HTTPStatusCode = resp.StatusCode
		resp.Body.Close()
	}

	// Always update the last check time
	monitor.Status.LastCheckTime = metav1.Now()
	if err := r.Status().Update(ctx, &monitor); err != nil {
		log.Error(err, "unable to update WebsiteMonitor status")
		return ctrl.Result{}, err
	}
	checkInterval, err := time.ParseDuration(monitor.Spec.CheckInterval)
	if err != nil {
		log.Error(err, "invalid checkInterval duration")
		// Don't requeue if interval is invalid. We'll be called again if the user fixes the spec.
		return ctrl.Result{}, err
	}

	log.Info("Reconciliation successful. Requeuing.", "after", checkInterval)
	return ctrl.Result{RequeueAfter: checkInterval}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *WebsiteMonitorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1.WebsiteMonitor{}).
		Named("websitemonitor").
		Complete(r)
}
