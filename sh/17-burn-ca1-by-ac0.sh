#!/usr/bin/env bash
source sh/scenario-env.sh
require_env AC0_PRV AC0_ADR CA1_ADR CID
"${cli[@]}" operation sbt burn-sbt "$AC0_PRV" "$AC0_ADR" "$CA1_ADR" 0 "$CID" --network-id="$NETWORK_ID" --log.level=fatal
