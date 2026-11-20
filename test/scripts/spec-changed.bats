#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

setup() {
  ROOT=$(cd "$BATS_TEST_DIRNAME/../.." && pwd)
  cd "$BATS_TEST_TMPDIR"
}

schema() {
  printf '{"openapi":"3.0.3","info":{"title":"Documenso v2 API","version":"%s"},"paths":{%s}}\n' "$1" "$2"
}

@test "reports unchanged when the fresh schema matches the pinned one" {
  schema 1.0.0 > pinned.json
  schema 1.0.0 > fresh.json
  run "$ROOT/hack/spec-changed.sh" pinned.json fresh.json
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=false\nold_version=1.0.0\nnew_version=1.0.0')" ]
}

@test "reports changed when the content differs under the same version" {
  schema 1.0.0 > pinned.json
  schema 1.0.0 '"/api/v2/envelope":{}' > fresh.json
  run "$ROOT/hack/spec-changed.sh" pinned.json fresh.json
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=true\nold_version=1.0.0\nnew_version=1.0.0')" ]
}

@test "reports changed with both versions when the version moves" {
  schema 1.0.0 > pinned.json
  schema 1.1.0 > fresh.json
  run "$ROOT/hack/spec-changed.sh" pinned.json fresh.json
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=true\nold_version=1.0.0\nnew_version=1.1.0')" ]
}

@test "fails without reporting when an input is missing" {
  schema 1.0.0 > pinned.json
  run "$ROOT/hack/spec-changed.sh" pinned.json missing.json
  [ "$status" -ne 0 ]
  [[ "$output" != *changed=* ]]
}

@test "fails when a version cannot be read" {
  schema 1.0.0 > pinned.json
  printf '{"info": [\n' > fresh.json
  run "$ROOT/hack/spec-changed.sh" pinned.json fresh.json
  [ "$status" -ne 0 ]
}
