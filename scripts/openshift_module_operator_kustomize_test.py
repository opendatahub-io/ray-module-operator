"""Regression tests for the module-controller OpenShift Kustomize overlay."""

from pathlib import Path
import os
import shutil
import subprocess

import yaml


REPO_ROOT = Path(__file__).absolute().parent.parent


def kustomize_command():
    """Return an available Kustomize command for local and CI environments."""
    configured_binary = os.environ.get("KUSTOMIZE_BIN")
    if configured_binary:
        return [configured_binary, "build"]

    local_binary = REPO_ROOT / "bin/kustomize"
    if local_binary.is_file() and os.access(str(local_binary), os.X_OK):
        return [str(local_binary), "build"]

    kubectl = shutil.which("kubectl")
    if kubectl:
        return [kubectl, "kustomize"]

    raise RuntimeError("Neither Kustomize nor kubectl kustomize is available")


def render_openshift_overlay():
    """Render the module-controller OpenShift overlay."""
    result = subprocess.run(
        kustomize_command() + [str(REPO_ROOT / "config/openshift")],
        check=True,
        capture_output=True,
        text=True,
    )
    return [obj for obj in yaml.safe_load_all(result.stdout) if obj]


def test_module_operator_deployment_service_account():
    """OpenShift overlay must wire the controller Deployment to its ServiceAccount."""
    deployment = next(
        obj
        for obj in render_openshift_overlay()
        if obj.get("kind") == "Deployment"
        and obj.get("metadata", {}).get("name") == "ray-module-operator-controller-manager"
    )
    assert deployment["spec"]["template"]["spec"]["serviceAccountName"] == (
        "ray-module-operator-controller-manager"
    )


def test_module_operator_includes_openshift_scc():
    """OpenShift overlay ships the Ray operand SCC fragment (not in generic default)."""
    kinds = {obj.get("kind") for obj in render_openshift_overlay()}
    assert "SecurityContextConstraints" in kinds