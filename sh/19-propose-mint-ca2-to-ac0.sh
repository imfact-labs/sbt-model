#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC1_PRV AC1_ADR AC0_ADR CA2_ADR CID
"${cli[@]}" operation sbt propose-mint "$AC1_PRV" "$AC1_ADR" "$CA2_ADR" "$AC0_ADR" "ca2-sbt-0" "https://example.com/sbt/ca2/0" OwnerOnly "$CID" --network-id="$NETWORK_ID" --log.level=fatal
