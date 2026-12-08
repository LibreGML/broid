# 测试体系 · 分层、覆盖维度与断言标准

> **用途**: 全仓测试的唯一事实源：分几层、每层测什么、断言怎么算达标  
> **状态**: 最新（2026-12-08）  
> **配对**: `scripts/build/verify-server.sh` · `.gitea/workflows/pipeline-*.yml` · `internal/testutil/mysqltest/`
> **可信度**: 高（对照 tip `5a1657b` · schema **116** · Go **1.27.4**）

## 0. 规模（实测）

| 端 | 用例 | 测试文件 | 执行入口 |
|---|---|---|---|
| 服务端 `ugb-server` | **718** | 149 | `scripts/build/verify-server.sh` |
| Android `ugb-android` | **431** | 94 | `:app:testDebugUnitTest` |
| Android 真机 `androidTest` | 34 个类 | 34 | `scripts/android/device-smoke.sh`（`ubg-device` 标签） |

服务端 45 个包全部有测试；零跳过。

## 1. 四层测试

| 层 | 跑在哪 | 依赖 | 用途 |
|---|---|---|---|
| **L1 纯逻辑单测** | 进程内，无 IO | 无 | 规则、校验、格式、解析、状态机 |
| **L2 MySQL 集成** | 真实 MariaDB/MySQL | `UGB_AUTH_TEST_MYSQL_DSN` | 落库、事务、行锁、唯一键、幂等 |
| **L3 Redis / HTTP** | miniredis + `httptest` | miniredis | 缓存键、限流、上游错误码、TLS |
| **L4 真机** | `ugb-device` runner / adb | 真机或模拟器 | 界面、生命周期、真实网络 |

**分层原则**：
- 能用 L1 表达的规则，不要拖到 L4 才验。
- 涉及行锁/唯一键/事务的，**必须** L2（`-race` 下跑）。
- 涉及第三方（TIM/微信/COS/AI）的，**必须** `httptest` 桩，禁止真连。

## 2. L2 覆盖包（20 个）

```
cmd/migrate          internal/admin        internal/auth         internal/chat
internal/cs           internal/gift         internal/im         internal/mall
internal/matchmaking  internal/minigame     internal/office     internal/party
internal/pay          internal/relation     internal/trend      internal/upload
internal/user         internal/vip          internal/wallet     internal/abuse
```

每个用例独立 `CREATE DATABASE ugb_auth_test_<包>_<场景>`，`defer DROP DATABASE` 清理。
库名必须以 `ugb_auth_test_` 开头，否则 `mysqltest` 拒绝（防止误连生产）。

**夹具必须复刻生产 schema**：
- 建表用迁移原文，不手写 DDL（手写会漏列，见 §6 第 1 条）
- GORM `AutoMigrate` 不带唯一键与索引（`AssetLedger` / `Media` 都出现过），需要显式补
- 业务不变量所依赖的种子数据（福利池 `issued`、麦位、唯一键）必须在夹具里还原

## 3. L3 覆盖（Redis / HTTP）

| 依赖 | 包 |
|---|---|
| miniredis | `auth` `im` `presence` `server` |
| httptest（路由/错误码） | `abuse` `admin` `auth` `chat` `cs` `gift` `gomoku` `im` `mall` `mine` 等 |

第三方桩：`im/tim_mock_test.go` 用自定义 `RoundTripper` 改写
`console.tim.qq.com` 请求，**业务代码零改动**，仍走真实 HTTP 栈（超时、响应体限制、JSON 解码）。

## 4. 八类覆盖维度

每个业务包按需覆盖，用例名里必须体现属于哪类：

| # | 维度 | 典型断言 |
|---|---|---|
| 1 | **正常路径** | 返回结果 + 副作用（DB 行值、流水条数、提示文案原文） |
| 2 | **边界值** | 0、负数、`math.MaxInt64`、上限+1、空串、10KB/100KB 超长 |
| 3 | **非法输入** | nil、格式错误、类型错误、未知字段、SQL 注入串 |
| 4 | **幂等** | 同 `bizID`/`requestID` 重复提交：只扣一次款、只写一条流水 |
| 5 | **并发/竞态** | N 路 goroutine，断言总扣减 == 成功笔数；`-race` 必须绿 |
| 6 | **事务回滚** | 唯一键冲突 / 余额不足 / 外键失败 → 整体回滚，无残留脏数据 |
| 7 | **超时/取消** | `context.WithCancel/Timeout` → 返回 `Canceled/DeadlineExceeded`，零残留 |
| 8 | **权限不足** | 越权访问他人资源、无权限操作 → 401/403，且数据未被修改 |
| 9 | **第三方错误码** | TIM `70398`(配额)/`70406`(已存在)、微信支付、COS 降级、AI 上游 |

## 5. 断言标准（不可协商）

**禁止**只断言 `err == nil`。每条用例都要校验真实结果与副作用。

### 5.1 正确示例：失败必须零副作用

```go
_, err := Spend(ctx, db, uid, 1, day, "TEST", "cap-over", nil)
if !errors.Is(err, ErrWelfareDailyLimited) {
    t.Fatalf("超日限额应报 ErrWelfareDailyLimited，实际 %v", err)
}
// 关键：失败后余额与流水都不能动。
if n := ledgerCount(t, db, uid, "cap-over"); n != 0 {
    t.Fatalf("超限失败却写了 %d 条流水", n)
}
```

### 5.2 正确示例：事务回滚

