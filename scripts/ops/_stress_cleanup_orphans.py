#!/usr/bin/env python3
"""Inspect and purge orphaned matchmaking / guandan rows left by stress users."""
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
dry = "--dry-run" in sys.argv


def q(sql: str) -> str:
    cmd = [
        "docker", "exec", "-i", ctr, "mysql", "-h", "127.0.0.1", "-P", "3306",
        "-u", user, f"-p{pwd}", db, "-N", "-B", "-e", sql,
    ]
    out = subprocess.check_output(cmd, stderr=subprocess.STDOUT).decode("utf-8", "replace")
    return "\n".join([ln for ln in out.splitlines() if "Using a password" not in ln]).strip()


print("=== guandan_player sample ===")
print(q("SHOW COLUMNS FROM ugb_guandan_player"))
print("---")
print(q("SELECT * FROM ugb_guandan_player LIMIT 20"))
print("=== match_ticket sample ===")
print(q("SHOW COLUMNS FROM ugb_match_ticket"))
print("---")
print(q("SELECT * FROM ugb_match_ticket LIMIT 20"))
print("=== match_party sample ===")
print(q("SHOW COLUMNS FROM ugb_match_party"))
print("---")
print(q("SELECT * FROM ugb_match_party LIMIT 20"))
print("=== match_party_member sample ===")
print(q("SHOW COLUMNS FROM ugb_match_party_member"))
print("---")
print(q("SELECT * FROM ugb_match_party_member LIMIT 30"))

# orphan members (user gone)
print("=== orphan party members ===")
print(
    q(
        """
SELECT m.id, m.party_id, m.user_id
FROM ugb_match_party_member m
LEFT JOIN `User` u ON u.id=m.user_id
WHERE u.id IS NULL
"""
    )
)
print("=== orphan tickets ===")
print(
    q(
        """
SELECT t.id, t.user_id
FROM ugb_match_ticket t
LEFT JOIN `User` u ON u.id=t.user_id
WHERE u.id IS NULL
"""
    )
)
print("=== orphan guandan players ===")
print(
    q(
        """
SELECT p.id, p.user_id
FROM ugb_guandan_player p
LEFT JOIN `User` u ON u.id=p.user_id
WHERE u.id IS NULL
"""
    )
)

# parties that only contain orphaned members or empty after stress
print("=== parties with any missing user ===")
print(
    q(
        """
SELECT DISTINCT p.id, p.status
FROM ugb_match_party p
JOIN ugb_match_party_member m ON m.party_id=p.id
LEFT JOIN `User` u ON u.id=m.user_id
WHERE u.id IS NULL
"""
    )
)

if dry:
    print("DRY_RUN_STOP")
    sys.exit(0)

q("SET FOREIGN_KEY_CHECKS=0")
try:
    # delete orphan members/tickets/players
    print(
        "del orphan members",
        q(
            """
DELETE m FROM ugb_match_party_member m
LEFT JOIN `User` u ON u.id=m.user_id
WHERE u.id IS NULL
"""
        ),
    )
    print(
        "del orphan tickets",
        q(
            """
DELETE t FROM ugb_match_ticket t
LEFT JOIN `User` u ON u.id=t.user_id
WHERE u.id IS NULL
"""
        ),
    )
    print(
        "del orphan guandan players",
        q(
            """
DELETE p FROM ugb_guandan_player p
LEFT JOIN `User` u ON u.id=p.user_id
WHERE u.id IS NULL
"""
        ),
    )
    # parties with zero members left
    print(
        "del empty parties",
        q(
            """
DELETE p FROM ugb_match_party p
LEFT JOIN ugb_match_party_member m ON m.party_id=p.id
WHERE m.id IS NULL
"""
        ),
    )
    # rooms with no seats / orphan host
    try:
        print(
            "del orphan rooms",
            q(
                """
DELETE r FROM ugb_match_room r
LEFT JOIN `User` u ON u.id=r.host_id
WHERE u.id IS NULL
"""
            ),
        )
    except subprocess.CalledProcessError as e:
        print("room cleanup skip", e)
    # empty seats already deleted; delete rooms with no seats
    try:
        print(
            "del empty rooms",
            q(
                """
DELETE r FROM ugb_match_room r
LEFT JOIN ugb_match_room_seat s ON s.room_id=r.id
WHERE s.id IS NULL
"""
            ),
        )
    except subprocess.CalledProcessError:
        pass
finally:
    q("SET FOREIGN_KEY_CHECKS=1")

print("=== after ===")
for t in [
    "ugb_match_ticket",
    "ugb_match_room",
    "ugb_match_room_seat",
    "ugb_match_party",
    "ugb_match_party_member",
    "ugb_guandan_player",
]:
    try:
        print(f"{t}=", q(f"SELECT COUNT(*) FROM `{t}`"))
    except subprocess.CalledProcessError:
        print(f"{t}=missing")
print("DONE")
