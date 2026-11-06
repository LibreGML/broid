#!/usr/bin/env python3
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
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", env["UGB_MYSQL_DSN"])
user, pwd, hostport, db = m.groups()
ctr = "1Panel-mysql-hSHU"
redis_pass = env.get("UGB_REDIS_PASSWORD", "")
redis_db = env.get("UGB_REDIS_DB", "1")


def q(sql: str) -> str:
    cmd = [
        "docker", "exec", "-i", ctr, "mysql", "-h", "127.0.0.1", "-P", "3306",
        "-u", user, f"-p{pwd}", db, "-N", "-e", sql,
    ]
    out = subprocess.check_output(cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")
    return "\n".join([ln for ln in out.splitlines() if "Using a password" not in ln]).strip()


print("remaining_138000=", q("SELECT COUNT(*) FROM `User` WHERE phone LIKE '138000%'"))
print("orphaned_wallets=", q("SELECT COUNT(*) FROM ugb_wallet w LEFT JOIN `User` u ON u.id=w.user_id WHERE u.id IS NULL"))
# leftover match structures
for t in [
    "ugb_match_ticket",
    "ugb_match_room",
    "ugb_match_room_seat",
    "ugb_match_party",
    "ugb_match_party_member",
    "ugb_guandan_table",
    "ugb_guandan_player",
    "ugb_wallet_ledger",
]:
    try:
        print(f"{t}=", q(f"SELECT COUNT(*) FROM `{t}`"))
    except subprocess.CalledProcessError as e:
        print(f"{t}=missing")

# ledger column names
try:
    print(
        "ledger_cols=",
        q(
            "SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='ugb_wallet_ledger'"
        ),
    )
except Exception:
    pass

# redis patterns
cmd = ["docker", "exec", "1Panel-redis-iAej", "redis-cli", "-n", str(redis_db)]
if redis_pass:
    cmd += ["-a", redis_pass]
for pat in ["*STRESS_*", "*stress*", "*138000*", "matchmaking:*", "mm:*"]:
    c2 = cmd + ["--scan", "--pattern", pat]
    try:
        out = subprocess.check_output(c2, stderr=subprocess.STDOUT).decode("utf-8", "replace")
    except subprocess.CalledProcessError as e:
        out = e.output.decode("utf-8", "replace") if e.output else ""
    keys = [k for k in out.splitlines() if k.strip() and "Warning" not in k]
    print(f"redis[{pat}]={len(keys)}")
    for k in keys[:15]:
        print(" ", k)
