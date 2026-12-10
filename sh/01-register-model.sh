#!/bin/bash
set -euo pipefail

# required env:
# GAC_PRV, GAC_ADR, CA_ADR, NFT_NAME, NFT_ROYALTY, CID
# optional env:
# NFT_URI, NFT_WHITE

cmd=(
  go run ./main.go operation nft register-model
  "$GAC_PRV"
  "$GAC_ADR"
  "$CA_ADR"
  "collection"
  10
  "$CID"
  --log.level=fatal
)

if [ -n "${NFT_URI:-}" ]; then
  cmd+=("--uri=$NFT_URI")
fi

if [ -n "${NFT_WHITE:-}" ]; then
  cmd+=("--white=$NFT_WHITE")
fi

"${cmd[@]}"
