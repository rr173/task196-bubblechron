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

func TestMarkReceivedRecordsFirstReceivedAt(t *testing.T) {
	sl, err := NewSlice("core-1", 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if sl.ReceivedAt != nil {
		t.Fatalf("新切片 received_at 应为空，实际 %v", *sl.ReceivedAt)
	}
	sl.MarkReceived()
	if sl.Status != SliceStatusAccepted {
		t.Fatalf("status = %s, want accepted", sl.Status)
	}
	if sl.ReceivedAt == nil {
		t.Fatal("首次接收未记录 received_at")
	}
	first := *sl.ReceivedAt

	// 再次接收：首次接收时间必须保留，不覆盖。
	sl.MarkReceived()
	if sl.ReceivedAt == nil || !sl.ReceivedAt.Equal(first) {
		t.Fatalf("重复接收覆盖了首次时间: got %v, want %v", sl.ReceivedAt, first)
	}
}
