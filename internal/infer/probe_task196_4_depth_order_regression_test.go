package infer_test

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug04_InferenceReturnsLayersInDepthOrder(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("order-core", "site-a", 0, 30)
	if err != nil {
		t.Fatal(err)
	}
	for i, top := range []float64{0, 10, 20} {
		sl, err := app.Sample.CreateSlice(core.ID, i+1, top, top+10)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Sample.TransitionSlice(sl.ID, model.SliceStatusAccepted); err != nil {
			t.Fatal(err)
		}
		if _, _, err := app.Sample.RecordObservation(sl.ID, int64(100-i*10), 1, 1, 1, -30); err != nil {
			t.Fatal(err)
		}
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	_, result, err := app.RunInference(profile.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Layers) != 3 || result.Layers[0].DepthTopCM >= result.Layers[1].DepthTopCM || result.Layers[1].DepthTopCM >= result.Layers[2].DepthTopCM {
		t.Fatalf("layers are not depth ordered: %#v", result.Layers)
	}
}
