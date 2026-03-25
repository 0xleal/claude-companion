package coverage

import (
	"testing"
)

func TestMergeRanges_NoOverlap(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 50}, {Start: 100, End: 150}}
	merged := MergeRanges(ranges)
	if len(merged) != 2 {
		t.Fatalf("expected 2 ranges, got %d", len(merged))
	}
}

func TestMergeRanges_Overlapping(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 100}, {Start: 50, End: 200}}
	merged := MergeRanges(ranges)
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged range, got %d", len(merged))
	}
	if merged[0].Start != 1 || merged[0].End != 200 {
		t.Fatalf("expected {1, 200}, got {%d, %d}", merged[0].Start, merged[0].End)
	}
}

func TestMergeRanges_Adjacent(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 100}, {Start: 101, End: 200}}
	merged := MergeRanges(ranges)
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged range, got %d", len(merged))
	}
}

func TestMergeRanges_Subset(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 200}, {Start: 50, End: 100}}
	merged := MergeRanges(ranges)
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged range, got %d", len(merged))
	}
	if merged[0].End != 200 {
		t.Fatalf("expected end=200, got %d", merged[0].End)
	}
}

func TestCoverage(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 100}, {Start: 200, End: 300}}
	pct := Coverage(ranges, 500)
	if pct < 0.39 || pct > 0.41 {
		t.Fatalf("expected ~0.40, got %f", pct)
	}
}

func TestCoverage_Full(t *testing.T) {
	ranges := []LineRange{{Start: 1, End: 500}}
	pct := Coverage(ranges, 500)
	if pct != 1.0 {
		t.Fatalf("expected 1.0, got %f", pct)
	}
}

func TestCoverage_Empty(t *testing.T) {
	pct := Coverage(nil, 500)
	if pct != 0.0 {
		t.Fatalf("expected 0.0, got %f", pct)
	}
}
