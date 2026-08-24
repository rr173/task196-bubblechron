package infer_test

import (
	"strings"
	"testing"

	"task196-bubblechron/internal/infer"
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug08_CheckpointSurvivesTaskReload(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("resume-core", "site-a", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	task := model.NewInferenceTask(profile.ID, "{}")
	task.ID = "resume-task"
	if err := st.CreateInferenceTask(task); err != nil {
		t.Fatal(err)
	}
	manager := infer.NewTaskManager(st)
	if err := manager.SaveCheckpoint(task.ID, &infer.ResumeState{Phase: "layers", ProcessedSeq: 7, GlobalMinKA: 2.5}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := st.GetInferenceTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reloaded.ResumeState, `"processed_seq":7`) {
		t.Fatalf("checkpoint was not persisted: %s", reloaded.ResumeState)
	}
}
