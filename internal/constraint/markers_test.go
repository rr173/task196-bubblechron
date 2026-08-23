package constraint

import (
	"testing"

	"task196-bubblechron/internal/model"
)

func TestBuildAnchorsAppliesDefaultInterval(t *testing.T) {
	marker, err := model.NewAgeMarker("core-1", 10, 20, 20, 20, "layer-count")
	if err != nil {
		t.Fatal(err)
	}
	anchors, conflict, err := BuildAnchors([]*model.AgeMarker{marker}, 0.5)
	if err != nil || conflict != nil {
		t.Fatalf("BuildAnchors() = conflict %v, err %v", conflict, err)
	}
	if len(anchors) != 1 || anchors[0].LowerKA != 19.5 || anchors[0].UpperKA != 20.5 {
		t.Fatalf("unexpected default interval: %#v", anchors)
	}
}

func TestBuildAnchorsDetectsReversedAgeIntervals(t *testing.T) {
	shallow, err := model.NewAgeMarker("core-1", 10, 40, 39, 41, "ash")
	if err != nil {
		t.Fatal(err)
	}
	deep, err := model.NewAgeMarker("core-1", 20, 10, 9, 11, "ash")
	if err != nil {
		t.Fatal(err)
	}
	_, conflict, err := BuildAnchors([]*model.AgeMarker{shallow, deep}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if conflict == nil || conflict.Type != model.ConflictReversedMarker {
		t.Fatalf("expected reversed marker conflict, got %#v", conflict)
	}
}
