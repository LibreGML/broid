# /handoff

会话收工落盘：

1. 更新 `PROGRESS.md` 交接区（当前阶段 / 本次会话 / 未完成 / 下一步 / 已知问题）  
2. 追加 §DELTA（最新在上）  
3. 若 SNAPSHOT 真相变了则改 §SNAPSHOT  
4. 新坑写入 `memory/pitfalls.md`；架构决定写 `docs/adr/` + `memory/decisions.md` 索引行  
