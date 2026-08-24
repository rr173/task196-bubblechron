package version_test

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug05_PublishFreezesEveryContaminatedSlice(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("publish-core", "site-a", 0, 40)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, top := range []float64{0, 10, 20} {
		sl, err := app.Sample.CreateSlice(core.ID, i+1, top, top+10)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, sl.ID)
		if _, err := app.Sample.TransitionSlice(sl.ID, model.SliceStatusAccepted); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := app.Sample.ContaminateSlices(ids, "probe"); err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateProfileStatus(profile.ID, model.ProfileStatusPending, model.ProfileStatusInferred); err != nil {
		t.Fatal(err)
	}
	result, err := app.Version.Publish(profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.FrozenSlices) != 3 {
		t.Fatalf("publish froze %d slices, want 3", len(result.FrozenSlices))
	}
	entries, err := st.ListExclusionsByProfile(profile.ID)
	if err != nil || len(entries) != 3 {
		t.Fatalf("stored exclusions = %d, err=%v, want 3", len(entries), err)
	}
	snapshot, err := app.Version.BuildSnapshot(profile.ID)
	if err != nil || snapshot.Exclusions != 3 {
		t.Fatalf("snapshot exclusions = %d, err=%v, want 3", snapshot.Exclusions, err)
	}
}
