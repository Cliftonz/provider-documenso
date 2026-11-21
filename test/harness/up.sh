#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

set -euo pipefail

cd "$(dirname "$0")"
set -a
# shellcheck source=images.env
. images.env
set +a

CLUSTER="${E2E_CLUSTER:-documenso-e2e}"
NAMESPACE=documenso
kc() { kubectl --context "kind-$CLUSTER" --namespace "$NAMESPACE" "$@"; }
credentials() {
  jq -n --arg token "$1" --arg url "$2" '{$token, $url}' > .out/credentials.json
  printf 'DOCUMENSO_URL=%s\nDOCUMENSO_TOKEN=%s\n' "$3" "$1" > .out/documenso.env
}

case "${E2E_TARGET:-kind}" in
  kind | saas) ;;
  *)
    echo "unknown E2E_TARGET \"$E2E_TARGET\", expected kind or saas" >&2
    exit 1
    ;;
esac

mkdir -p .out
if ! kind get clusters | grep -qx "$CLUSTER"; then
  kind create cluster --name "$CLUSTER" --image "$KIND_NODE_IMAGE" --config kind.yaml
fi

if [ "${E2E_TARGET:-kind}" = saas ]; then
  url="${DOCUMENSO_URL:-https://app.documenso.com}"
  credentials "$DOCUMENSO_TOKEN" "$url" "$url"
  exit
fi

openssl req -x509 -newkey rsa:2048 -nodes -keyout .out/cert.key -out .out/cert.crt -days 365 -subj /CN=documenso-e2e
openssl pkcs12 -export -out .out/cert.p12 -inkey .out/cert.key -in .out/cert.crt -passout pass:documenso-e2e

kubectl --context "kind-$CLUSTER" create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl --context "kind-$CLUSTER" apply -f -
kc create secret generic signing-certificate --from-file=cert.p12=.out/cert.p12 --dry-run=client -o yaml | kc apply -f -
envsubst "$(sed -n 's/^\([A-Z_]*\)=.*/${\1}/p' images.env | tr '\n' ' ')" < manifests/documenso.yaml | kc apply -f -
kc wait --for=condition=Available deployment --all --timeout=15m

token="$(./bootstrap.sh "$CLUSTER" http://localhost:30300)"
credentials "$token" "http://documenso.$NAMESPACE.svc.cluster.local:3000" http://localhost:30300
echo "wrote $(pwd)/.out/credentials.json and $(pwd)/.out/documenso.env"
