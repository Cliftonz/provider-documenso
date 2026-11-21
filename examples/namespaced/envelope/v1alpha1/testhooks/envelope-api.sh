#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelope.envelope.documenso.m.clifton.quest/example-envelope
object() {
  get "/envelope/$(at id)"
}
CREATED='.type == "TEMPLATE" and .title == "managed by provider-documenso" and .folderId != null'
UPDATED='.title == "updated by uptest"'
assert_api "$@"
