#!/usr/bin/env bash
source sh/scenario-env.sh
require_env GAC_PRV GAC_ADR AC0_ADR CID
"${cli[@]}" operation currency transfer "$GAC_PRV" "$GAC_ADR" "$AC0_ADR,$CID,$TRANSFER_AMOUNT" "$CID" --network-id="$NETWORK_ID" --log.level=fatal
