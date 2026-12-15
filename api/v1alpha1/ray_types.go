/*
Copyright 2026.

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

package v1alpha1

import (
	"github.com/opendatahub-io/odh-platform-utilities/api/common"
	fwapi "github.com/opendatahub-io/odh-platform-utilities/framework/api"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const RayInstanceName = "default-ray"

// RaySpec defines the desired state of the Ray module.
type RaySpec struct {
	common.ManagementSpec `json:",inline"`

	// ApplicationsNamespace is the namespace where the module operator deploys
	// operand resources. Projected by the platform operator; immutable once set.
	// +optional
	ApplicationsNamespace string `json:"applicationsNamespace,omitempty"`

	// PodMonitor is projected from the DataScienceCluster for API compatibility.
	// It no longer changes operator behavior: KubeRay dropped the RayClusterPodMonitor
	// feature gate (opendatahub-io/kuberay#284). Workload metrics monitoring is opt-in
	// per RayCluster via annotation; see the Monitoring section in README.md.
	// Allowed values are Managed and Removed; default Managed when omitted.
	// +kubebuilder:validation:Enum=Managed;Removed
	// +kubebuilder:default=Managed
	// +optional
	PodMonitor common.ManagementState `json:"podMonitor,omitempty"`
}

// Distribution describes the platform distribution context the module
// is currently aligned to. The module operator populates this from the
// ConfigMap values after completing any required upgrade process.
//
// +kubebuilder:object:generate=true
type Distribution struct {
	// Name is the distribution name (e.g., SelfManagedRHOAI, OpenDataHub, Standalone).
	// +optional
	Name string `json:"name,omitempty"`
	// Version is the distribution version (e.g., 3.5.1, 0.0.0).
	// +optional
	Version string `json:"version,omitempty"`
}

// RayStatus defines the observed state of the Ray module.
type RayStatus struct {
	fwapi.Status                 `json:",inline"`
	fwapi.ComponentReleaseStatus `json:",inline"`

	// Distribution is the platform distribution context this module is aligned to.
	// +optional
	Distribution Distribution `json:"distribution,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:validation:XValidation:rule="self.metadata.name == 'default-ray'",message="Ray name must be default-ray"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.spec.applicationsNamespace) || oldSelf.spec.applicationsNamespace == '' || self.spec.applicationsNamespace == oldSelf.spec.applicationsNamespace",message="applicationsNamespace is immutable once set"

// Ray is the module CR reconciled by the Ray module operator.
type Ray struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RaySpec   `json:"spec,omitempty"`
	Status RayStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// RayList contains a list of Ray.
type RayList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Ray `json:"items"`
}

func (r *Ray) GetStatus() *fwapi.Status {
	return &r.Status.Status
}

func (r *Ray) GetConditions() []fwapi.Condition {
	return r.Status.Conditions
}

func (r *Ray) SetConditions(conditions []fwapi.Condition) {
	r.Status.Conditions = conditions
}

func (r *Ray) GetReleaseStatus() *fwapi.ComponentReleaseStatus {
	return &r.Status.ComponentReleaseStatus
}

func (r *Ray) SetReleaseStatus(status fwapi.ComponentReleaseStatus) {
	r.Status.ComponentReleaseStatus = status
}

var _ fwapi.PlatformObject = &Ray{}
