#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

set -euo pipefail

CLUSTER="${E2E_CLUSTER:-documenso-e2e}"
UPTEST_CLOUD_CREDENTIALS="$(cat test/harness/.out/credentials.json)"
export UPTEST_CLOUD_CREDENTIALS
set -a
# shellcheck source=/dev/null
. test/harness/.out/documenso.env
set +a
mkdir -p _output
export KUBECONFIG="$PWD/_output/$CLUSTER.kubeconfig"
kind export kubeconfig --name "$CLUSTER" --kubeconfig "$KUBECONFIG"

make controlplane.up KIND_CLUSTER_NAME="$CLUSTER"
if [ -n "${E2E_PACKAGE:-}" ]; then
  crds=(crd/providers.pkg.crossplane.io crd/deploymentruntimeconfigs.pkg.crossplane.io)
  kubectl -n crossplane-system wait --for=condition=Available deployment --all --timeout=5m
  kubectl wait --for condition=Established --timeout=5m "${crds[@]}"
  {
    cat test/harness/runtimeconfig.yaml
    cat <<EOF
---
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-documenso
spec:
  package: $E2E_PACKAGE
  runtimeConfigRef:
    name: runtimeconfig-provider-documenso
EOF
  } | kubectl apply -f -
  kubectl wait provider.pkg provider-documenso --for condition=Healthy --timeout=5m
else
  hash="$(find apis internal cmd/provider package cluster/images go.mod go.sum -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1)"
  rm -f _output/xpkg/linux_*/*.xpkg
  make build PLATFORMS=linux_amd64
  make e2e.provider KIND_CLUSTER_NAME="$CLUSTER" LOCAL_XPKG_DIGEST="sha256:$hash" DRC_FILE=test/harness/runtimeconfig.yaml
  kubectl wait provider.pkg provider-documenso --for=jsonpath='{.status.currentIdentifier}'="xpkg.crossplane.internal/dev/provider-documenso@sha256:$hash" --timeout=5m
fi
kubectl -n crossplane-system wait --for=condition=Available deployment --all --timeout=5m

for example in $(test/harness/examples.sh); do
  make uptest UPTEST_INPUT_MANIFESTS="$example"
done
