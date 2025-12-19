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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// AureoleAppSpec defines the desired state of AureoleApp.
type AureoleAppSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	FrontendReplicas int32  `json:"frontendReplicas"`
	BackendReplicas  int32  `json:"backendReplicas"`
	PostgresStorage  string `json:"postgresStorage"`
	BackendCPU       string `json:"backendCPU,omitempty"`
	BackendMemory    string `json:"backendMemory,omitempty"`
}

// AureoleAppStatus defines the observed state of AureoleApp.
type AureoleAppStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	Ready bool `json:"ready"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// AureoleApp is the Schema for the aureoleapps API.
type AureoleApp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AureoleAppSpec   `json:"spec,omitempty"`
	Status AureoleAppStatus `json:"status,omitempty"`
}

type ResourceSpec struct {
	// +kubebuilder:default="250m"
	CPU string `json:"cpu,omitempty"`

	// +kubebuilder:default="512Mi"
	Memory string `json:"memory,omitempty"`
}

// +kubebuilder:object:root=true

// AureoleAppList contains a list of AureoleApp.
type AureoleAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AureoleApp `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AureoleApp{}, &AureoleAppList{})
}
