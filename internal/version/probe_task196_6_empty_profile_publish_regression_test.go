package version_test

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug06_EmptyProfilePublishReturnsDomainError(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("empty-publish-core", "site-a", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateProfileStatus(profile.ID, model.ProfileStatusPending, model.ProfileStatusInferred); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Version.Publish(profile.ID); err == nil {
		t.Fatal("publishing an empty profile must return an error")
	}
}
