#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-documenso authors
#
# SPDX-License-Identifier: Apache-2.0

# usage: diagnose-upbound.sh REGISTRY/ORG/REPO:TAG
#   XPKG_ACCESS_ID, XPKG_TOKEN  Upbound credentials to diagnose
# Never prints either value: they are secrets and the output lands in CI logs.
set -euo pipefail

path=${1#*/}
org=${path%%/*}
repo=${path#*/}
repo=${repo%%:*}

shape() {
  if [[ $1 =~ ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$ ]]; then echo UUID
  elif [[ $1 =~ ^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$ ]]; then echo JWT
  else echo unrecognised; fi
}
for name in XPKG_ACCESS_ID XPKG_TOKEN; do
  value=${!name}; whitespace=no
  if [[ $value =~ [[:space:]] ]]; then whitespace=yes; fi
  echo "$name: ${#value} characters, $(shape "$value") shape, whitespace $whitespace"
done
work=$(mktemp -d)
if DOCKER_CONFIG=$work/docker docker login xpkg.upbound.io -u "$XPKG_ACCESS_ID" --password-stdin <<< "$XPKG_TOKEN" > /dev/null 2>&1; then echo "docker login xpkg.upbound.io: accepted"; else echo "docker login xpkg.upbound.io: refused"; fi
up_version=$(sed -n 's/^UP_VERSION = //p' Makefile)
curl -fsSLo "$work/up" "https://cli.upbound.io/stable/${up_version}/bin/linux_amd64/up"
chmod +x "$work/up"
if HOME=$work "$work/up" login --token "$XPKG_TOKEN" > /dev/null 2>&1; then
  echo "up login --token XPKG_TOKEN: accepted"
  HOME=$work "$work/up" organization list
  repos=$(HOME=$work "$work/up" repository list --organization "$org")
  if grep -qE "^${repo}([[:space:]]|$)" <<< "$repos"; then echo "repository $org/$repo: visible"; else echo "repository $org/$repo: not visible"; fi
else echo "up login --token XPKG_TOKEN: refused"; fi
rm -rf "$work"
