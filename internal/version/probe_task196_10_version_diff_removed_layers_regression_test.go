package version_test

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug10_VersionDiffReportsRemovedLayers(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("diff-core", "site-a", 0, 30)
	if err != nil {
		t.Fatal(err)
	}
	p1, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	p2, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ReplaceLayerEstimates(p1.ID, []*model.LayerEstimate{{ProfileID: p1.ID, SliceID: "a", Seq: 1, AgeMinKA: 1, AgeMaxKA: 2}, {ProfileID: p1.ID, SliceID: "b", Seq: 2, AgeMinKA: 2, AgeMaxKA: 3}}); err != nil {
		t.Fatal(err)
	}
	if err := st.ReplaceLayerEstimates(p2.ID, []*model.LayerEstimate{{ProfileID: p2.ID, SliceID: "a", Seq: 1, AgeMinKA: 1, AgeMaxKA: 2}}); err != nil {
		t.Fatal(err)
	}
	diff, err := app.Version.DiffVersions(core.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if diff.RemovedLayers != 1 {
		t.Fatalf("removed layers = %d, want 1", diff.RemovedLayers)
	}
}
