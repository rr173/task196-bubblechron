package httpapi

import (
	"net/http"
	"strconv"

	"task196-bubblechron/internal/model"
)

// inferRequest 触发推断请求体（参数可选）。
type inferRequest struct {
	Params *model.InferParams `json:"params,omitempty"`
}

// runInference POST /api/profiles/{id}/infer：对剖面执行单调年代推断。
// 返回任务 ID、层估计与冲突摘要；存在阻塞冲突时仍返回 200，状态体现为 conflict。
func (h *Handler) runInference(w http.ResponseWriter, r *http.Request) {
	var req inferRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	params := model.DefaultInferParams()
	if req.Params != nil {
		params = *req.Params
	}
	profileID := r.PathValue("id")
	taskID, result, err := h.app.RunInference(profileID, params)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"task_id":  taskID,
		"profile":  result.Profile,
		"summary":  result.Summary,
		"layers":   result.Layers,
		"conflicts": result.Conflicts,
	})
}

// getTask GET /api/tasks/{id}：查询推断任务状态与游标。
func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	task, err := h.app.Store.GetInferenceTask(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// atoiDefault 解析查询参数，非法回退默认值。
func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
