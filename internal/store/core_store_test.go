package store

import (
	"testing"

	"task196-bubblechron/internal/model"
)

func TestCoreStorePersistsAndGuardsStatusTransitions(t *testing.T) {
	st, err := Open(Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	core, err := model.NewCore("core-1", "site-a", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.ID = "core-1"
	if err := st.CreateCore(core); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateCoreStatus(core.ID, model.CoreStatusRegistered, model.CoreStatusCollecting); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetCore(core.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.CoreStatusCollecting {
		t.Fatalf("status = %s, want collecting", got.Status)
	}
	if err := st.UpdateCoreStatus(core.ID, model.CoreStatusRegistered, model.CoreStatusAnalyzing); err != model.ErrInvalidState {
		t.Fatalf("stale transition error = %v, want %v", err, model.ErrInvalidState)
	}
}
