// Package infer 实现单调年代区间推断：
// 从切片气泡观测构造每层名义年龄与不确定性，沿深度自底向上传播单调约束，
// 结合硬锚点做区间钳制，输出层估计与约束冲突。
package infer

import (
	"math"

	"task196-bubblechron/internal/model"
)

// RateModel 年代积累速率经验模型：
// rate_cm_ka = RateCoeffA * bubble_index^(-RateCoeffB) + RateFloorCMKA
// 物理直觉：气泡数越多（越老的冰层封存越久），单位质量气泡越多，积累越慢（rate 越小）。
type RateModel struct {
	CoeffA        float64
	CoeffB        float64
	RateFloorCMKA float64
}

// NewRateModel 从推断参数构造速率模型。
func NewRateModel(p model.InferParams) *RateModel {
	return &RateModel{
		CoeffA:        p.RateCoeffA,
		CoeffB:        p.RateCoeffB,
		RateFloorCMKA: p.RateFloorCMKA,
	}
}

// Rate 计算给定气泡指数（个/克）对应的积累速率（cm/ka）。
// 指数为 0（无观测）时按最慢速率（floor）处理——保守估计。
func (m *RateModel) Rate(bubbleIndex float64) float64 {
	if bubbleIndex <= 0 {
		return m.RateFloorCMKA
	}
	rate := m.CoeffA*math.Pow(bubbleIndex, -m.CoeffB) + m.RateFloorCMKA
	if rate < m.RateFloorCMKA {
		return m.RateFloorCMKA
	}
	return rate
}

// AgeSpan 计算厚度 thickness 在给定速率下对应的年龄跨度（ka）：thickness / rate。
// 这是该深度段的完整累计年龄增量，用于层中心定位、层间缺口的年龄传播与深层累计。
// 此前曾误用 thickness / (rate * 2) 折半，导致未采样缺口的年龄跨度沿累计链被低估——
// 浅层与深层的累计年龄都会偏小。缺口对应的年龄跨度必须沿推断链与单调传播链完整保留。
func (m *RateModel) AgeSpan(thicknessCM, rateCMKA float64) float64 {
	if rateCMKA <= 0 {
		return math.Inf(1)
	}
	return thicknessCM / rateCMKA
}

// RateSensitivity 计算速率对气泡指数的弹性（用于不确定性传播）。
// d(rate)/d(bubbleIndex) = -CoeffB * CoeffA * bubbleIndex^(-CoeffB-1)
func (m *RateModel) RateSensitivity(bubbleIndex float64) float64 {
	if bubbleIndex <= 0 {
		return 0
	}
	return -m.CoeffB * m.CoeffA * math.Pow(bubbleIndex, -m.CoeffB-1)
}
