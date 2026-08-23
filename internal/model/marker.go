package model

import "time"

// AgeMarker 年龄标记：研究者对某个深度给出的绝对年代先验（ka，千年）。
// 锁定（locked）后的标记作为硬锚点参与单调约束推断。
type AgeMarker struct {
	ID         string       `json:"id"`
	CoreID     string       `json:"core_id"`
	DepthCM    float64      `json:"depth_cm"`
	AgeKA      float64      `json:"age_ka"`
	AgeLowerKA float64      `json:"age_lower_ka"`
	AgeUpperKA float64      `json:"age_upper_ka"`
	Source     string       `json:"source"`
	Status     MarkerStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
}

// NewAgeMarker 构造年龄标记，校验年龄为正且区间合法。
func NewAgeMarker(coreID string, depth, age, lower, upper float64, source string) (*AgeMarker, error) {
	if coreID == "" {
		return nil, NewInvalidInput("标记必须属于某个冰芯")
	}
	if depth < 0 {
		return nil, NewInvalidInput("标记深度不能为负")
	}
	if age <= 0 {
		return nil, NewInvalidInput("标记年龄必须为正（ka）")
	}
	if lower < 0 || upper < lower || age < lower || age > upper {
		return nil, NewInvalidInput("标记年龄区间无效：0 <= lower <= age <= upper")
	}
	if source == "" {
		return nil, NewInvalidInput("标记来源不能为空")
	}
	return &AgeMarker{
		CoreID:     coreID,
		DepthCM:    depth,
		AgeKA:      age,
		AgeLowerKA: lower,
		AgeUpperKA: upper,
		Source:     source,
		Status:     MarkerStatusCandidate,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

// AnchorInterval 返回硬锚点的绝对年龄区间。
func (m *AgeMarker) AnchorInterval() (float64, float64) {
	lo := m.AgeKA - (m.AgeKA - m.AgeLowerKA)
	hi := m.AgeKA + (m.AgeUpperKA - m.AgeKA)
	return lo, hi
}
