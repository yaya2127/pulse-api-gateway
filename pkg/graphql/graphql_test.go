package graphql

import "testing"

func TestDepthAnalyzer(t *testing.T) {
	analyzer := NewDepthAnalyzer(5)
	q := "{ user { profile { posts { comments { author { id } } } } } }"
	d := analyzer.AnalyzeDepth(q)
	if d != 6 {
		t.Fatalf("expected depth 6, got %d", d)
	}
}
