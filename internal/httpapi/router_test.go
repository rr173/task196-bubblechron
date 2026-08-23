package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func TestHealthRouteIsMountedOnRealHandler(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	res := httptest.NewRecorder()
	NewHandler(service.NewApp(st)).ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", res.Code)
	}
	if got := res.Header().Get("Content-Type"); got == "" {
		t.Fatal("health response must declare content type")
	}
}
