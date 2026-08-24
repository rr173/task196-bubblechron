package infer

import (
	"testing"

	"task196-bubblechron/internal/constraint"
	"task196-bubblechron/internal/model"
)

// testSlice 构造测试切片。
func testSlice(id string, seq int, top, bottom float64) *model.Slice {
	return &model.Slice{
		ID:            id,
		CoreID:        "core-1",
		Seq:           seq,
		TopDepthCM:    top,
		BottomDepthCM: bottom,
		ThicknessCM:   bottom - top,
		Status:        model.SliceStatusAccepted,
	}
}

// testObs 构造观测。
func testObs(sliceID string, count int64) *model.Observation {
	return &model.Observation{
		SliceID:     sliceID,
		BubbleCount: count,
		DensityGCM3: 0.85,
	}
}

// TestSolveMonotonic 验证：连续观测（气泡数随深度增加）推断出的年龄下界单调不减。
func TestSolveMonotonic(t *testing.T) {
	params := model.DefaultInferParams()
	solver := NewSolver(params)

	var inputs []SliceInput
	// 10 片，深度 0→100，气泡数从 100 递增到 136（越深越老）。
	for i := 0; i < 10; i++ {
		sl := testSlice(idOf(i), i+1, float64(i*10), float64(i*10+10))
		inputs = append(inputs, SliceInput{
			Slice: sl,
			Obs:   testObs(sl.ID, 100+int64(i*4)),
		})
	}
	res, err := solver.Solve(SolverInput{
		ProfileID: "p1",
		Slices:    inputs,
		Anchors:   nil,
		Params:    params,
	})
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if len(res.Layers) != 10 {
		t.Fatalf("期望 10 层估计，实际 %d", len(res.Layers))
	}
	for i := 1; i < len(res.Layers); i++ {
		if res.Layers[i].AgeMinKA < res.Layers[i-1].AgeMinKA-1e-9 {
			t.Fatalf("层 %d 下界 %v 小于层 %d 下界 %v（单调性被破坏）",
				i, res.Layers[i].AgeMinKA, i-1, res.Layers[i-1].AgeMinKA)
		}
	}
}

// TestSolveMarkerIntervalEmpty 验证：锚点区间与层传播区间无交集 → 阻塞冲突。
// 场景：中段锚点 [53,57]ka @ 85cm 落在低计数（异常年轻）切片上。
func TestSolveMarkerIntervalEmpty(t *testing.T) {
	params := model.DefaultInferParams()
	solver := NewSolver(params)

	var inputs []SliceInput
	for i := 0; i < 10; i++ {
		sl := testSlice(idOf(i), i+1, float64(i*10), float64(i*10+10))
		count := int64(100 + i*4)
		if i >= 7 && i <= 9 {
			count = int64(30 + i*3) // 中段异常低计数 → 异常年轻
		}
		inputs = append(inputs, SliceInput{Slice: sl, Obs: testObs(sl.ID, count)})
	}
	anchors := []*constraint.Anchor{
		{MarkerID: "m-shallow", DepthCM: 10, AgeKA: 2, LowerKA: 1.8, UpperKA: 2.2},
		{MarkerID: "m-mid", DepthCM: 85, AgeKA: 55, LowerKA: 53, UpperKA: 57}, // 与污染片冲突
		{MarkerID: "m-deep", DepthCM: 95, AgeKA: 60, LowerKA: 58, UpperKA: 62},
	}
	res, err := solver.Solve(SolverInput{ProfileID: "p2", Slices: inputs, Anchors: anchors, Params: params})
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	found := false
	for _, c := range res.Conflicts {
		if c.Type == model.ConflictMarkerIntervalEmpty && c.Blocking {
			found = true
		}
	}
	if !found {
		t.Fatalf("期望 marker_interval_empty 阻塞冲突，实际冲突: %+v", res.Conflicts)
	}
}

