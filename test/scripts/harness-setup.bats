#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load harness-helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
  stub kubectl 'if [ "${*: -3}" = "apply -f -" ]; then cat >> applied.yaml; fi'
  KUBECTL=kubectl UPTEST_CLOUD_CREDENTIALS='{"token":"api_t","url":"http://u"}' run "$ROOT/test/harness/setup.sh"
}

@test "stores the credentials as provider-secret in crossplane-system and default" {
  [ "$status" -eq 0 ]
  for ns in crossplane-system default; do
    grep -qF "kubectl -n $ns create secret generic provider-secret --from-literal=credentials={\"token\":\"api_t\",\"url\":\"http://u\"}" "$CALLS"
  done
}

@test "applies a ClusterProviderConfig and a namespaced ProviderConfig named default reading that secret" {
  [ "$status" -eq 0 ]
  [ "$(yq -o json -I0 '[.apiVersion, .kind, .metadata.name, .metadata.namespace, .spec.credentials]' applied.yaml)" = "$(printf '%s\n%s' \
    '["documenso.m.clifton.quest/v1beta1","ClusterProviderConfig","default",null,{"source":"Secret","secretRef":{"name":"provider-secret","namespace":"crossplane-system","key":"credentials"}}]' \
    '["documenso.m.clifton.quest/v1beta1","ProviderConfig","default","default",{"source":"Secret","secretRef":{"name":"provider-secret","namespace":"default","key":"credentials"}}]')" ]
}
