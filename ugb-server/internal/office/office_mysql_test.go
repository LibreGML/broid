package office

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 本文件用真实 MariaDB 覆盖 office 包的关键业务保证：
// 联系表单的指纹去重（含并发）、下载统计的按 IP 唯一计数（含并发）、
// 事务在计数溢出/中途失败时是否真的回滚、上下文取消是否留脏数据。
//
// 为什么不用 sqlmock：sqlmock 只能验证 SQL 文本，验证不了唯一索引是否真的
// 把并发重复提交挡成一行、也验证不了 InnoDB 事务回滚后的真实行数。

// openOfficeFixture 建隔离库并按迁移建三张表。
// 库名带随机后缀，保证多个测试并行时互不干扰，结束时 DROP。
func openOfficeFixture(t *testing.T, tag string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("隔离连接失败: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	name := fmt.Sprintf("ugb_auth_test_office_%s_%d", tag, time.Now().UnixNano()%1_000_000)
	if _, err := admin.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatalf("建隔离库失败: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE `" + name + "`"); err != nil {
			t.Errorf("清理隔离库失败: %v", err)
		}
	})
	cfg.DBName = name
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("打开隔离库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	mysqltest.CreateTable(t, db, "000110_office_download_counter.up.sql", "ugb_office_counter")
	mysqltest.CreateTable(t, db, "000111_office_download_unique_ip.up.sql", "ugb_office_download_ip")
	mysqltest.CreateTable(t, db, "000116_office_contact.up.sql", "ugb_office_contact")
	return db
}

func countRows(t *testing.T, db *gorm.DB, table string) int64 {
	t.Helper()
	var n int64
	if err := db.Table(table).Count(&n).Error; err != nil {
		t.Fatalf("统计 %s 失败: %v", table, err)
	}
	return n
}

func validContact() ContactInput {
	return ContactInput{Name: "张三", Email: "A@B.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9"}
}

func TestMySQLContactConcurrentSameContent(t *testing.T) {
	// 并发重复提交：N 个请求同时提交同一份内容，唯一索引必须只放一行进来，
	// 其余全部转成 Duplicate 并返回同一个 ID。这是「连点提交」的真实形态，
	// 也是 SQL 层唯一能证明去重有效的方式（单线程顺序提交走的是查表短路）。
	db := openOfficeFixture(t, "concurrent")
	svc := New(db)
	input := validContact()

	const n = 12
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]ContactResult, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = svc.SubmitContact(context.Background(), input)
		}(i)
	}
	close(start)
	wg.Wait()

	var firstID uint64
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("第 %d 个并发提交失败: %v", i, errs[i])
		}
		if results[i].ID == 0 {
			t.Fatalf("第 %d 个返回 ID=0", i)
		}
		if firstID == 0 {
			firstID = results[i].ID
		}
		if results[i].ID != firstID {
			t.Fatalf("第 %d 个返回 ID=%d，期望全部为 %d", i, results[i].ID, firstID)
		}
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 1 {
		t.Fatalf("落库 %d 行，期望 1 行", got)
	}
	// 恰好一个请求是新写入，其余都是 Duplicate。
	created := 0
	for _, r := range results {
		if !r.Duplicate {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("新写入计数=%d，期望恰好 1", created)
	}
}

func TestMySQLContactDifferentContentAllStored(t *testing.T) {
	// 并发提交不同内容：指纹不同，必须全部落库，不能被误判成重复。
	db := openOfficeFixture(t, "distinct")
	svc := New(db)

	const n = 8
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			in := validContact()
			in.Message = fmt.Sprintf("不同的诉求 %d", i)
			_, errs[i] = svc.SubmitContact(context.Background(), in)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 个提交失败: %v", i, err)
		}
	}
	if got := countRows(t, db, "ugb_office_contact"); got != int64(n) {
		t.Fatalf("落库 %d 行，期望 %d", got, n)
	}
}

