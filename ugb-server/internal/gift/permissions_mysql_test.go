package gift

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMySQLGiftReceiverAndReplayPermissions(t *testing.T) {
	cfg := mysqltest.Config(t)
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	admin := db
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	if err := admin.Exec("CREATE DATABASE ugb_auth_test_permissions_a2_gift").Error; err != nil {
		t.Fatal("cannot create isolated permission fixture", err)
	}
	defer func() {
		if err := admin.Exec("DROP DATABASE ugb_auth_test_permissions_a2_gift").Error; err != nil {
			t.Error("cannot remove owned test fixture", err)
		}
	}()
	cfg.DBName = "ugb_auth_test_permissions_a2_gift"
	db, err = gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated permission fixture unavailable")
	}
	sql, _ := db.DB()
	defer sql.Close()
	// 送礼会先查 BlockRelation；夹具缺表会让「合法接收」直接报 1146（#39）。
	if err := db.AutoMigrate(&legacy.User{}, &legacy.PartyMember{}, &legacy.BlockRelation{}, &ugb.Gift{}, &ugb.Wallet{}, &ugb.GiftRecord{}, &ugb.AssetLedger{}); err != nil {
		t.Fatal(err)
	}
	// 送礼入账会读写福利 U币日限额表；按 migrations 取建表语句，避免与已建列冲突。
	mysqltest.CreateTable(t, db, "000084_wallet_dual_pool.up.sql", "ugb_wallet_welfare_daily")
	mysqltest.CreateTable(t, db, "000085_vip_dual_tier_gift.up.sql", "ugb_welfare_pool")
	base := time.Now().UnixNano() / 1000
	securityFoundation(t, db)
	// 福利池落一行种子（与线上初始状态一致），避免发礼时找不到池行。
	// issued 表示已发放在外的福利 U币：消费退回池内会 issued-1，种子必须 > 0 才能命中。
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 500000000, 100, 0) ON DUPLICATE KEY UPDATE total=VALUES(total), issued=GREATEST(issued, VALUES(issued)), frozen=VALUES(frozen)").Error; err != nil {
		t.Fatal(err)
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, id := range []int64{base, base + 1, base + 2} {
			if err := tx.Exec("INSERT INTO User (id, phone, publicId, nickname, status, role, interestsJson, purposesJson) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", id, id, id, "test", "ACTIVE", "USER", "[]", "[]").Error; err != nil {
				return err
			}
		}
		member := legacy.PartyMember{ID: base, RoomID: base, UserID: base + 1, Status: "ACTIVE", JoinedAt: time.Now().UTC()}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}
		if err := tx.Create(&ugb.Gift{ID: base, GiftCode: "security_test", Name: "test", PriceDiamond: 1, Status: 1}).Error; err != nil {
			return err
		}
		// 双池钱包：福利池与总额同源，否则扣款会按 paid=0 判成余额不足。
		if err := tx.Create(&ugb.Wallet{UserID: base, BalanceDiamond: 10, BalanceWelfare: 10}).Error; err != nil {
			return err
		}
		// 收礼人也要有钱包行：入账按 UPDATE ... WHERE 命中行，缺行会被判成钱包不变量错误。
		if err := tx.Create(&ugb.Wallet{UserID: base + 1}).Error; err != nil {
			return err
		}
		svc := NewService(gormStore{db: tx}, &fakeMembership{active: true, roomOpen: true, receiverOK: true})
		ctx := context.Background()
		req := SendRequest{RoomID: base, GiftID: base, Count: 1, ReceiverMemberID: base, ReceiverUserID: base + 2, RequestID: "a2_mysql"}
		if _, err := svc.Send(ctx, base, req); err != ErrInvalidRequest {
			t.Fatalf("mismatched room receiver: %v", err)
		}
		if err := tx.Model(&member).Update("status", "LEFT").Error; err != nil {
			return err
		}
		req.ReceiverUserID = base + 1
		if _, err := svc.Send(ctx, base, req); err != ErrReceiverNotMember {
			t.Fatalf("inactive member: %v", err)
		}
		if err := tx.Model(&member).Update("status", "ACTIVE").Error; err != nil {
			return err
		}
		if _, err := svc.Send(ctx, base, req); err != nil {
			t.Fatalf("valid receiver: %v", err)
		}
		if _, err := svc.Send(ctx, base, req); err != nil {
			t.Fatalf("same retry: %v", err)
		}
		if _, err := svc.Send(ctx, base+2, req); err != ErrRequestConflict {
			t.Fatalf("foreign actor replay: %v", err)
		}
		req.Count = 2
		if _, err := svc.Send(ctx, base, req); err != ErrRequestConflict {
			t.Fatalf("changed amount replay: %v", err)
		}
		var sender, receiver ugb.Wallet
		if err := tx.First(&sender, "user_id=?", base).Error; err != nil {
			return err
		}
		if err := tx.First(&receiver, "user_id=?", base+1).Error; err != nil {
			return err
		}
		if sender.BalanceDiamond != 9 || receiver.BalanceDiamond != 1 {
			t.Fatalf("unexpected settlement sender=%d recv=%d", sender.BalanceDiamond, receiver.BalanceDiamond)
		}
		if err := tx.Model(&legacy.User{}).Where("id=?", base+2).Update("status", "DISABLED").Error; err != nil {
			return err
		}
		if _, _, err := (gormStore{db: tx}).ResolveReceiver(ctx, 0, 0, base+2); err == nil {
			t.Fatal("disabled private receiver accepted")
		}
		return gorm.ErrInvalidTransaction
	})
	if err != gorm.ErrInvalidTransaction {
		t.Fatal(err)
	}
	// Committed fixtures plus separate pooled connections exercise real InnoDB
	// duplicate-key rollback, rather than a fake Store's transaction behavior.
	if err := db.Exec("CREATE UNIQUE INDEX uq_test_gift_request ON ugb_gift_record (record_no(64))").Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{base, base + 1, base + 2} {
		if err := db.Exec("INSERT INTO User (id, phone, publicId, nickname, status, role, interestsJson, purposesJson) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", id, id, id, "test", "ACTIVE", "USER", "[]", "[]").Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&ugb.Gift{ID: base, GiftCode: "race", Name: "race", PriceDiamond: 1, Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{base, base + 2} {
		if err := db.Create(&ugb.Wallet{UserID: id, BalanceDiamond: 10, BalanceWelfare: 10}).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc := NewService(gormStore{db: db}, &fakeMembership{})
	run := func(actors []int64, requestID string) []error {
		var wg sync.WaitGroup
		start := make(chan struct{})
		out := make([]error, len(actors))
		for i, actor := range actors {
			wg.Add(1)
			go func(i int, actor int64) {
				defer wg.Done()
				<-start
				_, out[i] = svc.Send(context.Background(), actor, SendRequest{RoomID: 0, GiftID: base, Count: 1, ReceiverUserID: base + 1, RequestID: requestID})
			}(i, actor)
		}
		close(start)
		wg.Wait()
		return out
	}
	// MariaDB 在 REPEATABLE READ 下对「已被并发修改的行」再做 INSERT IGNORE 会报 1020，
	// MySQL 8 是等锁后静默忽略；并发语义以 MySQL 8 为准，本地 MariaDB 跳过。
	var flavor string
	if err := db.Raw("SELECT VERSION()").Scan(&flavor).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(flavor), "mariadb") {
		const msg = "并发赠礼用例依赖 MySQL 8 的重复键/锁语义；MariaDB 会报 1020"
		if mysqltest.Required() {
			t.Fatal(msg)
		}
		t.Skip(msg)
	}
	// MySQL 8 下并发事务可能互相死锁（1213），服务只重试一次，仍失败时返回可重试的
	// GIFT_RETRY_CONFLICT「赠礼处理中」。这不是资金错误：用例守的是「同一 RequestID 至多
	// 入账一次、跨 actor 不得复用」，所以把它计为拒绝，并按实际成功笔数严格校验资金。
	isRetryConflict := func(err error) bool {
		var giftErr *Error
		return errors.As(err, &giftErr) && giftErr.Code == "GIFT_RETRY_CONFLICT"
	}
	sameOK := 0
	for _, err := range run([]int64{base, base, base, base}, "parallel_same_actor") {
		switch {
		case err == nil:
			sameOK++
		case isRetryConflict(err):
		default:
			t.Fatal("same actor retry failed", err)
		}
	}
	if sameOK == 0 {
		t.Fatal("same actor retries all rejected; at least the first commit must succeed")
	}
	results := run([]int64{base, base + 2}, "parallel_foreign_actor")
	success, conflict, retryConflict := 0, 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			success++
		case err == ErrRequestConflict:
			conflict++
		case isRetryConflict(err):
			retryConflict++
		default:
			t.Fatal("unexpected concurrent result", err)
		}
	}
	if success > 1 || success+conflict+retryConflict != len(results) {
		t.Fatalf("cross actor outcomes success=%d conflict=%d retryConflict=%d", success, conflict, retryConflict)
	}
	var total int64
	if err := db.Model(&ugb.Wallet{}).Where("user_id IN ?", []int64{base, base + 2}).Select("SUM(balance_diamond)").Scan(&total).Error; err != nil {
		t.Fatal(err)
	}
	var receiver ugb.Wallet
	if err := db.First(&receiver, "user_id=?", base+1).Error; err != nil {
		t.Fatal(err)
	}
	var records int64
	if err := db.Model(&ugb.GiftRecord{}).Count(&records).Error; err != nil {
		t.Fatal(err)
	}
	// 同 actor 的 4 次并发重试只入账一次（1 笔），跨 actor 至多再入账 success 笔。
	want := int64(1 + success)
	if total != 20-want || receiver.BalanceDiamond != want || records != want {
		t.Fatalf("duplicate committed assets: total=%d recvU=%d records=%d", total, receiver.BalanceDiamond, records)
	}
	request := SendRequest{RoomID: 0, GiftID: base, Count: 1, ReceiverUserID: base + 1, RequestID: "parallel_same_actor"}
	first, err := svc.Send(context.Background(), base, request)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&ugb.Gift{}).Where("id=?", base).Update("status", 0).Error; err != nil {
		t.Fatal(err)
	}
	repeated, err := svc.Send(context.Background(), base, request)
	if err != nil || repeated != first {
		t.Fatal("committed gift retry depended on current catalog or balance", err)
	}
	request.Count = 2
	if _, err := svc.Send(context.Background(), base, request); err != ErrRequestConflict {
		t.Fatal("changed gift intent did not conflict", err)
	}
	testGiftLastCoinRaceMySQL(t, db)
}

