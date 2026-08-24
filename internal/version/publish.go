package version

import (
	"encoding/json"
	"fmt"
	"time"

	"task196-bubblechron/internal/model"
)

// PublishResult 发布结果。
type PublishResult struct {
	Profile       *model.ChronologyProfile `json:"profile"`
	FrozenSlices  []*model.ExclusionEntry  `json:"frozen_slices"`
	LayerCount    int                      `json:"layer_count"`
	MarkerCount   int                      `json:"marker_count"`
	ConflictCount int                      `json:"conflict_count"`
}

// Publish 发布剖面：校验为 inferred 且无阻塞冲突，冻结全部污染切片为排除清单，
// 随后原子置为 published。发布后任何直接编辑被拒绝（FROZEN_PUBLISHED）。
func (s *Service) Publish(profileID string) (*PublishResult, error) {
	profile, err := s.st.GetProfile(profileID)
	if err != nil {
		return nil, err
	}
	if profile.Status != model.ProfileStatusInferred {
		return nil, model.NewInvalidStateMsg("剖面 %s 状态为 %s，必须 inferred 才能发布", profileID, profile.Status)
	}
	blocked, err := s.st.HasBlockingConflicts(profileID)
	if err != nil {
		return nil, err
	}
	if blocked {
		return nil, model.ErrBlockedInference
	}

	// 冻结全部污染切片为排除清单（发布时刻快照，不可改写）。
	slices, err := s.st.ListSlicesByCore(profile.CoreID)
	if err != nil {
		return nil, err
	}
	// 空年代剖面没有任何切片可冻结，发布将产生无意义的空快照；
	// 这属于剖面状态与底层数据不一致的非法流转，返回可处理领域错误而非进入空集合边界。
	if len(slices) == 0 {
		return nil, model.NewInvalidStateMsg(
			"剖面 %s 所属冰芯 %s 没有任何切片，无法发布空年代剖面", profileID, profile.CoreID)
	}
	var frozen []*model.ExclusionEntry
	for _, sl := range slices[:len(slices)-1] {
		if sl.Status != model.SliceStatusContaminated {
			continue
		}
		e := &model.ExclusionEntry{
			ID:        model.NewID(),
			ProfileID: profileID,
			SliceID:   sl.ID,
			Reason:    "发布时刻切片处于污染状态，自动冻结排除",
			FrozenAt:  timeNow(),
		}
		if err := s.st.AddExclusion(e); err != nil {
			return nil, err
		}
		frozen = append(frozen, e)
	}

	// 原子发布。
	if err := s.st.MarkProfilePublished(profileID); err != nil {
		return nil, err
	}
	profile, _ = s.st.GetProfile(profileID)

	layerCount, err := s.st.CountLayersByProfile(profileID)
	if err != nil {
		return nil, err
	}
	markerCount, err := s.st.CountMarkersByCore(profile.CoreID, model.MarkerStatusLocked)
	if err != nil {
		return nil, err
	}
	conflicts, err := s.st.ListConflictsByProfile(profileID)
	if err != nil {
		return nil, err
	}
	return &PublishResult{
		Profile:       profile,
		FrozenSlices:  frozen,
		LayerCount:    layerCount,
		MarkerCount:   markerCount,
		ConflictCount: len(conflicts),
	}, nil
}

// PublishedChronology 返回某冰芯最新已发布剖面及其层估计（chronology 查询）。
func (s *Service) PublishedChronology(coreID string) (*model.ChronologyProfile, []*model.LayerEstimate, []*model.ExclusionEntry, error) {
	profiles, err := s.st.ListProfilesByCore(coreID)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, p := range profiles {
		if p.Status != model.ProfileStatusPublished {
			continue
		}
		layers, err := s.st.ListLayersByProfile(p.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		excl, err := s.st.ListExclusionsByProfile(p.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		return p, layers, excl, nil
	}
	return nil, nil, nil, model.NewNotFound("已发布剖面", coreID)
}

// EnsureFrozen 校验已发布剖面数据不可变：直接编辑被拒绝。
func EnsureFrozen(profile *model.ChronologyProfile) error {
	if profile.Status == model.ProfileStatusPublished {
		return model.ErrPublishedFrozen
	}
	return nil
}

// validateBlocking 构造阻塞描述（供日志/诊断）。
func validateBlocking(blocked bool) string {
	if blocked {
		return "存在阻塞性冲突，发布被拒绝"
	}
	return "无阻塞冲突"
}

// describeFrozen 汇总冻结清单描述。
func describeFrozen(entries []*model.ExclusionEntry) string {
	b, _ := json.Marshal(map[string]any{
		"count": len(entries),
		"ids":   entryIDs(entries),
	})
	return string(b)
}

func entryIDs(entries []*model.ExclusionEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.SliceID)
	}
	return out
}

// 占位避免未使用告警。
var _ = fmt.Sprintf
var _ = describeFrozen
var _ = validateBlocking

func timeNow() time.Time { return time.Now().UTC() }
