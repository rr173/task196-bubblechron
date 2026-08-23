package sample

import (
	"testing"

	"task196-bubblechron/internal/store"
)

func TestBug02_AcceptedSliceKeepsReceivedTimestamp(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	svc := NewService(st)
	core, _, err := svc.CreateCore("timestamp-core", "site-a", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	slice, err := svc.CreateSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TransitionSlice(slice.ID, "accepted"); err != nil {
		t.Fatal(err)
	}
	stored, err := st.GetSlice(slice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ReceivedAt == nil {
		t.Fatal("accepted slice lost its received timestamp")
	}
}
