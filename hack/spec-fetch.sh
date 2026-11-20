#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

# usage: spec-fetch.sh OUT
set -euo pipefail

tmp=$(mktemp "$1.XXXXXX")
trap 'rm -f "$tmp"' EXIT
curl -fsSL https://app.documenso.com/api/v2/openapi.json > "$tmp"
mv "$tmp" "$1"
