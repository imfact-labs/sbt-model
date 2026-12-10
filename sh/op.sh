#!/bin/bash
set -euo pipefail

bash sh/send_op.sh sh/00-create-contract-account.sh
bash sh/send_op.sh sh/01-register-model.sh
bash sh/send_op.sh sh/02-mint.sh
