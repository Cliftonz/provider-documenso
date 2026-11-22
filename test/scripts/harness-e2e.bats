#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
  mkdir -p test/harness/.out examples/namespaced/testhooks
  cp "$ROOT/test/harness/e2e.sh" "$ROOT/test/harness/examples.sh" "$ROOT/test/harness/runtimeconfig.yaml" test/harness/
  echo '{"token":"api_t","url":"http://u"}' > test/harness/.out/credentials.json
  printf 'DOCUMENSO_URL=http://h\nDOCUMENSO_TOKEN=api_t\n' > test/harness/.out/documenso.env
  stub kind
  stub make 'if [ "$1" = uptest ]; then echo "$UPTEST_CLOUD_CREDENTIALS $DOCUMENSO_URL $DOCUMENSO_TOKEN" >> uptest.env; fi'
  stub kubectl 'if [ "$1" = apply ]; then cat >> applied.yaml; fi'
}

example() {
  mkdir -p "examples/namespaced/$1/v1alpha1"
  printf 'kind: X\n' > "examples/namespaced/$1/v1alpha1/$1.yaml"
}

@test "package mode installs the given package instead of building and runs uptest on every example" {
  example folder
  example envelope
  E2E_PACKAGE=xpkg.upbound.io/cliftonz/provider-documenso:v9.9.9 run test/harness/e2e.sh
  [ "$status" -eq 0 ]
  [ "$(grep '^make uptest' "$CALLS")" = "$(printf 'make uptest UPTEST_INPUT_MANIFESTS=examples/namespaced/envelope/v1alpha1/envelope.yaml\nmake uptest UPTEST_INPUT_MANIFESTS=examples/namespaced/folder/v1alpha1/folder.yaml')" ]
  grep -q 'package: xpkg.upbound.io/cliftonz/provider-documenso:v9.9.9' applied.yaml
  grep -q 'kind: DeploymentRuntimeConfig' applied.yaml
  grep -q 'kubectl wait provider.pkg provider-documenso --for condition=Healthy' "$CALLS"
}

@test "local mode builds and deploys the provider pinned to a source digest" {
  mkdir -p apis internal cmd/provider package cluster/images
  touch apis/a.go go.mod go.sum
  run test/harness/e2e.sh
  [ "$status" -eq 0 ]
  grep -qx 'make build PLATFORMS=linux_amd64' "$CALLS"
  digest=$(sed -n 's/^make e2e.provider KIND_CLUSTER_NAME=documenso-e2e LOCAL_XPKG_DIGEST=\(sha256:[0-9a-f]\{64\}\) DRC_FILE=test\/harness\/runtimeconfig.yaml$/\1/p' "$CALLS")
  [ -n "$digest" ]
  grep -qF "kubectl wait provider.pkg provider-documenso --for=jsonpath={.status.currentIdentifier}=xpkg.crossplane.internal/dev/provider-documenso@$digest" "$CALLS"
  [ ! -e applied.yaml ]
}

@test "local mode deploys only the freshly built package" {
  mkdir -p apis internal cmd/provider package cluster/images _output/xpkg/linux_amd64 _output/xpkg/linux_arm64
  touch apis/a.go go.mod go.sum _output/xpkg/linux_amd64/provider-documenso-v0.0.0-1.gold.xpkg _output/xpkg/linux_arm64/provider-documenso-v0.0.0-1.gold.xpkg
  stub make 'if [ "$1" = build ]; then touch _output/xpkg/linux_amd64/provider-documenso-v0.0.0-2.gnew.xpkg; fi
if [ "$1" = e2e.provider ]; then ls _output/xpkg/linux_*/*.xpkg >> deployed; fi'
  run test/harness/e2e.sh
  [ "$status" -eq 0 ]
  [ "$(ls _output/xpkg/linux_*/*.xpkg)" = _output/xpkg/linux_amd64/provider-documenso-v0.0.0-2.gnew.xpkg ]
  [ "$(cat deployed)" = _output/xpkg/linux_amd64/provider-documenso-v0.0.0-2.gnew.xpkg ]
}

@test "exports the credentials and the hook environment to uptest" {
  example folder
  E2E_PACKAGE=p run test/harness/e2e.sh
  [ "$status" -eq 0 ]
  [ "$(cat uptest.env)" = '{"token":"api_t","url":"http://u"} http://h api_t' ]
}

@test "succeeds without running uptest when there are no examples" {
  E2E_PACKAGE=p run test/harness/e2e.sh
  [ "$status" -eq 0 ]
  grep -q '^make controlplane.up KIND_CLUSTER_NAME=documenso-e2e$' "$CALLS"
  ! grep -q '^make uptest' "$CALLS"
}
