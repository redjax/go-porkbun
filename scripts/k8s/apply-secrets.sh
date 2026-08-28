#!/usr/bin/env bash
set -Eeuo pipefail

THIS_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT=$(realpath -m "${THIS_DIR}/../..")
SECRETS_FILE="${REPO_ROOT}/deploy/kubernetes/overlays/homelab/porkbun-watch.env"

if [[ ! -f "${SECRETS_FILE}" ]]; then
  echo "[ERROR] Secrets file does not exist at path '${SECRETS_FILE}'." >&2
  exit 1
fi

echo "Applying secrets in file '${SECRETS_FILE}' to cluster."

kubectl -n homelab create secret generic porkbun-watch \
  --from-env-file="${SECRETS_FILE}" \
  --dry-run=client \
  -o yaml |
  kubectl apply -f -
