#!/usr/bin/env bash
set -euo pipefail
echo "== before =="
df -h / /var/lib/docker 2>/dev/null || df -h /
docker system df || true
echo "== prune =="
docker builder prune -af || true
docker image prune -af || true
# keep last 3 ugb-server tags if possible; remove dangling
docker images 'ugb-server' --format '{{.ID}} {{.Tag}} {{.CreatedAt}}' | head -40
echo "== after =="
df -h /
docker system df || true
