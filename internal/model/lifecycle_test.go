package model

import "testing"

func TestLifecycleTransitionsPreservePublishedAndIncorporatedStates(t *testing.T) {
	if ValidCoreTransitions(CoreStatusArchived)[CoreStatusRegistered] {
		t.Fatal("archived core must not transition")
	}
	if !ValidSliceTransitions(SliceStatusContaminated)[SliceStatusAccepted] {
		t.Fatal("contaminated slice should be recoverable")
	}
	if ValidSliceTransitions(SliceStatusIncorporated)[SliceStatusAccepted] {
		t.Fatal("incorporated slice must be frozen")
	}
	if ValidProfileTransitions(ProfileStatusPublished)[ProfileStatusConflict] {
		t.Fatal("published profile must be frozen")
	}
}

func TestObservationValidationAndBubbleIndex(t *testing.T) {
	if _, err := NewObservation("slice-1", -1, 0.8, 1, 2, -30); err == nil {
		t.Fatal("negative bubble count must be rejected")
	}
	o, err := NewObservation("slice-1", 80, 0.8, 1, 2, -30)
	if err != nil {
		t.Fatal(err)
	}
	if got := o.BubbleIndex(); got != 100 {
		t.Fatalf("BubbleIndex() = %v, want 100", got)
	}
}
