#!/usr/bin/env python3
"""Print SMS stress mint meta (one field per line).

只读隔离环境的压测配置（默认 /opt/200gb-ssd/ugb-stress/sms-meta.env），
不再读生产 /opt/200gb-ssd/ugb-server/.env：压测固定验证码属于压测环境的
测试账号，混用生产短信元数据会把压测登录取自生产账号配置（#43.11）。
"""
import argparse
import os

parser = argparse.ArgumentParser()
parser.add_argument("--env-path", default=os.environ.get("UGB_STRESS_SMS_META", "/opt/200gb-ssd/ugb-stress/sms-meta.env"))
args = parser.parse_args()

env = {}
if not os.path.exists(args.env_path):
    raise SystemExit(f"missing stress sms meta: {args.env_path}")
for line in open(args.env_path, encoding="utf-8"):
    line = line.strip()
    if not line or line.startswith("#") or "=" not in line:
        continue
    k, _, v = line.partition("=")
    env[k.strip()] = v.strip().strip('"').strip("'")

# 只输出压测需要的 4 个字段；不输出任何密钥、token 或账号密码。
print(env.get("UGB_SMS_DEV_FIXED_CODE", ""))
print(env.get("UGB_USER_AGREEMENT_VERSION", "2026-08-31-draft.1"))
print(env.get("UGB_PRIVACY_POLICY_VERSION", "2026-08-31-draft.1"))
print(env.get("UGB_SMS_PROVIDER", ""))
