package service

import (
	"path/filepath"
	"testing"
)

func TestBug01_ObservationLookupDoesNotPanic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "icechron.db")
	report, err := RunSmokeTest(path)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Passed || !report.IdempotentObs {
		t.Fatalf("smoke report did not preserve idempotency: %#v", report)
	}
}
