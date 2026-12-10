#!/usr/bin/env bash
set -euo pipefail

: "${NETWORK_ID:=mitum}"
: "${TRANSFER_AMOUNT:=1000000000}"
: "${CONTRACT_AMOUNT:=1000000}"

require_env() {
  local name
  for name in "$@"; do
    : "${!name:?missing environment variable: $name}"
  done
}

cli=(go run ./main.go)