```go
// 先制造唯一键冲突
db.Exec("INSERT INTO ugb_asset_ledger (..., biz_id) VALUES (..., 'dup')")
w0, p0, _ := readWallet(t, db, uid)

_, err = Spend(ctx, db, uid, 5, "", "TEST", "dup", nil)
if err == nil { t.Fatal("唯一键冲突应报错") }

// autocommit 时代这里会「先扣款再报错」，现在必须回滚。
w1, p1, _ := readWallet(t, db, uid)
if w1 != w0 || p1 != p0 {
    t.Fatalf("流水冲突未回滚: welfare %d->%d paid %d->%d", w0, w1, p0, p1)
}
```

### 5.3 正确示例：并发守恒

```go
success := atomic.Int64{}
for i := 0; i < 20; i++ {
    go func(i int) {
        if _, err := Spend(ctx, db, uid, 1, "", "TEST", fmt.Sprintf("c-%d", i), nil); err == nil {
            success.Add(1)
        }
    }(i)
}
w1, p1, _ := readWallet(t, db, uid)
if debited := (w0 - w1) + (p0 - p1); debited != success.Load() {
    t.Fatalf("并发扣款不守恒: 成功 %d 笔，实际扣减 %d", success.Load(), debited)
}
```

### 5.4 观察值不是不变量

并发下某些响应字段可能不准（例如 `replayed`），这类**只能 `t.Logf` 记录**，
不能进断言，否则 CI 上抢锁顺序一变就 flaky。真正的不变量（流水条数、余额增量、
状态机终态）才允许 `t.Fatalf`。

## 6. 已知缺陷（测试已锁定现状，未改业务代码）

| # | 严重度 | 位置 | 问题 |
|---|---|---|---|
| 1 | **高** | `securityops.Execute` | 并发同键抛 MariaDB **1020**、异键抛 **1213 死锁**，均无重试 → 500。实测 12 路扣款仅 1 笔成功。**账是平的**，属可用性缺陷 |
| 2 | **中** | `cs.go:383/406` | `cs.Send` 两次 Insert 未包事务，第二段失败时留下无人回应的消息 |
| 3 | **中** | `cs.go:362` | 游客（`userID==0`）图片跳过审核 |
| 4 | **中** | `ai_stream` | `persistAgent` 无幂等键，客户端重试落两行 AI 回复 |
| 5 | 低 | `MediaUrl.resolve` | `data:`/`file:` 含斜杠被拼成 baseUrl 下路径（同源 404，非 SSRF） |
| 6 | 低 | `admin_rest.go:62` | `AdminREST` 不校验 HTTP 状态码，500+`ErrorCode:0` 判成功 |
| 7 | 低 | `office/handler.go:52` | 公开端点多 1MB body 无上限（cs 是 64KB） |
| 8 | 低 | `ai_stream.go:229` | 上游已发 `[DONE]` 时客户端收到 2 个 |
| 9 | 低 | `handlers.go` `replay` | 并发下 `replayed` 响应字段不准（在事务开始前判定的） |

## 7. 已知未覆盖

1. `im.MaybeAutoReply` 全流程（3.5%）：需跨 `DB + Redis + social + chat + IM 桩` 五包装配，单包不适合，建议独立集成测试
2. `admin/media_reconcile` 后台对账循环：upload 侧只覆盖「入库失败即时删孤儿文件」与降级信号
3. 覆盖率仍偏低的包：`pool`(4.3%)、`sticker`(14.7%)、`relation`(14.9%)、`vip`(12.1%)
4. Android `PostLoginRouter` / `MediaUploader` 依赖 `NetworkModule` 单例，JVM 单测难覆盖，需 instrumented
5. `33 个 androidTest` 未逐个分层归类，目前由每夜 workflow 整体跑

## 8. CI 执行矩阵

| workflow | 触发 | 跑什么 | runner 标签 |
|---|---|---|---|
| `ci-security.yml` | push/PR | `secret-scan`（禁 `/etc/ugb-ci` 生产密钥） | `ugb-linux` |
| `pipeline-server.yml` | `ugb-server/**` 变更 | gofmt/vet/build/test + 迁移一致性 + docker 门禁 | `pr-runner`（PR）/ `ugb-linux`（main） |
| `pipeline-android.yml` | `ugb-android/**` 变更 | SDK + Gradle + `assembleDebug` + `testDebugUnitTest` + release 校验 | `pr-runner` |
| `pipeline-android-nightly.yml` | 每夜 | staging 只读回归 | `ugb-device` |
| `pipeline-admin.yml` / `pipeline-office.yml` | 对应目录变更 | 类型检查 + 构建 | `pr-runner` |

**隔离要求**：
- PR job 跑在 `gitea-runner-pr`，**不挂 `/etc/ugb-ci`**，拿不到生产凭据
- PR runner 有**自己的 cache 端口**（`3005`），不与发布 runner（`3002`）共用，避免 cache 401
- `device-smoke` 需要真机，只在 `ubg-device` 标签的机器上跑

## 9. 加用例的自检清单

新增测试前逐条确认：

- [ ] 覆盖了 §4 的哪一维度？用例名里体现了吗？
- [ ] 断言的是不变量还是「没报错」？
- [ ] 失败了会不会留脏数据？用不用断言零残留？
- [ ] 涉及并发？`-race` 下跑过吗？
- [ ] 涉及第三方？用 `httptest` 桩了吗？
- [ ] 夹具复刻生产 schema 了吗？唯一键/索引/种子数据齐吗？
- [ ] 库名以 `ugb_auth_test_` 开头、`defer DROP` 了吗？
- [ ] 跑过 `scripts/build/verify-server.sh` 全量了吗？
