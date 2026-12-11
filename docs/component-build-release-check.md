# Component build release check (RHAI-138613)

L2 PR validation that mirrors Konflux **odh-ray-module-operator** before changes merge.

## Konflux target

| Field | Value |
|-------|--------|
| Component | `odh-ray-module-operator` |
| Pipeline | `.tekton/odh-ray-module-operator-pull-request.yaml` |
| Dockerfile | `Dockerfile` (repository root) |
| Build context | `.` |

Only this `.tekton` PR target exists in the repository today.

## What runs

1. **Tekton inventory** — PR pipeline params match `Dockerfile` and path-context `.`.
2. **Hermetic preflight** — `go.mod` / `go.sum`, `go mod verify`, `go mod download`.
3. **Dockerfile inputs** — every root `COPY` source exists; bundled operand trees under `opt/manifests/{odh,rhoai}/kuberay`.
4. **Manifests / RBAC** — `kustomize build` for `config/crd`, `config/default`, `config/openshift`, and operand `opt/manifests/*/kuberay/openshift`;
   deployment uses `serviceAccountName: ray-module-operator-controller-manager`.
5. **Helm install bundle** — `charts/ray-module-operator/files/resources.yaml` contains CRDs (synced from OpenShift Kustomize).
6. **Image build** — `docker build -f Dockerfile` with repository root context (same as Konflux).
7. **Image smoke** — image `USER 1001`, `/manager -h` succeeds.
8. **Kind (optional)** — load image and rollout `config/default` when `RUN_KIND=1`.

Existing repo checks stay authoritative for their scopes; this lane does not duplicate them:

| Lane | Examples |
|------|----------|
| Unit / e2e | `make test`, `make test-e2e` (CI) |
| kube-linter | `make lint-manifests` (RHAI-138221) |
| Konflux PAC | `Red Hat Konflux / odh-ray-module-operator-on-pull-request` |
| Helm chart lint | `make helm-lint`, `make helm-chart-sync-check` |

## Local commands

From the repository root:

```bash
chmod +x scripts/validate-build.sh

# Fast path (no Docker / no Kind): hermetic + manifests + pytest overlay tests
SKIP_DOCKER=1 ./scripts/validate-build.sh

# Full Konflux-equivalent image build (needs Red Hat registry access for UBI bases)
./scripts/validate-build.sh

# Image build + Kind rollout smoke
RUN_KIND=1 ./scripts/validate-build.sh
```

Requires **Go 1.26**, **kubectl** (or **kustomize**), and **docker** for full runs. OpenShift overlay tests need **python3**, **pytest**, and **pyyaml** (`pip install pyyaml pytest`).

## CI

Workflow: `.github/workflows/component-build-release-check.yml`

- **Required check name (after branch protection):** `Build Validation Summary`
- The workflow runs on **every** pull request so the summary job always reports (safe as a required check — irrelevant PRs **skip** validation but **pass** the summary; they never stay pending).
- **Skips** full validation (summary still succeeds):
  - Draft pull requests
  - PR title contains `[skip build-check]`
  - `skip-build-check` label
  - PR diff does not touch watched paths (see below)

**Watched paths** (full validation runs only when the PR changes at least one):

- `.tekton/odh-ray-module-operator-*.yaml`
- `Dockerfile`, `go.mod`, `go.sum`
- `api/`, `cmd/`, `internal/`, `config/`, `hack/`
- `charts/ray-module-operator/**`, `opt/manifests/**`
- `scripts/validate-build.sh`, `scripts/openshift_module_operator_kustomize_test.py`
- `.github/workflows/component-build-release-check.yml`
- `docs/component-build-release-check.md`

Docs-only, workflow-only (other lanes), and `test/` changes outside watched paths skip the heavy job by design.

Manual run: **Actions → Component build release check → Run workflow** (optional `run_kind`, `skip_docker`).

## Fault injection (evidence for RHAI-138613)

Each failure class should be demonstrated once:

```bash
FAULT_INJECT=go-sum-missing SKIP_DOCKER=1 ./scripts/validate-build.sh   # hermetic
FAULT_INJECT=dockerfile-copy-missing SKIP_DOCKER=1 ./scripts/validate-build.sh
FAULT_INJECT=kustomize-broken SKIP_DOCKER=1 ./scripts/validate-build.sh
```

## Coverage limits

| Catchable on PR | Not covered (use other lanes) |
|-----------------|-------------------------------|
| Broken `Dockerfile`, missing `COPY` / operand bundles | Multi-arch Konflux builds |
| Missing / corrupt `go.sum` | Konflux cert-preflight, SAST, CHI |
| Module-controller and operand OpenShift kustomize regressions | Full ODH/RHOAI platform install (L3/L4) |
| Wrong image user / binary won’t start | Release sign-off |
| Optional Kind reconcile smoke | Operand reconciliation e2e in live clusters |
| Helm bundle drift vs `config/openshift` | Covered by `make helm-chart-sync-check` in CI |

## References

- Jira: [RHAI-138613](https://redhat.atlassian.net/browse/RHAI-138613)
- Skill: [component-build-release-check](https://github.com/red-hat-data-services/rhoai-guardrail-skills/tree/main/.agents/skills/component-build-release-check)