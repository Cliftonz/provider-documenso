#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load harness-helpers

setup() {
  cd "$BATS_TEST_TMPDIR"
  mkdir -p examples/namespaced/testhooks
}

example() {
  mkdir -p "examples/namespaced/$1/v1alpha1"
  printf 'kind: X\nmetadata:\n  annotations:\n%s\n' "${3:-    a: b}" > "examples/namespaced/$1/v1alpha1/$2.yaml"
}

@test "lists every example except manual intervention" {
  example folder folder
  example envelope envelope
  example envelope envelopeitem '    upjet.upbound.io/manual-intervention: needs a PDF'
  run "$ROOT/test/harness/examples.sh"
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'examples/namespaced/envelope/v1alpha1/envelope.yaml\nexamples/namespaced/folder/v1alpha1/folder.yaml')" ]
}

@test "lists nothing when there are no examples" {
  run "$ROOT/test/harness/examples.sh"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
