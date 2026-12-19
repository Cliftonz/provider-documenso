#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load helpers

REF=xpkg.upbound.io/cliftonz/provider-documenso:v0.2.0
ACCESS_ID=0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0
TOKEN=eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJyb2JvdCJ9.c2lnbmF0dXJl

setup() {
  setup_stubs
  stub curl "cp '$BATS_TEST_TMPDIR/up' \"\$2\""
  cd "$BATS_TEST_TMPDIR"
  printf 'CROSSPLANE_CLI_VERSION = v2.2.1\nUP_VERSION = v0.56.0\n' > Makefile
  export XPKG_ACCESS_ID=$ACCESS_ID XPKG_TOKEN=$TOKEN
}

# usage: up_stub LOGIN_STATUS REPOSITORY_ROW
up_stub() {
  cat > "$BATS_TEST_TMPDIR/up" <<STUB
#!/usr/bin/env bash
echo "up \$*" >> "$CALLS"
case \$1 in
  login) exit $1 ;;
  organization) printf 'NAME\ncliftonz\n' ;;
  repository) printf 'NAME   TYPE\n$2\n' ;;
esac
STUB
}

@test "describes both values without printing them" {
  stub docker
  up_stub 0 'provider-documenso   provider'
  run "$ROOT/hack/diagnose-upbound.sh" "$REF"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "XPKG_ACCESS_ID: 36 characters, UUID shape, whitespace no" ]
  [ "${lines[1]}" = "XPKG_TOKEN: ${#TOKEN} characters, JWT shape, whitespace no" ]
  [[ $output != *"$ACCESS_ID"* ]]
  [[ $output != *"$TOKEN"* ]]
}

@test "reports whitespace and unrecognised shapes" {
  stub docker
  up_stub 0 'provider-documenso   provider'
  XPKG_ACCESS_ID='robot id' XPKG_TOKEN='not-a-token' run "$ROOT/hack/diagnose-upbound.sh" "$REF"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "XPKG_ACCESS_ID: 8 characters, unrecognised shape, whitespace yes" ]
  [ "${lines[1]}" = "XPKG_TOKEN: 11 characters, unrecognised shape, whitespace no" ]
}

@test "reports a refused docker login and an accepted up login with its organizations" {
  stub docker 'exit 1'
  up_stub 0 'provider-documenso   provider'
  run "$ROOT/hack/diagnose-upbound.sh" "$REF"
  [ "$status" -eq 0 ]
  [ "${lines[2]}" = "docker login xpkg.upbound.io: refused" ]
  [ "${lines[3]}" = "up login --token XPKG_TOKEN: accepted" ]
  [ "${lines[4]}" = "NAME" ]
  [ "${lines[5]}" = "cliftonz" ]
  [ "${lines[6]}" = "repository cliftonz/provider-documenso: visible" ]
  grep -qxF "docker login xpkg.upbound.io -u $ACCESS_ID --password-stdin" "$CALLS"
  grep -qF "curl -fsSLo" "$CALLS"
  grep -qF "https://cli.upbound.io/stable/v0.56.0/bin/linux_amd64/up" "$CALLS"
  grep -qxF "up repository list --organization cliftonz" "$CALLS"
}

@test "reports a repository the token cannot see" {
  stub docker
  up_stub 0 'provider-posthog   provider'
  run "$ROOT/hack/diagnose-upbound.sh" "$REF"
  [ "$status" -eq 0 ]
  [ "${lines[6]}" = "repository cliftonz/provider-documenso: not visible" ]
  grep -qxF "up repository list --organization cliftonz" "$CALLS"
}

@test "reports an accepted docker login and a refused up login" {
  stub docker
  up_stub 1
  run "$ROOT/hack/diagnose-upbound.sh" "$REF"
  [ "$status" -eq 0 ]
  [ "${lines[2]}" = "docker login xpkg.upbound.io: accepted" ]
  [ "${lines[3]}" = "up login --token XPKG_TOKEN: refused" ]
  [ "${#lines[@]}" -eq 4 ]
}
