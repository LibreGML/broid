import re, subprocess
env={}
for line in open("/opt/200gb-ssd/ugb-server/.env",encoding="utf-8"):
    line=line.strip()
    if not line or line.startswith("#") or "=" not in line: continue
    k,_,v=line.partition("=")
    env[k.strip()]=v.strip().strip('"').strip("'")
m=re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", env["UGB_MYSQL_DSN"])
u,p,_,db=m.groups(); ctr="1Panel-mysql-hSHU"
def q(sql):
    return subprocess.check_output(["docker","exec","-i",ctr,"mysql","-N","-h","127.0.0.1","-P","3306","-u",u,f"-p{p}","-e",sql],text=True,stderr=subprocess.DEVNULL).strip()
print("max_connections", q("SHOW VARIABLES LIKE 'max_connections'").split()[-1])
print("threads_connected", q("SHOW STATUS LIKE 'Threads_connected'").split()[-1])
print("max_used_connections", q("SHOW STATUS LIKE 'Max_used_connections'").split()[-1])
