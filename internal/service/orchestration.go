package service

import (
	"encoding/json"
	"fmt"

	"task196-bubblechron/internal/model"
)

// ChronologyResult 端到端编排的产物：从建芯到发布。
type ChronologyResult struct {
	Core       *model.Core              `json:"core"`
	Profiles   []*model.ChronologyProfile `json:"profiles"`
	Published  *model.ChronologyProfile `json:"published,omitempty"`
	Layers     []*model.LayerEstimate   `json:"layers,omitempty"`
	Conflicts  []*model.Conflict        `json:"conflicts,omitempty"`
	Exclusions []*model.ExclusionEntry  `json:"exclusions,omitempty"`
}

// BuildDemoCore 构造演示冰芯：登记冰芯、连续切片、观测与标记。
// 返回用于自检与演示的标准数据集。
func (a *App) BuildDemoCore(name string) (*model.Core, []*model.Slice, []*model.Observation, []*model.AgeMarker, error) {
	core, _, err := a.Sample.CreateCore(name, "Dome C, East Antarctica", 0, 200)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	_, _ = a.Sample.TransitionCore(core.ID, model.CoreStatusAnalyzing)

	// 连续切片：10cm 一段，共 20 片。
	var slices []*model.Slice
	depth := 0.0
	for i := 0; i < 20; i++ {
		sl, err := a.Sample.CreateSlice(core.ID, i+1, depth, depth+10)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		slices = append(slices, sl)
		_, _ = a.Sample.TransitionSlice(sl.ID, model.SliceStatusAccepted)
		depth += 10
	}

	// 气泡观测：中段（第 8-10 片）计数异常（污染模拟），其余正常递减趋势。
	var obs []*model.Observation
	for i, sl := range slices {
		count := int64(120 - i*4) // 越深气泡越多 → 越老
		if i >= 7 && i <= 9 {
			count = int64(30 + i*3) // 中段异常低计数 → 与邻近层不协调
		}
		o, _, err := a.Sample.RecordObservation(sl.ID, count, 0.85, 4.2, 1013, -45)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		obs = append(obs, o)
	}

	// 标记：顶段（浅，年轻）、底段（深，年老）、中段（异常锚点，将引发冲突）。
	markers := []*model.AgeMarker{}
	m1, err := a.Constraint.CreateMarker(core.ID, 10, 2.0, 1.8, 2.2, "radiocarbon")
	if err != nil {
		return nil, nil, nil, nil, err
	}
	m2, err := a.Constraint.CreateMarker(core.ID, 190, 38.0, 36.0, 40.0, "ice-flow-model")
	if err != nil {
		return nil, nil, nil, nil, err
	}
	// 中段硬标记：深度 85cm 对应年龄 35ka，与周围速率推算（约 18ka）严重不符 → 冲突。
	// 取值同时保证与深锚点 [36,40]@190 不构成深度-年龄逆序。
	m3, err := a.Constraint.CreateMarker(core.ID, 85, 35.0, 33.0, 37.0, "tentative-tie")
	if err != nil {
		return nil, nil, nil, nil, err
	}
	markers = append(markers, m1, m2, m3)

	// 三个标记全部锁定：浅/深锚点可靠，中段锚点将暴露污染片区域的不协调。
	_, _ = a.Constraint.TransitionMarker(m1.ID, model.MarkerStatusLocked)
	_, _ = a.Constraint.TransitionMarker(m2.ID, model.MarkerStatusLocked)
	_, _ = a.Constraint.TransitionMarker(m3.ID, model.MarkerStatusLocked)
	return core, slices, obs, markers, nil
}

// RunEndToEnd 完整闭环：建数据 → 推断（预期冲突）→ 锁定标记/排除污染 → 重新推断 → 发布。
// 返回每一步的中间状态供自检断言。
func (a *App) RunEndToEnd(core *model.Core) (*ChronologyResult, error) {
	params := model.DefaultInferParams()
	params.ExcludeContaminated = true

	// 版本 1：包含中段异常观测与候选标记 → 预期推断出非单调冲突。
	profileV1, err := a.Version.CreateProfile(core.ID, params)
	if err != nil {
		return nil, err
	}
	_, res1, err := a.RunInference(profileV1.ID, params)
	if err != nil {
		return nil, err
	}
	if res1.Summary.Blocking == 0 {
		// 版本 1 中段锚点（55ka@85cm）落在异常观测区，必须检测到锚点区间冲突。
		return nil, fmt.Errorf("端到端流程失败：版本 1 未检测到任何阻塞冲突，处置闭环无法演示")
	}

	// 人工处置：把中段异常切片标记为污染（污染排除后锚点区域无切片参与）。
	allSlices, err := a.Sample.ListSlices(core.ID)
	if err != nil {
		return nil, err
	}
	var polluted []string
	for i, sl := range allSlices {
		if i >= 7 && i <= 9 {
			polluted = append(polluted, sl.ID)
		}
	}
	if _, err := a.Sample.ContaminateSlices(polluted, "气泡计数异常，疑似空气混入污染"); err != nil {
		return nil, err
	}

	// 版本 2：排除污染后重新推断并发布。
	profileV2, err := a.Version.CreateProfile(core.ID, params)
	if err != nil {
		return nil, err
	}
	_, res2, err := a.RunInference(profileV2.ID, params)
	if err != nil {
		return nil, err
	}
	if res2.Summary.Blocking > 0 {
		types := []string{}
		for _, c := range res2.Conflicts {
			if c.Blocking {
				types = append(types, fmt.Sprintf("%s(desc=%s)", c.Type, c.Description))
			}
		}
		return nil, fmt.Errorf("端到端流程失败：排除污染后仍存在 %d 个阻塞冲突: %v",
			res2.Summary.Blocking, types)
	}
	pub, err := a.Version.Publish(profileV2.ID)
	if err != nil {
		return nil, err
	}

	// 组装结果。
	result := &ChronologyResult{
		Core:      core,
		Published: pub.Profile,
		Layers:    res2.Layers,
		Conflicts: res2.Conflicts,
	}
	profiles, err := a.Version.ListProfiles(core.ID)
	if err != nil {
		return nil, err
	}
	result.Profiles = profiles
	_, _, exclusions, err := a.Version.PublishedChronology(core.ID)
	if err == nil {
		result.Exclusions = exclusions
	}

	// 附加快照展示（JSON 可序列化验证）。
	_, _ = a.Version.BuildSnapshot(profileV2.ID)
	return result, nil
}

// Describe 生成端到端结果的描述文本（自检输出）。
func Describe(r *ChronologyResult) (string, error) {
	b, err := json.MarshalIndent(map[string]any{
		"core":          r.Core.Name,
		"published_version": func() any {
			if r.Published == nil {
				return nil
			}
			return r.Published.Version
		}(),
		"layer_count":    len(r.Layers),
		"conflict_count": len(r.Conflicts),
		"exclusion_count": len(r.Exclusions),
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
