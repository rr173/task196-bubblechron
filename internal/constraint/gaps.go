package constraint

import (
	"encoding/json"
	"fmt"

	"task196-bubblechron/internal/model"
)

// Gap 一段层间缺口：相邻切片之间未被采样覆盖的深度区间。
type Gap struct {
	BeforeSliceID string  `json:"before_slice_id"`
	AfterSliceID  string  `json:"after_slice_id"`
	BeforeBottom  float64 `json:"before_bottom_cm"`
	AfterTop      float64 `json:"after_top_cm"`
	SizeCM        float64 `json:"size_cm"`
	MaxAgeDeltaKA float64 `json:"max_age_delta_ka"`
}

// DetectGaps 扫描排序后的切片列表，找出所有层间缺口。
// minRateCMKA 为最慢积累速率，用于估算缺口最大年龄增量。
func DetectGaps(slices []*model.Slice, minRateCMKA float64) []*Gap {
	var gaps []*Gap
	for i := 1; i < len(slices); i++ {
		prev, cur := slices[i-1], slices[i]
		if cur.TopDepthCM > prev.BottomDepthCM+1e-9 {
			size := cur.TopDepthCM - prev.BottomDepthCM
			gaps = append(gaps, &Gap{
				BeforeSliceID: prev.ID,
				AfterSliceID:  cur.ID,
				BeforeBottom:  prev.BottomDepthCM,
				AfterTop:      cur.TopDepthCM,
				SizeCM:        size,
				MaxAgeDeltaKA: RateUpperBound(size, minRateCMKA),
			})
		}
	}
	return gaps
}

// GapConflicts 把超阈值缺口转为 gap_excessive 冲突。
func GapConflicts(profileID string, gaps []*Gap, maxGapUncertaintyKA float64) []*model.Conflict {
	var out []*model.Conflict
	for _, g := range gaps {
		if g.MaxAgeDeltaKA > maxGapUncertaintyKA {
			detail, _ := json.Marshal(map[string]any{
				"gap_cm":           g.SizeCM,
				"max_age_delta_ka": g.MaxAgeDeltaKA,
				"threshold_ka":     maxGapUncertaintyKA,
			})
			out = append(out, model.NewConflict(
				profileID,
				model.ConflictGapExcessive,
				fmt.Sprintf("层间缺口 %.2fcm 对应的最大年龄增量 %.2f ka 超过阈值 %.2f ka，年代不确定性过大",
					g.SizeCM, g.MaxAgeDeltaKA, maxGapUncertaintyKA),
				[]string{g.BeforeSliceID, g.AfterSliceID},
				nil,
				string(detail),
			))
		}
	}
	return out
}

// MinDepthTop 返回排序后首片的顶深；无切片返回 0。
func MinDepthTop(slices []*model.Slice) float64 {
	if len(slices) == 0 {
		return 0
	}
	return slices[0].TopDepthCM
}

// MaxDepthBottom 返回排序后末片的底深；无切片返回 0。
func MaxDepthBottom(slices []*model.Slice) float64 {
	if len(slices) == 0 {
		return 0
	}
	return slices[len(slices)-1].BottomDepthCM
}
