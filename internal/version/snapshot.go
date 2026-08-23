package version

import (
	"task196-bubblechron/internal/model"
)

// BuildSnapshot 构造发布剖面的不可变快照（层估计、标记数、排除数的冻结副本）。
// 快照仅用于展示与导出，不提供改写入口。
func (s *Service) BuildSnapshot(profileID string) (*model.SnapshotProfile, error) {
	profile, err := s.st.GetProfile(profileID)
	if err != nil {
		return nil, err
	}
	params, err := model.UnmarshalInferParams(profile.ParamsJSON)
	if err != nil {
		return nil, err
	}
	layers, err := s.st.ListLayersByProfile(profileID)
	if err != nil {
		return nil, err
	}
	markerCount, err := s.st.CountMarkersByCore(profile.CoreID, model.MarkerStatusLocked)
	if err != nil {
		return nil, err
	}
	exclCount, err := s.st.CountExclusionsByProfile(profileID)
	if err != nil {
		return nil, err
	}
	_ = exclCount

	snap := &model.SnapshotProfile{
		ProfileID:   profileID,
		Version:     profile.Version,
		CoreID:      profile.CoreID,
		Params:      params,
		MarkerCount: markerCount,
		Exclusions:  0,
	}
	if profile.PublishedAt != nil {
		snap.PublishedAt = profile.PublishedAt.Format(timeFormat)
	}
	for _, l := range layers {
		snap.Layers = append(snap.Layers, model.SnapshotLayer{
			SliceID:       l.SliceID,
			Seq:           l.Seq,
			DepthTopCM:    l.DepthTopCM,
			DepthBottomCM: l.DepthBottomCM,
			AgeMinKA:      l.AgeMinKA,
			AgeMaxKA:      l.AgeMaxKA,
			RateCMKA:      l.RateCMKA,
			UncertaintyKA: l.UncertaintyKA,
			MonotonicOK:   l.MonotonicOK,
		})
	}
	return snap, nil
}

// ListAllSnapshots 列出某冰芯全部剖面的快照摘要。
func (s *Service) ListAllSnapshots(coreID string) ([]*model.SnapshotProfile, error) {
	profiles, err := s.st.ListProfilesByCore(coreID)
	if err != nil {
		return nil, err
	}
	var out []*model.SnapshotProfile
	for _, p := range profiles {
		snap, err := s.BuildSnapshot(p.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, nil
}

// SummaryView 剖面摘要（API 列表视图）。
type SummaryView struct {
	ProfileID   string `json:"profile_id"`
	Version     int    `json:"version"`
	Status      string `json:"status"`
	LayerCount  int    `json:"layer_count"`
	ConflictNum int    `json:"conflict_count"`
}

// ListSummaryViews 生成冰芯全部剖面的列表摘要。
func (s *Service) ListSummaryViews(coreID string) ([]SummaryView, error) {
	profiles, err := s.st.ListProfilesByCore(coreID)
	if err != nil {
		return nil, err
	}
	var out []SummaryView
	for _, p := range profiles {
		layers, err := s.st.CountLayersByProfile(p.ID)
		if err != nil {
			return nil, err
		}
		conflicts, err := s.st.ListConflictsByProfile(p.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, SummaryView{
			ProfileID:   p.ID,
			Version:     p.Version,
			Status:      string(p.Status),
			LayerCount:  layers,
			ConflictNum: len(conflicts),
		})
	}
	return out, nil
}
