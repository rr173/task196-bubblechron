package httpapi

import (
	"net/http"

	"task196-bubblechron/internal/model"
)

// coreStats 单冰芯统计。
type coreStats struct {
	CoreID        string `json:"core_id"`
	Slices        int    `json:"slices"`
	Observations  int    `json:"observations"`
	Markers       int    `json:"markers"`
	LockedMarkers int    `json:"locked_markers"`
	Profiles      int    `json:"profiles"`
	Published     int    `json:"published"`
	Contaminated  int    `json:"contaminated"`
	Layers        int    `json:"layers"`
}

// getCoreStats GET /api/cores/{id}/stats：冰芯级统计。
func (h *Handler) getCoreStats(w http.ResponseWriter, r *http.Request) {
	coreID := r.PathValue("id")
	if _, err := h.app.Sample.GetCore(coreID); err != nil {
		writeErr(w, err)
		return
	}
	st := &coreStats{CoreID: coreID}

	slices, err := h.app.Sample.ListSlices(coreID)
	if err != nil {
		writeErr(w, err)
		return
	}
	st.Slices = len(slices)
	for _, sl := range slices {
		if sl.Status == model.SliceStatusContaminated {
			st.Contaminated++
		}
		if has, err := h.app.Sample.HasObservation(sl.ID); err == nil && has {
			st.Observations++
		}
	}
	markers, err := h.app.Constraint.ListMarkers(coreID)
	if err != nil {
		writeErr(w, err)
		return
	}
	st.Markers = len(markers)
	st.LockedMarkers, _ = h.app.Store.CountMarkersByCore(coreID, model.MarkerStatusLocked)
	profiles, err := h.app.Version.ListProfiles(coreID)
	if err != nil {
		writeErr(w, err)
		return
	}
	st.Profiles = len(profiles)
	for _, p := range profiles {
		if p.Status == model.ProfileStatusPublished {
			st.Published++
		}
		layers, _ := h.app.Store.CountLayersByProfile(p.ID)
		st.Layers += layers
	}
	writeJSON(w, http.StatusOK, st)
}

// summary 全局统计。
type summary struct {
	Cores         int `json:"cores"`
	Slices        int `json:"slices"`
	Observations  int `json:"observations"`
	Markers       int `json:"markers"`
	Profiles      int `json:"profiles"`
	Published     int `json:"published_profiles"`
	InferenceTasks int `json:"inference_tasks"`
}

// getSummary GET /api/summary：全局统计。
func (h *Handler) getSummary(w http.ResponseWriter, _ *http.Request) {
	s := &summary{}
	cores, err := h.app.Sample.ListCores()
	if err != nil {
		writeErr(w, err)
		return
	}
	s.Cores = len(cores)
	for _, c := range cores {
		n, _ := h.app.Store.CountSlicesByCore(c.ID)
		s.Slices += n
		markers, _ := h.app.Constraint.ListMarkers(c.ID)
		s.Markers += len(markers)
		profiles, _ := h.app.Version.ListProfiles(c.ID)
		s.Profiles += len(profiles)
		for _, p := range profiles {
			if p.Status == model.ProfileStatusPublished {
				s.Published++
			}
		}
	}
	s.Observations, _ = h.app.Store.CountObservations()
	writeJSON(w, http.StatusOK, s)
}

// health GET /api/health：健康检查。
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "task196-bubblechron",
		"api":     apiPrefix,
	})
}
