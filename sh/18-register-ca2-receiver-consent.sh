#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC1_PRV AC1_ADR CA2_ADR CID
"${cli[@]}" operation sbt register-model "$AC1_PRV" "$AC1_ADR" "$CA2_ADR" "Consent SBT" "$CID" --uri="https://example.com/sbt/ca2" --issuance-mode=IssuanceModeReceiverConsent --network-id="$NETWORK_ID" --log.level=fatal
