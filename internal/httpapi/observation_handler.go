package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// observationRequest 写入观测请求体。
type observationRequest struct {
	BubbleCount  int64   `json:"bubble_count"`
	DensityGCM3  float64 `json:"density_g_cm3"`
	GasVolumeML  float64 `json:"gas_volume_ml"`
	PressureMbar float64 `json:"pressure_mbar"`
	TempC        float64 `json:"temp_c"`
}

// recordObservation POST /api/slices/{id}/observations：写入气泡观测（指纹幂等）。
func (h *Handler) recordObservation(w http.ResponseWriter, r *http.Request) {
	var req observationRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	obs, dup, err := h.app.Sample.RecordObservation(
		r.PathValue("id"), req.BubbleCount, req.DensityGCM3, req.GasVolumeML, req.PressureMbar, req.TempC)
	if err != nil {
		writeErr(w, err)
		return
	}
	status := http.StatusCreated
	if dup {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"observation": obs, "duplicate": dup})
}

// listObservations GET /api/slices/{id}/observations：列出切片全部观测。
func (h *Handler) listObservations(w http.ResponseWriter, r *http.Request) {
	obs, err := h.app.Sample.ListObservations(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"observations": obs, "count": len(obs)})
}
