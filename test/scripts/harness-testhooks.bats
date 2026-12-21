#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
  cat > x-api.sh <<HOOK
. "$ROOT/examples/namespaced/testhooks/documenso.sh"
MR=folder.folder.documenso.m.clifton.quest/x
object() { get /folder/x; }
CREATED='.name == "a"'
UPDATED='.name == "b"'
assert_api "\$@"
HOOK
  stub kubectl
  stub sleep "[ \$(grep -c ^sleep $CALLS) -le 60 ] || kill -9 \$PPID"
}

api_returns() {
  stub curl "printf '%s\n%s' '$2' $1"
}

@test "hook asserts the created object through the API with the raw api token" {
  api_returns 200 '{"name":"a"}'
  KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh
  [ "$status" -eq 0 ]
  grep -q 'curl .*-H Authorization: api_tok http://h/api/v2/folder/x$' "$CALLS"
}

@test "created hook snapshots the MR's atProvider so later phases can read it with at" {
  stub kubectl 'echo "{\"status\":{\"atProvider\":{\"id\":\"f1\"}}}"'
  echo 'echo "at id: $(at id)"' >> x-api.sh
  api_returns 200 '{"name":"a"}'
  TMPDIR="$BATS_TEST_TMPDIR" KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh
  [ "$status" -eq 0 ]
  [ "${lines[-1]}" = 'at id: f1' ]
  [ "$(jq -c . "$BATS_TEST_TMPDIR/documenso-e2e-x-api.json")" = '{"id":"f1"}' ]
  grep -qx 'kubectl -n default get folder.folder.documenso.m.clifton.quest/x -o json' "$CALLS"
}

@test "hook fails when the API object does not match" {
  api_returns 200 '{"name":"a"}'
  KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh updated
  [ "$status" -ne 0 ]
}

@test "hook treats a 404 as deleted" {
  api_returns 404 '{"message":"Not found"}'
  KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh deleted
  [ "$status" -eq 0 ]
}

@test "hook treats a soft-deleted object as deleted" {
  api_returns 200 '{"deletedAt":"2026-12-20T00:00:00Z"}'
  KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh deleted
  [ "$status" -eq 0 ]
}

@test "hook gives up on a live object after 60 attempts 5 seconds apart" {
  api_returns 200 '{"deletedAt":null}'
  KUBECTL=kubectl DOCUMENSO_URL=http://h DOCUMENSO_TOKEN=api_tok run bash x-api.sh deleted
  [ "$status" -eq 1 ]
  [ "$(grep -c ^curl "$CALLS")" -eq 60 ]
  [ "$(grep -cx 'sleep 5' "$CALLS")" -eq 60 ]
}
