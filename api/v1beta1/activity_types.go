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
	"algatux.dev/kube-activity-engine/api/v1beta1/states"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ActivityInputs map[string]string
type ActivityWorkersStatus map[string]ActivityWorkerStatus

type ActivityWorkerStatus struct {
	Id     string                     `json:"id"`
	Status states.ActivityWorkerState `json:"status"`
}

type ActivityType string

const (
	ActivityTypeScript ActivityType = "SCRIPT"
)

// ActivitySpec defines the desired state of Activity
type ActivitySpec struct {
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	Type ActivityType `json:"type"`
	// +optional
	// +kubebuilder:default={}
	Inputs ActivityInputs `json:"inputs,omitempty"`
}

// ActivityStatus defines the observed state of Activity.
type ActivityStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Activity resource.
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

	// ActivityWorkerStatuses
	WorkersStatus ActivityWorkersStatus `json:"workersStatus,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Activity is the Schema for the activities API
type Activity struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of Activity
	// +required
	Spec ActivitySpec `json:"spec"`

	// status defines the observed state of Activity
	// +optional
	Status ActivityStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// ActivityList contains a list of Activity
type ActivityList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Activity `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Activity{}, &ActivityList{})
}
