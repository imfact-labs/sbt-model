#!/usr/bin/env bash
# Expected result: rejected because CA1 SBT 0 uses IssuerOnly burn authorization.
source sh/scenario-env.sh
require_env AC1_PRV AC1_ADR CA1_ADR CID
"${cli[@]}" operation sbt burn-sbt "$AC1_PRV" "$AC1_ADR" "$CA1_ADR" 0 "$CID" --network-id="$NETWORK_ID" --log.level=fatal
