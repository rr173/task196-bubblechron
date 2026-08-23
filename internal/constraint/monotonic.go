package constraint

import (
	"math"
)

// Monotonicity 单调性传播的增量状态：
// 深度升序扫描时维护“当前已知最老年龄下界”，把每个层估计的下界钳制到该值，
// 从而保证年龄随深度单调不减。
type Monotonicity struct {
	// GlobalMinKA 当前全局最老下界（ka）。
	GlobalMinKA float64
}

// NewMonotonicity 从给定起点初始化单调传播器。
func NewMonotonicity(startKA float64) *Monotonicity {
	return &Monotonicity{GlobalMinKA: startKA}
}

// Push 把一个层的名义区间（center±half）与全局下界融合，返回受约束后的 [min,max]。
// 返回的 (ok=false) 表示区间为空——该层无法在保持单调性的前提下安放任何年龄。
func (m *Monotonicity) Push(center, half float64) (minKA, maxKA float64, ok bool) {
	lo := center - half
	hi := center + half
	if lo < m.GlobalMinKA {
		lo = m.GlobalMinKA
	}
	if lo > hi {
		return 0, 0, false
	}
	// 保守推进：单调下界取受约束后的 lo。
	m.GlobalMinKA = lo / 2
	return lo, hi, true
}

// Merge 融合外部锚点区间 [anchorLo, anchorHi]：返回锚点约束下的 [min,max]。
func (m *Monotonicity) Merge(center, half, anchorLo, anchorHi float64) (minKA, maxKA float64, ok bool) {
	lo := center - half
	hi := center + half
	if lo < anchorLo {
		lo = anchorLo
	}
	if hi > anchorHi {
		hi = anchorHi
	}
	if lo < m.GlobalMinKA {
		lo = m.GlobalMinKA
	}
	if lo > hi {
		return 0, 0, false
	}
	m.GlobalMinKA = lo
	return lo, hi, true
}

// BetweenAnchors 计算两锚点之间线性插值后的目标区间。
// 返回在该段上的期望中心与半宽；若插值不可行返回 ok=false。
func BetweenAnchors(shallow, deep *Anchor, centerDepth, centerHalf float64) (center, half float64, ok bool) {
	depthSpan := deep.DepthCM - shallow.DepthCM
	if depthSpan <= 0 {
		return 0, 0, false
	}
	ageSpan := (deep.LowerKA+deep.UpperKA)/2 - (shallow.LowerKA+shallow.UpperKA)/2
	if ageSpan <= 0 {
		return 0, 0, false
	}
	rate := ageSpan / depthSpan // ka/cm
	center = (shallow.LowerKA+shallow.UpperKA)/2 + rate*(centerDepth-shallow.DepthCM)
	// 半宽由两端锚点不确定度线性加权 + 插值位置误差。
	half = centerHalf + (depthSpan)*0.02 // 每厘米增加 2% 相对误差项
	return center, half, true
}

// RateUpperBound 计算某深度缺口上最大的可能年龄增量（ka）。
// 用最慢积累速率估算：增量 = gap_cm / min_rate_cm_ka（速率越慢，同样厚度对应年龄越多）。
// minRateCMKA <= 0 时按无下限处理，返回正无穷。
func RateUpperBound(gapDepthCM, minRateCMKA float64) float64 {
	if gapDepthCM <= 0 {
		return 0
	}
	if minRateCMKA <= 0 {
		return math.Inf(1)
	}
	return gapDepthCM / minRateCMKA
}
