package pay

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMySQLSignedPaymentNotifySettlement(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated database")
	}
	cfg.ParseTime = true
	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_pay_g_20261018"
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := admin.Exec("DROP DATABASE " + fixture).Error; err != nil {
			t.Error(err)
		}
	}()
	cfg.DBName = fixture
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	defer sql.Close()
	if err := db.AutoMigrate(&ugb.RechargeOrder{}, &ugb.Wallet{}); err != nil {
		t.Fatal(err)
	}
	data, err := migrations.Embedded.ReadFile("000073_security_foundation.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			lines = append(lines, line)
		}
	}
	for _, statement := range regexp.MustCompile(`;[\t ]*(?:\r?\n|$)`).Split(strings.Join(lines, "\n"), -1) {
		if strings.TrimSpace(statement) != "" {
			if err := db.Exec(statement).Error; err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := securityops.Prepare(context.Background(), db, true); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const apiKey = "0123456789abcdef0123456789abcdef"
	const publicKeyID = "PUB_KEY_ID_TEST_ONLY"
	nh, err := notify.NewRSANotifyHandler(apiKey, verifiers.NewSHA256WithRSAPubkeyVerifier(publicKeyID, key.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db, cfg: Config{AppID: "test-app", MchID: "test-merchant"}}
	h := handler{service: svc, handler: nh}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/notify", h.notify)
	for _, no := range []string{"order-one", "order-two", "order-rollback"} {
		if err := db.Create(&ugb.RechargeOrder{OrderNo: no, UserID: 101, AmountFen: 100, Diamond: 10, BonusDiamond: 2, Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated}).Error; err != nil {
			t.Fatal(err)
		}
	}
	call := func(order, transaction, merchant, app, currency, state string, amount int64, badSignature bool) int {
		t.Helper()
		plain, err := json.Marshal(map[string]any{"appid": app, "mchid": merchant, "out_trade_no": order, "transaction_id": transaction, "trade_state": state, "trade_type": "APP", "amount": map[string]any{"total": amount, "currency": currency}})
		if err != nil {
			t.Fatal(err)
		}
		block, _ := aes.NewCipher([]byte(apiKey))
		gcm, _ := cipher.NewGCM(block)
		nonce := "abcdefghijkl"
		aad := "transaction"
		ciphertext := base64.StdEncoding.EncodeToString(gcm.Seal(nil, []byte(nonce), plain, []byte(aad)))
		body, _ := json.Marshal(map[string]any{"id": "test-event", "create_time": time.Now().UTC().Format(time.RFC3339), "event_type": "TRANSACTION.SUCCESS", "resource_type": "encrypt-resource", "resource": map[string]any{"algorithm": "AEAD_AES_256_GCM", "ciphertext": ciphertext, "nonce": nonce, "associated_data": aad, "original_type": "transaction"}})
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		signNonce := "synthetic-test-nonce"
		hash := sha256.Sum256([]byte(ts + "\n" + signNonce + "\n" + string(body) + "\n"))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
		if err != nil {
			t.Fatal(err)
		}
		if badSignature {
			sig[0] ^= 1
		}
		r := httptest.NewRequest("POST", "/notify", bytes.NewReader(body))
		r.Header.Set("Wechatpay-Timestamp", ts)
		r.Header.Set("Wechatpay-Nonce", signNonce)
		r.Header.Set("Wechatpay-Serial", publicKeyID)
		r.Header.Set("Wechatpay-Signature", base64.StdEncoding.EncodeToString(sig))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}
	for _, tc := range []struct {
		name, order, tx, mch, app, currency, state string
		amount                                     int64
		bad                                        bool
		status                                     int
	}{
		{"bad signature", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 100, true, 400},
		{"wrong merchant", "order-one", "tx-one", "other", "test-app", "CNY", "SUCCESS", 100, false, 400},
		{"wrong app", "order-one", "tx-one", "test-merchant", "other", "CNY", "SUCCESS", 100, false, 400},
		{"wrong currency", "order-one", "tx-one", "test-merchant", "test-app", "USD", "SUCCESS", 100, false, 400},
		{"wrong amount", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 1, false, 400},
		{"valid", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 100, false, 200},
		{"consistent repeat", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 100, false, 200},
		{"inconsistent repeat amount", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 101, false, 400},
		{"inconsistent repeat transaction", "order-one", "tx-other", "test-merchant", "test-app", "CNY", "SUCCESS", 100, false, 400},
		{"reused transaction", "order-two", "tx-one", "test-merchant", "test-app", "CNY", "SUCCESS", 100, false, 400},
		{"out of order closed", "order-one", "tx-one", "test-merchant", "test-app", "CNY", "CLOSED", 100, false, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if status := call(tc.order, tc.tx, tc.mch, tc.app, tc.currency, tc.state, tc.amount, tc.bad); status != tc.status {
				t.Fatalf("status %d want %d", status, tc.status)
			}
		})
	}
	var wallet ugb.Wallet
	if err := db.Where("user_id=101").Take(&wallet).Error; err != nil {
		t.Fatal(err)
	}
	if wallet.BalanceDiamond != 12 {
		t.Fatalf("unexpected settled wallet %+v", wallet)
	}
	if err := db.Exec("CREATE TRIGGER fail_pay_ledger BEFORE INSERT ON ugb_asset_ledger FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='injected ledger failure'").Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkPaid(context.Background(), "order-rollback", "tx-rollback", 100); err == nil {
		t.Fatal("ledger failure silently credited")
	}
	if err := db.Exec("DROP TRIGGER fail_pay_ledger").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("user_id=101").Take(&wallet).Error; err != nil {
		t.Fatal(err)
	}
	if wallet.BalanceDiamond != 12 {
		t.Fatal("ledger failure partially committed")
	}
	if err := svc.MarkPaid(context.Background(), "order-rollback", "tx-rollback", 100); err != nil {
		t.Fatal(err)
	}
	t.Run("order_status_is_owned_and_minimal", func(t *testing.T) {
		var actor int64
		api := gin.New()
		if err := Register(api, svc, func(c *gin.Context) { c.Next() }, func(c *gin.Context) (int64, bool) { return actor, actor > 0 }); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			actor  int64
			number string
			want   int
		}{{101, "order-one", 200}, {102, "order-one", 404}, {101, "missing-order", 404}, {0, "order-one", 401}} {
			actor = tc.actor
			w := httptest.NewRecorder()
			api.ServeHTTP(w, httptest.NewRequest("GET", "/api/ugb/pay/recharge/orders/"+tc.number, nil))
			if w.Code != tc.want {
				t.Fatalf("actor=%d status=%d want=%d", actor, w.Code, tc.want)
			}
			if tc.want == 200 {
				var body struct {
					Data map[string]any `json:"data"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if len(body.Data) != 2 || body.Data["orderNo"] != "order-one" || body.Data["status"] != "PAID" {
					t.Fatal("incorrect or excessive payment status fields")
				}
			}
		}
	})
}
