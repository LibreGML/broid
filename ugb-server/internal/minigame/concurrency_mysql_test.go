package minigame_test

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/minigame"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/cards"
	"github.com/yougeban/ugb-server/internal/drawguess"
	"github.com/yougeban/ugb-server/internal/fight"
	"github.com/yougeban/ugb-server/internal/gomoku"
	"github.com/yougeban/ugb-server/internal/littlego"
	"github.com/yougeban/ugb-server/internal/mines"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type gameSnapshot struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}
type gameCall func(context.Context, int64, int64) (gameSnapshot, error)
type gameHarness struct {
	invite              func(context.Context, int64, int64, int64) (gameSnapshot, error)
	accept, get, resign gameCall
}

func gameAdapter[T any](invite func(context.Context, int64, int64, int64) (*T, error), accept, get, resign func(context.Context, int64, int64) (*T, error)) gameHarness {
	convert := func(value *T, err error) (gameSnapshot, error) {
		if err != nil {
			return gameSnapshot{}, err
		}
		data, e := json.Marshal(value)
		if e != nil {
			return gameSnapshot{}, e
		}
		var out gameSnapshot
		e = json.Unmarshal(data, &out)
		return out, e
	}
	adapt := func(fn func(context.Context, int64, int64) (*T, error)) gameCall {
		return func(ctx context.Context, me, id int64) (gameSnapshot, error) { return convert(fn(ctx, me, id)) }
	}
	return gameHarness{invite: func(ctx context.Context, me, peer, conv int64) (gameSnapshot, error) {
		return convert(invite(ctx, me, peer, conv))
	}, accept: adapt(accept), get: adapt(get), resign: adapt(resign)}
}

func TestMySQLAllSixGamesSerializeAcceptPollingAndResign(t *testing.T) {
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
		t.Fatal("isolated database unavailable")
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_games_g_20261018"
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
	if err := db.AutoMigrate(&legacy.User{}, &ugb.GomokuGame{}, &ugb.LittleGoGame{}, &ugb.MinesGame{}, &ugb.CardsGame{}, &ugb.FightGame{}, &ugb.DrawGuessGame{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{101, 102} {
		if err := db.Exec("INSERT INTO User (id,phone,publicId,nickname,status,role,interestsJson,purposesJson) VALUES (?,?,?,'test','ACTIVE','USER','[]','[]')", id, id, id).Error; err != nil {
			t.Fatal(err)
		}
	}
	g, lg, m, c, f, d := gomoku.New(db), littlego.New(db), mines.New(db), cards.New(db), fight.New(db), drawguess.New(db)
	cases := map[string]gameHarness{
		"gomoku":    gameAdapter(g.Invite, g.Accept, g.Get, g.Resign),
		"littlego":  gameAdapter(lg.Invite, lg.Accept, lg.Get, lg.Resign),
		"mines":     gameAdapter(m.Invite, m.Accept, m.Get, m.Resign),
		"cards":     gameAdapter(c.Invite, c.Accept, c.Get, c.Resign),
		"fight":     gameAdapter(f.Invite, f.Accept, f.Get, f.Resign),
		"drawguess": gameAdapter(d.Invite, d.Accept, func(ctx context.Context, me, id int64) (*drawguess.GameView, error) { return d.Get(ctx, me, id, 0) }, d.Resign),
	}
	ctx := context.Background()
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			invited, err := h.invite(ctx, 101, 102, 0)
			if err != nil {
				t.Fatal(err)
			}
			id, err := strconv.ParseInt(invited.ID, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			var wg sync.WaitGroup
			results := make(chan gameSnapshot, 10)
			failures := make(chan error, 10)
			for i := 0; i < 10; i++ {
				wg.Add(1)
				go func() { defer wg.Done(); v, err := h.accept(ctx, 102, id); results <- v; failures <- err }()
			}
			wg.Wait()
			close(results)
			close(failures)
			for err := range failures {
				if err != nil {
					t.Fatal(err)
				}
			}
			version := ""
			for out := range results {
				if out.Status != "PLAYING" {
					t.Fatalf("status %s", out.Status)
				}
				if version != "" && out.UpdatedAt != version {
					t.Fatal("duplicate accept reset game")
				}
				version = out.UpdatedAt
			}
			for i := 0; i < 10; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if _, err := h.get(ctx, 102, id); err != nil {
						t.Error(err)
					}
				}()
			}
			if _, err := h.resign(ctx, 101, id); err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			out, err := h.get(ctx, 102, id)
			if err != nil || out.Status != "FINISHED" {
				t.Fatalf("poll overwrote resignation: %+v %v", out, err)
			}
		})
	}
	t.Run("fight simultaneous throw and private 404", func(t *testing.T) {
		invited, err := f.Invite(ctx, 101, 102, 0)
		if err != nil {
			t.Fatal(err)
		}
		id, err := strconv.ParseInt(invited.ID, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Accept(ctx, 102, id); err != nil {
			t.Fatal(err)
		}
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.POST("/action", minigame.RevisionMiddleware(), func(c *gin.Context) {
			actor, _ := strconv.ParseInt(c.GetHeader("X-Test-Actor"), 10, 64)
			_, err := f.Throw(c.Request.Context(), actor, id, 42, 0.7)
			if err != nil {
				if domain, ok := err.(*minigame.Error); ok {
					c.Status(domain.Status)
				} else {
					c.Status(500)
				}
				return
			}
			c.Status(200)
		})
		call := func(actor int64, revision string) int {
			r := httptest.NewRequest("POST", "/action", nil)
			r.Header.Set("X-Test-Actor", strconv.FormatInt(actor, 10))
			if revision != "" {
				r.Header.Set("X-Game-Revision", revision)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			return w.Code
		}
		if status := call(999, "2000-01-01T00:00:00Z"); status != 404 {
			t.Fatalf("revision exposed private game: %d", status)
		}
		// Both may throw in the same volley.
		var wg sync.WaitGroup
		statuses := make(chan int, 2)
		for _, actor := range []int64{101, 102} {
			wg.Add(1)
			go func(actor int64) { defer wg.Done(); statuses <- call(actor, "") }(actor)
		}
		wg.Wait()
		close(statuses)
		ok := 0
		for status := range statuses {
			if status != 200 {
				t.Fatalf("simultaneous throw rejected: %d", status)
			}
			ok++
		}
		if ok != 2 {
			t.Fatalf("want 2 ok throws, got %d", ok)
		}
		next, err := f.Get(ctx, 101, id)
		if err != nil {
			t.Fatal(err)
		}
		if next.Status != "PLAYING" && next.Status != "FINISHED" && next.Status != "DRAW" {
			t.Fatalf("unexpected status: %+v", next)
		}
	})

}
