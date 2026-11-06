#!/usr/bin/env python3
"""Print SMS stress mint meta (one field per line). No secrets beyond fixed code needed for mint."""
env = {}
for line in open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")
print(env.get("UGB_SMS_DEV_FIXED_CODE", ""))
print(env.get("UGB_USER_AGREEMENT_VERSION", "2026-08-31-draft.1"))
print(env.get("UGB_PRIVACY_POLICY_VERSION", "2026-08-31-draft.1"))
print(env.get("UGB_SMS_PROVIDER", ""))
