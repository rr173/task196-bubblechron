package infer

import (
	"encoding/json"
	"fmt"
	"math"

	"task196-bubblechron/internal/constraint"
	"task196-bubblechron/internal/model"
)

// SliceInput 参与求解的一个切片及其最近观测（观测可缺失，缺失按最慢速率保守处理）。
type SliceInput struct {
	Slice *model.Slice
	Obs   *model.Observation
}

// SolverInput 求解器的完整输入。
type SolverInput struct {
	ProfileID string                 // 剖面 ID（冲突记录归属）
	Slices    []SliceInput           // 按深度升序
	Anchors   []*constraint.Anchor   // 按深度升序
	Params    model.InferParams
	// Checkpoint 在每处理完一个切片后回调，传入断点游标快照。
	// 为 nil 时跳过——纯计算/测试路径无持久化开销。
	Checkpoint func(*ResumeState)
}

// SolveResult 求解输出：层估计 + 约束冲突。
type SolveResult struct {
	Layers    []*model.LayerEstimate
	Conflicts []*model.Conflict
}

// Solver 单调年代区间求解器。
type Solver struct {
	rate *RateModel
	unc  *UncertaintyModel
}

// NewSolver 构造求解器。
func NewSolver(p model.InferParams) *Solver {
	return &Solver{
		rate: NewRateModel(p),
		unc:  NewUncertaintyModel(p),
	}
}

// Solve 执行单调约束推断。
// 主循环（自顶向下，年龄随深度单调不减）：
//  1. 每个切片用气泡观测估出名义年龄区间；
//  2. 硬锚点区间与层区间求交（marker_interval_empty 冲突检测）；
//  3. 全局最老下界单调传播（non_monotonic 冲突检测）；
//  4. 层间缺口按最慢速率计入累计年龄，保证深层不低估。
func (s *Solver) Solve(in SolverInput) (*SolveResult, error) {
	res := &SolveResult{}
	if len(in.Slices) == 0 {
		return res, model.NewInvalidInput("没有可用于推断的切片")
	}

	rateFloor := s.rate.RateFloorCMKA
	mono := constraint.NewMonotonicity(0)
	var accumulatedKA float64 // 层顶累计年龄
	var lastBottom float64    // 上一片底深（缺口检测）
	var prevRate = rateFloor  // 上一有效层速率（缺口连续性假设）
	var conflicts []*model.Conflict

	anchorIdx := 0 // 下一个待消费锚点
	for i, si := range in.Slices {
		sl := si.Slice

		// 缺口：缺失深度段的年龄增量按上一有效层速率估算（连续性假设），
		// 而不是最慢速率——否则排除污染片会让深层年龄暴增、误报冲突。
		if i > 0 && sl.TopDepthCM > lastBottom+1e-9 {
			gap := sl.TopDepthCM - lastBottom
			accumulatedKA += s.rate.AgeSpan(gap, prevRate)
		}
		lastBottom = sl.BottomDepthCM

		// 名义年龄：层中点。
		var rate, ageSpan, center, half float64
		if si.Obs != nil {
			idx := si.Obs.BubbleIndex()
			rate = s.rate.Rate(idx)
			ageSpan = s.rate.AgeSpan(sl.ThicknessCM, rate)
			countFrac := s.unc.CountPoissonFrac(si.Obs.BubbleCount)
			half = s.unc.LayerUncertainty(ageSpan, countFrac, rate)
			center = accumulatedKA + ageSpan/2
		} else {
			rate = rateFloor
			ageSpan = s.rate.AgeSpan(sl.ThicknessCM, rateFloor)
			half = s.unc.LayerUncertainty(ageSpan, 0, rateFloor) + 0.5
			center = accumulatedKA + ageSpan/2
		}
		accumulatedKA += ageSpan
		prevRate = rate

		iv := FromCenterHalf(center, half)

		// 锚点钳制：锚点深度落在本片范围内时强制相交。
		for anchorIdx < len(in.Anchors) && in.Anchors[anchorIdx].DepthCM < sl.TopDepthCM-1e-9 {
			// 锚点在更浅处（理论上已被消费），跳过。
			anchorIdx++
		}
		if anchorIdx < len(in.Anchors) && in.Anchors[anchorIdx].DepthCM >= sl.TopDepthCM-1e-9 && in.Anchors[anchorIdx].DepthCM <= sl.BottomDepthCM+1e-9 {
			a := in.Anchors[anchorIdx]
			anchorIv := Interval{Lo: a.LowerKA, Hi: a.UpperKA}
			inter := Intersect(iv, anchorIv)
			if inter.IsEmpty() {
				conflicts = append(conflicts, s.markerIntervalEmptyConflict(in.ProfileID, sl, a, iv, anchorIv))
			} else {
				iv = inter
			}
			anchorIdx++
		}

		// 单调传播。
		lo := math.Max(iv.Lo, mono.GlobalMinKA)
		monotonicOK := true
		if lo > iv.Hi+1e-9 {
			conflicts = append(conflicts, s.nonMonotonicConflict(in.ProfileID, sl, lo, iv))
			monotonicOK = false
			lo = iv.Hi // 本层无法单调，退化为名义区间，继续推进
		}
		mono.GlobalMinKA = lo
		mono.Push(iv.Center(), iv.HalfWidth())

		res.Layers = append(res.Layers, &model.LayerEstimate{
			ProfileID:     in.ProfileID,
			SliceID:       sl.ID,
			Seq:           sl.Seq,
			DepthTopCM:    sl.TopDepthCM,
			DepthBottomCM: sl.BottomDepthCM,
			AgeMinKA:      lo,
			AgeMaxKA:      iv.Hi,
			RateCMKA:      rateOf(si, sl, s.rate, rateFloor),
			UncertaintyKA: iv.HalfWidth(),
			MonotonicOK:   monotonicOK,
		})

		// 断点游标：每处理完一片即持久化当前推进状态，
		// 服务重启后可依据 processed_seq 从断点层号续算。
		if in.Checkpoint != nil {
			in.Checkpoint(&ResumeState{
				Phase:         "solve",
				ProcessedSeq:  i + 1,
				GlobalMinKA:   mono.GlobalMinKA,
				AccumulatedKA: accumulatedKA,
				LastSliceID:   sl.ID,
			})
		}
	}
	res.Conflicts = conflicts
	return res, nil
}

