package model

import "time"

// ChronologyProfile 年代剖面：一次推断的版本化结果容器。
// 同一冰芯可产生多个版本，每个版本从 pending 开始，最终可发布为不可变快照。
type ChronologyProfile struct {
	ID          string        `json:"id"`
	CoreID      string        `json:"core_id"`
	Version     int           `json:"version"`
	Status      ProfileStatus `json:"status"`
	ParamsJSON  string        `json:"params_json"`
	CreatedAt   time.Time     `json:"created_at"`
	PublishedAt *time.Time    `json:"published_at,omitempty"`
}

// NewChronologyProfile 构造待推断剖面（version 由调用方分配）。
func NewChronologyProfile(coreID string, version int, paramsJSON string) (*ChronologyProfile, error) {
	if coreID == "" {
		return nil, NewInvalidInput("剖面必须属于某个冰芯")
	}
	if version <= 0 {
		return nil, NewInvalidInput("剖面版本号必须为正整数")
	}
	return &ChronologyProfile{
		CoreID:     coreID,
		Version:    version,
		Status:     ProfileStatusPending,
		ParamsJSON: paramsJSON,
		CreatedAt:  time.Now().UTC(),
	}, nil
}
