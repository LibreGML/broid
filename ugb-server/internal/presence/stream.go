package presence

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"golang.org/x/time/rate"
)

const (
	maxWatchIDs  = 64
	pingInterval = 8 * time.Second
	readWindow   = 20 * time.Second
	ioTimeout    = 3 * time.Second
)

var upgrader = websocket.Upgrader{
	HandshakeTimeout: ioTimeout,
	// The native app authenticates with a Bearer header. Browser origins are not used.
	CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "" },
}

type watchRequest struct {
	Revision int      `json:"revision"`
	IDs      []string `json:"ids"`
}

type update struct {
	Revision int             `json:"revision"`
	Snapshot bool            `json:"snapshot"`
	Items    map[string]bool `json:"items"`
}

func (r watchRequest) users(me int64) []int64 {
	ids := []int64{me}
	seen := map[int64]bool{me: true}
	for _, raw := range r.IDs {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	return ids
}

func (h handler) stream(c *gin.Context) {
	me := auth.CurrentUser(c).ID
	if me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_MISSING", "请先登录")
		return
	}
	w := h.tracker.broker.join()
	if w == nil {
		response.Error(c, http.StatusServiceUnavailable, "PRESENCE_UNAVAILABLE", "在线状态暂不可用")
		return
	}
	defer h.tracker.broker.leave(w)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, c.Writer.Header())
	if err != nil {
		return
	}
	ctx := c.Request.Context()
	id := rand.Text()
	leaseErr := h.renew(ctx, me, id)
	defer func() {
		_ = conn.Close()
		if leaseErr != nil {
			return
		}
		cleanup, cancel := context.WithTimeout(context.Background(), ioTimeout)
		defer cancel()
		if _, err := h.tracker.changeLease(cleanup, me, id, "leave", 0); err != nil {
			slog.Warn("presence lease cleanup failed", "error", err)
		}
	}()
	if leaseErr != nil {
		return
	}

	// Closing the connection unblocks the reader on every exit path.
	requests := make(chan watchRequest, 1)
	pongs := make(chan struct{}, 1)
	readDone := make(chan struct{})
	go readStream(conn, requests, pongs, readDone)
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	authCheck := time.NewTicker(30 * time.Second)
	defer authCheck.Stop()
	if h.authenticate == nil {
		authCheck.Stop()
	}
	var token string
	if fields := strings.Fields(c.GetHeader("Authorization")); len(fields) == 2 {
		token = fields[1]
	}

	privacy := time.NewTimer(time.Hour)
	defer privacy.Stop()
	privacy.Stop()
	state := streamView{hidden: make(map[int64]time.Time), visible: make(map[int64]bool)}
	lastRenew := time.Now()
	nextActivity := lastRenew
	for {
		select {
		case <-ctx.Done():
			return
		case <-readDone:
			return
		case <-w.lost:
			return
		case <-ping.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(ioTimeout)); err != nil {
				return
			}
		case <-pongs:
			now := time.Now()
			if now.Sub(lastRenew) < pingInterval/2 {
				continue
			}
			lastRenew = now
			if err := h.renew(ctx, me, id); err != nil {
				return
			}
			if !now.Before(nextActivity) {
				nextActivity = now.Add(dbBumpMin)
				requestCtx, cancel := context.WithTimeout(ctx, ioTimeout)
				if err := h.tracker.recordActivity(requestCtx, me); err != nil {
					slog.Warn("presence activity update failed", "error", err)
				}
				cancel()
			}
		case <-authCheck.C:
			requestCtx, cancel := context.WithTimeout(ctx, ioTimeout)
			identity, err := h.authenticate(requestCtx, token)
			cancel()
			if err != nil || identity.ID != me {
				return
			}
		case req := <-requests:
			if req.Revision <= state.revision {
				return
			}
			ids := req.users(me)
			if !h.tracker.broker.watch(w, ids) {
				return
			}
			state.revision = req.Revision
			clear(state.hidden)
			clear(state.visible)
			if err := h.sendUpdate(ctx, conn, me, ids, &state, true); err != nil {
				return
			}
			state.schedulePrivacy(privacy)
		case <-w.wake:
			if err := h.sendUpdate(ctx, conn, me, h.tracker.broker.takeChanges(w), &state, false); err != nil {
				return
			}
			state.schedulePrivacy(privacy)
		case now := <-privacy.C:
			if err := h.sendUpdate(ctx, conn, me, state.expiredPrivacy(now), &state, false); err != nil {
				return
			}
			state.schedulePrivacy(privacy)
		}
	}
}

func (h handler) renew(ctx context.Context, me int64, id string) error {
	ctx, cancel := context.WithTimeout(ctx, ioTimeout)
	defer cancel()
	return h.tracker.renewSocket(ctx, me, id)
}

func readStream(conn *websocket.Conn, requests chan<- watchRequest, pongs chan<- struct{}, done chan<- struct{}) {
	defer close(done)
	conn.SetReadLimit(4096)
	_ = conn.SetReadDeadline(time.Now().Add(readWindow))
	conn.SetPongHandler(func(string) error {
		select {
		case pongs <- struct{}{}:
		default:
		}
		return conn.SetReadDeadline(time.Now().Add(readWindow))
	})
	limit := rate.NewLimiter(8, 4)
	for {
		var request watchRequest
		if err := conn.ReadJSON(&request); err != nil || !limit.Allow() || request.Revision <= 0 || len(request.IDs) > maxWatchIDs {
			return
		}
		select {
		case requests <- request:
		default:
			return
		}
	}
}

type streamView struct {
	revision int
	hidden   map[int64]time.Time
	visible  map[int64]bool
}

func (h handler) sendUpdate(ctx context.Context, conn *websocket.Conn, me int64, ids []int64, state *streamView, snapshot bool) error {
	if len(ids) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, ioTimeout)
	defer cancel()
	raw, err := h.tracker.onlineMany(ctx, ids)
	if err != nil {
		return err
	}
	peers := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id != me && raw[id] {
			peers = append(peers, id)
		}
	}
	hidden, err := h.onlinePrivacy(ctx, peers)
	if err != nil {
		// Break the stream and let the client clear its view if privacy cannot be applied.
		return err
	}
	items := make(map[string]bool, len(ids))
	for _, id := range ids {
		until, isHidden := hidden[id]
		if isHidden && !until.IsZero() {
			state.hidden[id] = until
		} else {
			delete(state.hidden, id)
		}
		online := raw[id] && !isHidden
		if snapshot || online != state.visible[id] {
			items[strconv.FormatInt(id, 10)] = online
			state.visible[id] = online
		}
	}
	if !snapshot && len(items) == 0 {
		return nil
	}
	_ = conn.SetWriteDeadline(time.Now().Add(ioTimeout))
	return conn.WriteJSON(update{Revision: state.revision, Snapshot: snapshot, Items: items})
}

func (s *streamView) schedulePrivacy(timer *time.Timer) {
	timer.Stop()
	var next time.Time
	for _, until := range s.hidden {
		if next.IsZero() || until.Before(next) {
			next = until
		}
	}
	if !next.IsZero() {
		timer.Reset(time.Until(next))
	}
}

func (s *streamView) expiredPrivacy(now time.Time) []int64 {
	var ids []int64
	for id, until := range s.hidden {
		if !until.After(now) {
			ids = append(ids, id)
		}
	}
	return ids
}
