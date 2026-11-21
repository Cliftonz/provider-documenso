#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=folder.folder.documenso.m.clifton.quest/example-folder
object() {
  get /folder | jq --arg id "$(at id)" '[.data[] | select(.id == $id)][0]'
}
CREATED='.name == "managed by provider-documenso"'
UPDATED='.name == "updated by uptest"'
assert_api "$@"