// markerIntervalEmptyConflict 构造硬标记区间与层区间无交集的冲突。
func (s *Solver) markerIntervalEmptyConflict(profileID string, sl *model.Slice, a *constraint.Anchor, layerIv, anchorIv Interval) *model.Conflict {
	detail, _ := json.Marshal(map[string]any{
		"layer_interval_ka":   []float64{layerIv.Lo, layerIv.Hi},
		"anchor_interval_ka":  []float64{anchorIv.Lo, anchorIv.Hi},
		"anchor_depth_cm":     a.DepthCM,
		"slice_depth_cm":      []float64{sl.TopDepthCM, sl.BottomDepthCM},
	})
	return model.NewConflict(
		profileID,
		model.ConflictMarkerIntervalEmpty,
		fmt.Sprintf("硬标记 %s 年龄区间 [%.2f, %.2f] ka 与切片 %s 传播区间 [%.2f, %.2f] ka 无交集",
			a.MarkerID, anchorIv.Lo, anchorIv.Hi, sl.ID, layerIv.Lo, layerIv.Hi),
		[]string{sl.ID},
		[]string{a.MarkerID},
		string(detail),
	)
}

// nonMonotonicConflict 构造层间单调性冲突。
func (s *Solver) nonMonotonicConflict(profileID string, sl *model.Slice, minLo float64, iv Interval) *model.Conflict {
	detail, _ := json.Marshal(map[string]any{
		"required_min_ka": minLo,
		"layer_interval_ka": []float64{iv.Lo, iv.Hi},
		"slice_depth_cm": []float64{sl.TopDepthCM, sl.BottomDepthCM},
	})
	return model.NewConflict(
		profileID,
		model.ConflictNonMonotonic,
		fmt.Sprintf("切片 %s（深度 %.1f–%.1fcm）名义区间 [%.2f, %.2f] ka 无法在单调约束（>= %.2f ka）下安放",
			sl.ID, sl.TopDepthCM, sl.BottomDepthCM, iv.Lo, iv.Hi, minLo),
		[]string{sl.ID},
		nil,
		string(detail),
	)
}

// rateOf 返回切片速率（cm/ka）。
func rateOf(si SliceInput, sl *model.Slice, m *RateModel, floor float64) float64 {
	if si.Obs != nil {
		return m.Rate(si.Obs.BubbleIndex())
	}
	return floor
}
