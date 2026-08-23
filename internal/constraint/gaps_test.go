package constraint

import (
	"math"
	"testing"

	"task196-bubblechron/internal/model"
)

func TestDetectGapsCalculatesMaximumAgeDelta(t *testing.T) {
	a := &model.Slice{ID: "a", TopDepthCM: 0, BottomDepthCM: 10}
	b := &model.Slice{ID: "b", TopDepthCM: 15, BottomDepthCM: 20}
	gaps := DetectGaps([]*model.Slice{a, b}, 2)
	if len(gaps) != 1 || gaps[0].SizeCM != 5 || gaps[0].MaxAgeDeltaKA != 2.5 {
		t.Fatalf("unexpected gaps: %#v", gaps)
	}
	if got := RateUpperBound(1, 0); !math.IsInf(got, 1) {
		t.Fatalf("RateUpperBound with no floor = %v, want +Inf", got)
	}
}
