package guandan

import (
	"time"

	"github.com/yougeban/ugb-server/internal/guandan/engine"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)
// SeatView is what every player may see about a seat. Hands of others are
// exposed only as counts (spec §2.1 防篡改 / 手牌私密).
// SeatView 座位视图（手牌仅本人可见）。
type SeatView struct {
	Seat       int    `json:"seat"`
	SeatName   string `json:"seatName"`
	Team       int    `json:"team"`
	UserID     string `json:"userId"`
	Nickname   string `json:"nickname"`
	AvatarURL  string `json:"avatarUrl"`
	HandCount  int    `json:"handCount"`
	Ready      bool   `json:"ready"`
	FinishRank int    `json:"finishRank"` // 1=头游 … 0 = still playing
	IsMe       bool   `json:"isMe"`
	Hosted     bool   `json:"hosted"` // 托管中：头像显示 bot 角标
	Bot        bool   `json:"bot"`    // 练习机器人席位
}
// View is the per-seat snapshot returned by every guandan endpoint.
// View 对局整体视图（分座位脱敏后下发）。
type View struct {
	ID           string             `json:"id"`
	Status       string             `json:"status"`
	Round        int                `json:"round"`
	Level        int                `json:"level"`
	LevelLabel   string             `json:"levelLabel"`
	TeamLevels   [2]int             `json:"teamLevels"`
	MySeat       int                `json:"mySeat"`
	MyTeam       int                `json:"myTeam"`
	TurnSeat     int                `json:"turnSeat"`
	MyTurn       bool               `json:"myTurn"`
	CanPass      bool               `json:"canPass"`
	MyHosted     bool               `json:"myHosted"`
	MyTimeouts   int                `json:"myTimeouts"` // 连续超时次数（达到 2 自动托管）
	DeadlineAt   *string            `json:"deadlineAt"`
	Seats        []SeatView         `json:"seats"`
	MyHand       []engine.Card      `json:"myHand"`
	LastPlay     *engine.Play       `json:"lastPlay"`
	Trick        []*engine.Play     `json:"trick"`
	Tributes     []engine.Tribute   `json:"tributes"`
	LastHand     *engine.HandResult `json:"lastHand"`
	WinnerTeam   *int               `json:"winnerTeam"`
	ResignedSeat *int               `json:"resignedSeat"`
	UpdatedAt    string             `json:"updatedAt"`
}
// buildView 组装对局视图（按观察者座位裁剪手牌）。
func buildView(game *ugb.GuandanGame, players []ugb.GuandanPlayer, st *engine.State, mySeat int, profiles map[int64]seatProfile) *View {
	v := &View{
		ID:         formatID(game.ID),
		Status:     st.Phase,
		Round:      st.Round,
		Level:      st.Level,
		LevelLabel: engine.RankLabel(st.Level),
		TeamLevels: st.TeamLevels,
		MySeat:     mySeat,
		MyTeam:     engine.TeamOf(mySeat),
		TurnSeat:   st.Turn,
		MyHand:     append([]engine.Card{}, st.Hands[mySeat]...),
		LastPlay:   st.LastPlay,
		Trick:      st.Trick[:],
		Tributes:   st.Tributes,
		LastHand:   st.LastHand,
		UpdatedAt:  game.UpdatedAt.UTC().Format(time.RFC3339Nano),
		MyHosted:   st.Hosted[mySeat],
		MyTimeouts: st.Timeouts[mySeat],
	}
	if v.Tributes == nil {
		v.Tributes = []engine.Tribute{}
	}
	if st.Phase == engine.PhasePlaying {
		v.MyTurn = st.Turn == mySeat
		v.CanPass = v.MyTurn && st.LastPlay != nil
	} else {
		v.TurnSeat = -1
	}
	if st.DeadlineMs > 0 {
		at := time.UnixMilli(st.DeadlineMs).UTC().Format(time.RFC3339Nano)
		v.DeadlineAt = &at
	}
	if st.Phase == engine.PhaseFinished {
		w := st.WinnerTeam
		v.WinnerTeam = &w
		if st.Resigned >= 0 {
			r := st.Resigned
			v.ResignedSeat = &r
		}
	}
	rank := map[int]int{}
	for i, s := range st.FinishOrder {
		rank[s] = i + 1
	}
	for _, p := range players {
		prof := profiles[p.UserID]
		nick := prof.Nickname
		if nick == "" && isPracticeBot(p.UserID) {
			nick = practiceBotNickname(p.Seat)
		}
		v.Seats = append(v.Seats, SeatView{
			Seat:       p.Seat,
			SeatName:   engine.SeatName(p.Seat),
			Team:       p.Team,
			UserID:     formatID(p.UserID),
			Nickname:   nick,
			AvatarURL:  prof.AvatarURL,
			HandCount:  len(st.Hands[p.Seat]),
			Ready:      st.Ready[p.Seat],
			FinishRank: rank[p.Seat],
			IsMe:       p.Seat == mySeat,
			Hosted:     st.Hosted[p.Seat],
			Bot:        isPracticeBot(p.UserID),
		})
	}
	return v
}
