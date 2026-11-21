#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelopeitem.envelopeitem.documenso.m.clifton.quest/example-envelopeitem
object() {
  get "/envelope/$(at envelopeId)" | jq --arg id "$(at id)" '[.envelopeItems[]? | select(.id == $id)][0]'
}
CREATED='.title == "example.pdf" and .documentDataId != null'
UPDATED='.title == "updated by uptest"'
assert_api "$@"
