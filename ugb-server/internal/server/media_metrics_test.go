package server

import "testing"

// TestMediaAuditMetrics：对账卡死条数与审核落库失败计数必须真的进 registry，
// 否则告警规则永远看不到它们。
func TestMediaAuditMetrics(t *testing.T) {
	m := NewMetrics()
	m.SetMediaAuditingStuck(3)
	m.ObserveMediaAuditApplyError()
	m.ObserveMediaAuditApplyError()
	families, err := m.registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]float64{}
	for _, family := range families {
		switch family.GetName() {
		case "ugb_media_auditing_stuck":
			values[family.GetName()] = family.GetMetric()[0].GetGauge().GetValue()
		case "ugb_media_audit_apply_errors_total":
			values[family.GetName()] = family.GetMetric()[0].GetCounter().GetValue()
		}
	}
	if values["ugb_media_auditing_stuck"] != 3 {
		t.Fatalf("stuck=%v", values["ugb_media_auditing_stuck"])
	}
	if values["ugb_media_audit_apply_errors_total"] != 2 {
		t.Fatalf("apply errors=%v", values["ugb_media_audit_apply_errors_total"])
	}
}
