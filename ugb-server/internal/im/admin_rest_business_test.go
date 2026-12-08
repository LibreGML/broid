package im

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// 本文件覆盖 im 包的业务入口：ImportAccount 的配额兜底、SendC2CTextAdmin 的报文契约、
// 群组操作的幂等收敛，以及 CleanupOrphanAccounts 的 keep 保护。
// 全部通过 tim_mock_test.go 的 httptest 桩驱动，不真连腾讯云。

const (
	pathAccountCheck  = "/v4/im_open_login_svc/account_check"
	pathAccountImport = "/v4/im_open_login_svc/account_import"
	pathAccountDelete = "/v4/im_open_login_svc/account_delete"
	pathSendMsg       = "/v4/openim/sendmsg"
	pathCreateGroup   = "/v4/group_open_http_svc/create_group"
	pathAddMember     = "/v4/group_open_http_svc/add_group_member"
	pathDelMember     = "/v4/group_open_http_svc/delete_group_member"
	pathDestroyGroup  = "/v4/group_open_http_svc/destroy_group"
	pathModifyGroup   = "/v4/group_open_http_svc/modify_group_base_info"
)

// TestImportAccountSkipsWriteWhenAlreadyImported 幂等语义：
// 账号已存在时必须直接成功且不再调 account_import，
// 否则每次 ensure 都会打出一次无意义的上游写请求。
func TestImportAccountSkipsWriteWhenAlreadyImported(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "Imported")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if err := s.ImportAccount("local1_u_42", "昵称"); err != nil {
		t.Fatalf("import: %v", err)
	}
	if got := mock.count(pathAccountCheck); got != 1 {
		t.Fatalf("account_check calls = %d, want 1", got)
	}
	if got := mock.count(pathAccountImport); got != 0 {
		t.Fatalf("already-imported account was imported again: %d calls", got)
	}
}

