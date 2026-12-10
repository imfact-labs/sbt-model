#!/usr/bin/env bash
# Proposal ID 0 becomes SBT ID 0 after this operation succeeds.
source sh/scenario-env.sh
require_env AC0_PRV AC0_ADR CA2_ADR CID
"${cli[@]}" operation sbt accept-issuance "$AC0_PRV" "$AC0_ADR" "$CA2_ADR" 0 "$CID" --network-id="$NETWORK_ID" --log.level=fatal
