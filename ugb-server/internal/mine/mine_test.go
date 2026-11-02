package mine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type fakeStore struct {
	wall     []GiftWallRow
	catalog  []ugb.Gift
	aggs     []GiftWallAggRow
	packages []legacy.PointPackage
	orders   []legacy.PaymentOrder
}

func (f *fakeStore) GiftWall(_ context.Context, _ int64, limit int) ([]GiftWallRow, error) {
	if len(f.wall) > limit {
		return f.wall[:limit], nil
	}
	return f.wall, nil
}

func (f *fakeStore) GiftCatalog(_ context.Context) ([]ugb.Gift, error) {
	if len(f.catalog) > 0 {
		return f.catalog, nil
	}
	return []ugb.Gift{{ID: 1, GiftCode: "rose", Name: "玫瑰", PriceDiamond: 1, Status: 1}}, nil
}

func (f *fakeStore) GiftWallAgg(_ context.Context, _ int64, side string) ([]GiftWallAggRow, error) {
	if len(f.aggs) > 0 {
		return f.aggs, nil
	}
	if side == "sent" || side == "received" {
		return []GiftWallAggRow{{
			GiftID: 1, TotalCount: 12, TotalDiamond: 12, TotalSilver: 12, // TotalSilver 列映射入账 U
			LastAt: time.Unix(1789000000, 0).UTC(),
		}}, nil
	}
	return nil, nil
}

func (f *fakeStore) Packages(_ context.Context) ([]legacy.PointPackage, error) {
	return f.packages, nil
}

func (f *fakeStore) CreditDiamond(_ context.Context, _ int64, _ int64, _, _ string) (int64, error) {
	return 0, nil
}

func (f *fakeStore) ToggleWear(_ context.Context, _, _ int64) (bool, error) {
	return false, nil
}

func (f *fakeStore) Backpack(_ context.Context, _ int64) ([]BackpackRow, error) {
	return []BackpackRow{}, nil
}

func (f *fakeStore) FindItem(_ context.Context, _ int64) (*ugb.Item, error) { return nil, nil }

func (f *fakeStore) FindItemByName(_ context.Context, _ string) (*ugb.Item, error) { return nil, nil }

func (f *fakeStore) ListDressCatalog(_ context.Context, _ string) ([]ugb.Item, error) {
	return nil, nil
}

func (f *fakeStore) EnsureWallet(_ context.Context, _ int64) error { return nil }

func (f *fakeStore) WalletDiamond(_ context.Context, _ int64) (int64, error) { return 0, nil }

func (f *fakeStore) DeductDiamond(_ context.Context, _, _ int64) (bool, error) { return false, nil }

func (f *fakeStore) GrantItem(_ context.Context, _, _ int64) error { return nil }

func (f *fakeStore) Orders(_ context.Context, _ int64, _ int) ([]legacy.PaymentOrder, error) {
	return f.orders, nil
}

func (f *fakeStore) PasswordHash(_ context.Context, _ int64) (string, error)   { return "", nil }
func (f *fakeStore) UpsertPassword(_ context.Context, _ int64, _ string) error { return nil }

func (f *fakeStore) DiamondLedger(_ context.Context, _ int64, _ int) ([]DiamondLedgerRow, error) {
	return nil, nil
}

func (f *fakeStore) Transact(_ context.Context, fn func(Store) error) error { return fn(f) }

func mineRouter(t *testing.T, service *Service) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-mine")
		c.Next()
	})
	Register(router, service, func(c *gin.Context) { c.Next() },
		func(c *gin.Context) (int64, bool) { return 3, true })
	return router
}

func TestMineRoutesWireContract(t *testing.T) {
	desc := "6元礼包"
	store := &fakeStore{
		wall: []GiftWallRow{
			{GiftName: "玫瑰", Total: 12, LastAt: time.Unix(1789000000, 0).UTC()},
		},
		packages: []legacy.PointPackage{{
			ID: 5, Code: "p6", Name: "6元包", PriceFen: 600, PaidPoints: 60,
			GiftPoints: 6, Status: "ACTIVE", Description: &desc,
		}},
		orders: []legacy.PaymentOrder{{
			OrderNo: "NO1", UserID: 3, ProductName: "6元包", AmountFen: 600,
			PaidCoins: 60, BonusCoins: 6, Status: "PAID", CreatedAt: time.Unix(1789000000, 0).UTC(),
		}},
	}
	router := mineRouter(t, NewService(store))

	get := func(path string) (*httptest.ResponseRecorder, map[string]any) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec, body
	}

	rec, body := get("/api/ugb/mine/gift-wall?side=received")
	if rec.Code != http.StatusOK {
		t.Fatalf("wall status=%d body=%s", rec.Code, rec.Body.String())
	}
	dataWall := body["data"].(map[string]any)
	items := dataWall["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["name"] != "玫瑰" || items[0].(map[string]any)["count"].(float64) != 12 {
		t.Fatalf("wall items = %v", items)
	}
	stats := dataWall["stats"].(map[string]any)
	if stats["uniqueGifts"].(float64) != 1 || stats["totalCount"].(float64) != 12 {
		t.Fatalf("wall stats = %v", stats)
	}

	rec, body = get("/api/ugb/mine/recharge/packages")
	if rec.Code != http.StatusOK {
		t.Fatalf("packages status=%d", rec.Code)
	}
	pkg := body["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if pkg["id"] != "5" || pkg["priceFen"].(float64) != 600 || pkg["description"] != "6元礼包" {
		t.Fatalf("package = %v", pkg)
	}

	rec, body = get("/api/ugb/mine/recharge/orders")
	if rec.Code != http.StatusOK {
		t.Fatalf("orders status=%d", rec.Code)
	}
	order := body["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if order["orderNo"] != "NO1" || order["status"] != "PAID" {
		t.Fatalf("order = %v", order)
	}
}

func (f *fakeStore) silverLedgerRemoved(_ context.Context, _ int64, _ int) ([]DiamondLedgerRow, error) {
	return nil, nil
}
