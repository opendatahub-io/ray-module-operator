# ray-module-operator README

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

Set `spec.components.ray.podMonitor: Removed` in the DataScienceCluster to
turn off automatic Ray workload monitoring. The platform projects this value to
`Ray/default-ray`; this operator renders it as the KubeRay
`RayClusterPodMonitor` feature gate. Allowed values are `Managed` and `Removed`,
with `Managed` as the default. Disabling removes owned PodMonitors and metrics
ingress policies; re-enabling restores them without restarting Ray workloads.
Changing the value rolls the KubeRay operator Deployment. This requires a KubeRay
image supporting the feature gate.

Release this module's CRD and controller before exposing the DSC field. Update
both ODH and RHOAI module manifest pins in the platform operator to revisions
containing the new CRD; an older schema drops the new field.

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
