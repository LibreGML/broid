// Package zodiac — 生日转星座。
//
// 【Java对照】工具方法。
// 【路由】—
// 【入口】zodiac.go
// 【表】—
// 【排查】筛选条件可用 SQLExpr。
package zodiac

import (
	"strings"
	"time"
)

// 文件 ugb-server/internal/zodiac/zodiac.go — 本文件职责：zodiac（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/zodiac/zodiac.go
// 搜: 星座 FromMonthDay FromTime Names Normalize SQLExpr Valid
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Canonical Chinese names (with 座 suffix).
var names = []string{
	"白羊座", "金牛座", "双子座", "巨蟹座",
	"狮子座", "处女座", "天秤座", "天蝎座",
	"射手座", "摩羯座", "水瓶座", "双鱼座",
}

// FromMonthDay：FromMonthDay（见实现）。
func FromMonthDay(month, day int) string {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return ""
	}
	md := month*100 + day
	switch {
	case md >= 321 && md <= 419:
		return "白羊座"
	case md >= 420 && md <= 520:
		return "金牛座"
	case md >= 521 && md <= 621:
		return "双子座"
	case md >= 622 && md <= 722:
		return "巨蟹座"
	case md >= 723 && md <= 822:
		return "狮子座"
	case md >= 823 && md <= 922:
		return "处女座"
	case md >= 923 && md <= 1023:
		return "天秤座"
	case md >= 1024 && md <= 1122:
		return "天蝎座"
	case md >= 1123 && md <= 1221:
		return "射手座"
	case md >= 1222 || md <= 119:
		return "摩羯座"
	case md >= 120 && md <= 218:
		return "水瓶座"
	case md >= 219 && md <= 320:
		return "双鱼座"
	default:
		return ""
	}
}

// FromTime：FromTime（见实现）。
func FromTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return FromMonthDay(int(t.Month()), t.Day())
}

// Normalize accepts "白羊" / "白羊座" / whitespace and returns canonical "白羊座", or "".
// Normalize：Normalize（见实现）。
func Normalize(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.HasSuffix(s, "座") {
		s += "座"
	}
	for _, n := range names {
		if s == n {
			return n
		}
	}
	return ""
}

// Valid reports whether raw is a known zodiac (with or without 座).
// Valid：Valid（见实现）。
func Valid(raw string) bool { return Normalize(raw) != "" }

// SQLExpr：SQLExpr（见实现）。
func SQLExpr(column string) string {
	col := strings.TrimSpace(column)
	if col == "" {
		col = "birthday"
	}
	md := "(MONTH(" + col + ")*100+DAY(" + col + "))"
	return "CASE " +
		"WHEN " + md + " BETWEEN 321 AND 419 THEN '白羊座' " +
		"WHEN " + md + " BETWEEN 420 AND 520 THEN '金牛座' " +
		"WHEN " + md + " BETWEEN 521 AND 621 THEN '双子座' " +
		"WHEN " + md + " BETWEEN 622 AND 722 THEN '巨蟹座' " +
		"WHEN " + md + " BETWEEN 723 AND 822 THEN '狮子座' " +
		"WHEN " + md + " BETWEEN 823 AND 922 THEN '处女座' " +
		"WHEN " + md + " BETWEEN 923 AND 1023 THEN '天秤座' " +
		"WHEN " + md + " BETWEEN 1024 AND 1122 THEN '天蝎座' " +
		"WHEN " + md + " BETWEEN 1123 AND 1221 THEN '射手座' " +
		"WHEN " + md + " >= 1222 OR " + md + " <= 119 THEN '摩羯座' " +
		"WHEN " + md + " BETWEEN 120 AND 218 THEN '水瓶座' " +
		"WHEN " + md + " BETWEEN 219 AND 320 THEN '双鱼座' " +
		"ELSE NULL END"
}

// Names：Names（见实现）。
func Names() []string {
	out := make([]string, len(names))
	copy(out, names)
	return out
}
