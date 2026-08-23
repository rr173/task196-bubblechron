package model

// LayerEstimate 单层切片推断出的封存年代区间。
// 年龄单位 ka（千年）；深度单位 cm；速率单位 cm/ka。
type LayerEstimate struct {
	ID            string  `json:"id"`
	ProfileID     string  `json:"profile_id"`
	SliceID       string  `json:"slice_id"`
	Seq           int     `json:"seq"`
	DepthTopCM    float64 `json:"depth_top_cm"`
	DepthBottomCM float64 `json:"depth_bottom_cm"`
	AgeMinKA      float64 `json:"age_min_ka"`
	AgeMaxKA      float64 `json:"age_max_ka"`
	RateCMKA      float64 `json:"rate_cm_ka"`
	UncertaintyKA float64 `json:"uncertainty_ka"`
	MonotonicOK   bool    `json:"monotonic_ok"`
}

// Center 区间中点，用于排序与展示。
func (l *LayerEstimate) Center() float64 {
	return (l.AgeMinKA + l.AgeMaxKA) / 2
}
