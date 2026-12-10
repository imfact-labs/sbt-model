#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC0_PRV AC0_ADR CA1_PUB CID
"${cli[@]}" operation currency create-contract-account "$AC0_PRV" "$AC0_ADR" "$CID,$CONTRACT_AMOUNT" "$CID" --key="$CA1_PUB,100" --network-id="$NETWORK_ID" --log.level=fatal
