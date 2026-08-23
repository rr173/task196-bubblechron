package model

import "time"

// ConflictType 约束冲突类型。
type ConflictType string

const (
	ConflictNegativeThickness       ConflictType = "negative_thickness"        // 负厚度切片
	ConflictDuplicateSlice          ConflictType = "duplicate_slice"           // 重复深度段
	ConflictReversedMarker          ConflictType = "reversed_marker"           // 硬标记深度-年龄逆序
	ConflictMarkerIntervalEmpty     ConflictType = "marker_interval_empty"     // 硬标记区间与传播区间无交集
	ConflictNonMonotonic            ConflictType = "non_monotonic"             // 层间区间交空，无法保持单调
	ConflictContaminatedParticipate ConflictType = "contaminated_participate"  // 污染切片参与推断
	ConflictGapExcessive            ConflictType = "gap_excessive"             // 层间缺口导致不确定性超阈值
)

// Blocking 判断该冲突是否阻塞推断（非阻塞为可解释警告）。
func (t ConflictType) Blocking() bool {
	switch t {
	case ConflictReversedMarker, ConflictMarkerIntervalEmpty, ConflictNonMonotonic:
		return true
	default:
		return false
	}
}

// Conflict 一条约束冲突或解释。
type Conflict struct {
	ID          string       `json:"id"`
	ProfileID   string       `json:"profile_id"`
	Type        ConflictType `json:"type"`
	Blocking    bool         `json:"blocking"`
	Description string       `json:"description"`
	SliceIDs    []string     `json:"slice_ids"`
	MarkerIDs   []string     `json:"marker_ids"`
	DetailJSON  string       `json:"detail_json"`
	CreatedAt   time.Time    `json:"created_at"`
}

// NewConflict 构造冲突记录（自动分配 ID）。
func NewConflict(profileID string, typ ConflictType, desc string, sliceIDs, markerIDs []string, detailJSON string) *Conflict {
	return &Conflict{
		ID:          NewID(),
		ProfileID:   profileID,
		Type:        typ,
		Blocking:    typ.Blocking(),
		Description: desc,
		SliceIDs:    sliceIDs,
		MarkerIDs:   markerIDs,
		DetailJSON:  detailJSON,
		CreatedAt:   time.Now().UTC(),
	}
}
