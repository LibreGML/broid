# L1 / L2 / L3 验收门槛

权威全文：`docs/specs/high-concurrency.md`。

| 档 | 门槛 |
|---|---|
| L1 | 读 P95 &lt; 300ms；写 P95 &lt; 800ms；错误率 &lt; 0.5% |
| L2 | 5xx &lt; 1%；正常账号抽检 PASS |
| L3 | restore 后关键表/schema 与测前一致 |

证据：`evidence/<date>/concurrency/` + `verdict.md`。
