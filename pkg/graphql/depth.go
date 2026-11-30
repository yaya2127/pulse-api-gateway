package graphql

type DepthAnalyzer struct {
	maxDepth int
}

func NewDepthAnalyzer(maxDepth int) *DepthAnalyzer {
	return &DepthAnalyzer{maxDepth: maxDepth}
}

func (a *DepthAnalyzer) AnalyzeDepth(query string) int {
	depth := 0
	current := 0
	for _, ch := range query {
		if ch == '{' {
			current++
			if current > depth {
				depth = current
			}
		} else if ch == '}' {
			if current > 0 {
				current--
			}
		}
	}
	return depth
}
