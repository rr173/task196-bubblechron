package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// createProfileRequest 创建剖面请求体（参数可选，缺省用默认）。
type createProfileRequest struct {
	Params *model.InferParams `json:"params,omitempty"`
}

// createProfile POST /api/cores/{id}/profiles：创建下一个版本的待推断剖面。
func (h *Handler) createProfile(w http.ResponseWriter, r *http.Request) {
	var req createProfileRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, model.NewInvalidInput("请求体非法：%v", err))
		return
	}
	params := model.DefaultInferParams()
	if req.Params != nil {
		params = *req.Params
	}
	p, err := h.app.Version.CreateProfile(r.PathValue("id"), params)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// listProfiles GET /api/cores/{id}/profiles：列出某冰芯全部剖面。
func (h *Handler) listProfiles(w http.ResponseWriter, r *http.Request) {
	views, err := h.app.Version.ListSummaryViews(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": views, "count": len(views)})
}

// getProfile GET /api/profiles/{id}：查询剖面详情。
func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	p, err := h.app.Version.GetProfile(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// getProfileLayers GET /api/profiles/{id}/layers：列出剖面层估计。
func (h *Handler) getProfileLayers(w http.ResponseWriter, r *http.Request) {
	layers, err := h.app.Version.LayerEstimates(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"layers": layers, "count": len(layers)})
}

// getProfileConflicts GET /api/profiles/{id}/conflicts：列出剖面约束冲突。
func (h *Handler) getProfileConflicts(w http.ResponseWriter, r *http.Request) {
	conflicts, err := h.app.Version.Conflicts(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conflicts": conflicts, "count": len(conflicts)})
}

// publishProfile POST /api/profiles/{id}/publish：发布剖面（冻结排除清单）。
func (h *Handler) publishProfile(w http.ResponseWriter, r *http.Request) {
	result, err := h.app.Version.Publish(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getChronology GET /api/cores/{id}/chronology：最新已发布年代剖面。
func (h *Handler) getChronology(w http.ResponseWriter, r *http.Request) {
	profile, layers, exclusions, err := h.app.Version.PublishedChronology(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"profile":    profile,
		"layers":     layers,
		"exclusions": exclusions,
		"layer_count": len(layers),
	})
}

// diffVersions GET /api/cores/{id}/diff?from=1&to=2：版本差异对比。
func (h *Handler) diffVersions(w http.ResponseWriter, r *http.Request) {
	from := atoiDefault(r.URL.Query().Get("from"), 1)
	to := atoiDefault(r.URL.Query().Get("to"), 2)
	diff, err := h.app.Version.DiffVersions(r.PathValue("id"), from, to)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, diff)
}