// TestBuildAnchorsReversed 验证：深度-年龄逆序的硬标记被检测。
func TestBuildAnchorsReversed(t *testing.T) {
	markers := []*model.AgeMarker{
		{ID: "m-shallow", CoreID: "c1", DepthCM: 50, AgeKA: 60, AgeLowerKA: 59, AgeUpperKA: 61, Status: model.MarkerStatusLocked},
		{ID: "m-deep", CoreID: "c1", DepthCM: 100, AgeKA: 30, AgeLowerKA: 29, AgeUpperKA: 31, Status: model.MarkerStatusLocked},
	}
	anchors, conflict, err := constraint.BuildAnchors(markers, 0)
	if err != nil {
		t.Fatalf("BuildAnchors 失败: %v", err)
	}
	if conflict == nil {
		t.Fatal("期望检测到 reversed_marker 冲突")
	}
	if conflict.Type != model.ConflictReversedMarker {
		t.Fatalf("期望 reversed_marker，实际 %s", conflict.Type)
	}
	if len(anchors) != 2 {
		t.Fatalf("期望 2 个锚点，实际 %d", len(anchors))
	}
}

func idOf(i int) string {
	return "slice-" + string(rune('a'+i))
}

// TestSolveEmitsCheckpointPerSlice 验证：求解器每处理完一个切片即回调断点游标，
// 游标的 processed_seq 单调递增、global_min_ka 单调不减、last_slice_id 逐片推进。
// 这是断点持久化链路的源头——回调不触发则下游存储永远写不到游标。
func TestSolveEmitsCheckpointPerSlice(t *testing.T) {
	params := model.DefaultInferParams()
	solver := NewSolver(params)

	var inputs []SliceInput
	for i := 0; i < 6; i++ {
		sl := testSlice(idOf(i), i+1, float64(i*10), float64(i*10+10))
		inputs = append(inputs, SliceInput{Slice: sl, Obs: testObs(sl.ID, 100+int64(i*4))})
	}

	var snaps []*ResumeState
	_, err := solver.Solve(SolverInput{
		ProfileID:  "p1",
		Slices:     inputs,
		Params:     params,
		Checkpoint: func(r *ResumeState) { snaps = append(snaps, r) },
	})
	if err != nil {
		t.Fatalf("Solve 失败: %v", err)
	}
	if len(snaps) != len(inputs) {
		t.Fatalf("期望每片回调一次断点（%d 次），实际 %d 次", len(inputs), len(snaps))
	}
	prevSeq, prevMin := 0, 0.0
	for i, r := range snaps {
		if r.ProcessedSeq != i+1 {
			t.Fatalf("断点 %d: processed_seq=%d，期望 %d", i, r.ProcessedSeq, i+1)
		}
		if r.ProcessedSeq <= prevSeq {
			t.Fatalf("断点 processed_seq 未单调递增：%d <= %d", r.ProcessedSeq, prevSeq)
		}
		if r.GlobalMinKA < prevMin-1e-9 {
			t.Fatalf("断点 global_min_ka 未单调不减：%v < %v", r.GlobalMinKA, prevMin)
		}
		if r.LastSliceID != idOf(i) {
			t.Fatalf("断点 %d: last_slice_id=%s，期望 %s", i, r.LastSliceID, idOf(i))
		}
		prevSeq, prevMin = r.ProcessedSeq, r.GlobalMinKA
	}
}

// TestSolveNoCheckpointNoCrash 验证：不传 Checkpoint 回调时纯计算路径无 nil 解引用。
func TestSolveNoCheckpointNoCrash(t *testing.T) {
	params := model.DefaultInferParams()
	solver := NewSolver(params)
	var inputs []SliceInput
	for i := 0; i < 3; i++ {
		sl := testSlice(idOf(i), i+1, float64(i*10), float64(i*10+10))
		inputs = append(inputs, SliceInput{Slice: sl, Obs: testObs(sl.ID, 100+int64(i*4))})
	}
	if _, err := solver.Solve(SolverInput{ProfileID: "p1", Slices: inputs, Params: params}); err != nil {
		t.Fatalf("无 Checkpoint 回调时 Solve 失败: %v", err)
	}
}
