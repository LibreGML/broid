# /verify

对**当前客户端相关改动**跑自治闭环（单轮到视觉自检）：

1. 读 `docs/workflow/android-autonomous-loop.md`  
2. `scripts\android\env-check.ps1`  
3. `scripts\android\verify-loop.ps1 -EvidenceDir evidence\<今天>\<短名>\iter-01`  
4. 用 UI dump/tap 进入目标页后再次 `capture.ps1`  
5. **打开截图做视觉判定**，写 `verdict.md`  
6. FAIL 则修码并 `/loop`；PASS 则更新 `PROGRESS.md`  

无截图证据 → 禁止输出「已完成」。
