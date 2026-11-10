# /loop

进入迭代循环直到清单全 PASS 或触发终止（最多 6 轮；同缺陷 3 轮）：

1. 读上一轮 `evidence/.../iter-NN/verdict.md`  
2. 按 FAIL 最小修码  
3. `build-install` → 导航 → `capture` → 看图 → 新 `iter-N+1/verdict.md`  
4. 全 PASS → 复制到 `final/` + 更新 `PROGRESS.md`  
5. 触终止 → 报告未能验证/需决策，仍归档证据  

规范：`docs/workflow/android-autonomous-loop.md` §I。
