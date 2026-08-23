package model

// CoreStatus 冰芯生命周期状态。
type CoreStatus string

const (
	CoreStatusRegistered CoreStatus = "registered" // 建档
	CoreStatusCollecting CoreStatus = "collecting" // 采集中
	CoreStatusAnalyzing  CoreStatus = "analyzing"  // 分析中
	CoreStatusArchived   CoreStatus = "archived"   // 已封存
)

// ValidCoreTransitions 返回从给定状态允许流转到的目标状态集合。
func ValidCoreTransitions(from CoreStatus) map[CoreStatus]bool {
	switch from {
	case CoreStatusRegistered:
		return map[CoreStatus]bool{CoreStatusCollecting: true, CoreStatusArchived: true}
	case CoreStatusCollecting:
		return map[CoreStatus]bool{CoreStatusAnalyzing: true, CoreStatusRegistered: true, CoreStatusArchived: true}
	case CoreStatusAnalyzing:
		return map[CoreStatus]bool{CoreStatusArchived: true, CoreStatusCollecting: true}
	case CoreStatusArchived:
		return map[CoreStatus]bool{}
	default:
		return map[CoreStatus]bool{}
	}
}

// SliceStatus 切片生命周期状态。
type SliceStatus string

const (
	SliceStatusPending      SliceStatus = "pending"      // 待测
	SliceStatusAccepted     SliceStatus = "accepted"     // 已接收
	SliceStatusContaminated SliceStatus = "contaminated" // 污染
	SliceStatusIncorporated SliceStatus = "incorporated" // 已纳入发布剖面
)

// ValidSliceTransitions 返回切片允许的目标状态集合。
func ValidSliceTransitions(from SliceStatus) map[SliceStatus]bool {
	switch from {
	case SliceStatusPending:
		return map[SliceStatus]bool{SliceStatusAccepted: true, SliceStatusContaminated: true}
	case SliceStatusAccepted:
		return map[SliceStatus]bool{SliceStatusContaminated: true, SliceStatusIncorporated: true}
	case SliceStatusContaminated:
		return map[SliceStatus]bool{SliceStatusAccepted: true, SliceStatusIncorporated: true}
	case SliceStatusIncorporated:
		// 已纳入发布剖面的切片由发布语义约束，不允许再改状态。
		return map[SliceStatus]bool{}
	default:
		return map[SliceStatus]bool{}
	}
}

// MarkerStatus 年龄标记状态。
type MarkerStatus string

const (
	MarkerStatusCandidate MarkerStatus = "candidate" // 候选
	MarkerStatusLocked    MarkerStatus = "locked"    // 锁定（硬锚点）
	MarkerStatusRevoked   MarkerStatus = "revoked"   // 撤销
)

// ValidMarkerTransitions 返回标记允许的目标状态集合。
func ValidMarkerTransitions(from MarkerStatus) map[MarkerStatus]bool {
	switch from {
	case MarkerStatusCandidate:
		return map[MarkerStatus]bool{MarkerStatusLocked: true, MarkerStatusRevoked: true}
	case MarkerStatusLocked:
		return map[MarkerStatus]bool{MarkerStatusRevoked: true}
	case MarkerStatusRevoked:
		return map[MarkerStatus]bool{MarkerStatusCandidate: true}
	default:
		return map[MarkerStatus]bool{}
	}
}

// ProfileStatus 年代剖面状态。
type ProfileStatus string

const (
	ProfileStatusPending  ProfileStatus = "pending"  // 待推断
	ProfileStatusConflict ProfileStatus = "conflict" // 约束冲突
	ProfileStatusInferred ProfileStatus = "inferred" // 已推断
	ProfileStatusPublished ProfileStatus = "published" // 已发布
)

// ValidProfileTransitions 返回剖面允许的目标状态集合。
func ValidProfileTransitions(from ProfileStatus) map[ProfileStatus]bool {
	switch from {
	case ProfileStatusPending:
		return map[ProfileStatus]bool{ProfileStatusConflict: true, ProfileStatusInferred: true}
	case ProfileStatusConflict:
		return map[ProfileStatus]bool{ProfileStatusInferred: true}
	case ProfileStatusInferred:
		return map[ProfileStatus]bool{ProfileStatusPublished: true, ProfileStatusConflict: true}
	case ProfileStatusPublished:
		return map[ProfileStatus]bool{} // 已发布不可再流转
	default:
		return map[ProfileStatus]bool{}
	}
}

// TaskStatus 推断任务状态。
type TaskStatus string

const (
	TaskStatusQueued   TaskStatus = "queued"
	TaskStatusRunning  TaskStatus = "running"
	TaskStatusDone     TaskStatus = "done"
	TaskStatusFailed   TaskStatus = "failed"
)

// ValidTaskTransitions 返回任务允许的目标状态集合。
func ValidTaskTransitions(from TaskStatus) map[TaskStatus]bool {
	switch from {
	case TaskStatusQueued:
		return map[TaskStatus]bool{TaskStatusRunning: true, TaskStatusFailed: true}
	case TaskStatusRunning:
		return map[TaskStatus]bool{TaskStatusDone: true, TaskStatusFailed: true}
	case TaskStatusDone:
		return map[TaskStatus]bool{}
	case TaskStatusFailed:
		return map[TaskStatus]bool{TaskStatusRunning: true}
	default:
		return map[TaskStatus]bool{}
	}
}
