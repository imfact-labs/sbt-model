#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC1_PRV AC1_ADR CA2_PUB CID
"${cli[@]}" operation currency create-contract-account "$AC1_PRV" "$AC1_ADR" "$CID,$CONTRACT_AMOUNT" "$CID" --key="$CA2_PUB,100" --network-id="$NETWORK_ID" --log.level=fatal
