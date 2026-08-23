package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// createCoreRequest 创建冰芯请求体。
type createCoreRequest struct {
	Name   string  `json:"name"`
	Site   string  `json:"site"`
	TopCM  float64 `json:"top_depth_cm"`
	Bottom float64 `json:"bottom_depth_cm"`
}

// createCore POST /api/cores：登记冰芯（同名幂等）。
func (h *Handler) createCore(w http.ResponseWriter, r *http.Request) {
	var req createCoreRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	core, existed, err := h.app.Sample.CreateCore(req.Name, req.Site, req.TopCM, req.Bottom)
	if err != nil {
		writeErr(w, err)
		return
	}
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"core": core, "existed": existed})
}

// listCores GET /api/cores：列出全部冰芯。
func (h *Handler) listCores(w http.ResponseWriter, _ *http.Request) {
	cores, err := h.app.Sample.ListCores()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cores": cores, "count": len(cores)})
}

// getCore GET /api/cores/{id}：查询冰芯。
func (h *Handler) getCore(w http.ResponseWriter, r *http.Request) {
	core, err := h.app.Sample.GetCore(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, core)
}

// transitionCoreRequest PATCH /api/cores/{id}/status 请求体。
type transitionCoreRequest struct {
	To string `json:"to"`
}

// transitionCore PATCH /api/cores/{id}/status：冰芯状态流转。
func (h *Handler) transitionCore(w http.ResponseWriter, r *http.Request) {
	var req transitionCoreRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	core, err := h.app.Sample.TransitionCore(r.PathValue("id"), model.CoreStatus(req.To))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, core)
}
