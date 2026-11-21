#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=envelopefield.envelopefield.documenso.m.clifton.quest/example-envelopefield
object() {
  get "/envelope/field/$(at id)"
}
CREATED='.type == "TEXT" and .fieldMeta.label == "managed by provider-documenso" and (.positionX | tonumber) == 10'
UPDATED='(.positionX | tonumber) == 20'
assert_api "$@"
