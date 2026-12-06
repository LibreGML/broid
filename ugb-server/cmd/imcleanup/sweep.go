package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/im"
)

// 文件 ugb-server/cmd/imcleanup/sweep.go — 本文件职责：sweep（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/imcleanup/sweep.go
// 搜: sweep
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// sweepUnknownPatterns：sweepUnknownPatterns（见实现）。
func sweepUnknownPatterns(svc *im.Service, keepBusinessIDs []int64, purgeIDs []int64, phones []string) (checked, imported, deleted int, err error) {
	keep := map[string]struct{}{}
	keep["administrator"] = struct{}{}
	keep["admin"] = struct{}{}
	for _, id := range keepBusinessIDs {
		keep[svc.WireUserID(id)] = struct{}{}
	}
	candidates := make([]string, 0, 4096)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		candidates = append(candidates, s)
	}
	// Explicit purge wires across generations.
	gens := []string{"legacy", "local1", "local", "prod", "ugb", "test", "java", "nest", "mini", "mp"}
	for _, id := range purgeIDs {
		n := strconv.FormatInt(id, 10)
		for _, g := range gens {
			add(g + "_u_" + n)
		}
		add(n)
		add("u_" + n)
	}
	for _, id := range keepBusinessIDs {
		// ensure keepers are not deleted even if listed elsewhere
		_ = id
	}
	for _, ph := range phones {
		add(ph)
	}
	// Broad numeric sweep beyond DB max (historical deleted users).
	for id := int64(1); id <= 200; id++ {
		n := strconv.FormatInt(id, 10)
		for _, g := range gens {
			add(g + "_u_" + n)
		}
		add(n)
		add("u_" + n)
	}

	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		uniq = append(uniq, c)
	}

	for i := 0; i < len(uniq); i += 100 {
		end := i + 100
		if end > len(uniq) {
			end = len(uniq)
		}
		chunk := uniq[i:end]
		items := make([]map[string]string, 0, len(chunk))
		for _, id := range chunk {
			items = append(items, map[string]string{"UserID": id})
		}
		out, e := svc.AdminREST(20*time.Second, "im_open_login_svc/account_check", map[string]any{
			"CheckItem": items,
		})
		checked += len(chunk)
		if e != nil {
			raw, _ := json.Marshal(out)
			fmt.Fprintf(os.Stderr, "sweep check err=%v body=%s\n", e, string(raw))
			continue
		}
		toDelete := make([]map[string]string, 0)
		// 远端返回结构异常时不能 panic 中断整轮清理；只在拿到列表时继续。
		rawItems, ok := out["ResultItem"].([]any)
		if !ok {
			raw, _ := json.Marshal(out)
			fmt.Fprintf(os.Stderr, "sweep unexpected ResultItem body=%s\n", string(raw))
			continue
		}
		for _, rawItem := range rawItems {
			item, ok := rawItem.(map[string]any)
			if !ok {
				continue
			}
			uid, _ := item["UserID"].(string)
			status, _ := item["AccountStatus"].(string)
			st := strings.ToUpper(status)
			if st != "IMPORTED" && st != "ONLINE" && st != "EXISTED" {
				continue
			}
			imported++
			if _, ok := keep[uid]; ok {
				fmt.Printf("SWEEP_KEEP %s status=%s\n", uid, status)
				continue
			}
			// 归属保护：只删本轮登记过的候选账号，远端返回的其它 UserID 一律跳过，
			// 避免配额检查把别的项目/租户的账号带进删除列表。
			if _, ok := seen[uid]; !ok {
				fmt.Printf("SWEEP_SKIP %s status=%s reason=not_registered\n", uid, status)
				continue
			}
			fmt.Printf("SWEEP_DELETE %s status=%s\n", uid, status)
			toDelete = append(toDelete, map[string]string{"UserID": uid})
		}
		if len(toDelete) == 0 {
			continue
		}
		if _, e := svc.AdminREST(20*time.Second, "im_open_login_svc/account_delete", map[string]any{
			"DeleteItem": toDelete,
		}); e != nil {
			fmt.Fprintf(os.Stderr, "sweep delete err=%v\n", e)
			continue
		}
		deleted += len(toDelete)
		time.Sleep(30 * time.Millisecond)
	}

	// App info / probe
	probe := "ugb_cleanup_probe_" + strconv.FormatInt(time.Now().Unix(), 10)
	_, err = svc.AdminREST(15*time.Second, "im_open_login_svc/account_import", map[string]any{
		"UserID": probe,
		"Nick":   "probe",
	})
	if err != nil {
		fmt.Printf("quota_probe_AFTER_SWEEP_FAILED userId=%s err=%v\n", probe, err)
	} else {
		fmt.Printf("quota_probe_AFTER_SWEEP_OK userId=%s\n", probe)
		_, _ = svc.AdminREST(15*time.Second, "im_open_login_svc/account_delete", map[string]any{
			"DeleteItem": []map[string]string{{"UserID": probe}},
		})
	}

	// Try get app info for account counters if available.
	if info, e := svc.AdminREST(15*time.Second, "openconfigsvr/getappinfo", map[string]any{
		"RequestField": []string{"AppName", "Company", "ActiveUserNum", "RegistUserNumAll", "RegistUserNumOneDay"},
	}); e == nil {
		b, _ := json.Marshal(info)
		fmt.Printf("appinfo=%s\n", string(b))
	} else {
		fmt.Printf("appinfo_err=%v\n", e)
	}
	return checked, imported, deleted, nil
}
