package graphql

type CostCalculator struct {
	defaultFieldCost int
	maxAllowedCost   int
}

func NewCostCalculator(fieldCost, maxCost int) *CostCalculator {
	return &CostCalculator{defaultFieldCost: fieldCost, maxAllowedCost: maxCost}
}

func (c *CostCalculator) CalculateSimpleCost(fieldCount int) int {
	return fieldCount * c.defaultFieldCost
}
