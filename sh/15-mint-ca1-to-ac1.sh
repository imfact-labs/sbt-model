#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC0_PRV AC0_ADR AC1_ADR CA1_ADR CID
"${cli[@]}" operation sbt mint "$AC0_PRV" "$AC0_ADR" "$CA1_ADR" "$AC1_ADR" "ca1-sbt-0" "https://example.com/sbt/ca1/0" IssuerOnly "$CID" --network-id="$NETWORK_ID" --log.level=fatal
