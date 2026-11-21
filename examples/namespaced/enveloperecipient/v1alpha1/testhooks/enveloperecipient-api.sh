#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

. "$(dirname "$0")/../../../testhooks/documenso.sh"
MR=enveloperecipient.enveloperecipient.documenso.m.clifton.quest/example-enveloperecipient
object() {
  get "/envelope/recipient/$(at id)"
}
CREATED='.email == "signer@example.com" and .name == "managed by provider-documenso" and .role == "SIGNER"'
UPDATED='.name == "updated by uptest"'
assert_api "$@"
