#!/usr/bin/env bash
# Writes a private CA and the server certificates that it signs, for the
# servers of the kind harness of the fleet manager.
#
# Usage: tls.sh <out-dir>
#
# It writes ca.key and ca.crt into <out-dir>, and <name>.key and <name>.crt
# for each server:
#   git       the Service git in the namespace fleet-harness, and localhost,
#             so a port-forward can use it too
#   keycloak  the Service keycloak in the namespace fleet-harness
#   fleet     the external address of the fleet manager
set -euo pipefail

out=${1:?usage: tls.sh <out-dir>}
mkdir -p "$out"

openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
  -subj "/CN=fleet-harness-ca" \
  -keyout "$out/ca.key" -out "$out/ca.crt" 2>/dev/null

# certificate <name> <host> <alternative names>
certificate() {
  local name=$1 host=$2 names=$3
  openssl req -newkey rsa:2048 -nodes \
    -subj "/CN=$host" \
    -keyout "$out/$name.key" -out "$out/$name.csr" 2>/dev/null

  printf '%s\n' \
    "subjectAltName=$names" \
    "basicConstraints=CA:FALSE" \
    "keyUsage=digitalSignature,keyEncipherment" \
    "extendedKeyUsage=serverAuth" >"$out/$name.ext"

  openssl x509 -req -days 2 -in "$out/$name.csr" \
    -CA "$out/ca.crt" -CAkey "$out/ca.key" -CAcreateserial \
    -extfile "$out/$name.ext" -out "$out/$name.crt" 2>/dev/null

  rm -f "${out:?}/${name:?}.csr" "${out:?}/${name:?}.ext" "${out:?}/ca.srl"
}

certificate git git.fleet-harness.svc \
  "DNS:git.fleet-harness.svc,DNS:git.fleet-harness.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
certificate keycloak keycloak.fleet-harness.svc "DNS:keycloak.fleet-harness.svc"
certificate fleet fleet.fleet-harness.test "DNS:fleet.fleet-harness.test"
