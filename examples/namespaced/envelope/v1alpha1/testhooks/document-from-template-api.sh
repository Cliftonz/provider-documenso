#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelope.envelope.documenso.m.clifton.quest/example-template-copy
object() {
  get "/envelope/$(at id)"
}
CREATED='.type == "DOCUMENT" and .status == "DRAFT" and .templateId != null and .title == "copied by provider-documenso"'
UPDATED='.title == "copy updated by uptest"'
if [ "${1:-created}" = created ]; then
  for _ in $(seq 60); do
    if assert_api created; then
      exit 0
    fi
    sleep 5
  done
  exit 1
fi
assert_api "$@"
