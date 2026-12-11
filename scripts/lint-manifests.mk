# Manifest lint profile registry for kube-linter (RHAI-138221).
#
# Included from the root Makefile. One explicit target per deployment
# context calls scripts/lint-manifests.sh.
#
# Profile names are slash-free (lint-manifests.sh validates a single path
# segment); see docs/rhai/kube-linter-assessment.md for kustomize roots.

LINT_PROFILES := \
	module-controller-openshift \
	module-controller-helm \
	operand-kuberay-openshift-odh \
	operand-kuberay-openshift-rhoai

.PHONY: lint-manifests print-lint-profiles $(addprefix lint-manifests/,$(LINT_PROFILES))

KUSTOMIZE_MODULE := sigs.k8s.io/kustomize/kustomize/v5@v5.8.1
HELM_MODULE := helm.sh/helm/v4/cmd/helm@v4.3.2

lint-manifests/module-controller-openshift:
	bash ./scripts/lint-manifests.sh module-controller-openshift \
	  config/openshift/kustomization.yaml \
	  $(KUSTOMIZE_MODULE) build config/openshift

lint-manifests/module-controller-helm:
	bash ./scripts/lint-manifests.sh module-controller-helm \
	  charts/ray-module-operator/Chart.yaml \
	  $(HELM_MODULE) template ray charts/ray-module-operator \
	  --namespace ray-module-operator-system --include-crds

lint-manifests/operand-kuberay-openshift-odh:
	bash ./scripts/lint-manifests.sh operand-kuberay-openshift-odh \
	  opt/manifests/odh/kuberay/openshift/kustomization.yaml \
	  $(KUSTOMIZE_MODULE) build opt/manifests/odh/kuberay/openshift

lint-manifests/operand-kuberay-openshift-rhoai:
	bash ./scripts/lint-manifests.sh operand-kuberay-openshift-rhoai \
	  opt/manifests/rhoai/kuberay/openshift/kustomization.yaml \
	  $(KUSTOMIZE_MODULE) build opt/manifests/rhoai/kuberay/openshift

lint-manifests: ## Lint every manifest profile (all run; fails afterwards)
	@failed=0; for profile in $(LINT_PROFILES); do \
	  $(MAKE) --no-print-directory lint-manifests/$$profile || failed=1; done; exit $$failed

print-lint-profiles: ## Print the lint profile list, one per line
	@printf '%s\n' $(LINT_PROFILES)