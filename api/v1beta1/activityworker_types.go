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

package v1beta1

import (
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type ActivityJob struct {
	Name            string        `json:"name"`
	Image           string        `json:"image"`
	Command         []string      `json:"command"`
	Args            []string      `json:"args"`
	Env             []v1.EnvVar   `json:"env"`
	ImagePullPolicy v1.PullPolicy `json:"imagePullPolicy"`
}

// ActivityWorkerSpec defines the desired state of ActivityWorker
type ActivityWorkerSpec struct {
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	Job *ActivityJob `json:"job"`
}

// ActivityWorkerStatus defines the observed state of ActivityWorker.
type ActivityWorkerStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the ActivityWorker resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// ActivityWorker is the Schema for the activityworkers API
type ActivityWorker struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of ActivityWorker
	// +required
	Spec ActivityWorkerSpec `json:"spec"`

	// status defines the observed state of ActivityWorker
	// +optional
	Status ActivityWorkerStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// ActivityWorkerList contains a list of ActivityWorker
type ActivityWorkerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ActivityWorker `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ActivityWorker{}, &ActivityWorkerList{})
}
