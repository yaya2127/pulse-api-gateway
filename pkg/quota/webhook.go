package quota

type BillingThresholdEvent struct {
	TenantID      string
	PercentUsed   float64
	ThresholdCrossed int
}

func CheckBillingAlert(tq *TenantQuota) *BillingThresholdEvent {
	if tq.MonthlyLimit <= 0 {
		return nil
	}
	pct := (float64(tq.Consumed) / float64(tq.MonthlyLimit)) * 100.0
	if pct >= 90.0 {
		return &BillingThresholdEvent{TenantID: tq.TenantID, PercentUsed: pct, ThresholdCrossed: 90}
	}
	if pct >= 80.0 {
		return &BillingThresholdEvent{TenantID: tq.TenantID, PercentUsed: pct, ThresholdCrossed: 80}
	}
	return nil
}
