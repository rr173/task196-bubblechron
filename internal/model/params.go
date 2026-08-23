package model

import "encoding/json"

// InferParams 单调年代推断的可调参数（随剖面持久化为 JSON）。
type InferParams struct {
	// RateCoeffA / RateCoeffB：年代速率经验模型的幂律系数。
	// rate_cm_ka = RateCoeffA * bubble_index^(-RateCoeffB) + RateFloorCMKA
	RateCoeffA   float64 `json:"rate_coeff_a"`
	RateCoeffB   float64 `json:"rate_coeff_b"`
	RateFloorCMKA float64 `json:"rate_floor_cm_ka"`

	// CountUncertaintyFrac：气泡计数相对不确定度（默认 0.08）。
	CountUncertaintyFrac float64 `json:"count_uncertainty_frac"`

	// MarkerUncertaintyKA：无显式上下界的标记默认半宽（ka）。
	MarkerUncertaintyKA float64 `json:"marker_uncertainty_ka"`

	// MaxGapUncertaintyKA：单段层间缺口允许的最大不确定性，超出报 gap_excessive。
	MaxGapUncertaintyKA float64 `json:"max_gap_uncertainty_ka"`

	// ExcludeContaminated：是否自动排除污染切片（true 则推断前过滤）。
	ExcludeContaminated bool `json:"exclude_contaminated"`
}

// DefaultInferParams 返回默认推断参数。
func DefaultInferParams() InferParams {
	return InferParams{
		RateCoeffA:            280.0, // 经验系数：每克 100 个气泡 → 约 2.8 cm/ka
		RateCoeffB:            0.9,
		RateFloorCMKA:         0.4,
		CountUncertaintyFrac:  0.08,
		MarkerUncertaintyKA:   0.5,
		MaxGapUncertaintyKA:   3.0,
		ExcludeContaminated:   true,
	}
}

// Marshal 序列化为 JSON 字符串。
func (p InferParams) Marshal() (string, error) {
	b, err := json.Marshal(p)
	return string(b), err
}

// UnmarshalInferParams 从 JSON 字符串解析参数，缺失字段回退默认值。
func UnmarshalInferParams(s string) (InferParams, error) {
	def := DefaultInferParams()
	if s == "" {
		return def, nil
	}
	if err := json.Unmarshal([]byte(s), &def); err != nil {
		return InferParams{}, NewInvalidInput("推断参数 JSON 非法：%v", err)
	}
	return def, nil
}

// SnapshotLayer 发布时的层估计快照（与 LayerEstimate 同构，保留冗余字段）。
type SnapshotLayer struct {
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

// SnapshotProfile 发布时冻结的剖面快照（markers 与 exclusions 的不可变副本）。
type SnapshotProfile struct {
	ProfileID   string          `json:"profile_id"`
	Version     int             `json:"version"`
	CoreID      string          `json:"core_id"`
	Params      InferParams     `json:"params"`
	Layers      []SnapshotLayer `json:"layers"`
	MarkerCount int             `json:"marker_count"`
	Exclusions  int             `json:"exclusions"`
	PublishedAt string          `json:"published_at"`
}
