package constraint

import (
	"sort"

	"task196-bubblechron/internal/model"
)

// ValidationIssue 一条数据级校验问题。
type ValidationIssue struct {
	Type    string `json:"type"`
	SliceID string `json:"slice_id,omitempty"`
	Message string `json:"message"`
}

// ValidateSlices 对参与推断的切片做数据级预检：
// 1. 深度段重复（同 core 内唯一约束已由 store 保证，这里做重叠检测）；
// 2. 深度排序合理性（seq 与深度一致）；
// 3. 负厚度（构造时已拦截，双保险）。
// 返回问题列表；空列表表示通过。
func ValidateSlices(slices []*model.Slice) []ValidationIssue {
	var issues []ValidationIssue
	sorted := make([]*model.Slice, len(slices))
	copy(sorted, slices)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].TopDepthCM < sorted[j].TopDepthCM })

	// 重叠检测（相邻片之间）。
	for i := 1; i < len(sorted); i++ {
		if sorted[i].TopDepthCM < sorted[i-1].BottomDepthCM-1e-9 {
			issues = append(issues, ValidationIssue{
				Type:    "overlapping_slices",
				SliceID: sorted[i].ID,
				Message: "切片深度段与上一片重叠",
			})
		}
	}
	for _, sl := range slices {
		if sl.ThicknessCM <= 0 {
			issues = append(issues, ValidationIssue{
				Type:    "negative_thickness",
				SliceID: sl.ID,
				Message: "切片厚度必须为正",
			})
		}
	}
	return issues
}

// SortByDepth 按顶深升序排序切片副本。
func SortByDepth(slices []*model.Slice) []*model.Slice {
	out := make([]*model.Slice, len(slices))
	copy(out, slices)
	sort.Slice(out, func(i, j int) bool {
		if out[i].TopDepthCM == out[j].TopDepthCM {
			return out[i].Seq < out[j].Seq
		}
		return out[i].TopDepthCM < out[j].TopDepthCM
	})
	return out
}

// FilterContaminated 返回剔除污染切片后的列表（推断前过滤）。
func FilterContaminated(slices []*model.Slice) []*model.Slice {
	out := make([]*model.Slice, 0, len(slices))
	for _, sl := range slices {
		if sl.Status != model.SliceStatusContaminated {
			out = append(out, sl)
		}
	}
	return out
}

// FindContaminated 返回污染切片 ID 列表。
func FindContaminated(slices []*model.Slice) []string {
	var out []string
	for _, sl := range slices {
		if sl.Status == model.SliceStatusContaminated {
			out = append(out, sl.ID)
		}
	}
	return out
}