// TestImportAccountTreatsVendorDuplicatesAsSuccess 第三方幂等码：
// 70406 与 "already" 文本都表示账号已存在，必须收敛为成功，
// 否则并发 ensure 会把这个可忽略的冲突冒泡成 502。
func TestImportAccountTreatsVendorDuplicatesAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"code-70406", errBody(70406, "account already exists")},
		{"text-already", `{"ActionStatus":"FAIL","ErrorCode":0,"ErrorInfo":"user already exist"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newTIMMock(t, func(req timRequest) (int, string) {
				if req.Path == pathAccountCheck {
					return 200, checkResult(checkUserID(req), "NotExist")
				}
				return 200, tc.body
			})
			s := newConfiguredService(t)
			if err := s.ImportAccount("local1_u_42", ""); err != nil {
				t.Fatalf("duplicate import should be idempotent: %v", err)
			}
			if got := mock.count(pathAccountImport); got != 1 {
				t.Fatalf("account_import calls = %d, want 1", got)
			}
		})
	}
}

// TestImportAccountPropagatesUnrelatedVendorErrors 非幂等错误必须原样上抛：
// 把未知错误吞成成功会让用户「看起来同步了，其实收不到消息」。
func TestImportAccountPropagatesUnrelatedVendorErrors(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "NotExist")
		}
		return 200, errBody(70001, "internal error")
	})
	s := newConfiguredService(t)
	err := s.ImportAccount("local1_u_42", "")
	if err == nil {
		t.Fatal("unrelated vendor error was swallowed")
	}
	if !strings.Contains(err.Error(), "code=70001") {
		t.Fatalf("error lost the vendor code: %v", err)
	}
	// 非配额错误不能触发释放槽位/重试。
	if got := mock.count(pathAccountImport); got != 1 {
		t.Fatalf("account_import calls = %d, want 1 (no retry for non-quota errors)", got)
	}
	if got := mock.count(pathAccountDelete); got != 0 {
		t.Fatalf("unrelated error deleted an account slot: %d", got)
	}
}

// TestImportAccountQuotaExceededFreesSlotAndRetries 70398 配额兜底：
// 释放一个临时槽位后必须重试一次并成功，且顺序必须是
// check(目标) → import(失败) → check(候选) → delete → import(成功)。
func TestImportAccountQuotaExceededFreesSlotAndRetries(t *testing.T) {
	var imports int
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			uid := checkUserID(req)
			// 只有第一个候选 legacy_u_1 占用着槽位。
			if uid == "legacy_u_1" {
				return 200, checkResult(uid, "Imported")
			}
			return 200, checkResult(uid, "NotExist")
		case pathAccountImport:
			imports++
			if imports == 1 {
				return 200, errBody(70398, "account num exceeds the limit")
			}
			return 200, okBody()
		case pathAccountDelete:
			return 200, okBody()
		}
		return 404, "{}"
	})
	s := newConfiguredService(t)
	if err := s.ImportAccount("local1_u_42", "昵称"); err != nil {
		t.Fatalf("quota fallback should succeed: %v", err)
	}

	if imports != 2 {
		t.Fatalf("account_import calls = %d, want 2 (initial + retry)", imports)
	}
	if got := mock.count(pathAccountDelete); got != 1 {
		t.Fatalf("account_delete calls = %d, want 1", got)
	}
	// 被释放的必须正是占用槽位的那个候选。
	paths := mock.paths()
	want := []string{pathAccountCheck, pathAccountImport, pathAccountCheck, pathAccountDelete, pathAccountImport}
	if len(paths) != len(want) {
		t.Fatalf("request sequence = %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("request sequence = %v, want %v", paths, want)
		}
	}
}

// TestImportAccountQuotaExceededWithoutFreeSlot 没有可释放槽位时必须返回原始 70398，
// 而不是伪装成功；同时不能出现「删了别人的账号」这种副作用。
func TestImportAccountQuotaExceededWithoutFreeSlot(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			return 200, checkResult(checkUserID(req), "NotExist")
		case pathAccountImport:
			return 200, errBody(70398, "quota")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	err := s.ImportAccount("local1_u_42", "")
	if err == nil || !strings.Contains(err.Error(), "code=70398") {
		t.Fatalf("error = %v, want the original quota error", err)
	}
	if got := mock.count(pathAccountDelete); got != 0 {
		t.Fatalf("deleted an account even though no candidate existed: %d", got)
	}
	// 9 个候选全部 check 过一遍，但一次 import 就够（没有可重试的前提）。
	if got := mock.count(pathAccountCheck); got != 10 {
		t.Fatalf("account_check calls = %d, want 10 (target + 9 candidates)", got)
	}
}

// TestImportAccountQuotaRetryFailureIsReturned 重试仍失败时必须返回第二次的错误，
// 让上层知道「兜底也救不回来」，而不是复用第一次的文案。
func TestImportAccountQuotaRetryFailureIsReturned(t *testing.T) {
	var imports int
	newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			uid := checkUserID(req)
			if uid == "legacy_u_1" {
				return 200, checkResult(uid, "Imported")
			}
			return 200, checkResult(uid, "NotExist")
		case pathAccountImport:
			imports++
			if imports == 1 {
				return 200, errBody(70398, "quota")
			}
			return 200, errBody(70002, "retry failed")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	err := s.ImportAccount("local1_u_42", "")
	if err == nil || !strings.Contains(err.Error(), "code=70002") {
		t.Fatalf("error = %v, want the retry error", err)
	}
}

// TestImportAccountCheckFailureFallsThroughToImport 记录真实行为：
// account_check 失败时 ImportAccount 忽略该错误并继续尝试 import。
// 这是「宁可多写一次也不漏同步」的取舍，但会掩盖上游不可用，测试把现状钉住。
func TestImportAccountCheckFailureFallsThroughToImport(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, "<html>bad gateway</html>"
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if err := s.ImportAccount("local1_u_42", ""); err != nil {
		t.Fatalf("import after a failed pre-check: %v", err)
	}
	if got := mock.count(pathAccountImport); got != 1 {
		t.Fatalf("account_import calls = %d, want 1", got)
	}
}

// TestImportAccountValidation 非法输入：
// 空串与纯空白必须在本地拦下（"empty wire user id"），不能发给上游。
func TestImportAccountValidation(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	for _, input := range []string{"", "   ", "\t\n"} {
		err := s.ImportAccount(input, "")
		if err == nil || !strings.Contains(err.Error(), "empty wire user id") {
			t.Fatalf("input %q: error = %v", input, err)
		}
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("invalid wire id still hit the vendor %d times", got)
	}
}

// TestImportAccountOversizedWireIDIsRejectedUpstream 超长账号（>32 字节是 TIM 的硬限制）
// 当前不在本地校验，会被原样发给上游。这里记录现状：请求确实发出去了。
func TestImportAccountOversizedWireIDIsRejectedUpstream(t *testing.T) {
	longID := "local1_u_" + strings.Repeat("9", 40)
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			return 200, checkResult(checkUserID(req), "NotExist")
		case pathAccountImport:
			return 200, errBody(70004, "userid invalid")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	err := s.ImportAccount(longID, "")
	if err == nil || !strings.Contains(err.Error(), "code=70004") {
		t.Fatalf("error = %v, want upstream rejection", err)
	}
	reqs := mock.requests()
	if len(reqs) == 0 || reqs[len(reqs)-1].Body["UserID"] != longID {
		t.Fatal("oversized wire id was not forwarded verbatim")
	}
}

// TestFreeOneAccountSlotContinuesAfterDeleteFailure 释放槽位时的容错：
// 某个候选删除失败要跳到下一个，而不是整体放弃。
func TestFreeOneAccountSlotContinuesAfterDeleteFailure(t *testing.T) {
	var deleted []string
	newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			uid := checkUserID(req)
			if uid == "legacy_u_1" || uid == "legacy_u_2" {
				return 200, checkResult(uid, "Imported")
			}
			return 200, checkResult(uid, "NotExist")
		case pathAccountDelete:
			items, _ := req.Body["DeleteItem"].([]any)
			uid := ""
			if len(items) > 0 {
				item, _ := items[0].(map[string]any)
				uid, _ = item["UserID"].(string)
			}
			deleted = append(deleted, uid)
			if uid == "legacy_u_1" {
				return 200, errBody(70001, "delete failed")
			}
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if !s.freeOneAccountSlot() {
		t.Fatal("slot should have been freed by the second candidate")
	}
	if len(deleted) != 2 || deleted[0] != "legacy_u_1" || deleted[1] != "legacy_u_2" {
		t.Fatalf("delete attempts = %v, want [legacy_u_1 legacy_u_2]", deleted)
	}
}

// TestSendC2CTextAdminBuildsProviderBody 报文契约：
// 字段名、默认文案、离线推送与回调开关都必须与客户端约定一致，
// 少一个字段客户端就会收到「空消息」或重复入账。
func TestSendC2CTextAdminBuildsProviderBody(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "Imported")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if err := s.SendC2CTextAdmin(10, 20, "  你好  ", ""); err != nil {
		t.Fatalf("send: %v", err)
	}

	reqs := mock.requests()
	last := reqs[len(reqs)-1]
	if last.Path != pathSendMsg {
		t.Fatalf("last call = %s, want sendmsg", last.Path)
	}
	body := last.Body
	if body["From_Account"] != "local1_u_10" || body["To_Account"] != "local1_u_20" {
		t.Fatalf("accounts = %v -> %v", body["From_Account"], body["To_Account"])
	}
	if body["SyncOtherMachine"] != float64(1) {
		t.Fatalf("SyncOtherMachine = %v", body["SyncOtherMachine"])
	}
	random, _ := body["MsgRandom"].(float64)
	if random < 0 || random > 2147483647 {
		t.Fatalf("MsgRandom = %v, want int32 range", body["MsgRandom"])
	}

	msgBody, _ := body["MsgBody"].([]any)
	if len(msgBody) != 1 {
		t.Fatalf("MsgBody length = %d", len(msgBody))
	}
	elem, _ := msgBody[0].(map[string]any)
	if elem["MsgType"] != "TIMTextElem" {
		t.Fatalf("MsgType = %v", elem["MsgType"])
	}
	content, _ := elem["MsgContent"].(map[string]any)
	// 文本必须被 trim 过：前后空格会污染气泡文案。
	if content["Text"] != "你好" {
		t.Fatalf("Text = %q, want trimmed 你好", content["Text"])
	}

	push, _ := body["OfflinePushInfo"].(map[string]any)
	if push["PushFlag"] != float64(0) || push["Title"] != "游个伴" || push["Desc"] != "你好" {
		t.Fatalf("OfflinePushInfo = %v", push)
	}

	// 无信封（ping-only）时必须禁止前后回调，避免产生第二条 MessageRecord。
	forbid, _ := body["ForbidCallbackControl"].([]any)
	if len(forbid) != 2 || forbid[0] != "ForbidBeforeSendMsgCallback" || forbid[1] != "ForbidAfterSendMsgCallback" {
		t.Fatalf("ForbidCallbackControl = %v", body["ForbidCallbackControl"])
	}
	if _, ok := body["CloudCustomData"]; ok {
		t.Fatal("ping-only message must not carry CloudCustomData")
	}
}

// TestSendC2CTextAdminWithEnvelopeAllowsCallbacks 带信封时必须透传 CloudCustomData
// 且不再禁止回调（否则自动回复落库了却没人确认送达）。
func TestSendC2CTextAdminWithEnvelopeAllowsCallbacks(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "Imported")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	const custom = `{"v":2,"sig":"x"}`
	if err := s.SendC2CTextAdmin(10, 20, "hi", custom); err != nil {
		t.Fatalf("send: %v", err)
	}
	reqs := mock.requests()
	body := reqs[len(reqs)-1].Body
	if body["CloudCustomData"] != custom {
		t.Fatalf("CloudCustomData = %v", body["CloudCustomData"])
	}
	if _, ok := body["ForbidCallbackControl"]; ok {
		t.Fatal("envelope message must not forbid callbacks")
	}
}

// TestSendC2CTextAdminDefaultText 空文案边界：必须回落到默认提示，
// 否则用户会收到一个空气泡。
func TestSendC2CTextAdminDefaultText(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "Imported")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	for _, text := range []string{"", "   ", "\n\t"} {
		if err := s.SendC2CTextAdmin(10, 20, text, ""); err != nil {
			t.Fatalf("send %q: %v", text, err)
		}
	}
	reqs := mock.requests()
	body := reqs[len(reqs)-1].Body
	msgBody, _ := body["MsgBody"].([]any)
	elem, _ := msgBody[0].(map[string]any)
	content, _ := elem["MsgContent"].(map[string]any)
	if content["Text"] != "你收到一条新消息" {
		t.Fatalf("default text = %q", content["Text"])
	}
}

// TestSendC2CTextAdminPeerImportFailureAborts 收件人导入失败必须中止发送：
// 发给一个不存在的 TIM 账号只会得到 6032 invalid receiver，白白产生脏状态。
func TestSendC2CTextAdminPeerImportFailureAborts(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			return 200, checkResult(checkUserID(req), "NotExist")
		case pathAccountImport:
			uid, _ := req.Body["UserID"].(string)
			if uid == "local1_u_20" {
				return 200, errBody(70001, "import failed")
			}
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	err := s.SendC2CTextAdmin(10, 20, "hi", "")
	if err == nil || !strings.HasPrefix(err.Error(), "import peer:") {
		t.Fatalf("error = %v, want import peer prefix", err)
	}
	if got := mock.count(pathSendMsg); got != 0 {
		t.Fatalf("sendmsg called %d times despite peer import failure", got)
	}
}

// TestSendC2CTextAdminSenderImportFailureStillSends 发件人导入失败只是降级：
// 管理员通知不依赖发件人是否已在 TIM 建档，仍应尽力发出。
func TestSendC2CTextAdminSenderImportFailureStillSends(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			return 200, checkResult(checkUserID(req), "NotExist")
		case pathAccountImport:
			uid, _ := req.Body["UserID"].(string)
			if uid == "local1_u_10" {
				return 200, errBody(70001, "sender import failed")
			}
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if err := s.SendC2CTextAdmin(10, 20, "hi", ""); err != nil {
		t.Fatalf("sender import failure must not block the send: %v", err)
	}
	if got := mock.count(pathSendMsg); got != 1 {
		t.Fatalf("sendmsg calls = %d, want 1", got)
	}
}

// TestEnsurePublicGroupTreatsAlreadyUsedAsSuccess 群组幂等：
// 10021（group id already used）表示群已建好，必须返回同一个 groupID
// 并继续同步成员，而不是让整个外发流程失败。
func TestEnsurePublicGroupTreatsAlreadyUsedAsSuccess(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathCreateGroup {
			return 200, errBody(10021, "group id already used")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	got, err := s.EnsurePublicGroup("ugb_g_1", "群聊1", []string{"local1_u_10", "local1_u_20"})
	if err != nil {
		t.Fatalf("existing group should be idempotent: %v", err)
	}
	if got != "ugb_g_1" {
		t.Fatalf("group id = %q", got)
	}
	if n := mock.count(pathAddMember); n != 1 {
		t.Fatalf("add_group_member calls = %d, want 1", n)
	}
	// 成员列表必须原样带过去（去空白、跳过空串）。
	addReqs := mock.requests()
	var add timRequest
	for _, req := range addReqs {
		if req.Path == pathAddMember {
			add = req
		}
	}
	members, _ := add.Body["MemberList"].([]any)
	if len(members) != 2 {
		t.Fatalf("members forwarded = %d, want 2", len(members))
	}
	if add.Body["GroupId"] != "ugb_g_1" || add.Body["Silence"] != float64(1) {
		t.Fatalf("unexpected add body: %v", add.Body)
	}
}

// TestEnsurePublicGroupWithoutMembersSkipsMemberSync 空成员列表时不能发 add_group_member，
// 否则上游会报参数错误并把建群结果判成失败。
func TestEnsurePublicGroupWithoutMembersSkipsMemberSync(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathCreateGroup {
			return 200, errBody(10021, "group id already used")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	if _, err := s.EnsurePublicGroup("ugb_g_1", "群聊1", []string{"  ", ""}); err != nil {
		t.Fatalf("ensure group: %v", err)
	}
	if n := mock.count(pathAddMember); n != 0 {
		t.Fatalf("empty member list still synced: %d calls", n)
	}
	// 全空白的成员列表也不应把 MemberList 写进建群 body。
	for _, req := range mock.requests() {
		if req.Path != pathCreateGroup {
			continue
		}
		if _, ok := req.Body["MemberList"]; ok {
			t.Fatal("blank members leaked into create_group body")
		}
	}
}

// TestEnsurePublicGroupGeneratesIDWhenEmpty 空 groupID 必须由服务端生成 ugb_ 前缀 ID，
// 不能把空串发给上游。
func TestEnsurePublicGroupGeneratesIDWhenEmpty(t *testing.T) {
	newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	got, err := s.EnsurePublicGroup("   ", "群聊1", nil)
	if err != nil {
		t.Fatalf("ensure group: %v", err)
	}
	if !strings.HasPrefix(got, "ugb_") || len(got) <= len("ugb_") {
		t.Fatalf("generated group id = %q", got)
	}
}

// TestEnsurePublicGroupPropagatesRealFailures 真正的建群失败（权限/参数）必须上抛。
func TestEnsurePublicGroupPropagatesRealFailures(t *testing.T) {
	newTIMMock(t, func(req timRequest) (int, string) {
		return 200, errBody(10003, "invalid group name")
	})
	s := newConfiguredService(t)
	if _, err := s.EnsurePublicGroup("ugb_g_1", "", nil); err == nil {
		t.Fatal("real create failure was swallowed")
	}
}

// TestDestroyPublicGroupTreatsMissingAsSuccess 解散幂等：
// 10010/10015/not found 都表示群已不存在，收敛为成功；
// 其他错误必须上抛，否则会静默留下一个活着的群。
func TestDestroyPublicGroupTreatsMissingAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		ok   bool
	}{
		{"10010", errBody(10010, "group not exist"), true},
		{"10015", errBody(10015, "group not found"), true},
		{"not-found-text", `{"ActionStatus":"FAIL","ErrorCode":0,"ErrorInfo":"group not exist"}`, true},
		{"10003", errBody(10003, "permission denied"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newTIMMock(t, func(timRequest) (int, string) { return 200, tc.body })
			s := newConfiguredService(t)
			err := s.DestroyPublicGroup("ugb_g_1")
			if tc.ok && err != nil {
				t.Fatalf("missing group should be idempotent: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("real destroy failure was swallowed")
			}
		})
	}
}

// TestGroupOperationsValidateInputs 空 groupID 必须本地拒绝，不能发上游。
func TestGroupOperationsValidateInputs(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	for name, call := range map[string]func() error{
		"destroy":  func() error { return s.DestroyPublicGroup("  ") },
		"add":      func() error { return s.AddGroupMembers("", []string{"local1_u_1"}) },
		"remove":   func() error { return s.RemoveGroupMembers("", []string{"local1_u_1"}) },
		"modify":   func() error { return s.ModifyGroupBaseInfo("", "n", "") },
		"withdraw": func() error { return s.WithdrawGroup("", 1) },
	} {
		if err := call(); err == nil {
			t.Fatalf("%s accepted an empty group id", name)
		}
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("invalid group operations still hit the vendor %d times", got)
	}
}

// TestAddGroupMembersIdempotentCodes 加人幂等：10013（已在群）/10019（部分成功）收敛为成功。
func TestAddGroupMembersIdempotentCodes(t *testing.T) {
	for _, code := range []int{10013, 10019} {
		t.Run(strings.TrimSpace(errBody(code, "")), func(t *testing.T) {
			newTIMMock(t, func(timRequest) (int, string) { return 200, errBody(code, "member already in group") })
			s := newConfiguredService(t)
			if err := s.AddGroupMembers("ugb_g_1", []string{"local1_u_1"}); err != nil {
				t.Fatalf("code %d should be idempotent: %v", code, err)
			}
		})
	}
	// 空成员列表直接成功且不发请求。
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	if err := s.AddGroupMembers("ugb_g_1", []string{"", "  "}); err != nil {
		t.Fatalf("blank member list: %v", err)
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("blank member list hit the vendor %d times", got)
	}
}

// TestRemoveGroupMembersIdempotentAndValidation 删人幂等：10004（成员不存在）收敛为成功。
func TestRemoveGroupMembersIdempotentAndValidation(t *testing.T) {
	newTIMMock(t, func(timRequest) (int, string) { return 200, errBody(10004, "member not exist") })
	s := newConfiguredService(t)
	if err := s.RemoveGroupMembers("ugb_g_1", []string{"local1_u_1"}); err != nil {
		t.Fatalf("missing member should be idempotent: %v", err)
	}
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	if err := s.RemoveGroupMembers("ugb_g_1", nil); err != nil {
		t.Fatalf("empty remove: %v", err)
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("empty remove hit the vendor %d times", got)
	}
}

// TestModifyGroupBaseInfoNoOpWhenNothingChanged 无字段变更时必须跳过上游调用，
// 避免无意义的写放大。
func TestModifyGroupBaseInfoNoOpWhenNothingChanged(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	if err := s.ModifyGroupBaseInfo("ugb_g_1", "   ", ""); err != nil {
		t.Fatalf("no-op modify: %v", err)
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("no-op modify hit the vendor %d times", got)
	}

	if err := s.ModifyGroupBaseInfo("ugb_g_1", "新名字", "https://cdn/face.png"); err != nil {
		t.Fatalf("modify: %v", err)
	}
	reqs := mock.requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	if reqs[0].Body["Name"] != "新名字" || reqs[0].Body["FaceUrl"] != "https://cdn/face.png" {
		t.Fatalf("modify body = %v", reqs[0].Body)
	}
}

// TestWithdrawValidation 撤回参数校验：缺 from/to/msgKey 或 seq=0 必须本地拒绝。
func TestWithdrawValidation(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	cases := []struct {
		name string
		err  error
	}{
		{"missing-from", s.WithdrawC2C("", "local1_u_20", "key")},
		{"missing-to", s.WithdrawC2C("local1_u_10", " ", "key")},
		{"missing-key", s.WithdrawC2C("local1_u_10", "local1_u_20", "  ")},
		{"zero-seq", s.WithdrawGroup("ugb_g_1", 0)},
	}
	for _, tc := range cases {
		if tc.err == nil {
			t.Fatalf("%s: invalid withdraw accepted", tc.name)
		}
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("invalid withdraws hit the vendor %d times", got)
	}

	if err := s.WithdrawC2C("local1_u_10", "local1_u_20", "msgkey"); err != nil {
		t.Fatalf("valid withdraw: %v", err)
	}
	reqs := mock.requests()
	body := reqs[len(reqs)-1].Body
	if body["MsgKey"] != "msgkey" || body["Reason"] != "ugb_delete_for_everyone" {
		t.Fatalf("withdraw body = %v", body)
	}
}

// TestGroupOperationsConcurrentIdempotency 并发幂等：
// 20 个 goroutine 同时确保同一个群存在（上游都回 10021），
// 必须全部拿到同一个 groupID 且无错误、无死锁。
func TestGroupOperationsConcurrentIdempotency(t *testing.T) {
	const callers = 20
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathCreateGroup {
			return 200, errBody(10021, "group id already used")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)

	var wg sync.WaitGroup
	ids := make([]string, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids[i], errs[i] = s.EnsurePublicGroup("ugb_g_1", "群聊1", []string{"local1_u_1"})
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d failed: %v", i, err)
		}
		if ids[i] != "ugb_g_1" {
			t.Fatalf("caller %d got group id %q", i, ids[i])
		}
	}
	if got := mock.count(pathCreateGroup); got != callers {
		t.Fatalf("create_group calls = %d, want %d", got, callers)
	}
	if got := mock.count(pathAddMember); got != callers {
		t.Fatalf("add_group_member calls = %d, want %d", got, callers)
	}
}

// TestCleanupOrphanAccountsRespectsKeepList 孤儿清理的权限边界：
// 管理员账号与 keep 列表里的业务账号绝不能被删，其余导入态账号才删。
func TestCleanupOrphanAccountsRespectsKeepList(t *testing.T) {
	var deletedIDs []string
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			// 把所有被检查的账号都当成「已导入」。
			items, _ := req.Body["CheckItem"].([]any)
			results := make([]map[string]any, 0, len(items))
			for _, raw := range items {
				item, _ := raw.(map[string]any)
				uid, _ := item["UserID"].(string)
				results = append(results, map[string]any{"UserID": uid, "AccountStatus": "Imported"})
			}
			return 200, `{"ActionStatus":"OK","ErrorCode":0,"ResultItem":` + mustJSON(results) + `}`
		case pathAccountDelete:
			items, _ := req.Body["DeleteItem"].([]any)
			for _, raw := range items {
				item, _ := raw.(map[string]any)
				uid, _ := item["UserID"].(string)
				deletedIDs = append(deletedIDs, uid)
			}
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)

	checked, imported, deleted, err := s.CleanupOrphanAccounts([]int64{7}, 1, "administrator")
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	// 候选去重后共 8 个（local1_u_1/local_u_1/prod_u_1/ugb_u_1/test_u_1/1/u_1 + extra administrator），
	// 其中 administrator 在 keep 里，其余 7 个都必须被删。
	if checked != 8 || imported != 8 || deleted != 7 {
		t.Fatalf("counts = checked:%d imported:%d deleted:%d, want 8/8/7", checked, imported, deleted)
	}
	for _, uid := range deletedIDs {
		if uid == "administrator" || uid == "local1_u_7" {
			t.Fatalf("cleanup deleted a protected account: %s", uid)
		}
	}
	if got := mock.count(pathAccountDelete); got != 1 {
		t.Fatalf("delete batches = %d, want 1", got)
	}
}

// TestCleanupOrphanAccountsDeleteFailureIsCounted 删除失败时不能计入 deleted，
// 否则运维面板会显示「清理成功」但脏账号还在。
func TestCleanupOrphanAccountsDeleteFailureIsCounted(t *testing.T) {
	newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			items, _ := req.Body["CheckItem"].([]any)
			results := make([]map[string]any, 0, len(items))
			for _, raw := range items {
				item, _ := raw.(map[string]any)
				uid, _ := item["UserID"].(string)
				results = append(results, map[string]any{"UserID": uid, "AccountStatus": "Imported"})
			}
			return 200, `{"ActionStatus":"OK","ErrorCode":0,"ResultItem":` + mustJSON(results) + `}`
		case pathAccountDelete:
			return 200, errBody(70001, "delete failed")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	checked, imported, deleted, err := s.CleanupOrphanAccounts(nil, 1)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if checked != 7 || imported != 7 {
		t.Fatalf("checked/imported = %d/%d, want 7/7", checked, imported)
	}
	if deleted != 0 {
		t.Fatalf("failed deletes were counted: %d", deleted)
	}
}

// TestCleanupOrphanAccountsCheckFailureAborts check 失败必须整体返回错误，
// 不能继续删（此时我们对上游状态一无所知）。
func TestCleanupOrphanAccountsCheckFailureAborts(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, errBody(70001, "check failed")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	_, _, deleted, err := s.CleanupOrphanAccounts(nil, 1)
	if err == nil {
		t.Fatal("check failure was swallowed")
	}
	if deleted != 0 {
		t.Fatalf("deleted %d accounts after a failed check", deleted)
	}
	if got := mock.count(pathAccountDelete); got != 0 {
		t.Fatalf("delete ran after a failed check: %d", got)
	}
}

// TestCleanupOrphanAccountsIgnoresNonImportedStatus 非导入态（NotExist）不能算孤儿，
// 也不能计入 imported。
func TestCleanupOrphanAccountsIgnoresNonImportedStatus(t *testing.T) {
	newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			items, _ := req.Body["CheckItem"].([]any)
			results := make([]map[string]any, 0, len(items))
			for _, raw := range items {
				item, _ := raw.(map[string]any)
				uid, _ := item["UserID"].(string)
				results = append(results, map[string]any{"UserID": uid, "AccountStatus": "NotExist"})
			}
			return 200, `{"ActionStatus":"OK","ErrorCode":0,"ResultItem":` + mustJSON(results) + `}`
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	checked, imported, deleted, err := s.CleanupOrphanAccounts(nil, 1)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if checked != 7 || imported != 0 || deleted != 0 {
		t.Fatalf("counts = %d/%d/%d, want 7/0/0", checked, imported, deleted)
	}
}

// TestCleanupOrphanAccountsScanMaxBoundary scanMax<=0 必须归一化为 500，
// 不能变成「一个都不扫」。这里用 0 与负数各跑一次，断言确实扫了默认批量。
func TestCleanupOrphanAccountsScanMaxBoundary(t *testing.T) {
	for _, scanMax := range []int64{0, -5} {
		scanMax := scanMax
		// 每个子测试独占一个 mock：mock 是进程级 transport 包装，
		// 同一函数内连续安装会互相覆盖，必须靠 t.Cleanup 在子测试结束时恢复。
		t.Run(fmt.Sprintf("scanMax=%d", scanMax), func(t *testing.T) {
			mock := newTIMMock(t, func(req timRequest) (int, string) {
				if req.Path == pathAccountCheck {
					return 200, `{"ActionStatus":"OK","ErrorCode":0,"ResultItem":[]}`
				}
				return 200, okBody()
			})
			s := newConfiguredService(t)
			checked, _, _, err := s.CleanupOrphanAccounts(nil, scanMax)
			if err != nil {
				t.Fatalf("scanMax %d: %v", scanMax, err)
			}
			// 归一化到 500 个业务 ID × 去重后的候选写法，分批 flush（每批 100）。
			if checked < 500 {
				t.Fatalf("scanMax %d scanned only %d accounts", scanMax, checked)
			}
			if mock.count(pathAccountCheck) < 5 {
				t.Fatalf("scanMax %d issued %d check batches", scanMax, mock.count(pathAccountCheck))
			}
		})
	}
}

// TestWireUserIDRoundTrip wire 格式是客户端与 TIM 的唯一契约：
// 生成、解析、异常输入必须严格。
func TestWireUserIDRoundTrip(t *testing.T) {
	s := newConfiguredService(t)
	for _, id := range []int64{1, 42, 999999, 9223372036854775807} {
		wire := s.WireUserID(id)
		if wire != "local1_u_"+itoa(id) {
			t.Fatalf("WireUserID(%d) = %q", id, wire)
		}
		back, err := s.ParseWireUserID(wire)
		if err != nil || back != id {
			t.Fatalf("ParseWireUserID(%q) = %d, %v", wire, back, err)
		}
	}
	// 0 与负数也遵循同一格式（生成端不校验，校验在上游/调用方）。
	if got := s.WireUserID(0); got != "local1_u_0" {
		t.Fatalf("WireUserID(0) = %q", got)
	}
	if got := s.WireUserID(-1); got != "local1_u_-1" {
		t.Fatalf("WireUserID(-1) = %q", got)
	}
}

// TestParseWireUserIDRejectsMalformed 解析必须拒绝错误世代、错误分隔符与注入串。
func TestParseWireUserIDRejectsMalformed(t *testing.T) {
	s := newConfiguredService(t)
	for _, wire := range []string{
		"",
		"local1_u_",
		"local1_u_abc",
		"local1_u_1_2",
		"local2_u_1",           // 其他世代
		"legacy_u_1",           // 历史世代
		"local1x_u_1",          // 前缀不匹配
		"local1_u_ 1",          // 空格
		"local1_u_1; DROP TABLE User", // 注入尝试
		"LOCAL1_U_1",
		"local1_u_1\n",
	} {
		if got, err := s.ParseWireUserID(wire); err == nil {
			t.Fatalf("malformed wire id %q accepted as %d", wire, got)
		}
	}
}

// TestValidTencentUserIDBoundaries TIM 账号长度上限是 32 字节：
// 边界必须精确（32 通过、33 拒绝），并且按字节而不是 rune 计算。
func TestValidTencentUserIDBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		want  bool
	}{
		{"empty", "", false},
		{"one-char", "a", true},
		{"32-bytes", strings.Repeat("a", 32), true},
		{"33-bytes", strings.Repeat("a", 33), false},
		{"11-chinese-runes", strings.Repeat("中", 11), false}, // 33 字节
		{"10-chinese-runes", strings.Repeat("中", 10), false}, // 30 字节但字符集不允许
		{"underscore", "local1_u_42", true},
		{"dot-at-dash", "a.b@c-d", true},
		{"space", "a b", false},
		{"slash", "a/b", false},
		{"colon", "a:b", false},
		{"sql", "1' OR '1'='1", false},
		{"newline", "a\nb", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validTencentUserID(tc.value); got != tc.want {
				t.Fatalf("validTencentUserID(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

// TestWireUserIDConcurrentStability 并发生成/解析不能串味（配置只读，但格式化必须无共享状态）。
func TestWireUserIDConcurrentStability(t *testing.T) {
	s := newConfiguredService(t)
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 64; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			wire := s.WireUserID(int64(i))
			back, err := s.ParseWireUserID(wire)
			if err != nil || back != int64(i) {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent wire id round-trip failed: %v", err)
		}
	}
}

// TestSendC2CTextAdminPropagatesTransportFailure 超时/断连维度：
// SendC2CTextAdmin 内部把 deadline 硬编码成 12s，测试无法等它超时；
// 这里用「上游断连」触发同一条 transport 错误路径，断言错误必须上抛
// （而不是被当成发送成功，让调用方误以为对方收到了通知）。
// 12s deadline 本身的生效由 TestAdminRESTTimeoutAndTransportFailure 覆盖。
func TestSendC2CTextAdminPropagatesTransportFailure(t *testing.T) {
	base := baseTransport()
	original := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == pathAccountCheck {
			clone := req.Clone(req.Context())
			clone.URL.Scheme = "http"
			clone.URL.Host = "127.0.0.1:1" // 必然连接失败
			return base.RoundTrip(clone)
		}
		return nil, errors.New("dial tcp: connection reset by peer")
	})
	t.Cleanup(func() { http.DefaultTransport = original })

	s := newConfiguredService(t)
	err := s.SendC2CTextAdmin(10, 20, "hi", "")
	if err == nil {
		t.Fatal("transport failure reported success")
	}
	if !strings.Contains(err.Error(), "im rest transport") {
		t.Fatalf("error not classified as transport: %v", err)
	}
}

// itoa 是测试内的十进制格式化小工具。
func itoa(v int64) string { return strconv.FormatInt(v, 10) }
