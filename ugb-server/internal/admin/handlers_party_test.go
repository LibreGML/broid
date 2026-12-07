package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 后台「房间分类」把显隐叫 visible，历史表列叫 enabled（#57）。
// 这里锁住两件事：后台发 visible 必须真的改 enabled 列；列表必须同时回
// visible/name/sort，否则后台表格显示空白或点了没反应。

func openPartyMock(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      raw,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	return db, mock
}

func partyPatchContext(id, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/ugb/admin/party/categories/"+id, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: id}}
	return c, w
}

func TestPatchPartyCategoryAcceptsVisible(t *testing.T) {
	db, mock := openPartyMock(t)
	// 后台发的是 visible=false，落库必须写 enabled 列。
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `PartyCategory` SET `enabled`=\\?,`updatedAt`=\\? WHERE id = \\?").
		WithArgs(false, sqlmock.AnyArg(), "CITY_WALK").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	c, w := partyPatchContext("CITY_WALK", `{"visible":false}`)
	handler{svc: NewService(db)}.patchPartyCategory(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPatchPartyCategoryKeepsEnabledAlias(t *testing.T) {
	db, mock := openPartyMock(t)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `PartyCategory` SET `enabled`=\\?,`updatedAt`=\\? WHERE id = \\?").
		WithArgs(true, sqlmock.AnyArg(), "CITY_WALK").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	c, w := partyPatchContext("CITY_WALK", `{"enabled":true}`)
	handler{svc: NewService(db)}.patchPartyCategory(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListPartyCategoriesReturnsAdminFieldNames(t *testing.T) {
	db, mock := openPartyMock(t)
	mock.ExpectQuery("SELECT .* FROM `PartyCategory`").
		WillReturnRows(sqlmock.NewRows([]string{"id", "label", "visual", "tone", "sortOrder", "enabled", "createdAt", "updatedAt"}).
			AddRow("CITY_WALK", "交友", "city", "blue", 10, true, time.Now().UTC(), time.Now().UTC()))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/party/categories", nil)
	handler{svc: NewService(db)}.listPartyCategories(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			Items []map[string]any `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v body=%s", err, w.Body.String())
	}
	if len(body.Data.Items) != 1 {
		t.Fatalf("items=%v", body.Data.Items)
	}
	item := body.Data.Items[0]
	if item["visible"] != true || item["enabled"] != true {
		t.Fatalf("visible/enabled=%v/%v", item["visible"], item["enabled"])
	}
	if item["name"] != "交友" || item["label"] != "交友" {
		t.Fatalf("name/label=%v/%v", item["name"], item["label"])
	}
	if item["sort"] != float64(10) || item["sortOrder"] != float64(10) {
		t.Fatalf("sort/sortOrder=%v/%v", item["sort"], item["sortOrder"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// 编译期保证：partyCategory 字段名与 legacy 实体保持对应（改实体时这里会先报错）。
var _ = legacy.PartyCategory{Enabled: true}
