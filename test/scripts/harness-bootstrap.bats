#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

load harness-helpers

setup() {
  setup_stubs
  cd "$BATS_TEST_TMPDIR"
}

bootstrap() {
  stub kubectl "if [[ \"\$*\" == *'SELECT count(*) FROM \"User\"'* ]]; then echo $1; fi"
  stub curl "if [[ \"\$*\" == */api/v2/envelope ]]; then echo $2; fi"
  run "$ROOT/test/harness/bootstrap.sh" e2e http://localhost:30300
}

@test "signs up the e2e user through the auth API with the webapp origin" {
  bootstrap 0 200
  [ "$status" -eq 0 ]
  grep -q '^curl .*-H Origin: http://localhost:30300 .*http://localhost:30300/api/auth/email-password/signup$' "$CALLS"
  body=$(grep -o -- '-d {.*} ' "$CALLS" | cut -c4-)
  [ "$(jq -r .email <<< "$body")" = admin@documenso-e2e.local ]
}

@test "skips sign-up when the e2e user exists" {
  bootstrap 1 200
  [ "$status" -eq 0 ]
  ! grep -q signup "$CALLS"
}

@test "prints an api token whose sha512 is stored for the personal team and accepted by the API" {
  bootstrap 0 200
  [ "$status" -eq 0 ]
  [[ "$output" =~ ^api_[a-z0-9]{16}$ ]]
  hash=$(printf %s "$output" | sha512sum | cut -d' ' -f1)
  grep -q '^kubectl --context kind-e2e --namespace documenso exec deploy/postgres -- psql .* UPDATE "User" SET "emailVerified" = now()' "$CALLS"
  grep -q 'INSERT INTO "ApiToken" (name, token, algorithm, "teamId", "userId")' "$CALLS"
  grep -q "SELECT 'documenso-e2e', '$hash', 'SHA512', t.id, u.id" "$CALLS"
  grep -qx "curl .*-H Authorization: $output http://localhost:30300/api/v2/envelope" "$CALLS"
}

@test "fails without printing a token when the API rejects it" {
  bootstrap 0 401
  [ "$status" -ne 0 ]
  [ -z "$output" ]
}
