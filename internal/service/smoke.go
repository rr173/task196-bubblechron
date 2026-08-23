package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// SmokeReport 自检报告。
type SmokeReport struct {
	Passed            bool     `json:"passed"`
	Steps             []string `json:"steps"`
	DBPath            string   `json:"db_path"`
	Core              string   `json:"core"`
	PublishedVersion  int      `json:"published_version"`
	LayerCount        int      `json:"layer_count"`
	ConflictCount     int      `json:"conflict_count"`
	ExclusionCount    int      `json:"exclusion_count"`
	RestoredSlices    int      `json:"restored_slices"`
	IdempotentObs     bool     `json:"idempotent_observation"`
	MonotonicVerified bool     `json:"monotonic_verified"`
}

// RunSmokeTest 离线自检：完整业务闭环 + 持久化重启恢复验证。
// 用真实文件数据库：先跑一遍闭环，关闭后重新打开同一库断言恢复结果。
func RunSmokeTest(dbPath string) (*SmokeReport, error) {
	if dbPath == "" {
		dbPath = filepath.Join(os.TempDir(), fmt.Sprintf("icechron-smoke-%d.db", os.Getpid()))
	}
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	report := &SmokeReport{DBPath: dbPath}
	var fail error
	runStep := func(name string, fn func() error) {
		if fail != nil {
			return
		}
		if err := fn(); err != nil {
			fail = fmt.Errorf("步骤失败 [%s]: %w", name, err)
			return
		}
		report.Steps = append(report.Steps, name)
	}

	// 第一阶段：完整闭环。
	runStep("打开数据库并迁移", func() error {
		st, err := store.Open(store.Options{Path: dbPath})
		if err != nil {
			return err
		}
		app := NewApp(st)
		core, slices, obs, markers, err := app.BuildDemoCore("BCO-196-SMOKE")
		if err != nil {
			return err
		}
		report.Core = core.Name

		// 幂等观测验证：同一内容重复提交返回既有记录且不新增。
		dup, dupFlag, err := app.Sample.RecordObservation(slices[0].ID,
			obs[0].BubbleCount, obs[0].DensityGCM3, obs[0].GasVolumeML, obs[0].PressureMbar, obs[0].TempC)
		if err != nil {
			return err
		}
		report.IdempotentObs = dupFlag && dup.ID == obs[0].ID
		if !report.IdempotentObs {
			return fmt.Errorf("观测指纹幂等失败")
		}
		if len(markers) != 3 {
			return fmt.Errorf("期望 3 个年龄标记，实际 %d", len(markers))
		}

		// 端到端：推断 → 冲突 → 处置 → 重新推断 → 发布。
		result, err := app.RunEndToEnd(core)
		if err != nil {
			return err
		}
		if result.Published == nil || result.Published.Status != model.ProfileStatusPublished {
			return fmt.Errorf("剖面未成功发布")
		}
		report.PublishedVersion = result.Published.Version
		report.LayerCount = len(result.Layers)
		report.ConflictCount = len(result.Conflicts)
		report.ExclusionCount = len(result.Exclusions)
		if report.LayerCount != 17 { // 20 片 - 3 片污染排除
			return fmt.Errorf("排除污染后期望 17 层估计，实际 %d", report.LayerCount)
		}
		if report.ExclusionCount != 3 {
			return fmt.Errorf("期望冻结 3 个污染切片，实际 %d", report.ExclusionCount)
		}
		// 单调性验证：层估计年龄随深度单调不减。
		if !layersMonotonic(result.Layers) {
			return fmt.Errorf("发布剖面的层估计不满足年龄随深度单调不减")
		}
		report.MonotonicVerified = true

		// 发布后冻结校验：对已发布剖面重跑推断必须被拒绝。
		_, _, err = app.RunInference(result.Published.ID, model.DefaultInferParams())
		if err == nil || model.AsDomainError(err) == nil || model.AsDomainError(err).Code != model.ErrCodeFrozenPublished {
			return fmt.Errorf("已发布剖面应拒绝重跑推断")
		}
		return st.Close()
	})

	// 第二阶段：重启恢复验证。
	runStep("关闭并重新打开同一数据库验证恢复", func() error {
		st, err := store.Open(store.Options{Path: dbPath})
		if err != nil {
			return err
		}
		defer st.Close()
		app := NewApp(st)

		core, err := app.Store.GetCoreByName("BCO-196-SMOKE")
		if err != nil {
			return fmt.Errorf("重启后冰芯未恢复: %w", err)
		}
		slices, err := app.Sample.ListSlices(core.ID)
		if err != nil {
			return err
		}
		report.RestoredSlices = len(slices)
		if report.RestoredSlices != 20 {
			return fmt.Errorf("重启后期望 20 个切片，实际 %d", report.RestoredSlices)
		}
		profiles, err := app.Version.ListProfiles(core.ID)
		if err != nil {
			return err
		}
		if len(profiles) != 2 {
			return fmt.Errorf("重启后期望 2 个剖面版本，实际 %d", len(profiles))
		}
		published, layers, exclusions, err := app.Version.PublishedChronology(core.ID)
		if err != nil {
			return fmt.Errorf("重启后已发布剖面未恢复: %w", err)
		}
		if published.Version != report.PublishedVersion {
			return fmt.Errorf("重启后发布版本不一致")
		}
		if len(layers) != report.LayerCount || len(exclusions) != report.ExclusionCount {
			return fmt.Errorf("重启后层估计/排除清单数量不一致")
		}
		// 观测幂等跨重启验证。
		if n, err := app.Store.CountObservations(); err != nil || n != 20 {
			return fmt.Errorf("重启后期望 20 条观测，实际 %d", n)
		}
		// 快照可生成。
		if _, err := app.Version.BuildSnapshot(published.ID); err != nil {
			return fmt.Errorf("重启后快照生成失败: %w", err)
		}
		return nil
	})

	if fail != nil {
		report.Passed = false
		return report, fail
	}
	report.Passed = true
	return report, nil
}