func TestMySQLContactFieldBoundaries(t *testing.T) {
	// 字段长度边界必须与迁移里的 VARCHAR 宽度一致：
	// name 64、email 190、subject 190、message 2000。正好等于上限要能存进去，
	// 上限+1 必须在服务层被拒（否则 MySQL 严格模式会抛 1406 而不是给用户可读提示）。
	db := openOfficeFixture(t, "bounds")
	svc := New(db)

	cases := []struct {
		name    string
		input   ContactInput
		wantErr bool
		msgPart string
	}{
		{name: "name恰好64字", input: ContactInput{Name: strings.Repeat("名", 64), Email: "a@b.com", Message: "x"}},
		{name: "name65字", input: ContactInput{Name: strings.Repeat("名", 65), Email: "a@b.com", Message: "x"}, wantErr: true, msgPart: "称呼需为 1-64 个字"},
		{name: "name空", input: ContactInput{Name: "", Email: "a@b.com", Message: "x"}, wantErr: true, msgPart: "称呼需为 1-64 个字"},
		{name: "name纯空格", input: ContactInput{Name: "   ", Email: "a@b.com", Message: "x"}, wantErr: true, msgPart: "称呼需为 1-64 个字"},
		{name: "subject恰好190字", input: ContactInput{Name: "张三", Email: "a@b.com", Subject: strings.Repeat("主", 190), Message: "x"}},
		{name: "subject191字", input: ContactInput{Name: "张三", Email: "a@b.com", Subject: strings.Repeat("主", 191), Message: "x"}, wantErr: true, msgPart: "主题不能超过 190 个字"},
		{name: "subject空", input: ContactInput{Name: "张三", Email: "a@b.com", Message: "x"}},
		{name: "message恰好2000字", input: ContactInput{Name: "张三", Email: "a@b.com", Message: strings.Repeat("内", 2000)}},
		{name: "message2001字", input: ContactInput{Name: "张三", Email: "a@b.com", Message: strings.Repeat("内", 2001)}, wantErr: true, msgPart: "留言需为 1-2000 个字"},
		{name: "message空", input: ContactInput{Name: "张三", Email: "a@b.com", Message: ""}, wantErr: true, msgPart: "留言需为 1-2000 个字"},
		{name: "email过长", input: ContactInput{Name: "张三", Email: strings.Repeat("a", 185) + "@b.com", Message: "x"}, wantErr: true, msgPart: "邮箱格式不正确"},
		{name: "email大写归一", input: ContactInput{Name: "张三", Email: "A@B.COM", Message: "x"}},
	}

	for idx, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 每个子用例给唯一 IP：指纹包含 IP，否则前面的用例会让后面的判成重复，
			// 测的就不是字段边界而是去重逻辑了。
			tc.input.ClientIP = fmt.Sprintf("198.51.100.%d", idx+1)
			before := countRows(t, db, "ugb_office_contact")
			out, err := svc.SubmitContact(context.Background(), tc.input)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidContact) {
					t.Fatalf("err=%v 期望 ErrInvalidContact", err)
				}
				if !strings.Contains(err.Error(), tc.msgPart) {
					t.Fatalf("错误文案=%q 期望包含 %q", err.Error(), tc.msgPart)
				}
				if got := countRows(t, db, "ugb_office_contact"); got != before {
					t.Fatalf("非法输入仍落库: %d -> %d", before, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("期望成功，实际 %v", err)
			}
			if out.ID == 0 || out.Duplicate {
				t.Fatalf("out=%+v", out)
			}
			if got := countRows(t, db, "ugb_office_contact"); got != before+1 {
				t.Fatalf("落库行数=%d 期望 %d", got, before+1)
			}
			// 入库后长度必须与输入一致（不能被 MySQL 静默截断）。
			var stored Contact
			if err := db.First(&stored, out.ID).Error; err != nil {
				t.Fatal(err)
			}
			if stored.Name != strings.TrimSpace(tc.input.Name) {
				t.Fatalf("name 被截断: %q", stored.Name)
			}
			if len([]rune(stored.Message)) != len([]rune(strings.TrimSpace(tc.input.Message))) {
				t.Fatalf("message 长度=%d 期望 %d", len([]rune(stored.Message)), len([]rune(strings.TrimSpace(tc.input.Message))))
			}
		})
	}
}

