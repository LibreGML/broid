// Package migrations owns the forward-only schema shipped with the binary.
package migrations

import "embed"

const (
	TableName          = "ugb_schema_migrations"
	LatestVersion uint = 96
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
	MaxRuntimeVersion   uint = 96
)

// Embedded avoids dependence on a process working directory or a mounted source tree.
//
//go:embed *.up.sql
var Embedded embed.FS
