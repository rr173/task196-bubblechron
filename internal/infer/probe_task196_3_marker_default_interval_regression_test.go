package infer_test

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug03_ExactMarkerUsesConfiguredUncertainty(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("marker-core", "site-a", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	slice, err := app.Sample.CreateSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Sample.TransitionSlice(slice.ID, model.SliceStatusAccepted); err != nil {
		t.Fatal(err)
	}
	if _, _, err := app.Sample.RecordObservation(slice.ID, 100, 1, 1, 1, -30); err != nil {
		t.Fatal(err)
	}
	marker, err := app.Constraint.CreateMarker(core.ID, 5, 1.6, 1.6, 1.6, "layer-count")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Constraint.TransitionMarker(marker.ID, model.MarkerStatusLocked); err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	_, result, err := app.RunInference(profile.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	if result.Summary.Blocking != 0 {
		t.Fatalf("exact marker was not widened by configured uncertainty: %#v", result.Conflicts)
	}
}
