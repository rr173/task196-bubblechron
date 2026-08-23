package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// createSliceRequest 创建切片请求体。
type createSliceRequest struct {
	Seq   int     `json:"seq"`
	TopCM float64 `json:"top_depth_cm"`
	Bottom float64 `json:"bottom_depth_cm"`
}

// createSlice POST /api/cores/{id}/slices：登记切片。
func (h *Handler) createSlice(w http.ResponseWriter, r *http.Request) {
	var req createSliceRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	sl, err := h.app.Sample.CreateSlice(r.PathValue("id"), req.Seq, req.TopCM, req.Bottom)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sl)
}

// listSlices GET /api/cores/{id}/slices：列出某冰芯全部切片。
func (h *Handler) listSlices(w http.ResponseWriter, r *http.Request) {
	slices, err := h.app.Sample.ListSlices(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slices": slices, "count": len(slices)})
}

// getSlice GET /api/slices/{id}：查询切片。
func (h *Handler) getSlice(w http.ResponseWriter, r *http.Request) {
	sl, err := h.app.Sample.GetSlice(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sl)
}

// transitionSliceRequest PATCH /api/slices/{id}/status 请求体。
type transitionSliceRequest struct {
	To string `json:"to"`
}

// transitionSlice PATCH /api/slices/{id}/status：切片状态流转（含污染标记）。
func (h *Handler) transitionSlice(w http.ResponseWriter, r *http.Request) {
	var req transitionSliceRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	sl, err := h.app.Sample.TransitionSlice(r.PathValue("id"), model.SliceStatus(req.To))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sl)
}
