package im

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// AdminREST calls Tencent IM REST with the admin UserSig.
func (s *Service) AdminREST(ctxDeadline time.Duration, command string, body any) (map[string]any, error) {
	if s.cfg.SDKAppID <= 0 || strings.TrimSpace(s.cfg.SecretKey) == "" {
		return nil, fmt.Errorf("tencent im not configured")
	}
	admin := strings.TrimSpace(s.cfg.AdminUser)
	if admin == "" {
		admin = "administrator"
	}
	sig, err := createTencentUserSig(s.cfg.SDKAppID, s.cfg.SecretKey, admin, int64(s.cfg.UserSigTTL.Seconds()), s.now().Unix())
	if err != nil {
		return nil, err
	}
	random := rand.Int31()
	if random < 0 {
		random = -random
	}
	urlStr := fmt.Sprintf(
		"https://console.tim.qq.com/v4/%s?sdkappid=%d&identifier=%s&usersig=%s&random=%d&contenttype=json",
		command, s.cfg.SDKAppID, url.QueryEscape(admin), url.QueryEscape(sig), random,
	)
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: ctxDeadline}
	if client.Timeout <= 0 {
		client.Timeout = 12 * time.Second
	}
	resp, err := client.Post(urlStr, "application/json", bytes.NewReader(payload))
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			return nil, fmt.Errorf("im rest transport: %w", urlError.Err)
		}
		return nil, errors.New("im rest transport failed")
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if readErr != nil || len(raw) > 1<<20 {
		return nil, errors.New("im rest response unavailable")
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, errors.New("im rest response invalid")
	}
	codeVal := out["ErrorCode"]
	var code float64
	switch t := codeVal.(type) {
	case float64:
		code = t
	case json.Number:
		code, _ = t.Float64()
	case string:
		code, _ = strconv.ParseFloat(t, 64)
	}
	if code != 0 {
		slog.Warn("im rest error", "command", command, "code", code)
		return out, fmt.Errorf("im rest %s: code=%v", command, code)
	}
	return out, nil
}

// EnsurePublicGroup creates a Public group if missing and returns the group id.
// When the group already exists, it still tries to add the provided members.
func (s *Service) EnsurePublicGroup(groupID, name string, memberWireIDs []string) (string, error) {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		groupID = "ugb_" + strconv.FormatInt(s.now().UnixNano(), 36)
	}
	type member struct {
		MemberAccount string `json:"Member_Account"`
	}
	members := make([]member, 0, len(memberWireIDs))
	for _, id := range memberWireIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		members = append(members, member{MemberAccount: id})
	}
	body := map[string]any{
		"Type":            "Public",
		"GroupId":         groupID,
		"Name":            name,
		"ApplyJoinOption": "FreeAccess",
	}
	if len(members) > 0 {
		body["MemberList"] = members
	}
	_, err := s.AdminREST(12*time.Second, "group_open_http_svc/create_group", body)
	if err != nil {
		// 10021 group id already used — treat as success, then sync members.
		if strings.Contains(err.Error(), "10021") || strings.Contains(err.Error(), "group id already used") {
			if len(memberWireIDs) > 0 {
				_ = s.AddGroupMembers(groupID, memberWireIDs)
			}
			return groupID, nil
		}
		return "", err
	}
	return groupID, nil
}

// DestroyPublicGroup tears down a TIM group (destroy_group). Idempotent on missing groups.
func (s *Service) DestroyPublicGroup(groupID string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("empty group id")
	}
	_, err := s.AdminREST(12*time.Second, "group_open_http_svc/destroy_group", map[string]any{
		"GroupId": groupID,
	})
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "10010") || strings.Contains(msg, "10015") ||
			strings.Contains(msg, "not found") || strings.Contains(msg, "group not exist") {
			return nil
		}
		return err
	}
	return nil
}

// RemoveGroupMembers kicks TIM accounts out of a group.
func (s *Service) RemoveGroupMembers(groupID string, memberWireIDs []string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("empty group id")
	}
	accounts := make([]string, 0, len(memberWireIDs))
	for _, id := range memberWireIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		accounts = append(accounts, id)
	}
	if len(accounts) == 0 {
		return nil
	}
	body := map[string]any{
		"GroupId":             groupID,
		"Silence":             1,
		"MemberToDel_Account": accounts,
	}
	_, err := s.AdminREST(12*time.Second, "group_open_http_svc/delete_group_member", body)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "10004") || strings.Contains(msg, "not found") ||
			strings.Contains(msg, "10010") {
			return nil
		}
		return err
	}
	return nil
}

