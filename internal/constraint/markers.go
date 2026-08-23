package constraint

import (
	"encoding/json"
	"fmt"

	"task196-bubblechron/internal/model"
)

// Anchor 一个参与求解的硬锚点：深度 + 年龄区间 + 标记 ID。
type Anchor struct {
	MarkerID string  `json:"marker_id"`
	DepthCM  float64 `json:"depth_cm"`
	AgeKA    float64 `json:"age_ka"`
	LowerKA  float64 `json:"lower_ka"`
	UpperKA  float64 `json:"upper_ka"`
}

// AnchorInterval 返回锚点年龄区间（含默认不确定性半宽）。
func (a *Anchor) AnchorInterval() (float64, float64) {
	return a.LowerKA, a.UpperKA
}

// BuildAnchors 将锁定标记转换为求解锚点，并检测深度-年龄逆序。
// 返回：锚点列表、逆序冲突（首个违规对）、nil。
func BuildAnchors(markers []*model.AgeMarker, defaultHalfWidth float64) ([]*Anchor, *model.Conflict, error) {
	anchors := make([]*Anchor, 0, len(markers))
	for _, m := range markers {
		lo, hi := m.AnchorInterval()
		if m.AgeLowerKA == m.AgeKA && m.AgeUpperKA == m.AgeKA && defaultHalfWidth < 0 {
			// 无显式区间时套用默认不确定性半宽。
			lo = m.AgeKA - defaultHalfWidth
			hi = m.AgeKA + defaultHalfWidth
		}
		if lo < 0 {
			lo = 0
		}
		anchors = append(anchors, &Anchor{
			MarkerID: m.ID,
			DepthCM:  m.DepthCM,
			AgeKA:    m.AgeKA,
			LowerKA:  lo,
			UpperKA:  hi,
		})
	}
	// 深度-年龄单调性：按深度升序，年龄区间必须整体不减。
	for i := 1; i < len(anchors); i++ {
		if anchors[i].UpperKA < anchors[i-1].LowerKA {
			detail, _ := json.Marshal(map[string]any{
				"shallow": map[string]any{"marker_id": anchors[i-1].MarkerID, "depth_cm": anchors[i-1].DepthCM, "interval_ka": []float64{anchors[i-1].LowerKA, anchors[i-1].UpperKA}},
				"deep":    map[string]any{"marker_id": anchors[i].MarkerID, "depth_cm": anchors[i].DepthCM, "interval_ka": []float64{anchors[i].LowerKA, anchors[i].UpperKA}},
			})
			conf := model.NewConflict(
				"",
				model.ConflictReversedMarker,
				fmt.Sprintf("硬标记逆序：深度 %.2fcm 处年龄区间上界 %.2f ka 小于深度 %.2fcm 处区间下界 %.2f ka",
					anchors[i-1].DepthCM, anchors[i-1].UpperKA, anchors[i].DepthCM, anchors[i].LowerKA),
				nil, []string{anchors[i-1].MarkerID, anchors[i].MarkerID}, string(detail),
			)
			return anchors, conf, nil
		}
	}
	return anchors, nil, nil
}

// ClampAnchorsToRange 把锚点裁剪到冰芯深度范围（防御越界锚点）。
func ClampAnchorsToRange(anchors []*Anchor, top, bottom float64) []*Anchor {
	out := make([]*Anchor, 0, len(anchors))
	for _, a := range anchors {
		if a.DepthCM < top || a.DepthCM > bottom {
			continue
		}
		out = append(out, a)
	}
	return out
}
