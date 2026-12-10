#!/bin/bash
set -euo pipefail

# required env:
# GAC_PRV, GAC_ADR, CA_ADR, NFT_RECEIVER_ADR, NFT_HASH, NFT_URI, CID
# optional env:
# NFT_CREATOR (example: mca...,100)

cmd=(
  go run ./main.go operation nft mint
  "$GAC_PRV"
  "$GAC_ADR"
  "$CA_ADR"
  "$AC0_ADR"
  "abcd"
  "http://example.com"
  "$CID"
  --log.level=fatal
)

if [ -n "${NFT_CREATOR:-}" ]; then
  cmd+=("--creator=$NFT_CREATOR")
fi

"${cmd[@]}"
