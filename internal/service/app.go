// Package service 组合各业务包，提供应用级编排与自检入口。
package service

import (
	"sync"
	"sync/atomic"
	"time"

	"task196-bubblechron/internal/constraint"
	"task196-bubblechron/internal/infer"
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/sample"
	"task196-bubblechron/internal/store"
	"task196-bubblechron/internal/version"
)

// App 应用根对象：聚合各领域服务与存储。
type App struct {
	Store      *store.Store
	Sample     *sample.Service
	Constraint *constraint.Service
	Infer      *infer.Service
	Version    *version.Service
	InferTasks *infer.TaskManager

	// inflight 以剖面为粒度的进程内推断槽位（"执行中" 标记）。
	// 采用非阻塞抢占：同一剖面已有推断在执行时，新请求立即失败为并发冲突，
	// 而非阻塞等待——这与"幂等可重跑"语义一致（推断结束后槽位释放，允许后续重跑）。
	// 这是并发不变量的主防线；Store.ClaimInferenceTask 的原子抢占为持久化层次级防线。
	inflight *sync.Map // map[string]*sync.Mutex

	// 测试钩子：slowInfer 仅在测试中设为非零，占住槽位后、释放前的延迟，
	// 放大并发窗口使其余请求在第一个推断运行期间到达、被 try-lock 拒绝。
	// inflightStarted 标记首个请求已占住槽位，供测试观测。生产路径始终为 0。
	inflightStarted atomic.Bool
	slowInfer       time.Duration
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
		inflight:   &sync.Map{},
	}
}

// tryAcquireInflight 尝试非阻塞地占用剖面的推断槽位。
// 返回 (true, release)：占用成功，调用方须在推断执行结束后调用 release 释放槽位。
// 返回 (false, nil)：该剖面已有推断在执行，调用方应收到 ErrInferInProgress。
func (a *App) tryAcquireInflight(profileID string) (bool, func()) {
	muAny, _ := a.inflight.LoadOrStore(profileID, &sync.Mutex{})
	mu := muAny.(*sync.Mutex)
	if !mu.TryLock() {
		return false, nil
	}
	return true, func() { mu.Unlock() }
}

// RunInference 便捷入口：创建推断任务记录并执行推断。
// 并发不变量：同一剖面同时收到多个推断请求时，恰有一个实际运行，其余立即收到
// ErrInferInProgress（HTTP 409）。由进程内非阻塞抢占（整段执行期持有槽位）作为主防线，
// Store.ClaimInferenceTask 原子抢占作为持久化层次级防线，双重保证不会出现多个成功推断。
// 推断为幂等重跑：结束后槽位释放，允许后续（非并发）重跑。
// 返回任务 ID 与推断结果；任务在成功后标记 done，失败标记 failed。
func (a *App) RunInference(profileID string, params model.InferParams) (string, *infer.Result, error) {
	// 进程内非阻塞抢占：占用剖面推断槽位，整段执行期间不释放。
	// 这是并发不变量的关键——同一剖面的并发请求恰有一个抢占成功，其余立即失败。
	acquired, release := a.tryAcquireInflight(profileID)
	if !acquired {
		return "", nil, model.ErrInferInProgress
	}
	defer release()
	a.inflightStarted.Store(true)
	defer a.inflightStarted.Store(false)
	// 仅测试用：放慢首个推断，放大并发窗口。生产为 0。
	if a.slowInfer > 0 {
		time.Sleep(a.slowInfer)
	}

	// 乐观预检：快速拒绝明显冲突的请求（同剖面已有 queued/running 任务），
	// 例如前一次推断崩溃留下 running 任务未清理的情况。
	if busy, err := a.Infer.ProfileInferenceBusy(profileID); err != nil {
		return "", nil, err
	} else if busy {
		return "", nil, model.ErrInferInProgress
	}

	// 原子抢占：插入新任务当且仅当同剖面无 queued/running 任务。
	// 检查与插入在单条 SQL 内完成，作为持久化层防线（跨进程/重启场景）。
	task := model.NewInferenceTask(profileID, mustMarshalParams(params))
	task.ID = model.NewID()
	if err := a.Store.ClaimInferenceTask(task); err != nil {
		return "", nil, err
	}
	if ok, err := a.InferTasks.Start(task.ID); err != nil || !ok {
		_ = a.InferTasks.Fail(task.ID, err)
		return task.ID, nil, err
	}
	result, err := a.Infer.Infer(profileID, params)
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