// ModifyGroupBaseInfo updates TIM group name / face URL.
func (s *Service) ModifyGroupBaseInfo(groupID, name, faceURL string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("empty group id")
	}
	body := map[string]any{"GroupId": groupID}
	if n := strings.TrimSpace(name); n != "" {
		body["Name"] = n
	}
	if f := strings.TrimSpace(faceURL); f != "" {
		body["FaceUrl"] = f
	}
	if len(body) == 1 {
		return nil
	}
	_, err := s.AdminREST(12*time.Second, "group_open_http_svc/modify_group_base_info", body)
	return err
}

// AddGroupMembers adds TIM accounts into an existing group (idempotent per member).
func (s *Service) AddGroupMembers(groupID string, memberWireIDs []string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("empty group id")
	}
	type member struct {
		MemberAccount string `json:"Member_Account"`
	}
	list := make([]member, 0, len(memberWireIDs))
	for _, id := range memberWireIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		list = append(list, member{MemberAccount: id})
	}
	if len(list) == 0 {
		return nil
	}
	body := map[string]any{
		"GroupId":    groupID,
		"Silence":    1,
		"MemberList": list,
	}
	_, err := s.AdminREST(12*time.Second, "group_open_http_svc/add_group_member", body)
	if err != nil {
		msg := err.Error()
		// Already in group / partial success — ignore for idempotency.
		if strings.Contains(msg, "10013") || strings.Contains(msg, "already") ||
			strings.Contains(msg, "10019") {
			return nil
		}
		return err
	}
	return nil
}

// ImportAccount ensures a TIM account exists (idempotent).
func (s *Service) ImportAccount(wireUserID, nick string) error {
	wireUserID = strings.TrimSpace(wireUserID)
	if wireUserID == "" {
		return fmt.Errorf("empty wire user id")
	}
	if ok, _ := s.AccountExists(wireUserID); ok {
		return nil
	}
	body := map[string]any{
		"UserID": wireUserID,
		"Nick":   nick,
	}
	_, err := s.AdminREST(8*time.Second, "im_open_login_svc/account_import", body)
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "70406") || strings.Contains(msg, "already") {
		return nil
	}
	// Quota exceeded: try to free one unused slot then retry once.
	if strings.Contains(msg, "70398") {
		if freed := s.freeOneAccountSlot(); freed {
			_, err2 := s.AdminREST(8*time.Second, "im_open_login_svc/account_import", body)
			if err2 == nil {
				return nil
			}
			return err2
		}
	}
	return err
}

// SendC2CTextAdmin pushes a C2C TIM text with a signed business envelope so
// BeforeSend/AfterSend callbacks accept it and the peer's SDK listener fires.
// Use this for server-originated chat cards (e.g. intimate-relation invites)
// that already have a MessageRecord row.
func (s *Service) SendC2CTextAdmin(fromBusinessID, toBusinessID int64, text, cloudCustomData string) error {
	from := s.WireUserID(fromBusinessID)
	to := s.WireUserID(toBusinessID)
	if err := s.ImportAccount(from, ""); err != nil {
		slog.Warn("im import sender for admin c2c", "error", err, "user", fromBusinessID)
	}
	if err := s.ImportAccount(to, ""); err != nil {
		return fmt.Errorf("import peer: %w", err)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		text = "你收到一条新消息"
	}
	body := map[string]any{
		"SyncOtherMachine": 1,
		"From_Account":     from,
		"To_Account":       to,
		"MsgRandom":        rand.Int31(),
		"MsgBody": []map[string]any{
			{
				"MsgType": "TIMTextElem",
				"MsgContent": map[string]any{
					"Text": text,
				},
			},
		},
		"OfflinePushInfo": map[string]any{
			"PushFlag": 0,
			"Title":    "游个伴",
			"Desc":     text,
		},
	}
	if strings.TrimSpace(cloudCustomData) != "" {
		body["CloudCustomData"] = cloudCustomData
	} else {
		// Ping-only notify: skip callbacks so we do not require an envelope
		// and do not create a second MessageRecord.
		body["ForbidCallbackControl"] = []string{
			"ForbidBeforeSendMsgCallback",
			"ForbidAfterSendMsgCallback",
		}
	}
	_, err := s.AdminREST(12*time.Second, "openim/sendmsg", body)
	return err
}

