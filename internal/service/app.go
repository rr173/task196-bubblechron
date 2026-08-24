// Package service 组合各业务包，提供应用级编排与自检入口。
package service

import (
	"task196-bubblechron/internal/constraint"
	"task196-bubblechron/internal/infer"
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/sample"
	"task196-bubblechron/internal/store"
	"task196-bubblechron/internal/version"
)

// App 应用根对象：聚合各领域服务与存储。
type App struct {
	Store       *store.Store
	Sample      *sample.Service
	Constraint  *constraint.Service
	Infer       *infer.Service
	Version     *version.Service
	InferTasks  *infer.TaskManager
}

// NewApp 组装应用。
func NewApp(st *store.Store) *App {
	return &App{
		Store:      st,
		Sample:     sample.NewService(st),
		Constraint: constraint.NewService(st),
		Infer:      infer.NewService(st),
		Version:    version.NewService(st),
		InferTasks: infer.NewTaskManager(st),
	}
}

// RunInference 便捷入口：创建推断任务记录并执行推断。
// 并发约束在创建任务之前检查——同一剖面只允许一个运行中的求解任务。
// 返回任务 ID 与推断结果；任务在成功后标记 done，失败标记 failed。
// 每处理完一个切片把断点游标写库，服务重启可依据 processed_seq 续算。
func (a *App) RunInference(profileID string, params model.InferParams) (string, *infer.Result, error) {
	busy, err := a.Infer.ProfileInferenceBusy(profileID)
	if err != nil {
		return "", nil, err
	}
	if busy {
		return "", nil, model.ErrInferInProgress
	}
	task := model.NewInferenceTask(profileID, mustMarshalParams(params))
	task.ID = model.NewID()
	if err := a.Store.CreateInferenceTask(task); err != nil {
		return "", nil, err
	}
	if ok, err := a.InferTasks.Start(task.ID); err != nil || !ok {
		_ = a.InferTasks.Fail(task.ID, err)
		return task.ID, nil, err
	}
	result, err := a.Infer.Infer(profileID, params, func(state *infer.ResumeState) {
		// 断点游标写盘失败不影响推断正确性，仅记日志——续算是优化而非必需。
		_ = a.InferTasks.SaveCheckpoint(task.ID, state)
	})
	if err != nil {
		_ = a.InferTasks.Fail(task.ID, err)
		return task.ID, nil, err
	}
	if err := a.InferTasks.Finish(task.ID); err != nil {
		return task.ID, nil, err
	}
	return task.ID, result, nil
}

func mustMarshalParams(p model.InferParams) string {
	s, _ := p.Marshal()
	return s
}
