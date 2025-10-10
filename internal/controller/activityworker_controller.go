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
	"errors"

	"algatux.dev/kube-activity-engine/internal/exceptions"
	"algatux.dev/kube-activity-engine/internal/state_machine"
	"algatux.dev/kube-activity-engine/internal/state_machine/activityworker_transition"
	"github.com/go-logr/logr"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	"algatux.dev/kube-activity-engine/api/v1beta1"
)

// ActivityWorkerReconciler reconciles a ActivityWorker object
type ActivityWorkerReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=kube-activity-engine.algatux.dev,resources=activityworkers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kube-activity-engine.algatux.dev,resources=activityworkers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kube-activity-engine.algatux.dev,resources=activityworkers/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
func (r *ActivityWorkerReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	worker := &v1beta1.ActivityWorker{}
	err := r.Get(ctx, req.NamespacedName, worker)
	if err != nil {
		log.Error(err, "unable to fetch ActivityWorker")
		// we'll ignore not-found errors, since they can't be fixed by an immediate
		// requeue (we'll need to wait for a new notification), and we can get them
		// on deleted requests.

		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	printActivityWorkerInfo(&log, worker)

	var res ctrl.Result

	var handler activityworker_transition.ActivityWorkerStateTransitionHandler
	handler, err = state_machine.RetrieveTransitionHandlerForActivityWorker(worker)
	if err != nil {
		var noHandlerErr *exceptions.NoHandlerError
		if errors.As(err, &noHandlerErr) {
			log.Info("No transition handler selectable")
			return ctrl.Result{}, nil
		}
	}

	log.Info("Handler selected", "handler", handler.Name())

	res, err = handler.Change(ctx, r.Client, worker)
	if err != nil {
		return res, err
	}

	return res, r.Status().Update(ctx, worker)

}

func printActivityWorkerInfo(logger *logr.Logger, worker *v1beta1.ActivityWorker) {
	var lastCondition v1.Condition
	if len(worker.Status.Conditions) > 0 {
		lastCondition = worker.Status.Conditions[len(worker.Status.Conditions)-1]
	} else {
		lastCondition = v1.Condition{}
	}

	logger.Info(
		"ActivityWorker",
		"Name", worker.GetName(),
		"Namespace", worker.Namespace,
		"CreatedAt", worker.GetCreationTimestamp().Time.UTC().Format("2006-01-02T15:04:05Z"),
		"LastCondition", map[string]any{
			"Type":               lastCondition.Type,
			"Status":             lastCondition.Status,
			"LastTransitionTime": lastCondition.LastTransitionTime.Time.UTC().Format("2006-01-02T15:04:05Z"),
			"Reason":             lastCondition.Reason,
			"Message":            lastCondition.Message,
		},
	)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ActivityWorkerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1beta1.ActivityWorker{}).
		Named("activityworker").
		Complete(r)
}
