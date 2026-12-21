#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelope.envelope.documenso.m.clifton.quest/example-document
object() {
  get "/envelope/$(at id)"
}
CREATED='.type == "DOCUMENT" and .status == "PENDING" and .title == "managed by provider-documenso"'
UPDATED='.title == "updated by uptest" and .status == "CANCELLED"'
if [ "${1:-created}" = created ]; then
  for _ in $(seq 60); do
    if assert_api created; then
      exit 0
    fi
    sleep 5
  done
  exit 1
fi
if [ "$1" = updated ]; then
  ${KUBECTL} -n default patch "$MR" --type merge -p '{"spec":{"forProvider":{"cancel":true,"cancelReason":"cancelled by uptest"}}}'
  for _ in $(seq 60); do
    if assert_api updated; then
      exit 0
    fi
    sleep 5
  done
  exit 1
fi
assert_api "$@"
