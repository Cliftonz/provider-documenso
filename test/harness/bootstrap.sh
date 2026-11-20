#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

set -euo pipefail

CLUSTER="$1"
URL="$2"
EMAIL=admin@documenso-e2e.local
psql() {
  kubectl --context "kind-$CLUSTER" --namespace documenso exec deploy/postgres -- psql -U documenso -d documenso -v ON_ERROR_STOP=1 -tAc "$1"
}

if [ "$(psql "SELECT count(*) FROM \"User\" WHERE email = '$EMAIL'")" = 0 ]; then
  curl -fsS -o /dev/null -H "Origin: $URL" -H 'Content-Type: application/json' \
    -d "{\"name\":\"documenso-e2e\",\"email\":\"$EMAIL\",\"password\":\"Documenso-e2e-1\"}" "$URL/api/auth/email-password/signup"
fi

token="api_$(openssl rand -hex 8)"
hash="$(printf %s "$token" | sha512sum | cut -d' ' -f1)"
psql "UPDATE \"User\" SET \"emailVerified\" = now() WHERE email = '$EMAIL';
DELETE FROM \"ApiToken\" WHERE name = 'documenso-e2e';
INSERT INTO \"ApiToken\" (name, token, algorithm, \"teamId\", \"userId\")
  SELECT 'documenso-e2e', '$hash', 'SHA512', t.id, u.id FROM \"User\" u
  JOIN \"Organisation\" o ON o.\"ownerUserId\" = u.id JOIN \"Team\" t ON t.\"organisationId\" = o.id
  WHERE u.email = '$EMAIL';" > /dev/null

test "$(curl -sS -o /dev/null -w '%{http_code}' -H "Authorization: $token" "$URL/api/v2/envelope")" = 200
echo "$token"
