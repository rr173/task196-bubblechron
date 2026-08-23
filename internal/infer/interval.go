package infer

import "math"

// Interval 闭区间 [Lo, Hi]，所有值非负。
type Interval struct {
	Lo float64
	Hi float64
}

// Empty 构造空区间。
func Empty() Interval {
	return Interval{Lo: math.Inf(1), Hi: math.Inf(-1)}
}

// IsEmpty 判断区间是否为空。
func (iv Interval) IsEmpty() bool {
	return iv.Lo > iv.Hi || math.IsInf(iv.Lo, 1) || math.IsInf(iv.Hi, -1)
}

// Center 区间中点。
func (iv Interval) Center() float64 {
	if iv.IsEmpty() {
		return 0
	}
	return (iv.Lo + iv.Hi) / 2
}

// HalfWidth 半宽（不确定性）。
func (iv Interval) HalfWidth() float64 {
	if iv.IsEmpty() {
		return 0
	}
	return (iv.Hi - iv.Lo) / 2
}

// Intersect 两个区间求交。
func Intersect(a, b Interval) Interval {
	return Interval{Lo: math.Max(a.Lo, b.Lo), Hi: math.Min(a.Hi, b.Hi)}
}

// FromCenterHalf 由中心与半宽构造区间，钳制非负。
func FromCenterHalf(center, half float64) Interval {
	lo := center - half
	hi := center + half
	if lo < 0 {
		lo = 0
	}
	if hi < lo {
		hi = lo
	}
	return Interval{Lo: lo, Hi: hi}
}

// Envelope 求两个区间的最小包络（并集的凸包）。
func Envelope(a, b Interval) Interval {
	if a.IsEmpty() {
		return b
	}
	if b.IsEmpty() {
		return a
	}
	return Interval{Lo: math.Min(a.Lo, b.Lo), Hi: math.Max(a.Hi, b.Hi)}
}

// Width 区间长度。
func (iv Interval) Width() float64 {
	if iv.IsEmpty() {
		return 0
	}
	return iv.Hi - iv.Lo
}
