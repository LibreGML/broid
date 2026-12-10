// Package migrations owns the forward-only schema shipped with the binary.
package migrations

import "embed"

// 文件 ugb-server/migrations/embed.go — 本文件职责：embed（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/migrations/embed.go
// 搜: embed
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	TableName          = "ugb_schema_migrations"
	LatestVersion uint = 120
	// Schema 120: ugb_recharge_order.refund_no（补退款流水号，财务对账可回查，见 #72）.
	// Schema 119: ugb_recharge_order.vip_tier_snapshot/vip_days_snapshot/refund_state（现金会员按下单快照履约 + 补退款态，见 #72）.
	// Schema 118: ugb_vip_plan.version/updated_by（套餐定价乐观锁 + 修改人留痕，见 #73）.
	// Schema 117: ugb_vip_plan（会员四档定价落表，管理端改价 APP 端即时读最新）.
	// Schema 116: ugb_office_contact（官网联系表单落表 + 10 分钟指纹去重；116 避开 114/115 的管理端迁移）.
	// Schema 115: admin.must_change_password（建号强制首登改密）.
	// Schema 114: admin.permissions_version（权限变更立即生效）.
	// Schema 114: ugb_office_contact（旧编号，已顺延到 116）.
	// Schema 113: ugb_recharge_order.wx_transaction_id 唯一索引（支付交易号 DB 兜底去重）.
	// Schema 112: vip block_share + ugb_vip_auto_reply (禁分享 / 离线自动回复).
	// Schema 111: ugb_office_download_ip (官网下载按唯一 IP 计数).
	// Schema 110: ugb_office_counter (官网 Android 下载点击持久化计数).
	// Schema 109: mall U-coin loop (merchant payable, multi-address, order snapshot, apply review, ugb_official ON).
	// Schema 108: ugb_vip_privacy hide_popularity + allow_view_fans.
	// Schema 107: WAITING created_at >10m → EXPIRED (align InviteTTL).
	// Schema 106: force-close dual sessions older than 30m; retire open fight games.
	// Schema 105: re-clean dual open sessions by created_at (104 ALTER bumped updated_at).
	// Schema 104: dual 1v1 session lifecycle (presence / soft_close; expire/abandon stale).
	// Schema 103: ugb_pool_game private-chat 1v1 billiards (invite/accept/shot state sync).
	// Schema 102: ugb_media object_key + public_url for audit-gate CDN display.
	// Schema 101: ugb_media_audit COS CI fields (object_key/job_id/label/score/callback_raw).
	// Schema 100: ugb_party_room_extra (wallpaper_url separate from PartyRoom.coverUrl).
	// Schema 99: cookie/diamond/carousel replace cupid/pegasus/dream_castle (transparent-object SVGA).
	// Schema 98: magpie/meteor/crystal attempt (superseded by 99; rows disabled).
	// Schema 97: 12 local SVGA gift catalog (fullscreen FX); old gifts status=0.
	// Schema 96: guandan 2v2 + matchmaking (ticket/party/room/queue lock, guandan game/player).
	// Schema 95: ugb_trend feed indexes (status,id) + (status,city,id).
	// Schema 94: reset ugb_admin_user admin login password.
	// Schema 93: welfare conservation rebase (5亿 plan; issued == SUM(welfare)).
	// Schema 92: admin console P1 (sys dict).
	// Schema 91: web admin console (staff auth, audit, moderation, CS config).
	// Schema 90: backfill missing first-1000 register welfare (+1000).
	// Schema 89: special phones in first-1000 register welfare (+1000 each).
	// Schema 88: ugb_recharge_order.product_kind + vip_plan_id (cash VIP checkout).
	// Schema 87: ugb_vip_privacy (online stealth).
	// Schema 86: special-account welfare + permanent purple ops seed.
	// Schema 85: four-drill VIP + per-tier gift claim + vip_order + welfare pool.
	// Schema 84: dual-pool wallet (welfare/paid) + welfare daily + ledger split cols.
	MinMigrationVersion uint = 73
	MinRuntimeVersion   uint = 74
	MaxRuntimeVersion   uint = 120
)

// Embedded avoids dependence on a process working directory or a mounted source tree.
//
//go:embed *.up.sql
var Embedded embed.FS
