package infer

import (
	"math"

	"task196-bubblechron/internal/model"
)

// UncertaintyModel 不确定性传播：
// 1. 气泡计数按泊松误差（sqrt(count)）折算为相对不确定度；
// 2. 速率模型参数误差经灵敏度传播到年龄跨度；
// 3. 深度测量误差线性叠加。
type UncertaintyModel struct {
	CountFrac     float64 // 计数相对不确定度（默认 0.08）
	DepthErrCM    float64 // 深度测量误差（cm）
	RateParamFrac float64 // 速率参数相对误差
}

// NewUncertaintyModel 从推断参数构造不确定度模型。
func NewUncertaintyModel(p model.InferParams) *UncertaintyModel {
	return &UncertaintyModel{
		CountFrac:     p.CountUncertaintyFrac,
		DepthErrCM:    0.5,
		RateParamFrac: 0.10,
	}
}

// CountPoissonFrac 计算计数泊松相对误差：sqrt(n)/n，与基础计数误差取大。
func (u *UncertaintyModel) CountPoissonFrac(count int64) float64 {
	if count <= 0 {
		return u.CountFrac
	}
	poisson := math.Sqrt(float64(count)) / float64(count)
	if poisson < u.CountFrac {
		poisson = u.CountFrac
	}
	return poisson
}

// LayerUncertainty 计算单层年龄半宽（ka）：
// half = ageSpan * (countFrac + rateParamFrac) + depthErrCM / rate。
func (u *UncertaintyModel) LayerUncertainty(ageSpanKA, countFrac, rateCMKA float64) float64 {
	rateTerm := 0.0
	if rateCMKA > 0 {
		rateTerm = u.DepthErrCM / rateCMKA
	}
	return ageSpanKA*(countFrac+u.RateParamFrac) + rateTerm
}

// AgeAtDepth 给定速率把深度跨度换算为年龄跨度。
func (u *UncertaintyModel) AgeAtDepth(depthSpanCM, rateCMKA float64) float64 {
	if rateCMKA <= 0 {
		return math.Inf(1)
	}
	return depthSpanCM / rateCMKA
}
