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

dsn = env["UGB_MYSQL_DSN"]
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
if not m:
    sys.exit("Cannot parse UGB_MYSQL_DSN")
user, pwd, hostport, db = m.groups()
host, port = hostport.split(":")
ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")


def q(sql: str) -> str:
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
    return subprocess.check_output(cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")


print("=== phone 138000% users ===")
print(q("SELECT COUNT(*) FROM `User` WHERE phone LIKE '138000%';"))
print("=== zero-coin (or no wallet) ===")
print(
    q(
        """
SELECT COUNT(*) FROM `User` u
LEFT JOIN ugb_wallet w ON w.user_id=u.id
WHERE u.phone LIKE '138000%'
  AND COALESCE(w.balance_diamond,0)=0
  AND COALESCE(w.balance_welfare,0)=0
  AND COALESCE(w.balance_paid,0)=0
  AND COALESCE(w.balance_silver,0)=0
"""
    )
)
print("=== sample phones (20) ===")
print(
    q(
        """
SELECT u.id, u.phone,
  COALESCE(w.balance_diamond,0), COALESCE(w.balance_welfare,0),
  COALESCE(w.balance_paid,0), COALESCE(w.balance_silver,0)
FROM `User` u LEFT JOIN ugb_wallet w ON w.user_id=u.id
WHERE u.phone LIKE '138000%'
ORDER BY u.phone LIMIT 20
"""
    )
)
print("=== 138000 with ANY balance ===")
print(
    q(
        """
SELECT u.id, u.phone,
  COALESCE(w.balance_diamond,0)+COALESCE(w.balance_welfare,0)+COALESCE(w.balance_paid,0)+COALESCE(w.balance_silver,0) AS coins
FROM `User` u LEFT JOIN ugb_wallet w ON w.user_id=u.id
WHERE u.phone LIKE '138000%'
  AND (COALESCE(w.balance_diamond,0)+COALESCE(w.balance_welfare,0)+COALESCE(w.balance_paid,0)+COALESCE(w.balance_silver,0))>0
ORDER BY coins DESC LIMIT 30
"""
    )
)
print("=== redis STRESS key count (first 500 scanned) ===")
scan = subprocess.check_output(
    ["docker", "exec", "1Panel-redis-iAej", "redis-cli", "-n", "1", "--scan", "--pattern", "*STRESS_*"],
    stderr=subprocess.STDOUT,
).decode("utf-8", "replace")
keys = [k for k in scan.splitlines() if k.strip()]
print(len(keys))
print("\n".join(keys[:30]))
