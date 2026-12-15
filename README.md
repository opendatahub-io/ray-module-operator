# ray-module-operator

Module operator for the Ray component in OpenDataHub. Manages the lifecycle of the
KubeRay operator (install, upgrade, status, removal) as part of the ODH modular architecture.

## Overview

This operator reconciles a `Ray` custom resource (`components.platform.opendatahub.io/v1alpha1`)
and is deployed by the ODH platform operator when the Ray module is enabled.

**Epic:** [RHOAIENG-62503](https://redhat.atlassian.net/browse/RHOAIENG-62503)
**Feature:** [RHAISTRAT-1064](https://redhat.atlassian.net/browse/RHAISTRAT-1064)

## Development

### Prerequisites

- Go 1.25+
- Docker or Podman

### Build

```sh
make build
```

### Test

```sh
make test
```

### Lint

```sh
make lint
```

### Konflux-equivalent build check (PR lane)

See [docs/component-build-release-check.md](docs/component-build-release-check.md). Fast local run:

```sh
SKIP_DOCKER=1 ./scripts/validate-build.sh
```

### Docker Build

```sh
make docker-build IMG=quay.io/opendatahub/odh-ray-module-operator:latest
```

### Operand manifests

The Ray module owns the KubeRay operand manifests. Platform installation
manifests contain only the module operator; the image carries the selected
KubeRay snapshot under `/opt/manifests/kuberay`.

Normal builds use the committed snapshots under `opt/manifests/{odh,rhoai}`.
Run `make update-manifests` in a connected environment to refresh them from
the pinned upstream KubeRay commits.

Release the [PodMonitor RBAC update](https://redhat.atlassian.net/browse/RHAI-23212)
with or before the [KubeRay PodMonitor controller](https://redhat.atlassian.net/browse/RHAI-23206).

### Monitoring

**Release pairing:** Ship this module together with a KubeRay operator image that
includes [opendatahub-io/kuberay#284](https://github.com/opendatahub-io/kuberay/pull/284)
(no `RayClusterPodMonitor` feature gate). The bundled `params.env` image tag is a
snapshot default; installs override the operand image via platform `RELATED_IMAGE_*`
values.

**Workload metrics:** KubeRay creates PodMonitors only when a `RayCluster` (or
RayJob-managed cluster) carries the monitoring opt-in annotation documented in
upstream KubeRay `DEVELOPMENT.md`. Ray-module-operator does not annotate
RayClusters; platform components, users, or supporting controllers must set it.

**Upgrade impact:** Previously, `spec.components.ray.podMonitor: Managed` (DSC
default) enabled monitoring through the removed feature gate. After this fix,
clusters that never had the annotation will not get PodMonitors until the
annotation is applied; existing PodMonitors are not removed by this change alone.

**DSC field `spec.components.ray.podMonitor`:** Still projected to `Ray/default-ray`
for schema compatibility. The module operator does not map it to Deployment args or
feature gates anymore ([RHAI-151518](https://redhat.atlassian.net/browse/RHAI-151518)).
Reimplementing global disable for `Removed` (delete owned monitors / block creation)
is follow-up work if product still requires it.

Operand overlays set `RHOAI_MONITORING_*` on the KubeRay Deployment from
`opt/manifests/*/kuberay/openshift/params.env` (collector namespace and labels for
metrics NetworkPolicies). Refresh snapshots with `make update-manifests` when
bumping the pinned KubeRay SHAs.

## License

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
