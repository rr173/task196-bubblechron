package infer

import (
	"encoding/json"
	"fmt"

	"task196-bubblechron/internal/constraint"
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// Service 推断编排服务：把切片观测、硬锚点、约束与求解器串成一次推断，
// 并把层估计、冲突与剖面状态原子落库。
type Service struct {
	st *store.Store
}

// NewService 构造推断服务。
func NewService(st *store.Store) *Service {
	return &Service{st: st}
}

// Result 一次推断的完整产物（层估计 + 冲突 + 摘要）。
type Result struct {
	Profile   *model.ChronologyProfile `json:"profile"`
	Layers    []*model.LayerEstimate   `json:"layers"`
	Conflicts []*model.Conflict        `json:"conflicts"`
	Summary   Summary                  `json:"summary"`
}

// Infer 对给定剖面执行一次完整推断。
// 该操作是幂等的重跑：每次覆盖层估计与冲突；剖面状态按冲突情况收敛到
// conflict 或 inferred。已发布剖面拒绝重跑。
func (s *Service) Infer(profileID string, params model.InferParams) (*Result, error) {
	profile, err := s.st.GetProfile(profileID)
	if err != nil {
		return nil, err
	}
	if profile.Status == model.ProfileStatusPublished {
		return nil, model.ErrPublishedFrozen
	}

	// 并发约束（同一剖面只允许一个 queued/running 求解任务）由服务入口
	// App.RunInference 通过 Store.ClaimInferenceTask 原子抢占强制；
	// 本方法保持纯计算语义，供离线/重放路径直接调用。

	// 准备数据：切片（含污染过滤）与观测。
	allSlices, err := s.st.ListSlicesByCore(profile.CoreID)
	if err != nil {
		return nil, err
	}
	working := constraint.SortByDepth(allSlices)
	if params.ExcludeContaminated {
		working = constraint.FilterContaminated(working)
	}
	inputs := make([]SliceInput, 0, len(working))
	for _, sl := range working {
		obs, err := s.st.LatestObservationBySlice(sl.ID)
		if err != nil {
			if model.AsDomainError(err) != nil {
				obs = nil
			} else {
				return nil, err
			}
		}
		inputs = append(inputs, SliceInput{Slice: sl, Obs: obs})
	}

	// 硬锚点。
	markers, err := s.st.ListLockedMarkersByCore(profile.CoreID)
	if err != nil {
		return nil, err
	}
	anchors, revConflict, err := constraint.BuildAnchors(markers, params.MarkerUncertaintyKA)
	if err != nil {
		return nil, err
	}
	if revConflict != nil {
		revConflict.ProfileID = profileID
	}

	// 数据级校验与缺口。
	issues := constraint.ValidateSlices(working)
	var validationConflicts []*model.Conflict
	for _, is := range issues {
		detail, _ := json.Marshal(is)
		typ := model.ConflictDuplicateSlice
		if is.Type == "negative_thickness" {
			typ = model.ConflictNegativeThickness
		}
		validationConflicts = append(validationConflicts, model.NewConflict(
			profileID, typ, is.Message, []string{is.SliceID}, nil, string(detail)))
	}
	gaps := constraint.DetectGaps(working, params.RateFloorCMKA)
	gapConflicts := constraint.GapConflicts(profileID, gaps, params.MaxGapUncertaintyKA)
	contamConflicts := DetectContaminatedParticipation(profileID, allSlices, params)

	// 求解。
	solver := NewSolver(params)
	solveResult, err := solver.Solve(SolverInput{
		ProfileID: profileID,
		Slices:    inputs,
		Anchors:   anchors,
		Params:    params,
	})
	if err != nil {
		return nil, err
	}

	// 合并冲突并落库。
	conflicts := MergeConflicts(
		conflictOrNil(revConflict),
		validationConflicts,
		gapConflicts,
		contamConflicts,
		solveResult.Conflicts,
	)
	if err := s.st.ReplaceConflicts(profileID, conflicts); err != nil {
		return nil, err
	}
	if err := s.st.ReplaceLayerEstimates(profileID, solveResult.Layers); err != nil {
		return nil, err
	}

	// 剖面状态收敛。
	blocked := IsBlocked(conflicts)
	target := model.ProfileStatusInferred
	if blocked {
		target = model.ProfileStatusConflict
	}
	if err := s.st.UpdateProfileStatus(profileID, profile.Status, target); err != nil {
		return nil, err
	}
	profile.Status = target

	return &Result{
		Profile:   profile,
		Layers:    solveResult.Layers,
		Conflicts: conflicts,
		Summary:   SummarizeConflicts(conflicts),
	}, nil
}

// ProfileInferenceBusy 判断剖面是否已有 queued/running 的推断任务。
// 用于乐观检查；真正的并发安全由 Store.ClaimInferenceTask 的原子抢占保证。
func (s *Service) ProfileInferenceBusy(profileID string) (bool, error) {
	task, err := s.st.LatestTaskByProfile(profileID)
	if err != nil {
		if model.AsDomainError(err) != nil {
			// 无历史任务 → 不忙。
			return false, nil
		}
		return false, err
	}
	if task.Status == model.TaskStatusQueued || task.Status == model.TaskStatusRunning {
		return true, nil
	}
	return false, nil
}

// conflictOrNil 把可能为 nil 的冲突转为切片。
func conflictOrNil(c *model.Conflict) []*model.Conflict {
	if c == nil {
		return nil
	}
	return []*model.Conflict{c}
}

// RecoverInterrupted 重启后恢复：把上次中断的任务标记为失败，
// 返回其游标信息供调用方决定重跑（smoke-test 验证路径）。
func (s *Service) RecoverInterrupted(profileID string) (string, error) {
	task, err := s.st.LatestTaskByProfile(profileID)
	if err != nil {
		return "", err
	}
	if task.Status == model.TaskStatusRunning || task.Status == model.TaskStatusQueued {
		if err := s.st.MarkTaskFailed(task.ID, "服务重启，推断任务中断"); err != nil {
			return "", err
		}
		return fmt.Sprintf("interrupted task %s resumed, resume_state=%s", task.ID, task.ResumeState), nil
	}
	return "", nil
}
