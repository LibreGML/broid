# Prometheus 指标接入说明（ugb-api）

> **用途**: 运维把 `ugb-api` 接进 Prometheus 时照此执行；开发改指标时同步更新本页  
> **适用对象**: 运维 / 后端开发  
> **最后更新**: 2026-11-26  
> **状态**: 本地验证通过；合入 `main` 后由 Gitea CD 部署，是否已上线以 §7 的检查为准  
> **配对**: `ugb-server/internal/server/metrics.go` · `docs/adr/0010-prometheus-metrics-endpoint.md` · `docs/specs/high-concurrency.md`

## 1. 端点

`GET /metrics`，一个地址两种格式，按请求头区分：

| 调用方 | 得到 | 触发条件 |
|---|---|---|
| Prometheus | Prometheus 文本（text 0.0.4） | 请求头 `Accept` 带 `text/plain;version=…` 或 `application/openmetrics-text` |
| 其它客户端 | JSON 汇总 | 默认。curl、浏览器、脚本都属于这一类 |
| 任何人 | Prometheus 文本 | 显式加 `?format=prometheus` |

Prometheus 用**默认抓取配置**即可：不用改 `metrics_path`，不用加参数。

## 2. 从哪里抓

- **公网拿不到。** `https://minip.jsxzygb.com/ugb-api/metrics` 返回 403，由站点反代 `ugb-server/deploy/ugb-api.conf` 拦截。
- **逐副本抓，不要经过负载均衡。** 两个副本的计数器各自独立。经 `lb` 会被轮询到不同副本，同一个序列的值会来回跳，`rate()` 会算错。

| 场景 | 目标 |
|---|---|
| Prometheus 容器接入 `1panel-network` | `ugb-api:8080`、`ugb-api-2:8080` |
| 在生产主机上随手看 | `curl http://127.0.0.1:8080/metrics`（经 `lb`，落在任意副本） |
| 在生产主机上看指定副本 | `docker exec ugb-api wget -qO- http://127.0.0.1:8080/metrics`（`ugb-api-2` 同理） |
| 在开发机上 | `scripts\diagnose\metrics-check.ps1`，或 `metrics-fetch.ps1 -Target api -Format prometheus` |

抓取配置示例：

```yaml
scrape_configs:
  - job_name: ugb-api
    scrape_interval: 15s
    static_configs:
      - targets: ['ugb-api:8080']
        labels: { replica: ugb-api }
      - targets: ['ugb-api-2:8080']
        labels: { replica: ugb-api-2 }
```

如果 Prometheus 必须从别的主机经公网抓，需要在 `ugb-api.conf` 里为每个副本各放行一个带鉴权的入口。这是尚未做的部分。

## 3. 指标

| 指标 | 类型 | 标签 | 含义 |
|---|---|---|---|
| `ugb_http_requests_total` | Counter | method、route、status | 请求数。`route` 是路由模板，未匹配记 `/<unmatched>`；非标准 method 记 `OTHER` |
| `ugb_http_request_duration_seconds` | Histogram | method、route | 请求耗时。桶边界含 0.3s、0.8s，对应读、写两条 P95 目标 |
| `ugb_http_requests_in_flight` | Gauge | 无 | 正在处理的请求数 |
| `ugb_http_panics_total` | Counter | route | 被恢复中间件接住的 panic |
| `ugb_http_rate_limit_total` | Counter | scope、outcome | IP 限流判定：`allowed`、`limited`、`redis_error` |
| `ugb_mysql_pool_max_open_connections` | Gauge | 无 | MySQL 连接池上限 |
| `ugb_mysql_pool_open_connections` | Gauge | 无 | MySQL 当前连接数（含空闲） |
| `ugb_mysql_pool_in_use_connections` | Gauge | 无 | MySQL 使用中的连接数 |
| `ugb_mysql_pool_idle_connections` | Gauge | 无 | MySQL 空闲连接数 |
| `ugb_mysql_pool_wait_count_total` | Counter | 无 | 等待 MySQL 连接的累计次数 |
| `ugb_mysql_pool_wait_duration_seconds_total` | Counter | 无 | 等待 MySQL 连接的累计时长 |
| `ugb_redis_pool_open_connections` | Gauge | 无 | Redis 当前连接数 |
| `ugb_redis_pool_idle_connections` | Gauge | 无 | Redis 空闲连接数 |
| `ugb_redis_pool_hits_total` | Counter | 无 | Redis 复用空闲连接的次数 |
| `ugb_redis_pool_misses_total` | Counter | 无 | Redis 新建连接的次数 |
| `ugb_redis_pool_timeouts_total` | Counter | 无 | Redis 等待连接超时的次数 |
| `go_*`、`process_*` | 无 | 无 | Go 运行时与进程指标：goroutine、内存、文件句柄等 |

`redis_error` 表示限流器查 Redis 失败并放行了请求。这段时间等于没有限流。

## 4. 注意事项

- **探活和抓取请求也计入**，`route` 是 `/ready` 或 `/metrics`。统计业务流量时用 `{route!~"/ready|/metrics"}` 过滤。
- **计数器在进程重启后归零**，`rate()` 会自动识别并处理。
- **标签取值是有界的**：路由模板 × 7 个标准 method × 状态码。
- **跨副本聚合**用 `sum by (le)`、`sum by (route)`。

## 5. 常用查询

阈值来自 `docs/specs/high-concurrency.md`：L1 稳态读 P95 < 300ms、写 P95 < 800ms、错误率 < 0.5%；L2 压测窗 5xx < 1%。

```promql
# 业务 QPS，两个副本合计
sum(rate(ugb_http_requests_total{route!~"/ready|/metrics"}[5m]))

# 5xx 比例
sum(rate(ugb_http_requests_total{route!~"/ready|/metrics", status=~"5.."}[5m]))
/ sum(rate(ugb_http_requests_total{route!~"/ready|/metrics"}[5m]))

# P95 延迟
histogram_quantile(0.95, sum by (le) (rate(ugb_http_request_duration_seconds_bucket{route!~"/ready|/metrics"}[5m])))

# 300ms 内完成的请求占比
sum(rate(ugb_http_request_duration_seconds_bucket{le="0.3"}[5m]))
/ sum(rate(ugb_http_request_duration_seconds_count[5m]))

# 限流器 Redis 故障
increase(ugb_http_rate_limit_total{outcome="redis_error"}[10m])

# panic
increase(ugb_http_panics_total[10m])
```

`rate()`、`histogram_quantile()` 和桶占比这三类查询在 2026-11-26 的本地演练里用真实 Prometheus 跑通过，其余几条没有逐条验证。告警规则还没有配，由运维在接入时定。

## 6. JSON 汇总

默认格式，只统计业务请求，不含 `/ready` 和 `/metrics`。

| 字段 | 含义 |
|---|---|
| `requests`、`qps` | 业务请求数；`qps` 是进程启动以来的平均值 |
| `errors5xx` | 5xx 响应数 |
| `unauthorized` | 401 响应数 |
| `rateLimitRedisErrors` | 限流器查 Redis 失败的次数 |
| `latencyMs` | 最近 2048 个业务请求的 P50、P95、P99 |
| `slo` | 目标阈值，原样回显 |

旧字段 `authFail`、`redisErrors`、`mysqlWait` 已移除：前者统计的是所有 401，中者只有限流器在调，后者从未被调用。

## 7. 上线判据

`scripts\security\metrics-exposure-smoke.ps1` 退出码为 0：公网各种写法都拿不到指标，且 `/ugb-api/ready` 仍然 200。不需要账号。
