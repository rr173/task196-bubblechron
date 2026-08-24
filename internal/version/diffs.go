package version

import (
	"fmt"
	"sort"
	"time"

	"task196-bubblechron/internal/model"
)

// timeFormat 快照时间戳格式。
const timeFormat = time.RFC3339

// LayerDiff 单层在两个版本间的差异。
type LayerDiff struct {
	Seq        int     `json:"seq"`
	SliceID    string  `json:"slice_id"`
	V1AgeMinKA float64 `json:"v1_age_min_ka"`
	V1AgeMaxKA float64 `json:"v1_age_max_ka"`
	V2AgeMinKA float64 `json:"v2_age_min_ka"`
	V2AgeMaxKA float64 `json:"v2_age_max_ka"`
	DeltaMinKA float64 `json:"delta_min_ka"`
	DeltaMaxKA float64 `json:"delta_max_ka"`
}

// VersionDiff 两个剖面版本之间的层估计差异。
type VersionDiff struct {
	CoreID        string       `json:"core_id"`
	FromVersion   int          `json:"from_version"`
	ToVersion     int          `json:"to_version"`
	LayerChanges  []*LayerDiff `json:"layer_changes"`
	ChangedLayers int          `json:"changed_layers"`
	AddedLayers   int          `json:"added_layers"`
	RemovedLayers int          `json:"removed_layers"`
}

// DiffVersions 对比同一冰芯两个版本剖面的层估计。
// 返回 nil 表示版本不存在或两版本相同。
func (s *Service) DiffVersions(coreID string, fromVer, toVer int) (*VersionDiff, error) {
	profiles, err := s.st.ListProfilesByCore(coreID)
	if err != nil {
		return nil, err
	}
	var from, to *model.ChronologyProfile
	for _, p := range profiles {
		if p.Version == fromVer {
			from = p
		}
		if p.Version == toVer {
			to = p
		}
	}
	if from == nil || to == nil {
		return nil, model.NewNotFound("剖面版本", fmt.Sprintf("%d/%d", fromVer, toVer))
	}
	fromLayers, err := s.st.ListLayersByProfile(from.ID)
	if err != nil {
		return nil, err
	}
	toLayers, err := s.st.ListLayersByProfile(to.ID)
	if err != nil {
		return nil, err
	}
	bySeq := map[int]*model.LayerEstimate{}
	for _, l := range toLayers {
		bySeq[l.Seq] = l
	}
	diff := &VersionDiff{CoreID: coreID, FromVersion: fromVer, ToVersion: toVer}
	for _, l := range fromLayers {
		t, ok := bySeq[l.Seq]
		if !ok {
			// 旧版本中的该层在新版本中已消失，计入移除。
			diff.RemovedLayers++
			continue
		}
		delete(bySeq, l.Seq)
		if l.AgeMinKA != t.AgeMinKA || l.AgeMaxKA != t.AgeMaxKA {
			diff.LayerChanges = append(diff.LayerChanges, &LayerDiff{
				Seq:        l.Seq,
				SliceID:    l.SliceID,
				V1AgeMinKA: l.AgeMinKA,
				V1AgeMaxKA: l.AgeMaxKA,
				V2AgeMinKA: t.AgeMinKA,
				V2AgeMaxKA: t.AgeMaxKA,
				DeltaMinKA: t.AgeMinKA - l.AgeMinKA,
				DeltaMaxKA: t.AgeMaxKA - l.AgeMaxKA,
			})
		}
	}
	// bySeq 中剩余的是新版本独有、旧版本缺失的层，计入新增。
	diff.AddedLayers = len(bySeq)
	sort.Slice(diff.LayerChanges, func(i, j int) bool { return diff.LayerChanges[i].Seq < diff.LayerChanges[j].Seq })
	diff.ChangedLayers = len(diff.LayerChanges)
	return diff, nil
}

// FormatDiff 生成人类可读的差异描述（自检/日志用）。
func FormatDiff(d *VersionDiff) string {
	if d == nil {
		return "版本对比无结果"
	}
	return fmt.Sprintf("版本 %d → %d：变更 %d 层、新增 %d 层、移除 %d 层",
		d.FromVersion, d.ToVersion, d.ChangedLayers, d.AddedLayers, d.RemovedLayers)
}
