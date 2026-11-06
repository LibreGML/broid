#!/usr/bin/env python3
"""Probe MySQL/redis pool env + max_connections (no secrets printed)."""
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

print("sms_provider=", env.get("UGB_SMS_PROVIDER", ""))
print("sms_dev_set=", "yes" if env.get("UGB_SMS_DEV_FIXED_CODE") else "no")
print("mysql_open=", env.get("UGB_MYSQL_MAX_OPEN_CONNS"))
print("mysql_idle=", env.get("UGB_MYSQL_MAX_IDLE_CONNS"))
print("redis_pool=", env.get("UGB_REDIS_POOL_SIZE"))
print("degrade=", env.get("UGB_DEGRADE_NONCRITICAL_WRITES"))
print("agreement=", env.get("UGB_USER_AGREEMENT_VERSION"))
print("privacy=", env.get("UGB_PRIVACY_POLICY_VERSION"))

dsn = env.get("UGB_MYSQL_DSN", "")
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
if not m:
    sys.exit("Cannot parse UGB_MYSQL_DSN")
user, pwd, hostport, db = m.groups()
ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")


def mysql(*args):
    return subprocess.check_output(
        ["docker", "exec", "-i", ctr, "mysql", "-N", "-h", "127.0.0.1", "-P", "3306",
         "-u", user, f"-p{pwd}", *args],
        text=True,
        stderr=subprocess.DEVNULL,
    )


print("max_connections=", mysql("-e", "SHOW VARIABLES LIKE 'max_connections';").split()[-1])
print("threads_connected=", mysql("-e", "SHOW STATUS LIKE 'Threads_connected';").split()[-1])
print("max_used_connections=", mysql("-e", "SHOW STATUS LIKE 'Max_used_connections';").split()[-1])
print("trend_count=", mysql(db, "-e", "SELECT COUNT(*) FROM ugb_trend;").strip())
print("trend_ids=", ",".join(mysql(db, "-e", "SELECT id FROM ugb_trend ORDER BY id DESC LIMIT 5;").split()))
print("room_ids=", ",".join(mysql(db, "-e", "SELECT id FROM ugb_party_room ORDER BY id DESC LIMIT 3;").split()[:3]) if True else "")
try:
    print("room_ids=", ",".join(mysql(db, "-e", "SHOW TABLES LIKE 'ugb_%room%';").split()))
except Exception as e:
    print("room_probe_err=", e)
