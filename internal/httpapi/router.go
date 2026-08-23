package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/service"
)

// API 路由前缀。
const apiPrefix = "/api"

// Handler 聚合 HTTP 处理器。
type Handler struct {
	app *service.App
	mux *http.ServeMux
}

// NewHandler 构造 HTTP 处理器并注册全部路由。
func NewHandler(app *service.App) *Handler {
	h := &Handler{app: app, mux: http.NewServeMux()}
	h.registerRoutes()
	return h
}

// ServeHTTP 实现 http.Handler。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

// registerRoutes 注册全部路由（26 个可访问 API）。
func (h *Handler) registerRoutes() {
	// 冰芯。
	h.mux.HandleFunc("POST "+apiPrefix+"/cores", h.createCore)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores", h.listCores)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}", h.getCore)
	h.mux.HandleFunc("PATCH "+apiPrefix+"/cores/{id}/status", h.transitionCore)

	// 切片。
	h.mux.HandleFunc("POST "+apiPrefix+"/cores/{id}/slices", h.createSlice)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/slices", h.listSlices)
	h.mux.HandleFunc("GET "+apiPrefix+"/slices/{id}", h.getSlice)
	h.mux.HandleFunc("PATCH "+apiPrefix+"/slices/{id}/status", h.transitionSlice)

	// 观测。
	h.mux.HandleFunc("POST "+apiPrefix+"/slices/{id}/observations", h.recordObservation)
	h.mux.HandleFunc("GET "+apiPrefix+"/slices/{id}/observations", h.listObservations)

	// 标记。
	h.mux.HandleFunc("POST "+apiPrefix+"/cores/{id}/markers", h.createMarker)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/markers", h.listMarkers)
	h.mux.HandleFunc("PATCH "+apiPrefix+"/markers/{id}/status", h.transitionMarker)

	// 剖面。
	h.mux.HandleFunc("POST "+apiPrefix+"/cores/{id}/profiles", h.createProfile)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/profiles", h.listProfiles)
	h.mux.HandleFunc("GET "+apiPrefix+"/profiles/{id}", h.getProfile)
	h.mux.HandleFunc("GET "+apiPrefix+"/profiles/{id}/layers", h.getProfileLayers)
	h.mux.HandleFunc("GET "+apiPrefix+"/profiles/{id}/conflicts", h.getProfileConflicts)

	// 推断与发布。
	h.mux.HandleFunc("POST "+apiPrefix+"/profiles/{id}/infer", h.runInference)
	h.mux.HandleFunc("POST "+apiPrefix+"/profiles/{id}/publish", h.publishProfile)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/chronology", h.getChronology)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/diff", h.diffVersions)

	// 任务、统计与健康。
	h.mux.HandleFunc("GET "+apiPrefix+"/tasks/{id}", h.getTask)
	h.mux.HandleFunc("GET "+apiPrefix+"/cores/{id}/stats", h.getCoreStats)
	h.mux.HandleFunc("GET "+apiPrefix+"/summary", h.getSummary)
	h.mux.HandleFunc("GET "+apiPrefix+"/health", h.health)
}