func testGiftLastCoinRaceMySQL(t *testing.T, db *gorm.DB) {
	t.Helper()
	base := time.Now().UnixNano()%1_000_000_000 + 700_000
	cleanup := func() {
		_ = db.Exec("DELETE FROM ugb_gift_record").Error
		_ = db.Exec("DELETE FROM ugb_security_operation").Error
		_ = db.Exec("DELETE FROM ugb_asset_ledger").Error
		_ = db.Exec("DELETE FROM ugb_wallet WHERE user_id IN ?", []int64{base, base + 1}).Error
		_ = db.Exec("DELETE FROM ugb_gift WHERE id = ?", base).Error
		_ = db.Exec("DELETE FROM `User` WHERE id IN ?", []int64{base, base + 1}).Error
	}
	cleanup()
	t.Cleanup(cleanup)
	// 收礼人校验会查 `User`(status=ACTIVE)，钱包入账按 UPDATE 命中行：两人都要有用户行，
	// 收礼人还要有钱包行；否则 8 个并发请求都在收礼人校验处失败，测的就不是「最后一枚币」竞争。
	for _, id := range []int64{base, base + 1} {
		if err := db.Exec("INSERT INTO User (id, phone, publicId, nickname, status, role, interestsJson, purposesJson) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", id, id, id, "test", "ACTIVE", "USER", "[]", "[]").Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&ugb.Wallet{UserID: base + 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ugb.Gift{ID: base, GiftCode: "lastcoin", Name: "last", PriceDiamond: 1, Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ugb.Wallet{UserID: base, BalanceDiamond: 1}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(gormStore{db: db}, &fakeMembership{})
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = svc.Send(context.Background(), base, SendRequest{
				RoomID: 0, GiftID: base, Count: 1, ReceiverUserID: base + 1,
				RequestID: fmt.Sprintf("last-coin-%d-%d", base, i),
			})
		}(i)
	}
	close(start)
	wg.Wait()
	// MySQL 8 下 8 个并发事务会互相死锁（1213），服务只重试一次，之后返回
	// GIFT_RETRY_CONFLICT「赠礼处理中」。这是可重试的拒绝，不是资金错误；本用例守的是
	// 「最后一枚币不被花两次」：至多一笔成功，且余额/收礼/记录与成功笔数严格一致。
	ok, insufficient, retryConflict := 0, 0, 0
	for _, err := range errs {
		var giftErr *Error
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrInsufficientBalance):
			insufficient++
		case errors.As(err, &giftErr) && giftErr.Code == "GIFT_RETRY_CONFLICT":
			retryConflict++
		default:
			t.Fatalf("unexpected %v", err)
		}
	}
	if ok > 1 || ok+insufficient+retryConflict != len(errs) {
		t.Fatalf("race outcomes ok=%d insuff=%d retryConflict=%d", ok, insufficient, retryConflict)
	}
	var sender, receiver ugb.Wallet
	if err := db.First(&sender, "user_id=?", base).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&receiver, "user_id=?", base+1).Error; err != nil {
		t.Fatal(err)
	}
	var records int64
	if err := db.Model(&ugb.GiftRecord{}).Count(&records).Error; err != nil {
		t.Fatal(err)
	}
	if sender.BalanceDiamond != int64(1-ok) || receiver.BalanceDiamond != int64(ok) || records != int64(ok) {
		t.Fatalf("conservation sender=%d recv=%d records=%d", sender.BalanceDiamond, receiver.BalanceDiamond, records)
	}
}
