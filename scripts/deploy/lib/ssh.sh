#!/usr/bin/env bash
# Shared SSH helpers for Linux CD (Gitea Actions / local).
# Secrets must come from env — never from the git tree.
set -euo pipefail

# Stackable EXIT hooks so signing cleanup + key shred both run.
UGB_EXIT_HOOKS=()

ugb_run_exit_hooks() {
  local h
  # Run in reverse registration order (LIFO).
  for ((i = ${#UGB_EXIT_HOOKS[@]} - 1; i >= 0; i--)); do
    h="${UGB_EXIT_HOOKS[$i]}"
    # shellcheck disable=SC2086
    eval "$h" || true
  done
}

ugb_on_exit() {
  UGB_EXIT_HOOKS+=("$1")
  trap ugb_run_exit_hooks EXIT
}

ugb_ssh_cleanup() {
  if [[ -n "${UGB_SSH_KEY_FILE:-}" && -f "${UGB_SSH_KEY_FILE}" ]]; then
    shred -u "${UGB_SSH_KEY_FILE}" 2>/dev/null || rm -f "${UGB_SSH_KEY_FILE}"
  fi
  if [[ -n "${UGB_SSH_DIR:-}" && -d "${UGB_SSH_DIR}" ]]; then
    rm -rf "${UGB_SSH_DIR}"
  fi
}

ugb_ssh_setup() {
  local key_material="${PROD_SSH_PRIVATE_KEY:-}"
  local host="${PROD_SSH_HOST:-124.220.198.219}"
  local user="${PROD_SSH_USER:-root}"

  if [[ -z "$key_material" && -f /etc/ugb-ci/prod_deploy_key ]]; then
    key_material="$(cat /etc/ugb-ci/prod_deploy_key)"
  fi
  if [[ -z "$key_material" ]]; then
    echo "ERROR: PROD_SSH_PRIVATE_KEY secret (or /etc/ugb-ci/prod_deploy_key) required" >&2
    exit 1
  fi

  UGB_SSH_DIR="$(mktemp -d /tmp/ugb-ssh.XXXXXX)"
  UGB_SSH_KEY_FILE="${UGB_SSH_DIR}/key"
  umask 077
  printf '%s\n' "$key_material" >"${UGB_SSH_KEY_FILE}"
  # Normalize Windows CRLF if secret was pasted from Windows
  sed -i 's/\r$//' "${UGB_SSH_KEY_FILE}"
  chmod 600 "${UGB_SSH_KEY_FILE}"
  ugb_on_exit ugb_ssh_cleanup

  export UGB_SSH_HOST="$host"
  export UGB_SSH_USER="$user"
  export UGB_SSH_TARGET="${user}@${host}"
  export UGB_SSH_OPTS=(-i "${UGB_SSH_KEY_FILE}" -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new)

  # Connectivity probe (fail fast before packaging/upload).
  if ! ssh "${UGB_SSH_OPTS[@]}" -o ConnectTimeout=15 "${UGB_SSH_TARGET}" 'echo ugb-ssh-ok' >/dev/null; then
    echo "ERROR: cannot SSH to ${UGB_SSH_TARGET}" >&2
    exit 1
  fi
}

ugb_ssh() {
  ssh "${UGB_SSH_OPTS[@]}" "${UGB_SSH_TARGET}" "$@"
}

ugb_scp() {
  scp "${UGB_SSH_OPTS[@]}" "$@"
}
