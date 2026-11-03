package matchmaking_test

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	driver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yougeban/ugb-server/internal/guandan"
	"github.com/yougeban/ugb-server/internal/matchmaking"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/migrations"
)

func isolatedDB(t *testing.T) *gorm.DB {
	t.Helper()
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
	const fixture = "ugb_auth_test_guandan_mm_20261103"
	_ = admin.Exec("DROP DATABASE IF EXISTS " + fixture).Error
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = admin.Exec("DROP DATABASE " + fixture).Error
		if s, err := admin.DB(); err == nil {
			_ = s.Close()
		}
	})
	cfg.DBName = fixture
	cfg.MultiStatements = true
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			_ = s.Close()
		}
	})
	if err := db.AutoMigrate(&legacy.User{}); err != nil {
		t.Fatal(err)
	}
	ddl, err := migrations.Embedded.ReadFile("000096_guandan_matchmaking.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(string(ddl)).Error; err != nil {
		t.Fatal(err)
	}
	for id := int64(201); id <= 216; id++ {
		if err := db.Exec("INSERT INTO User (id,phone,publicId,nickname,status,role,interestsJson,purposesJson) VALUES (?,?,?,?,'ACTIVE','USER','[]','[]')",
			id, id, id, "玩家"+strconv.FormatInt(id, 10)).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func gameOf(t *testing.T, st *matchmaking.Status) int64 {
	t.Helper()
	if st == nil || st.Status != "IN_GAME" || st.GameID == nil {
		t.Fatalf("expected IN_GAME, got %+v", st)
	}
	id, _ := strconv.ParseInt(*st.GameID, 10, 64)
	return id
}

func TestMySQLSoloQueueConcurrentPairing(t *testing.T) {
	db := isolatedDB(t)
	svc := matchmaking.New(db)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for uid := int64(201); uid <= 208; uid++ {
		wg.Add(1)
		go func(uid int64) {
			defer wg.Done()
			_, err := svc.Enqueue(ctx, uid, matchmaking.GameGuandan, matchmaking.ModeSolo, 0)
			errs <- err
		}(uid)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	games := map[int64][]int64{}
	for uid := int64(201); uid <= 208; uid++ {
		st, err := svc.Ticket(ctx, uid)
		if err != nil {
			t.Fatal(err)
		}
		gid := gameOf(t, st)
		games[gid] = append(games[gid], uid)
	}
	if len(games) != 2 {
		t.Fatalf("8 solo players should form 2 tables, got %v", games)
	}
	for gid, users := range games {
		if len(users) != 4 {
			t.Fatalf("game %d has %v", gid, users)
		}
	}
	// a matched player cannot enqueue again while the game is active
	if _, err := svc.Enqueue(ctx, 201, matchmaking.GameGuandan, matchmaking.ModeSolo, 0); err == nil {
		t.Fatal("enqueue while in game must fail")
	}
}

func TestMySQLPartyVsPartyKeepsTeammatesOpposite(t *testing.T) {
	db := isolatedDB(t)
	svc := matchmaking.New(db)
	gsvc := guandan.New(db)
	ctx := context.Background()
	makeParty := func(leader, mate int64) int64 {
		p, err := svc.CreateParty(ctx, leader, matchmaking.GameGuandan)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := strconv.ParseInt(p.ID, 10, 64)
		inv, err := svc.InviteParty(ctx, leader, id, mate, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(inv.InviteText, "ugb_guandanparty:"+p.ID) {
			t.Fatalf("invite text %q", inv.InviteText)
		}
		if _, err := svc.Enqueue(ctx, leader, matchmaking.GameGuandan, matchmaking.ModeParty, id); err == nil {
			t.Fatal("party with pending invite must not queue")
		}
		if _, err := svc.ReadyParty(ctx, mate, id, true); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.ReadyParty(ctx, leader, id, true); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Enqueue(ctx, leader, matchmaking.GameGuandan, matchmaking.ModeParty, id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	makeParty(209, 210)
	st, err := svc.Ticket(ctx, 210)
	if err != nil || st.Status != "QUEUED" {
		t.Fatalf("teammate should see QUEUED: %+v %v", st, err)
	}
	makeParty(211, 212)
	gid := gameOf(t, mustTicket(t, svc, 209))
	if gameOf(t, mustTicket(t, svc, 212)) != gid {
		t.Fatal("both parties must share one game")
	}
	view, err := gsvc.Get(ctx, 209, gid)
	if err != nil {
		t.Fatal(err)
	}
	team := map[string]int{}
	for _, s := range view.Seats {
		team[s.UserID] = s.Team
	}
	if team["209"] != team["210"] || team["211"] != team["212"] || team["209"] == team["211"] {
		t.Fatalf("teams broken: %v", team)
	}
	if view.Status != "READY" {
		t.Fatalf("queued match should wait for ready, got %s", view.Status)
	}
	for _, uid := range []int64{209, 210, 211, 212} {
		if view, err = gsvc.Ready(ctx, uid, gid); err != nil {
			t.Fatal(err)
		}
	}
	if view.Status != "PLAYING" || len(view.MyHand) != 27 {
		t.Fatalf("all ready should deal: %s hand=%d", view.Status, len(view.MyHand))
	}
	if _, err := gsvc.Get(ctx, 201, gid); err == nil {
		t.Fatal("outsider must get 404")
	}
}

func mustTicket(t *testing.T, svc *matchmaking.Service, uid int64) *matchmaking.Status {
	t.Helper()
	st, err := svc.Ticket(context.Background(), uid)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestMySQLPrivateRoomStartsAndPlays(t *testing.T) {
	db := isolatedDB(t)
	svc := matchmaking.New(db)
	gsvc := guandan.New(db)
	ctx := context.Background()
	room, err := svc.CreateRoom(ctx, 213, matchmaking.GameGuandan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(room.InviteText, "ugb_guandan:"+room.Code) {
		t.Fatalf("invite text %q", room.InviteText)
	}
	rid, _ := strconv.ParseInt(room.ID, 10, 64)
	for _, uid := range []int64{214, 215, 216} {
		if _, err := svc.JoinRoom(ctx, uid, room.Code); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.JoinRoom(ctx, 201, room.Code); err == nil {
		t.Fatal("fifth player must be rejected")
	}
	if _, err := svc.StartRoom(ctx, 213, rid); err == nil {
		t.Fatal("start without ready must fail")
	}
	var last *matchmaking.RoomView
	for _, uid := range []int64{213, 214, 215, 216} {
		if last, err = svc.ReadyRoom(ctx, uid, rid, true); err != nil {
			t.Fatal(err)
		}
	}
	if last.Status != "STARTED" || last.GameID == nil {
		t.Fatalf("room should auto start: %+v", last)
	}
	gid, _ := strconv.ParseInt(*last.GameID, 10, 64)
	view, err := gsvc.Get(ctx, 213, gid)
	if err != nil {
		t.Fatal(err)
	}
	if view.Status != "PLAYING" {
		t.Fatalf("room game should start PLAYING, got %s", view.Status)
	}
	byUser := map[int]int64{}
	for _, s := range view.Seats {
		id, _ := strconv.ParseInt(s.UserID, 10, 64)
		byUser[s.Seat] = id
	}
	leader := byUser[view.TurnSeat]
	lv, err := gsvc.Get(ctx, leader, gid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gsvc.Pass(ctx, leader, gid); err == nil {
		t.Fatal("leader must not pass")
	}
	card := lv.MyHand[len(lv.MyHand)-1]
	after, err := gsvc.Play(ctx, leader, gid, []string{card.ID})
	if err != nil {
		t.Fatal(err)
	}
	if after.LastPlay == nil || after.LastPlay.Seat != lv.MySeat || len(after.MyHand) != 26 {
		t.Fatalf("play not applied: %+v", after.LastPlay)
	}
	// someone else cannot play a card they do not hold / out of turn
	if _, err := gsvc.Play(ctx, leader, gid, []string{card.ID}); err == nil {
		t.Fatal("replay must fail")
	}
	next := byUser[after.TurnSeat]
	if _, err := gsvc.Pass(ctx, next, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := gsvc.Resign(ctx, next, gid); err != nil {
		t.Fatal(err)
	}
	final, err := gsvc.Get(ctx, leader, gid)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "FINISHED" || final.WinnerTeam == nil || *final.WinnerTeam == final.Seats[after.TurnSeat].Team {
		t.Fatalf("resign should end the match for the other team: %+v", final.WinnerTeam)
	}
	if st := mustTicket(t, svc, leader); st.Status != "IDLE" {
		t.Fatalf("finished game should release players, got %s", st.Status)
	}
}
