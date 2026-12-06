#!/usr/bin/env bash
# Dev-only CA and certs in certs/ (git-ignored). Never use them in production.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p certs && cd certs

openssl req -x509 -newkey rsa:2048 -nodes -days 365 -subj "/CN=fridge-dev-ca" \
  -keyout ca.key -out ca.crt 2>/dev/null

sign() { # name, extra subjectAltName
  openssl req -newkey rsa:2048 -nodes -subj "/CN=$1" -keyout "$1.key" -out "$1.csr" 2>/dev/null
  openssl x509 -req -in "$1.csr" -CA ca.crt -CAkey ca.key -CAcreateserial -days 365 \
    ${2:+-extfile <(printf 'subjectAltName=%s' "$2")} -out "$1.crt" 2>/dev/null
  rm "$1.csr"
}

sign broker "DNS:mosquitto,DNS:localhost"
sign ingest
sign test-sensor-a

# Broker and ingest run as other users in their containers; only their keys are made readable.
chmod 600 *.key
chmod 644 broker.key ingest.key
echo "certs ready in certs/"
