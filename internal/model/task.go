package model

import "time"

// ExclusionEntry 发布剖面的冻结排除清单条目。
// 发布时把当时标记为污染的切片全部冻结，后续不可改写。
type ExclusionEntry struct {
	ID        string    `json:"id"`
	ProfileID string    `json:"profile_id"`
	SliceID   string    `json:"slice_id"`
	Reason    string    `json:"reason"`
	FrozenAt  time.Time `json:"frozen_at"`
}

// InferenceTask 一次推断任务的执行记录，携带可恢复的游标状态。
// resume_state 为 JSON：{"processed_seq": N, "global_min_ka": X, "phase": "..."}
type InferenceTask struct {
	ID          string     `json:"id"`
	ProfileID   string     `json:"profile_id"`
	Status      TaskStatus `json:"status"`
	ParamsJSON  string     `json:"params_json"`
	ResumeState string     `json:"resume_state"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	Error       string     `json:"error,omitempty"`
}

// NewInferenceTask 构造排队中的推断任务。
func NewInferenceTask(profileID, paramsJSON string) *InferenceTask {
	return &InferenceTask{
		ProfileID:   profileID,
		Status:      TaskStatusQueued,
		ParamsJSON:  paramsJSON,
		ResumeState: `{"processed_seq":0,"global_min_ka":0,"phase":"idle"}`,
	}
}
