import os,re,subprocess
env={}
for line in open("/opt/200gb-ssd/ugb-server/.env",encoding="utf-8"):
    line=line.strip()
    if not line or line.startswith("#") or "=" not in line: continue
    k,_,v=line.partition("="); env[k.strip()]=v.strip().strip('"').strip("'")
m=re.match(r"([^:]+):([^@]+)@tcp\(([^)]+)\)/([^?]+)", env["UGB_MYSQL_DSN"])
user,pwd,_,db=m.groups(); ctr="1Panel-mysql-hSHU"
def q(sql):
    return subprocess.check_output(["docker","exec","-i",ctr,"mysql","-N","-h","127.0.0.1","-P","3306","-u",user,f"-p{pwd}",db,"-e",sql],text=True,stderr=subprocess.DEVNULL)
print(q("DESCRIBE partyroom").splitlines()[0:8])
print("ids=", ",".join(q("SELECT id FROM partyroom ORDER BY id DESC LIMIT 10").split()))
