package service_test

import (
	"sync"
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestBug07_OnlyOneInferenceTaskRuns(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	core, _, err := app.Sample.CreateCore("concurrency-core", "site-a", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	sl, err := app.Sample.CreateSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Sample.TransitionSlice(sl.ID, model.SliceStatusAccepted); err != nil {
		t.Fatal(err)
	}
	if _, _, err := app.Sample.RecordObservation(sl.ID, 100, 1, 1, 1, -30); err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, err := app.RunInference(profile.ID, model.DefaultInferParams())
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if successes != 1 {
		t.Fatalf("concurrent callers completed %d inferences, want exactly 1", successes)
	}
}
