package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// createMarkerRequest 创建年龄标记请求体。
type createMarkerRequest struct {
	DepthCM    float64 `json:"depth_cm"`
	AgeKA      float64 `json:"age_ka"`
	LowerKA    float64 `json:"age_lower_ka"`
	UpperKA    float64 `json:"age_upper_ka"`
	Source     string  `json:"source"`
}

// createMarker POST /api/cores/{id}/markers：登记年龄标记。
func (h *Handler) createMarker(w http.ResponseWriter, r *http.Request) {
	var req createMarkerRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	m, err := h.app.Constraint.CreateMarker(
		r.PathValue("id"), req.DepthCM, req.AgeKA, req.LowerKA, req.UpperKA, req.Source)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// listMarkers GET /api/cores/{id}/markers：列出某冰芯全部标记。
func (h *Handler) listMarkers(w http.ResponseWriter, r *http.Request) {
	markers, err := h.app.Constraint.ListMarkers(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"markers": markers, "count": len(markers)})
}

// transitionMarkerRequest PATCH /api/markers/{id}/status 请求体。
type transitionMarkerRequest struct {
	To string `json:"to"`
}

// transitionMarker PATCH /api/markers/{id}/status：标记状态流转（锁定/撤销）。
func (h *Handler) transitionMarker(w http.ResponseWriter, r *http.Request) {
	var req transitionMarkerRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	m, err := h.app.Constraint.TransitionMarker(r.PathValue("id"), model.MarkerStatus(req.To))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