// SendCustomC2C pushes a TIMCustomElem C2C message (e.g. gift cards).
// Callbacks are skipped: gift cards are rendered from CustomElem on the client
// and do not require a chat MessageRecord envelope.
func (s *Service) SendCustomC2C(fromBusinessID, toBusinessID int64, data []byte, desc string) error {
	from := s.WireUserID(fromBusinessID)
	to := s.WireUserID(toBusinessID)
	if err := s.ImportAccount(from, ""); err != nil {
		slog.Warn("im import sender for custom c2c", "error", err, "user", fromBusinessID)
	}
	if err := s.ImportAccount(to, ""); err != nil {
		return fmt.Errorf("import peer: %w", err)
	}
	desc = strings.TrimSpace(desc)
	if desc == "" {
		desc = "你收到一份礼物"
	}
	body := map[string]any{
		"SyncOtherMachine": 1,
		"From_Account":     from,
		"To_Account":       to,
		"MsgRandom":        rand.Int31(),
		"MsgBody": []map[string]any{
			{
				"MsgType": "TIMCustomElem",
				"MsgContent": map[string]any{
					"Data": string(data),
					"Desc": desc,
					"Ext":  "",
				},
			},
		},
		"OfflinePushInfo": map[string]any{
			"PushFlag": 0,
			"Title":    "游个伴",
			"Desc":     desc,
		},
		"ForbidCallbackControl": []string{
			"ForbidBeforeSendMsgCallback",
			"ForbidAfterSendMsgCallback",
		},
	}
	_, err := s.AdminREST(12*time.Second, "openim/sendmsg", body)
	return err
}

// WithdrawC2C recalls a C2C message for both sides via TIM admin API.
func (s *Service) WithdrawC2C(fromAccount, toAccount, msgKey string) error {
	fromAccount = strings.TrimSpace(fromAccount)
	toAccount = strings.TrimSpace(toAccount)
	msgKey = strings.TrimSpace(msgKey)
	if fromAccount == "" || toAccount == "" || msgKey == "" {
		return fmt.Errorf("withdraw missing from/to/msgKey")
	}
	_, err := s.AdminREST(10*time.Second, "openim/admin_msgwithdraw", map[string]any{
		"From_Account": fromAccount,
		"To_Account":   toAccount,
		"MsgKey":       msgKey,
		"Reason":       "ugb_delete_for_everyone",
	})
	return err
}

// WithdrawGroup recalls a group message by MsgSeq when available.
func (s *Service) WithdrawGroup(groupID string, msgSeq uint64) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" || msgSeq == 0 {
		return fmt.Errorf("withdraw group missing id/seq")
	}
	_, err := s.AdminREST(10*time.Second, "group_open_http_svc/group_msg_recall", map[string]any{
		"GroupId": groupID,
		"MsgSeqList": []map[string]any{
			{"MsgSeq": msgSeq},
		},
		"Reason": "ugb_delete_for_everyone",
	})
	return err
}

// AccountExists checks whether a TIM userid is already imported.
func (s *Service) AccountExists(wireUserID string) (bool, error) {
	body := map[string]any{
		"CheckItem": []map[string]string{{"UserID": wireUserID}},
	}
	out, err := s.AdminREST(8*time.Second, "im_open_login_svc/account_check", body)
	if err != nil {
		return false, err
	}
	items, _ := out["ResultItem"].([]any)
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		if asString(item["UserID"]) != wireUserID {
			continue
		}
		status := strings.ToUpper(asString(item["AccountStatus"]))
		return status == "IMPORTED" || status == "ONLINE" || status == "EXISTED", nil
	}
	return false, nil
}

