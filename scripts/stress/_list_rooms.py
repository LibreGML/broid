#!/usr/bin/env python3
import os, re, subprocess, sys
env = {}
for line in open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")
dsn = env.get("UGB_MYSQL_DSN", "")
m = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", dsn)
user, pwd, _, db = m.groups()
ctr = os.environ.get("UGB_MYSQL_CONTAINER", "1Panel-mysql-hSHU")

def q(sql):
    return subprocess.check_output(
        ["docker", "exec", "-i", ctr, "mysql", "-N", "-h", "127.0.0.1", "-P", "3306",
         "-u", user, f"-p{pwd}", db, "-e", sql],
        text=True, stderr=subprocess.DEVNULL,
    )

print("trends=", ",".join(q("SELECT id FROM ugb_trend WHERE status='NORMAL' ORDER BY id DESC LIMIT 20").split()))
print("tables=", ",".join(q("SHOW TABLES LIKE 'ugb_%room%'").split()))
for t in q("SHOW TABLES").split():
    if "room" in t.lower() or "party" in t.lower() or "live" in t.lower():
        print("tbl=", t)
