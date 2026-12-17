package shadow

import "testing"

func TestShadowPoolAndDiff(t *testing.T) {
	disp := NewAsyncDispatcher(1)
	if !disp.Enqueue(ShadowJob{Method: "POST", Path: "/v1/settle"}) {
		t.Fatal("expected first job to enqueue")
	}
	if disp.Enqueue(ShadowJob{Method: "POST", Path: "/v1/settle"}) {
		t.Fatal("expected overflow job to drop without blocking")
	}
	diff := CompareResponses(200, 500, 12, 48)
	if diff.StatusMatch || diff.LatencyDeltaMs != 36 {
		t.Fatalf("unexpected diff: %+v", diff)
	}
}
