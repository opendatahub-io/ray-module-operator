# RHAI kube-linter assessment (RHAI-138221)

## Scope

| Profile | Entry file | Render command | Purpose |
| --- | --- | --- | --- |
| `module-controller-openshift` | `config/openshift/kustomization.yaml` | `kustomize build config/openshift` | ODH/RHOAI module-controller install (Kustomize) |
| `module-controller-helm` | `charts/ray-module-operator/Chart.yaml` | `helm template ray charts/ray-module-operator --namespace ray-module-operator-system --include-crds` | Modular-arch Helm install bundle |
| `operand-kuberay-openshift-odh` | `opt/manifests/odh/kuberay/openshift/kustomization.yaml` | `kustomize build opt/manifests/odh/kuberay/openshift` | Bundled KubeRay operand (ODH distribution) |
| `operand-kuberay-openshift-rhoai` | `opt/manifests/rhoai/kuberay/openshift/kustomization.yaml` | `kustomize build opt/manifests/rhoai/kuberay/openshift` | Bundled KubeRay operand (RHOAI distribution) |

The Ray module controller deploys the `openshift` overlay from `opt/manifests/<dist>/kuberay` at runtime (`internal/constants/constants.go`).

**Canonical local/CI command:** `make lint-manifests` (or `make lint-manifests/<profile>`).

**Pins:** kube-linter `golang.stackrox.io/kube-linter@v0.8.3`, Kustomize `sigs.k8s.io/kustomize/kustomize/v5@v5.8.1`, Helm `helm.sh/helm/v4@v4.3.2`.

## Exclusions (not lint profiles)

- `config/samples/`, `internal/controller/testdata/`, `test/e2e/` Kind assets
- `dist/install.yaml` and other generated install artifacts not used in production paths
- `opt/manifests/*/kuberay/overlays/test-overrides/`, `kubernetes-was-v1alpha2/`
- `opt/manifests/*/kuberay/default-with-webhooks/` — cert-manager webhook path not selected by the module controller (`ManifestOverlay=openshift`)
- CRD bases under `config/crd/bases/` and operand `crd/bases/` are linted via parent overlays, not standalone

## Check adaptations

| Check | Disposition | Evidence |
| --- | --- | --- |
| `access-to-secrets` | Global exclude | KubeRay operand `ClusterRole` watches operand secrets |
| `access-to-create-pods` | Global exclude | KubeRay operand creates Ray worker pods and jobs |
| Other baseline checks | Enabled | See `.kube-linter.yaml` |

## Manifest fixes applied for green lint

- Module controller: include `config/network-policy` in the OpenShift kustomize root; pin default module-controller image tag to `v0.1.0` (kube-linter `latest-tag`)
- Helm chart: align default `values.yaml` image tag with the Kustomize bundle
- RHOAI operand RBAC: drop hardcoded `redhat-ods-applications` on configmap/gateway `ClusterRoleBinding` subjects so the rendered namespace matches the operand `ServiceAccount` (same pattern as opendatahub-io/kuberay RHAI-138235)

## Custom check evidence

Run `bash scripts/kube-linter-custom-checks.sh` — positive/negative fixtures under `scripts/kube-linter-fixtures/`.

## Coverage limits

- Effective runtime RBAC aggregation, platform-injected identities, and controller-time namespace rewriting (`internal/controller/render.go`) are not fully represented in static renders
- Operand-created Ray workloads are out of scope (not in any checked-in install bundle)
- Branch protection must list each `kube-linter (<profile>)` job when enabling required checks