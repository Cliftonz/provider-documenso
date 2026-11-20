#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load harness-helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
  cp -r "$ROOT/test/harness" harness
  mkdir -p harness/.out
  touch harness/.out/credentials.json harness/.out/documenso.env harness/.out/cert.p12
  stub kind
}

@test "deletes the cluster and everything bound to it" {
  run harness/down.sh
  [ "$status" -eq 0 ]
  grep -qx 'kind delete cluster --name documenso-e2e' "$CALLS"
  [ ! -e harness/.out ]
}

@test "deletes the cluster named by E2E_CLUSTER" {
  E2E_CLUSTER=other run harness/down.sh
  [ "$status" -eq 0 ]
  grep -qx 'kind delete cluster --name other' "$CALLS"
}
