#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
  cp -r "$ROOT/test/harness" harness
  rm -rf harness/.out
  stub kind
}

@test "saas mode writes the credentials from the environment without deploying Documenso" {
  stub kubectl 'exit 1'
  E2E_TARGET=saas DOCUMENSO_TOKEN=api_abc DOCUMENSO_URL=https://sign.example.com run harness/up.sh
  [ "$status" -eq 0 ]
  [ "$(jq -c . harness/.out/credentials.json)" = '{"token":"api_abc","url":"https://sign.example.com"}' ]
  [ "$(cat harness/.out/documenso.env)" = "$(printf 'DOCUMENSO_URL=https://sign.example.com\nDOCUMENSO_TOKEN=api_abc')" ]
}

@test "saas mode defaults the url to app.documenso.com" {
  E2E_TARGET=saas DOCUMENSO_TOKEN=api_abc run env -u DOCUMENSO_URL harness/up.sh
  [ "$status" -eq 0 ]
  [ "$(jq -r .url harness/.out/credentials.json)" = https://app.documenso.com ]
}

@test "fails on an unknown E2E_TARGET" {
  E2E_TARGET=SaaS DOCUMENSO_TOKEN=api_abc run harness/up.sh
  [ "$status" -ne 0 ]
  [ ! -e harness/.out/credentials.json ]
  [ "$output" = 'unknown E2E_TARGET "SaaS", expected kind or saas' ]
}

kind_up() {
  stub kubectl "if [ \"\${*: -3}\" = 'apply -f -' ]; then cat >> $PWD/applied.yaml; fi"
  printf '#!/usr/bin/env bash\necho "bootstrap $*" >> "%s"\n%s\n' "$CALLS" "$1" > harness/bootstrap.sh
  run harness/up.sh
}

@test "kind mode writes the in-cluster Service URL for the provider and the NodePort URL for the hooks" {
  kind_up 'echo api_0123456789abcdef'
  [ "$status" -eq 0 ]
  [ "$(jq -c . harness/.out/credentials.json)" = '{"token":"api_0123456789abcdef","url":"http://documenso.documenso.svc.cluster.local:3000"}' ]
  [ "$(cat harness/.out/documenso.env)" = "$(printf 'DOCUMENSO_URL=http://localhost:30300\nDOCUMENSO_TOKEN=api_0123456789abcdef')" ]
  grep -qx 'bootstrap documenso-e2e http://localhost:30300' "$CALLS"
}

@test "kind mode deploys the images pinned in images.env" {
  kind_up 'echo api_0123456789abcdef'
  [ "$status" -eq 0 ]
  for image in DOCUMENSO_IMAGE POSTGRES_IMAGE INBUCKET_IMAGE; do
    pinned=$(sed -n "s/^$image=//p" harness/images.env)
    [[ "$pinned" == *:*@sha256:* ]]
    grep -q "image: $pinned\$" applied.yaml
  done
  ! grep -q '\${' applied.yaml
}

@test "kind mode mounts a signing certificate that opens with the configured passphrase" {
  kind_up 'echo api_0123456789abcdef'
  [ "$status" -eq 0 ]
  grep -q 'create secret generic signing-certificate --from-file=cert.p12=.out/cert.p12' "$CALLS"
  passphrase=$(yq -r 'select(.kind == "ConfigMap" and .metadata.name == "documenso") | .data.NEXT_PRIVATE_SIGNING_PASSPHRASE' applied.yaml)
  openssl pkcs12 -in harness/.out/cert.p12 -noout -passin "pass:$passphrase"
  path=$(yq -r 'select(.kind == "ConfigMap" and .metadata.name == "documenso") | .data.NEXT_PRIVATE_SIGNING_LOCAL_FILE_PATH' applied.yaml)
  mount=$(yq -r 'select(.kind == "Deployment" and .metadata.name == "documenso") | .spec.template.spec.containers[0].volumeMounts[] | select(.name == "signing-certificate") | .mountPath' applied.yaml)
  [ "$path" = "$mount/cert.p12" ]
}

@test "kind mode writes no credentials when the bootstrap fails" {
  kind_up 'exit 1'
  [ "$status" -ne 0 ]
  [ ! -e harness/.out/credentials.json ]
  [ ! -e harness/.out/documenso.env ]
}
