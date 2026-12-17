package quota

import "testing"

func TestTenantQuota_EnforceAndAlert(t *testing.T) {
	tq := NewTenantQuota("tenant-addis-fin", TierPro, 1000)
	res := tq.Consume(850)
	if !res.Allowed || res.Remaining != 150 {
		t.Fatalf("unexpected quota result: %+v", res)
	}
	alert := CheckBillingAlert(tq)
	if alert == nil || alert.ThresholdCrossed != 80 {
		t.Fatalf("expected 80%% threshold alert, got %+v", alert)
	}
	deny := tq.Consume(200)
	if deny.Allowed {
		t.Fatal("expected over-quota request to be rejected")
	}
}
