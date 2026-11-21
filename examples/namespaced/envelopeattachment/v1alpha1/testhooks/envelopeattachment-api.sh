#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelopeattachment.envelopeattachment.documenso.m.clifton.quest/example-envelopeattachment
object() {
  get "/envelope/attachment?envelopeId=$(at envelopeId)" | jq --arg id "$(at id)" '[.data[]? | select(.id == $id)][0]'
}
CREATED='.type == "link" and .label == "managed by provider-documenso" and .data == "https://example.com/terms"'
UPDATED='.label == "updated by uptest"'
assert_api "$@"
