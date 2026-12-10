#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC0_PRV AC0_ADR CA1_ADR CID
"${cli[@]}" operation sbt register-model "$AC0_PRV" "$AC0_ADR" "$CA1_ADR" "Direct SBT" "$CID" --uri="https://example.com/sbt/ca1" --issuance-mode=IssuanceModeDirect --network-id="$NETWORK_ID" --log.level=fatal