func TestMySQLContactSQLInjectionIsInert(t *testing.T) {
	// 注入文本必须原样保存，且表结构完好：证明走的是参数化查询。
	db := openOfficeFixture(t, "inject")
	svc := New(db)
	payload := `'; DROP TABLE ugb_office_contact; --`

	in := validContact()
	in.Message = payload
	out, err := svc.SubmitContact(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	var stored Contact
	if err := db.First(&stored, out.ID).Error; err != nil {
		t.Fatalf("表可能已被破坏: %v", err)
	}
	if stored.Message != payload {
		t.Fatalf("注入文本被改写: %q", stored.Message)
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 1 {
		t.Fatalf("行数=%d", got)
	}
}

func TestMySQLContactClientIPAndFingerprint(t *testing.T) {
	// IP 进入指纹：同一内容、不同 IP 必须是两条（不同人提交同一句话是真实场景）；
	// 同一内容、同一 IP 才是重复。IP 端口/中括号归一后必须视为同一来源。
	db := openOfficeFixture(t, "fingerprint")
	svc := New(db)

	a := validContact()
	a.ClientIP = "203.0.113.10"
	if _, err := svc.SubmitContact(context.Background(), a); err != nil {
		t.Fatal(err)
	}

	// 同一 IP 带端口：归一化后指纹相同 → 重复。
	b := validContact()
	b.ClientIP = "203.0.113.10:5555"
	dup, err := svc.SubmitContact(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	if !dup.Duplicate {
		t.Fatal("同一 IP 带端口应判为重复")
	}

	// 不同 IP：新行。
	c := validContact()
	c.ClientIP = "198.51.100.7"
	fresh, err := svc.SubmitContact(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Duplicate {
		t.Fatal("不同 IP 不应判为重复")
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 2 {
		t.Fatalf("行数=%d 期望 2", got)
	}

	// 非法 IP 归一成空串：仍可提交，但指纹里 ip 为空。
	d := validContact()
	d.ClientIP = "not-an-ip"
	out, err := svc.SubmitContact(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	var stored Contact
	if err := db.First(&stored, out.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.ClientIP != "" {
		t.Fatalf("非法 IP 应归一为空，实际 %q", stored.ClientIP)
	}
}

func TestMySQLContactContextCancel(t *testing.T) {
	// 取消/超时：上下文失效时不能留下半行记录。
	db := openOfficeFixture(t, "cancel")
	svc := New(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.SubmitContact(ctx, validContact()); err == nil {
		t.Fatal("已取消上下文仍成功")
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 0 {
		t.Fatalf("取消后残留 %d 行", got)
	}

	ctx2, cancel2 := context.WithDeadline(context.Background(), time.Now().Add(-time.Millisecond))
	defer cancel2()
	if _, err := svc.SubmitContact(ctx2, validContact()); err == nil {
		t.Fatal("已超时上下文仍成功")
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 0 {
		t.Fatalf("超时后残留 %d 行", got)
	}
}

func TestMySQLDownloadClickConcurrentDistinctIPs(t *testing.T) {
	// 并发点击（不同 IP）：每个 IP 计一次，计数必须精确等于 IP 数。
	// 这里同时覆盖 counter 行的 OnConflict 自增在并发下的正确性。
	db := openOfficeFixture(t, "clicks")
	svc := New(db)

	const n = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	stats := make([]Stats, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			stats[i], errs[i] = svc.RecordUniqueIPClick(context.Background(), fmt.Sprintf("203.0.113.%d", 100+i))
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 个并发点击失败: %v", i, err)
		}
	}
	if got := countRows(t, db, "ugb_office_download_ip"); got != int64(n) {
		t.Fatalf("IP 行数=%d 期望 %d", got, n)
	}
	final, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if final.Clicks != int64(n) {
		t.Fatalf("计数=%d 期望 %d", final.Clicks, n)
	}
	// 恰好 n 次 Counted=true（每次都是新 IP）。
	counted := 0
	for _, s := range stats {
		if s.Counted {
			counted++
		}
	}
	if counted != n {
		t.Fatalf("Counted 次数=%d 期望 %d", counted, n)
	}
}

func TestMySQLDownloadClickConcurrentSameIP(t *testing.T) {
	// 并发点击（同一 IP）：只计 1 次，IP 表只 1 行。这是「连点下载」的防护。
	db := openOfficeFixture(t, "sameip")
	svc := New(db)

	const n = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	counted := make([]bool, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			var s Stats
			s, errs[i] = svc.RecordUniqueIPClick(context.Background(), "203.0.113.200")
			counted[i] = s.Counted
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 个并发点击失败: %v", i, err)
		}
	}
	if got := countRows(t, db, "ugb_office_download_ip"); got != 1 {
		t.Fatalf("IP 行数=%d 期望 1", got)
	}
	final, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if final.Clicks != 1 {
		t.Fatalf("计数=%d 期望 1", final.Clicks)
	}
	ok := 0
	for _, c := range counted {
		if c {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("Counted=true 的次数=%d 期望 1", ok)
	}
}

func TestMySQLDownloadClickCounterOverflow(t *testing.T) {
	// 边界：计数到 BIGINT 上限后继续自增，MySQL 抛 1690 越界。
	// 此时事务必须整体回滚——新 IP 不能留在 download_ip 表里，
	// 否则这个 IP 之后永远无法再计数（记录已存在会被 DoNothing 忽略）。
	db := openOfficeFixture(t, "overflow")
	svc := New(db)

	if err := db.Exec("INSERT INTO ugb_office_counter (counter_key, value, updated_at) VALUES (?, ?, NOW(3))",
		AndroidAPKDownloadKey, int64(math.MaxInt64)).Error; err != nil {
		t.Fatal(err)
	}
	_, err := svc.RecordUniqueIPClick(context.Background(), "203.0.113.77")
	if err == nil {
		t.Fatal("计数溢出时应返回错误")
	}
	if got := countRows(t, db, "ugb_office_download_ip"); got != 0 {
		t.Fatalf("溢出后 IP 行残留 %d 行（事务未回滚）", got)
	}
	var value int64
	if err := db.Raw("SELECT value FROM ugb_office_counter WHERE counter_key = ?", AndroidAPKDownloadKey).Scan(&value).Error; err != nil {
		t.Fatal(err)
	}
	if value != math.MaxInt64 {
		t.Fatalf("计数被改写: %d", value)
	}
}

func TestMySQLDownloadStats(t *testing.T) {
	// 统计读取：无行返回 0（不报错）、有行返回真实值、且不因点击而漂移。
	db := openOfficeFixture(t, "stats")
	svc := New(db)

	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatalf("空表应返回 0 而非错误: %v", err)
	}
	if stats.Clicks != 0 {
		t.Fatalf("clicks=%d", stats.Clicks)
	}

	if _, err := svc.RecordUniqueIPClick(context.Background(), "203.0.113.30"); err != nil {
		t.Fatal(err)
	}
	stats, err = svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Clicks != 1 {
		t.Fatalf("clicks=%d 期望 1", stats.Clicks)
	}
	// 同一 IP 再点：不涨。
	if _, err := svc.RecordUniqueIPClick(context.Background(), "203.0.113.30"); err != nil {
		t.Fatal(err)
	}
	stats, err = svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Clicks != 1 {
		t.Fatalf("重复点击后 clicks=%d 期望 1", stats.Clicks)
	}
}

func TestMySQLDownloadClickContextCancel(t *testing.T) {
	// 取消后不能留下 IP 行（否则该 IP 之后被误判为已计过）。
	db := openOfficeFixture(t, "clickcancel")
	svc := New(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.RecordUniqueIPClick(ctx, "203.0.113.44"); err == nil {
		t.Fatal("已取消上下文仍成功")
	}
	if got := countRows(t, db, "ugb_office_download_ip"); got != 0 {
		t.Fatalf("取消后残留 %d 行", got)
	}
}
