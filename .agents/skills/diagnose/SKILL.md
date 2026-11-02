---
name: diagnose
description: 一键环境与 ready 诊断；排障时先跑 scripts/diagnose。
---

# SKILL — 诊断

1. 打开 `docs/ops/troubleshooting.md` 对症状。  
2. 运行：`powershell -NoProfile -File scripts\diagnose\diagnose.ps1`  
3. 需要时：`docs/ops/code-map.md` 打开文件。  
4. 修复后 `scripts\build\verify-*.ps1`，更新 `PROGRESS.md`。  
