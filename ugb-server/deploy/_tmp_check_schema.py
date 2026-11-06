import re
import subprocess
import sys

text = open("/opt/200gb-ssd/ugb-server/.env", encoding="utf-8").read()
m = re.search(r"^UGB_MYSQL_DSN=(.+)$", text, re.M)
if not m:
    raise SystemExit("no DSN")
raw = m.group(1).strip().strip('"').strip("'")
mm = re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", raw)
if not mm:
    raise SystemExit("bad DSN shape")
user, pwd, host, db = mm.groups()
cmd = [
    "docker",
    "exec",
    "1Panel-mysql-hSHU",
    "mysql",
    "-N",
    "-u",
    user,
    f"-p{pwd}",
    db,
    "-e",
    "SELECT version, dirty FROM ugb_schema_migrations ORDER BY version DESC LIMIT 8",
]
r = subprocess.run(cmd, capture_output=True, text=True)
sys.stdout.write(r.stdout)
sys.stderr.write(r.stderr)
raise SystemExit(r.returncode)
