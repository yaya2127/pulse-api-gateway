package quota

import "sync"

type PlanTier string

const (
	TierFree       PlanTier = "FREE"
	TierPro        PlanTier = "PRO"
	TierEnterprise PlanTier = "ENTERPRISE"
)

type TenantQuota struct {
	mu           sync.Mutex
	TenantID     string
	Tier         PlanTier
	MonthlyLimit int64
	Consumed     int64
}

func NewTenantQuota(id string, tier PlanTier, limit int64) *TenantQuota {
	return &TenantQuota{TenantID: id, Tier: tier, MonthlyLimit: limit}
}
