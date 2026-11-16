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

// 文件 ugb-server/cmd/imcleanup/diagnose.go — 本文件职责：diagnose（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/imcleanup/diagnose.go
// 搜: diagnose
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// diagnoseAccounts：diagnoseAccounts（见实现）。
func diagnoseAccounts(svc *im.Service, activeIDs []int64) {
	wires := make([]string, 0, len(activeIDs)+5)
	for _, id := range activeIDs {
		wires = append(wires, svc.WireUserID(id))
	}
	wires = append(wires, "administrator", "admin", "1", "u_1", "legacy_u_3", "legacy_u_11", "legacy_u_48")
	// unique
	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(wires))
	for _, w := range wires {
		if _, ok := seen[w]; ok {
			continue
		}
		seen[w] = struct{}{}
		uniq = append(uniq, w)
	}
	items := make([]map[string]string, 0, len(uniq))
	for _, id := range uniq {
		items = append(items, map[string]string{"UserID": id})
	}
	out, err := svc.AdminREST(20*time.Second, "im_open_login_svc/account_check", map[string]any{
		"CheckItem": items,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "diagnose account_check error: %v\n", err)
		raw, _ := json.Marshal(out)
		fmt.Fprintf(os.Stderr, "body=%s\n", string(raw))
		return
	}
	imported := 0
	resultItems, _ := out["ResultItem"].([]any)
	for _, raw := range resultItems {
		item, _ := raw.(map[string]any)
		uid, _ := item["UserID"].(string)
		status, _ := item["AccountStatus"].(string)
		if strings.EqualFold(status, "Imported") || strings.EqualFold(status, "Online") || strings.EqualFold(status, "Existed") {
			imported++
			fmt.Printf("IMPORTED %s status=%s\n", uid, status)
		}
	}
	fmt.Printf("diagnose_checked=%d diagnose_imported=%d\n", len(uniq), imported)

	// Alternate patterns: bare ids + u_<id>
	alt := make([]string, 0, 200)
	for i := 1; i <= 100; i++ {
		alt = append(alt, strconv.Itoa(i), "u_"+strconv.Itoa(i))
	}
	altImported := 0
	for i := 0; i < len(alt); i += 100 {
		end := i + 100
		if end > len(alt) {
			end = len(alt)
		}
		chunk := alt[i:end]
		checkItems := make([]map[string]string, 0, len(chunk))
		for _, id := range chunk {
			checkItems = append(checkItems, map[string]string{"UserID": id})
		}
		out2, err := svc.AdminREST(20*time.Second, "im_open_login_svc/account_check", map[string]any{
			"CheckItem": checkItems,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "alt check error: %v\n", err)
			continue
		}
		for _, raw := range out2["ResultItem"].([]any) {
			item, _ := raw.(map[string]any)
			status, _ := item["AccountStatus"].(string)
			uid, _ := item["UserID"].(string)
			if strings.EqualFold(status, "Imported") || strings.EqualFold(status, "Online") || strings.EqualFold(status, "Existed") {
				altImported++
				fmt.Printf("ALT_IMPORTED %s status=%s\n", uid, status)
			}
		}
	}
	fmt.Printf("alt_imported=%d\n", altImported)

	probe := "ugb_cleanup_probe_" + strconv.FormatInt(time.Now().Unix(), 10)
	_, err = svc.AdminREST(15*time.Second, "im_open_login_svc/account_import", map[string]any{
		"UserID": probe,
		"Nick":   "probe",
	})
	if err != nil {
		fmt.Printf("quota_probe_import_FAILED userId=%s err=%v\n", probe, err)
		return
	}
	fmt.Printf("quota_probe_import_OK userId=%s\n", probe)
	_, _ = svc.AdminREST(15*time.Second, "im_open_login_svc/account_delete", map[string]any{
		"DeleteItem": []map[string]string{{"UserID": probe}},
	})
	fmt.Printf("quota_probe_deleted userId=%s\n", probe)
}
