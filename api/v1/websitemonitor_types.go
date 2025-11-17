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

// WebsiteMonitorSpec defines the desired state of WebsiteMonitor
type WebsiteMonitorSpec struct {
	// +kubebuilder:validation:Required
	URL string `json:"url"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(s|m|h))+$"
	CheckInterval string `json:"checkInterval"`
}

type WebsiteMonitorStatus struct {
	// HealthStatus shows the last known health of the website.
	// +kubebuilder:validation:Optional
	HealthStatus string `json:"healthStatus,omitempty"`

	// HTTPStatusCode was the last HTTP status code received.
	// +kubebuilder:validation:Optional
	HTTPStatusCode int `json:"httpStatusCode,omitempty"`

	// LastCheckTime was the last time the monitor performed a check.
	// +kubebuilder:validation:Optional
	LastCheckTime metav1.Time `json:"lastCheckTime,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// WebsiteMonitor is the Schema for the websitemonitors API
type WebsiteMonitor struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of WebsiteMonitor
	// +required
	Spec WebsiteMonitorSpec `json:"spec"`

	// status defines the observed state of WebsiteMonitor
	// +optional
	Status WebsiteMonitorStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// WebsiteMonitorList contains a list of WebsiteMonitor
type WebsiteMonitorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []WebsiteMonitor `json:"items"`
}

func init() {
	SchemeBuilder.Register(&WebsiteMonitor{}, &WebsiteMonitorList{})
}