// layersMonotonic 检查层估计按深度序年龄下界单调不减。
func layersMonotonic(layers []*model.LayerEstimate) bool {
	if len(layers) == 0 {
		return false
	}
	prev := 0.0
	for _, l := range layers {
		if l.AgeMinKA < prev-1e-9 {
			return false
		}
		prev = l.AgeMinKA
	}
	return true
}

// FormatSmokeReport 生成自检输出的多行文本。
func FormatSmokeReport(r *SmokeReport) string {
	var sb strings.Builder
	sb.WriteString("=== IceCore BubbleChronology Smoke Test ===\n")
	sb.WriteString(fmt.Sprintf("DB: %s\n", r.DBPath))
	sb.WriteString(fmt.Sprintf("Core: %s\n", r.Core))
	sb.WriteString(fmt.Sprintf("Published version: %d\n", r.PublishedVersion))
	sb.WriteString(fmt.Sprintf("Layer estimates: %d\n", r.LayerCount))
	sb.WriteString(fmt.Sprintf("Conflicts: %d\n", r.ConflictCount))
	sb.WriteString(fmt.Sprintf("Frozen exclusions: %d\n", r.ExclusionCount))
	sb.WriteString(fmt.Sprintf("Restored slices after reopen: %d\n", r.RestoredSlices))
	sb.WriteString(fmt.Sprintf("Idempotent observation: %v\n", r.IdempotentObs))
	sb.WriteString(fmt.Sprintf("Monotonic verified: %v\n", r.MonotonicVerified))
	for _, s := range r.Steps {
		sb.WriteString("  [ok] " + s + "\n")
	}
	if r.Passed {
		sb.WriteString("RESULT: PASS\n")
	} else {
		sb.WriteString("RESULT: FAIL\n")
	}
	return sb.String()
}
