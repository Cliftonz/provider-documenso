#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelope.envelope.documenso.m.clifton.quest/example-envelope
state="${TMPDIR:-/tmp}/documenso-e2e-envelope-id"
if [ "${1:-created}" = created ]; then
  ${KUBECTL} -n default get "$MR" -o jsonpath='{.metadata.annotations.crossplane\.io/external-name}' > "$state"
fi
object() {
  get "/envelope/$(cat "$state")" | jq 'if .deletedAt == null then . else null end'
}
CREATED='.type == "TEMPLATE" and .title == "managed by provider-documenso" and .folderId != null'
UPDATED='.title == "updated by uptest"'
assert_api "$@"
