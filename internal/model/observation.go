package model

import "time"

// Observation 切片的气泡观测：气泡计数、冰密度、气体体积等。
// Fingerprint 为内容哈希，用于重复提交幂等。
type Observation struct {
	ID           string    `json:"id"`
	SliceID      string    `json:"slice_id"`
	BubbleCount  int64     `json:"bubble_count"`
	DensityGCM3  float64   `json:"density_g_cm3"`
	GasVolumeML  float64   `json:"gas_volume_ml"`
	PressureMbar float64   `json:"pressure_mbar"`
	TempC        float64   `json:"temp_c"`
	Fingerprint  string    `json:"fingerprint"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewObservation 构造观测记录，校验物理量纲。
func NewObservation(sliceID string, count int64, density, gasVol, pressure, temp float64) (*Observation, error) {
	if sliceID == "" {
		return nil, NewInvalidInput("观测必须关联切片")
	}
	if count < 0 {
		return nil, NewInvalidInput("气泡计数不能为负")
	}
	if density <= 0 || density > 1 {
		return nil, NewInvalidInput("冰密度必须在 (0,1] g/cm³（含气泡的冰密度通常 0.7~0.92）")
	}
	if gasVol < 0 || pressure < 0 {
		return nil, NewInvalidInput("气体体积与压力不能为负")
	}
	return &Observation{
		SliceID:      sliceID,
		BubbleCount:  count,
		DensityGCM3:  density,
		GasVolumeML:  gasVol,
		PressureMbar: pressure,
		TempC:        temp,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// BubbleIndex 计算单位质量气泡数（个/克），用于年代速率经验模型。
func (o *Observation) BubbleIndex() float64 {
	if o.DensityGCM3 <= 0 {
		return 0
	}
	return float64(o.BubbleCount) / o.DensityGCM3
}
