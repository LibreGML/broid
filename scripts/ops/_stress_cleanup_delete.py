#!/usr/bin/env python3
"""Delete stress users (phone LIKE 138000%) with zero wallet balances + related ugb_* rows + STRESS redis keys.

Safety:
- Only phones matching ^138000
- Only when all wallet pools are 0 (or wallet row missing)
- Never touch Nest schema DDL
- Prints counts before/after
"""
from __future__ import annotations

import os
import re
import subprocess
import sys

env = {}
for line in open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")

dsn = env["UGB_MYSQL_DSN"]
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
if not m:
    sys.exit("Cannot parse UGB_MYSQL_DSN")
user, pwd, hostport, db = m.groups()
ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")
redis_ctr = os.environ.get("UGB_REDIS_CONTAINER", "1Panel-redis-iAej")
redis_pass = env.get("UGB_REDIS_PASSWORD", "")
redis_db = env.get("UGB_REDIS_DB", "1")
dry = "--dry-run" in sys.argv


def mysql(sql: str, multi: bool = False) -> str:
    cmd = [
        "docker",
        "exec",
        "-i",
        ctr,
        "mysql",
        "-h",
        "127.0.0.1",
        "-P",
        "3306",
        "-u",
        user,
        f"-p{pwd}",
        db,
        "-N",
        "-e",
        sql,
    ]
    out = subprocess.check_output(cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")
    # strip password warning lines
    lines = [ln for ln in out.splitlines() if "Using a password" not in ln]
    return "\n".join(lines).strip()


def redis_cli(*args: str) -> str:
    cmd = ["docker", "exec", redis_ctr, "redis-cli", "-n", str(redis_db)]
    if redis_pass:
        cmd += ["-a", redis_pass]
    cmd += list(args)
    out = subprocess.check_output(cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")
    lines = [ln for ln in out.splitlines() if "Warning: Using a password" not in ln]
    return "\n".join(lines).strip()


TARGET_SQL = """
SELECT u.id FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id=u.id
WHERE u.phone LIKE '138000%'
  AND COALESCE(w.balance_diamond,0)=0
  AND COALESCE(w.balance_welfare,0)=0
  AND COALESCE(w.balance_paid,0)=0
  AND COALESCE(w.balance_silver,0)=0
"""

ids_raw = mysql(TARGET_SQL)
ids = [ln.strip() for ln in ids_raw.splitlines() if ln.strip().isdigit()]
print(f"target_users={len(ids)}")
if not ids:
    print("nothing_to_delete")
    sys.exit(0)

id_list = ",".join(ids)
print(f"id_sample={','.join(ids[:10])}")

# Discover ugb_* tables with a user_id-like column
cols = mysql(
    """
SELECT TABLE_NAME, COLUMN_NAME
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME LIKE 'ugb\\_%'
  AND COLUMN_NAME IN (
    'user_id','from_user_id','to_user_id','owner_id','author_id',
    'sender_id','receiver_id','actor_id','target_user_id','uid',
    'follower_id','followee_id','blocker_id','blocked_id','visitor_id','host_id'
  )
ORDER BY TABLE_NAME, COLUMN_NAME
"""
)
pairs = []
for ln in cols.splitlines():
    parts = ln.split()
    if len(parts) >= 2:
        pairs.append((parts[0], parts[1]))
print(f"ugb_fk_columns={len(pairs)}")

# Pre-counts
for table, col in pairs:
    try:
        c = mysql(f"SELECT COUNT(*) FROM `{table}` WHERE `{col}` IN ({id_list})")
        if c and c != "0":
            print(f"pre {table}.{col}={c}")
    except subprocess.CalledProcessError as e:
        print(f"skip_count {table}.{col}: {e.output.decode('utf-8','replace')[:120]}")

# Nest-ish related tables often used by app for same users
extra_tables = [
    ("ugb_wallet", "user_id"),
    ("ugb_wallet_ledger", "user_id"),
]
# also common Nest auth/session if present
nest_candidates = mysql(
    """
SELECT TABLE_NAME FROM information_schema.TABLES
WHERE TABLE_SCHEMA=DATABASE()
  AND TABLE_NAME IN (
    'RefreshToken','Device','UserProfile','UserSetting','UserLocation',
    'SmsCode','LoginLog','UserSession','Session'
  )
"""
)
print("nest_candidate_tables=")
print(nest_candidates)

if dry:
    print("DRY_RUN_STOP")
    sys.exit(0)

# Delete child ugb rows first, then wallet, then User
# Prefer deleting by discovered columns
deleted = {}
# Disable FK checks for nested Nest FKs if any
mysql("SET FOREIGN_KEY_CHECKS=0")
try:
    for table, col in pairs:
        sql = f"DELETE FROM `{table}` WHERE `{col}` IN ({id_list})"
        try:
            mysql(sql)
            deleted[f"{table}.{col}"] = "ok"
            print(f"deleted {table}.{col}")
        except subprocess.CalledProcessError as e:
            msg = e.output.decode("utf-8", "replace") if e.output else str(e)
            print(f"FAIL {table}.{col}: {msg[:200]}")
            raise

    # Auth tokens / devices if columns exist
    for table in [
        t for t in nest_candidates.splitlines() if t.strip()
    ]:
        # detect userId vs user_id
        cols2 = mysql(
            f"""
SELECT COLUMN_NAME FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='{table}'
  AND COLUMN_NAME IN ('userId','user_id','UserId')
"""
        )
        for col in [c.strip() for c in cols2.splitlines() if c.strip()]:
            mysql(f"DELETE FROM `{table}` WHERE `{col}` IN ({id_list})")
            print(f"deleted {table}.{col}")

    # Finally delete User rows
    mysql(f"DELETE FROM `User` WHERE id IN ({id_list}) AND phone LIKE '138000%'")
    print("deleted User")
finally:
    mysql("SET FOREIGN_KEY_CHECKS=1")

left = mysql("SELECT COUNT(*) FROM `User` WHERE phone LIKE '138000%'")
print(f"remaining_138000_users={left}")

# Redis STRESS keys
deleted_redis = 0
# SCAN via redis-cli --scan
scan_cmd = ["docker", "exec", redis_ctr, "redis-cli", "-n", str(redis_db)]
if redis_pass:
    scan_cmd += ["-a", redis_pass]
scan_cmd += ["--scan", "--pattern", "*STRESS_*"]
try:
    scan = subprocess.check_output(scan_cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")
except subprocess.CalledProcessError as e:
    scan = e.output.decode("utf-8", "replace") if e.output else ""
    print(f"redis_scan_warn={scan[:300]}")
keys = [
    k.strip()
    for k in scan.splitlines()
    if k.strip() and "Warning:" not in k and "USING A PASSWORD" not in k.upper()
]
print(f"stress_redis_keys={len(keys)}")
for k in keys:
    try:
        redis_cli("DEL", k)
        deleted_redis += 1
    except subprocess.CalledProcessError:
        pass
print(f"deleted_redis={deleted_redis}")

# Also clear sms codes for those phones if table exists
try:
    phones = mysql("SELECT phone FROM `User` WHERE phone LIKE '138000%'")
except Exception:
    phones = ""
# users already deleted; clear leftover sms by pattern if table exists
sms_tables = mysql(
    """
SELECT TABLE_NAME FROM information_schema.TABLES
WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME IN ('SmsCode','ugb_sms_code','sms_code')
"""
)
for t in [x.strip() for x in sms_tables.splitlines() if x.strip()]:
    cols2 = mysql(
        f"""
SELECT COLUMN_NAME FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='{t}'
  AND COLUMN_NAME IN ('phone','mobile','Phone')
"""
    )
    for col in [c.strip() for c in cols2.splitlines() if c.strip()]:
        mysql(f"DELETE FROM `{t}` WHERE `{col}` LIKE '138000%'")
        print(f"deleted {t}.{col} pattern")

print("DONE")
