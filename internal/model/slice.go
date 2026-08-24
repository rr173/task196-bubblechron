package model

import "time"

// Slice 冰芯切片：沿深度切分的观测单元。
type Slice struct {
	ID            string      `json:"id"`
	CoreID        string      `json:"core_id"`
	Seq           int         `json:"seq"`
	TopDepthCM    float64     `json:"top_depth_cm"`
	BottomDepthCM float64     `json:"bottom_depth_cm"`
	ThicknessCM   float64     `json:"thickness_cm"`
	Status        SliceStatus `json:"status"`
	ReceivedAt    *time.Time  `json:"received_at,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
}

// NewSlice 构造切片并校验厚度为正。
func NewSlice(coreID string, seq int, top, bottom float64) (*Slice, error) {
	if coreID == "" {
		return nil, NewInvalidInput("切片必须属于某个冰芯")
	}
	if seq <= 0 {
		return nil, NewInvalidInput("切片序号必须为正整数")
	}
	if top < 0 || bottom <= top {
		return nil, ErrNegativeThickness
	}
	now := time.Now().UTC()
	return &Slice{
		CoreID:        coreID,
		Seq:           seq,
		TopDepthCM:    top,
		BottomDepthCM: bottom,
		ThicknessCM:   bottom - top,
		Status:        SliceStatusPending,
		CreatedAt:     now,
	}, nil
}

// MarkReceived 标记切片为已接收，并记录首次接收时间。
// 已有接收时间的切片再次接收时保留首次时间，不覆盖。
func (s *Slice) MarkReceived() {
	s.Status = SliceStatusAccepted
	if s.ReceivedAt == nil {
		now := time.Now().UTC()
		s.ReceivedAt = &now
	}
}