func (s *Service) freeOneAccountSlot() bool {
	// Prefer deleting clearly ephemeral test accounts if present.
	candidates := []string{
		"legacy_u_1", "legacy_u_2", "legacy_u_4", "legacy_u_5",
		"legacy_u_6", "legacy_u_7", "legacy_u_8", "legacy_u_9", "legacy_u_10",
	}
	for _, id := range candidates {
		ok, _ := s.AccountExists(id)
		if !ok {
			continue
		}
		body := map[string]any{
			"DeleteItem": []map[string]string{{"UserID": id}},
		}
		if _, err := s.AdminREST(8*time.Second, "im_open_login_svc/account_delete", body); err == nil {
			slog.Warn("im freed account slot", "deleted", id)
			return true
		}
	}
	return false
}

// CleanupOrphanAccounts scans likely TIM UserIDs and deletes those not in
// keepBusinessIDs. Keeps administrator + current wire IDs only.
// extraCandidates covers phones / wx openids / other historical identifiers.
func (s *Service) CleanupOrphanAccounts(keepBusinessIDs []int64, scanMax int64, extraCandidates ...string) (checked, imported, deleted int, err error) {
	if scanMax <= 0 {
		scanMax = 500
	}
	keep := map[string]struct{}{}
	admin := strings.TrimSpace(s.cfg.AdminUser)
	if admin == "" {
		admin = "administrator"
	}
	keep[admin] = struct{}{}
	for _, id := range keepBusinessIDs {
		if id > 0 {
			keep[s.WireUserID(id)] = struct{}{}
		}
	}
	gen := strings.TrimSpace(s.cfg.DataGeneration)
	if gen == "" {
		gen = "legacy"
	}
	altGens := []string{gen, "local1", "local", "prod", "ugb", "test"}
	seenEnqueue := map[string]struct{}{}
	batch := make([]string, 0, 100)
	flushCheck := func() error {
		if len(batch) == 0 {
			return nil
		}
		items := make([]map[string]string, 0, len(batch))
		for _, id := range batch {
			items = append(items, map[string]string{"UserID": id})
		}
		out, err := s.AdminREST(15*time.Second, "im_open_login_svc/account_check", map[string]any{
			"CheckItem": items,
		})
		checked += len(batch)
		batch = batch[:0]
		if err != nil {
			return err
		}
		resultItems, _ := out["ResultItem"].([]any)
		toDelete := make([]map[string]string, 0)
		for _, raw := range resultItems {
			item, _ := raw.(map[string]any)
			uid := asString(item["UserID"])
			status := strings.ToUpper(asString(item["AccountStatus"]))
			if status != "IMPORTED" && status != "ONLINE" && status != "EXISTED" {
				continue
			}
			imported++
			if _, ok := keep[uid]; ok {
				continue
			}
			toDelete = append(toDelete, map[string]string{"UserID": uid})
		}
		for i := 0; i < len(toDelete); i += 100 {
			end := i + 100
			if end > len(toDelete) {
				end = len(toDelete)
			}
			chunk := toDelete[i:end]
			if _, err := s.AdminREST(20*time.Second, "im_open_login_svc/account_delete", map[string]any{
				"DeleteItem": chunk,
			}); err != nil {
				slog.Warn("im orphan delete batch failed", "error", err, "n", len(chunk))
				continue
			}
			deleted += len(chunk)
			for _, d := range chunk {
				slog.Warn("im deleted orphan account", "userId", d["UserID"])
			}
		}
		return nil
	}
	enqueue := func(id string) error {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil
		}
		if _, ok := seenEnqueue[id]; ok {
			return nil
		}
		seenEnqueue[id] = struct{}{}
		batch = append(batch, id)
		if len(batch) < 100 {
			return nil
		}
		if err := flushCheck(); err != nil {
			return err
		}
		time.Sleep(20 * time.Millisecond)
		return nil
	}
	for id := int64(1); id <= scanMax; id++ {
		n := strconv.FormatInt(id, 10)
		for _, g := range altGens {
			if err := enqueue(g + "_u_" + n); err != nil {
				return checked, imported, deleted, err
			}
		}
		if err := enqueue(n); err != nil {
			return checked, imported, deleted, err
		}
		if err := enqueue("u_" + n); err != nil {
			return checked, imported, deleted, err
		}
	}
	for _, extra := range extraCandidates {
		if err := enqueue(extra); err != nil {
			return checked, imported, deleted, err
		}
	}
	if err := flushCheck(); err != nil {
		return checked, imported, deleted, err
	}
	return checked, imported, deleted, nil
}
