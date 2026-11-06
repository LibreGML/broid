#!/usr/bin/env bash
# Canonical UGB paths on production (vdb). Source this file; do not execute.
# shellcheck shell=bash

UGB_SSD_ROOT="${UGB_SSD_ROOT:-/opt/200gb-ssd}"
UGB_HOME_DEFAULT="${UGB_SSD_ROOT}/ugb-server"
UGB_ADMIN_HOME_DEFAULT="${UGB_SSD_ROOT}/ugb-admin"
UGB_STRESS_HOME_DEFAULT="${UGB_SSD_ROOT}/ugb-stress"
UGB_SRC_HOME_DEFAULT="${UGB_SSD_ROOT}/ugb-server-src"

ugb_resolve_home() {
  local override="${1:-}"
  if [[ -n "$override" && -d "$override" ]]; then
    printf '%s\n' "$override"
    return 0
  fi
  printf '%s\n' "$UGB_HOME_DEFAULT"
}
