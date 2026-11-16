package minigame

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 文件 ugb-server/internal/minigame/invite.go — 邀请卡解析与文案。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/minigame/invite.go
// 搜: 小游戏 行锁 revision WithGameLock 乐观锁 冲突 GAME_BUSY GAME_SUPERSEDED GAME_EXPIRED GET_LOCK 参与者校验 InviteText Parse Parsed PreviewLabel PreviewOfText Type
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Type：Type（见实现）。
type Type string

const (
	Gomoku    Type = "gomoku"
	Cards     Type = "cards"
	Fight     Type = "fight"
	Pool      Type = "pool"
	DrawGuess Type = "drawguess"
	Mines     Type = "mines"
	LittleGo  Type = "littlego"
	// Guandan: 私人房分享，数字为 6 位房号（非对局 ID）。
	Guandan Type = "guandan"
	// GuandanParty: 组队邀请，数字为 partyId。
	GuandanParty Type = "guandanparty"
)

// Parsed 结构体：Parsed（见实现）。
type Parsed struct {
	Type   Type
	GameID int64
}

var markerRe = regexp.MustCompile(`(?m)^ugb_(gomoku|cards|fight|pool|drawguess|mines|littlego|guandan|guandanparty):(\d+)\s*$`)

// InviteText：邀请Text。
func InviteText(t Type, gameID int64) string {
	switch t {
	case Gomoku:
		return fmt.Sprintf("五子棋邀请\nugb_gomoku:%d\n点开即可进入对局", gameID)
	case Cards:
		return fmt.Sprintf("掼蛋邀请\nugb_cards:%d\n点开即可进入对局", gameID)
	case Fight:
		return fmt.Sprintf("标枪对决邀请\nugb_fight:%d\n点开即可进入对局", gameID)
	case Pool:
		return fmt.Sprintf("台球邀请\nugb_pool:%d\n点开即可进入对局", gameID)
	case DrawGuess:
		return fmt.Sprintf("你画我猜邀请\nugb_drawguess:%d\n点开即可进入对局", gameID)
	case Mines:
		return fmt.Sprintf("双人扫雷邀请\nugb_mines:%d\n点开即可进入对局", gameID)
	case LittleGo:
		return fmt.Sprintf("小围棋邀请\nugb_littlego:%d\n点开即可进入对局 · 吃3子胜", gameID)
	case Guandan:
		return fmt.Sprintf("掼蛋房间邀请 · 房号 %06d\nugb_guandan:%06d\n点开入座，四人准备后开局", gameID, gameID)
	case GuandanParty:
		return fmt.Sprintf("掼蛋组队邀请\nugb_guandanparty:%d\n点开加入队伍，一起匹配 2v2", gameID)
	default:
		return fmt.Sprintf("小游戏邀请\nugb_%s:%d\n点开即可进入对局", t, gameID)
	}
}

// PreviewLabel：PreviewLabel（见实现）。
func PreviewLabel(t Type) string {
	switch t {
	case Gomoku:
		return "[五子棋邀请]"
	case Cards:
		return "[掼蛋邀请]"
	case Fight:
		return "[标枪对决邀请]"
	case Pool:
		return "[台球邀请]"
	case DrawGuess:
		return "[你画我猜邀请]"
	case Mines:
		return "[双人扫雷邀请]"
	case LittleGo:
		return "[小围棋邀请]"
	case Guandan:
		return "[掼蛋房间邀请]"
	case GuandanParty:
		return "[掼蛋组队邀请]"
	default:
		return "[小游戏邀请]"
	}
}

// Parse：解析。
func Parse(content string) (Parsed, bool) {
	m := markerRe.FindStringSubmatch(content)
	if len(m) != 3 {
		// also accept marker anywhere on a line
		for _, line := range strings.Split(content, "\n") {
			line = strings.TrimSpace(line)
			for _, t := range []Type{Gomoku, Cards, Fight, Pool, DrawGuess, Mines, LittleGo, GuandanParty, Guandan} {
				prefix := "ugb_" + string(t) + ":"
				if strings.HasPrefix(line, prefix) {
					id, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, prefix)), 10, 64)
					if err == nil && id > 0 {
						return Parsed{Type: t, GameID: id}, true
					}
				}
			}
		}
		return Parsed{}, false
	}
	id, err := strconv.ParseInt(m[2], 10, 64)
	if err != nil || id <= 0 {
		return Parsed{}, false
	}
	return Parsed{Type: Type(m[1]), GameID: id}, true
}

// PreviewOfText：PreviewOfText（见实现）。
func PreviewOfText(text string) (string, bool) {
	if p, ok := Parse(text); ok {
		return PreviewLabel(p.Type), true
	}
	checks := []struct {
		needle string
		label  string
	}{
		{"五子棋邀请", "[五子棋邀请]"},
		{"掼蛋房间邀请", "[掼蛋房间邀请]"},
		{"掼蛋组队邀请", "[掼蛋组队邀请]"},
		{"掼蛋邀请", "[掼蛋邀请]"},
		{"打牌邀请", "[掼蛋邀请]"}, // 历史文案兼容
		{"标枪对决邀请", "[标枪对决邀请]"},
		{"双人格斗邀请", "[标枪对决邀请]"}, // 历史文案兼容
		{"台球邀请", "[台球邀请]"},
		{"你画我猜邀请", "[你画我猜邀请]"},
		{"双人扫雷邀请", "[双人扫雷邀请]"},
		{"小围棋邀请", "[小围棋邀请]"},
	}
	for _, c := range checks {
		if strings.Contains(text, c.needle) || text == c.label {
			return c.label, true
		}
	}
	return "", false
}
