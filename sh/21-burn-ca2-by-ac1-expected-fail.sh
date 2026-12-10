#!/usr/bin/env bash
# Expected result: rejected because CA2 SBT 0 uses OwnerOnly burn authorization.
source sh/scenario-env.sh
require_env AC1_PRV AC1_ADR CA2_ADR CID
"${cli[@]}" operation sbt burn-sbt "$AC1_PRV" "$AC1_ADR" "$CA2_ADR" 0 "$CID" --network-id="$NETWORK_ID" --log.level=fatal
