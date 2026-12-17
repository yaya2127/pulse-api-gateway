package quota

type QuotaResult struct {
	Allowed   bool
	Remaining int64
}

func (tq *TenantQuota) Consume(units int64) QuotaResult {
	tq.mu.Lock()
	defer tq.mu.Unlock()
	if tq.Consumed+units > tq.MonthlyLimit {
		return QuotaResult{
			Allowed:   false,
			Remaining: tq.MonthlyLimit - tq.Consumed,
		}
	}
	tq.Consumed += units
	return QuotaResult{
		Allowed:   true,
		Remaining: tq.MonthlyLimit - tq.Consumed,
	}
}
