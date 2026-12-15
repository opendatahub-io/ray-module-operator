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
	"strings"
	"testing"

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

func TestRenderKustomizeDoesNotInjectRayClusterPodMonitorGate(t *testing.T) {
	t.Run("podMonitor state does not alter feature gates", func(t *testing.T) {
		for _, state := range []common.ManagementState{"", common.Managed, common.Removed} {
			t.Run(string(state), func(t *testing.T) {
				rr := &types.ReconciliationRequest{
					Instance:  &componentsv1alpha1.Ray{Spec: componentsv1alpha1.RaySpec{PodMonitor: state}},
					Manifests: []types.ManifestInfo{{Path: "kuberay", ContextDir: "openshift"}},
				}
				render := RenderKustomize(filepath.Join("testdata", "manifests"), func(context.Context, *types.ReconciliationRequest) (string, error) {
					return "test-apps", nil
				})
				if err := render(t.Context(), rr); err != nil {
					t.Fatalf("render: %v", err)
				}
				dep := findResource(t, indexByGVK(rr.Resources), gvk{"apps/v1", "Deployment"}, "kuberay-operator")
				containers, _, err := unstructured.NestedSlice(dep.Object, "spec", "template", "spec", "containers")
				if err != nil {
					t.Fatalf("read containers: %v", err)
				}
				args, _, err := unstructured.NestedStringSlice(containers[0].(map[string]any), "args")
				if err != nil {
					t.Fatalf("read args: %v", err)
				}
				want := "--feature-gates=RayClusterNetworkPolicy=true,RayClusterMTLS=true"
				if args[1] != want {
					t.Fatalf("args = %v, want leader-elect + %q", args, want)
				}
				for _, arg := range args {
					if strings.Contains(arg, "RayClusterPodMonitor") {
						t.Fatalf("render must not inject removed gate RayClusterPodMonitor: %q", arg)
					}
				}
			})
		}
	})
}
