#!/bin/bash
set -euo pipefail

# required env:
# GAC_PRV, GAC_ADR, CID, CA_PUB

go run ./main.go operation currency create-contract-account \
  "$GAC_PRV" \
  "$GAC_ADR" \
  "$CID,1000000" \
  "$CID" \
  --key="$CA_PUB,100" \
  --log.level=fatal
