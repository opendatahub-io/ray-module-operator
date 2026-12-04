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

package controller

import (
	"context"
	"path/filepath"
	"testing"

	. "github.com/onsi/gomega"
	"github.com/opendatahub-io/odh-platform-utilities/api/common"
	"github.com/opendatahub-io/odh-platform-utilities/framework/controller/actions/gc"
	"github.com/opendatahub-io/odh-platform-utilities/framework/controller/types"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	componentsv1alpha1 "github.com/opendatahub-io/ray-module-operator/api/v1alpha1"
	"github.com/opendatahub-io/ray-module-operator/internal/constants"
)

func TestForceNamespacedResources_OverridesHardcodedNamespace(t *testing.T) {
	objs := []unstructured.Unstructured{
		{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"name":      "kuberay-operator",
					"namespace": "redhat-ods-applications",
				},
			},
		},
		{
			Object: map[string]any{
				"apiVersion": "rbac.authorization.k8s.io/v1",
				"kind":       "ClusterRole",
				"metadata": map[string]any{
					"name": "kuberay-operator",
				},
			},
		},
	}

	forceNamespacedResources("ray-module-test", objs)

	if got := objs[0].GetNamespace(); got != "ray-module-test" {
		t.Errorf("Deployment namespace = %q, want ray-module-test", got)
	}
	if got := objs[1].GetNamespace(); got != "" {
		t.Errorf("ClusterRole namespace = %q, want empty", got)
	}
}

func TestStampPartOfLabels(t *testing.T) {
	objs := []unstructured.Unstructured{
		{
			Object: map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"name": "kuberay-operator",
					"labels": map[string]any{
						"app": "kuberay-operator",
					},
				},
			},
		},
		{
			Object: map[string]any{
				"apiVersion": "apiextensions.k8s.io/v1",
				"kind":       "CustomResourceDefinition",
				"metadata": map[string]any{
					"name": "fakes.lifecycle.ray.test.io",
				},
			},
		},
	}

	stampPartOfLabels(objs)

	if got := objs[0].GetLabels()[gc.DefaultPartOfLabelKey]; got != constants.ComponentName {
		t.Errorf("Deployment part-of = %q, want %s", got, constants.ComponentName)
	}
	if objs[0].GetLabels()["app"] != "kuberay-operator" {
		t.Errorf("existing app label was dropped")
	}
	if _, ok := objs[1].GetLabels()[gc.DefaultPartOfLabelKey]; ok {
		t.Errorf("CRD must not get part-of label")
	}
}

func TestRenderKustomizePodMonitor(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state common.ManagementState
		want  string
	}{
		{name: "default", want: "--feature-gates=RayClusterNetworkPolicy=true,RayClusterMTLS=true,RayClusterPodMonitor=true"},
		{name: "managed", state: common.Managed, want: "--feature-gates=RayClusterNetworkPolicy=true,RayClusterMTLS=true,RayClusterPodMonitor=true"},
		{name: "removed", state: common.Removed, want: "--feature-gates=RayClusterNetworkPolicy=true,RayClusterMTLS=true,RayClusterPodMonitor=false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			rr := &types.ReconciliationRequest{
				Instance:  &componentsv1alpha1.Ray{Spec: componentsv1alpha1.RaySpec{PodMonitor: tc.state}},
				Manifests: []types.ManifestInfo{{Path: "kuberay", ContextDir: "openshift"}},
			}
			render := RenderKustomize(filepath.Join("testdata", "manifests"), func(context.Context, *types.ReconciliationRequest) (string, error) {
				return "test-apps", nil
			})
			g.Expect(render(t.Context(), rr)).To(Succeed())
			dep := findResource(t, indexByGVK(rr.Resources), gvk{"apps/v1", "Deployment"}, "kuberay-operator")
			containers, _, err := unstructured.NestedSlice(dep.Object, "spec", "template", "spec", "containers")
			g.Expect(err).NotTo(HaveOccurred())
			args, _, err := unstructured.NestedStringSlice(containers[0].(map[string]any), "args")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(args).To(Equal([]string{"--leader-elect=true", tc.want}))
			before := dep.DeepCopy()
			g.Expect(setPodMonitorFeatureGate(rr.Resources, tc.state != common.Removed)).To(Succeed())
			after := findResource(t, indexByGVK(rr.Resources), gvk{"apps/v1", "Deployment"}, "kuberay-operator")
			g.Expect(after.Object).To(Equal(before.Object), "rendering an unchanged gate must be idempotent")
		})
	}
}

func TestSetPodMonitorFeatureGateAddsMissingFlag(t *testing.T) {
	g := NewWithT(t)
	obj := unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "apps/v1", "kind": "Deployment", "metadata": map[string]any{"name": "kuberay-operator"},
		"spec": map[string]any{"template": map[string]any{"spec": map[string]any{"containers": []any{
			map[string]any{"name": "kuberay-operator"}, map[string]any{"name": "proxy", "args": []any{"--secure-listen-address=:8443"}},
		}}}},
	}}
	resources := []unstructured.Unstructured{obj}
	g.Expect(setPodMonitorFeatureGate(resources, false)).To(Succeed())
	containers, _, err := unstructured.NestedSlice(obj.Object, "spec", "template", "spec", "containers")
	g.Expect(err).NotTo(HaveOccurred())
	args, _, err := unstructured.NestedStringSlice(containers[0].(map[string]any), "args")
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(args).To(Equal([]string{"--feature-gates=RayClusterPodMonitor=false"}))
	proxyArgs, _, err := unstructured.NestedStringSlice(containers[1].(map[string]any), "args")
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(proxyArgs).To(Equal([]string{"--secure-listen-address=:8443"}))
}
