package infer

import (
	"encoding/json"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// ResumeState 推断任务的持久化游标，支持中断后从断点续算。
type ResumeState struct {
	Phase         string  `json:"phase"`
	ProcessedSeq  int     `json:"processed_seq"`
	GlobalMinKA   float64 `json:"global_min_ka"`
	AccumulatedKA float64 `json:"accumulated_ka"`
	LastSliceID   string  `json:"last_slice_id"`
}

// NewResumeState 构造初始游标。
func NewResumeState() *ResumeState {
	return &ResumeState{Phase: "idle", ProcessedSeq: 0, GlobalMinKA: 0, AccumulatedKA: 0}
}

// Marshal 序列化游标为 JSON。
func (r *ResumeState) Marshal() string {
	b, _ := json.Marshal(r)
	return string(b)
}

// UnmarshalResumeState 反序列化游标；非法 JSON 回退初始状态。
func UnmarshalResumeState(s string) *ResumeState {
	r := NewResumeState()
	if s == "" {
		return r
	}
	_ = json.Unmarshal([]byte(s), r)
	return r
}

// TaskManager 推断任务的状态机与断点持久化。
type TaskManager struct {
	st *store.Store
}

// NewTaskManager 构造任务管理器。
func NewTaskManager(st *store.Store) *TaskManager {
	return &TaskManager{st: st}
}

// Start 启动任务（queued → running），返回启动成功与否。
func (m *TaskManager) Start(taskID string) (bool, error) {
	if err := m.st.UpdateTaskStatus(taskID, model.TaskStatusQueued, model.TaskStatusRunning); err != nil {
		return false, err
	}
	return true, nil
}

// SaveCheckpoint 保存断点游标（每处理一个切片调用一次）。
// 把 ResumeState 序列化为 JSON 后委托存储层落库；落库失败不中断推断——
// 游标只是续算优化，缺失时退回全量重算，不应让一次写盘失败毁掉整次推断。
func (m *TaskManager) SaveCheckpoint(taskID string, state *ResumeState) error {
	if state == nil {
		state = NewResumeState()
	}
	return m.st.SaveTaskResumeState(taskID, state.Marshal())
}

// Finish 完成任务（running → done）。
func (m *TaskManager) Finish(taskID string) error {
	return m.st.UpdateTaskStatus(taskID, model.TaskStatusRunning, model.TaskStatusDone)
}

// Fail 标记失败（running → failed），记录原因。
func (m *TaskManager) Fail(taskID string, err error) error {
	if err == nil {
		err = model.NewInvalidInput("未知推断错误")
	}
	return m.st.MarkTaskFailed(taskID, err.Error())
}
