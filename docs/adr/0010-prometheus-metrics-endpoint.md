# ADR 0010 · 指标端点：Prometheus 文本走 /metrics，访问在 nginx 层收紧

> **STATUS**: Accepted（本地验证通过；经 PR 合入 `main` 后由 Gitea CD 部署）  
> **FACT_CHECK**: 2026-11-26  
> **代码**: `ugb-server/internal/server/metrics.go` · `ugb-server/deploy/ugb-api.conf`  
> **接入说明**: `docs/ops/prometheus-metrics.md`

## 背景

`/metrics` 原先是手写的计数器加字符串拼出的文本，没有标签、没有直方图。经 LB 抓取时两个副本的计数器来回跳，探活请求占了计数的大头，并且公网可匿名访问。运维要接 Prometheus，应用侧需要一个标准、能按接口定位问题的指标端点。

## 决定

1. **指标用 `prometheus/client_golang`**，不再手拼文本。每个实例一个独立 registry，同时导出 Go 运行时与进程指标。
2. **标签只用有界取值。** `route` 是路由模板（未匹配记 `/<unmatched>`），`method` 只认 7 个标准方法（其余记 `OTHER`），`status` 是状态码。用户 ID、原始路径、requestId 不进标签。
3. **延迟用直方图。** 桶边界含 0.3s 与 0.8s，对应 `docs/specs/high-concurrency.md` 的读、写 P95 目标。
4. **一个地址两种格式。** Prometheus 按它的 Accept 头拿到文本，默认抓取配置即可工作；其它客户端默认拿到 JSON 汇总，`?format=prometheus` 强制文本。
5. **JSON 汇总只算业务请求**，不含 `/ready` 和 `/metrics`。Prometheus 输出保留它们并带标签，可按需过滤。
6. **访问控制放在 nginx 层**：`location = /ugb-api/metrics { deny all; }`，Go 侧不做鉴权。主机回环 `127.0.0.1:8080` 仍可读。
7. **逐副本抓取。** Prometheus 在容器网络内直接抓 `ugb-api:8080`、`ugb-api-2:8080`，不经 LB。

## 后果

- 公网 `https://minip.jsxzygb.com/ugb-api/metrics` 变为 403。`AGENTS.md` §4 的 Metrics 行与三个读公网地址的脚本已同步改为经 SSH 取数。
- 依赖图强制把 `github.com/golang-jwt/jwt/v5` 从 v5.3.0 升到 v5.3.1，因为 `client_golang` 自 v1.24.1 起就声明依赖它，换旧版本躲不开。差异已逐文件核对：新增的是默认不开启的 `nbf` 必填开关，外加把签名解码挪了位置；本项目用的 `ParseWithClaims` 与 HS256 签名行为不变，`internal/auth`、`internal/admin` 测试通过。
- JSON 字段变更：`authFail` 改名 `unauthorized`，`redisErrors` 改名 `rateLimitRedisErrors`，删除从未被调用的 `mysqlWait`。
- 未做：经公网带鉴权的抓取入口、告警规则。两者由运维接入时按需提出。
