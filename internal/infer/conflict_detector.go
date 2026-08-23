package infer

import (
	"encoding/json"
	"fmt"

	"task196-bubblechron/internal/model"
)

// DetectContaminatedParticipation 检查污染切片是否参与了推断。
// params.ExcludeContaminated=true 时推断已自动过滤污染片，此冲突仅为提示；
// false 时污染片参与求解，属于需要人工处理的警告。
func DetectContaminatedParticipation(profileID string, slices []*model.Slice, params model.InferParams) []*model.Conflict {
	var out []*model.Conflict
	for _, sl := range slices {
		if sl.Status != model.SliceStatusContaminated {
			continue
		}
		detail, _ := json.Marshal(map[string]any{
			"slice_status":        string(sl.Status),
			"exclude_contaminated": params.ExcludeContaminated,
		})
		out = append(out, model.NewConflict(
			profileID,
			model.ConflictContaminatedParticipate,
			fmt.Sprintf("切片 %s 被标记为污染（%s），是否参与推断取决于推断参数 exclude_contaminated=%v",
				sl.ID, sl.Status, params.ExcludeContaminated),
			[]string{sl.ID},
			nil,
			string(detail),
		))
	}
	return out
}

// MergeConflicts 合并多来源冲突（去重）。
func MergeConflicts(groups ...[]*model.Conflict) []*model.Conflict {
	seen := map[string]bool{}
	var out []*model.Conflict
	for _, group := range groups {
		for _, c := range group {
			key := fmt.Sprintf("%s|%v|%v|%s", c.Type, c.SliceIDs, c.MarkerIDs, c.Description)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, c)
		}
	}
	return out
}

// Summarize 生成冲突摘要（供 API/自检展示）。
type Summary struct {
	Total         int            `json:"total"`
	Blocking      int            `json:"blocking"`
	ByType        map[string]int `json:"by_type"`
	BlockingTypes []string       `json:"blocking_types"`
}

// SummarizeConflicts 统计冲突类型分布。
func SummarizeConflicts(conflicts []*model.Conflict) Summary {
	s := Summary{ByType: map[string]int{}, BlockingTypes: []string{}}
	for _, c := range conflicts {
		s.Total++
		s.ByType[string(c.Type)]++
		if c.Blocking {
			s.Blocking++
			s.BlockingTypes = append(s.BlockingTypes, string(c.Type))
		}
	}
	return s
}

// IsBlocked 判断是否存在阻塞性冲突。
func IsBlocked(conflicts []*model.Conflict) bool {
	for _, c := range conflicts {
		if c.Blocking {
			return true
		}
	}
	return false
}
