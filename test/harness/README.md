<!--
SPDX-FileCopyrightText: 2026 The provider-documenso authors

SPDX-License-Identifier: Apache-2.0
-->

# Documenso test harness

A kind cluster named `documenso-e2e` that end to end tests run against. By default it runs a self-hosted Documenso with Postgres and an Inbucket mail server, bootstrapped headlessly so the tests get a real API token. Crossplane and the provider are installed into the same cluster by `e2e.sh`.

Every image is pinned by tag and digest in `images.env`.

## Run

Requires Docker, kind, kubectl, curl, jq, openssl and envsubst; run under bash (WSL Ubuntu or Linux).

```sh
test/harness/up.sh     # create cluster if missing, deploy Documenso, bootstrap a token
test/harness/e2e.sh    # install Crossplane and the locally built provider, run uptest on every example
E2E_PACKAGE=xpkg.upbound.io/cliftonz/provider-documenso:v0.1.0 test/harness/e2e.sh   # same, with a published package
test/harness/down.sh   # delete the cluster and test/harness/.out
```

`up.sh` writes `test/harness/.out/credentials.json`, the ProviderConfig secret:

| Key | Meaning |
|---|---|
| `token` | `api_` token of the e2e user's personal team |
| `url` | `http://documenso.documenso.svc.cluster.local:3000`, the in-cluster Service; the provider appends `/api/v2` |

It also writes `test/harness/.out/documenso.env` with `DOCUMENSO_URL` (`http://localhost:30300`, the host side of the same app through the NodePort) and `DOCUMENSO_TOKEN`; `e2e.sh` exports them for the API test hooks.

`bootstrap.sh` signs up `admin@documenso-e2e.local` through the web app's auth API, marks the email verified, stores a fresh token for the personal team in Postgres and checks that `GET /api/v2/envelope` returns 200 with it. Running `up.sh` again skips the sign-up and replaces the token.

## SaaS mode

```sh
E2E_TARGET=saas DOCUMENSO_TOKEN=api_... test/harness/up.sh
E2E_TARGET=saas test/harness/e2e.sh
```

`DOCUMENSO_URL` defaults to `https://app.documenso.com`. `up.sh` then only creates the kind cluster and writes the given credentials; no Documenso is deployed.

## API test hooks

Each example root runs `<group>/v1alpha1/testhooks/<kind>-api.sh` against the Documenso API with the e2e token: as post-assert hook it checks the created object, as pre-delete hook with `updated` it checks the update-parameter value, and as post-delete hook with `deleted` it waits for the MR to go and the object to be gone. `examples/namespaced/testhooks/documenso.sh` holds the shared phases.
