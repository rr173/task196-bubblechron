package sample

import (
	"fmt"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateSlice 登记切片：校验冰芯存在、深度位于冰芯范围内、厚度为正、深度段不重复。
func (s *Service) CreateSlice(coreID string, seq int, top, bottom float64) (*model.Slice, error) {
	core, err := s.st.GetCore(coreID)
	if err != nil {
		return nil, err
	}
	if top < core.TopDepthCM || bottom > core.BottomDepthCM {
		return nil, model.NewInvalidInput(
			"切片深度 [%v, %v] 超出冰芯范围 [%v, %v]", top, bottom, core.TopDepthCM, core.BottomDepthCM)
	}
	sl, err := model.NewSlice(coreID, seq, top, bottom)
	if err != nil {
		return nil, err
	}
	sl.ID = model.NewID()
	if err := s.st.CreateSlice(sl); err != nil {
		return nil, err
	}
	return sl, nil
}

// CreateSlicesBulk 批量登记连续切片（自检与导入场景）。
// 从 startDepth 起按给定厚度顺序切分；返回登记成功的切片列表。
func (s *Service) CreateSlicesBulk(coreID string, startDepth float64, thicknesses []float64) ([]*model.Slice, error) {
	core, err := s.st.GetCore(coreID)
	if err != nil {
		return nil, err
	}
	_ = core
	if len(thicknesses) == 0 {
		return nil, model.NewInvalidInput("切片厚度列表不能为空")
	}
	seqCount, err := s.st.CountSlicesByCore(coreID)
	if err != nil {
		return nil, err
	}
	var out []*model.Slice
	depth := startDepth
	for i, th := range thicknesses {
		if th <= 0 {
			return nil, model.NewInvalidInput("第 %d 片厚度必须为正", i+1)
		}
		sl, err := s.CreateSlice(coreID, seqCount+i+1, depth, depth+th)
		if err != nil {
			return nil, fmt.Errorf("登记第 %d 片失败: %w", i+1, err)
		}
		out = append(out, sl)
		depth += th
	}
	return out, nil
}

// GetSlice 查询切片。
func (s *Service) GetSlice(id string) (*model.Slice, error) {
	return s.st.GetSlice(id)
}

// ListSlices 列出某冰芯全部切片。
func (s *Service) ListSlices(coreID string) ([]*model.Slice, error) {
	return s.st.ListSlicesByCore(coreID)
}

// TransitionSlice 流转切片状态（校验合法转移）。
// 污染与恢复是核心操作：污染切片将被推断排除，恢复后重新纳入。
func (s *Service) TransitionSlice(id string, to model.SliceStatus) (*model.Slice, error) {
	sl, err := s.st.GetSlice(id)
	if err != nil {
		return nil, err
	}
	if !model.ValidSliceTransitions(sl.Status)[to] {
		return nil, model.NewInvalidStateMsg("切片状态 %s 不允许流转到 %s", sl.Status, to)
	}
	// 目标为已接收时，首次接收时间在流转时记录（已有则保留）。
	// 内存对象与持久化共享同一时间戳，避免重载后出现不一致。
	var receivedAt *time.Time
	if to == model.SliceStatusAccepted && sl.ReceivedAt == nil {
		now := time.Now().UTC()
		receivedAt = &now
	} else if sl.ReceivedAt != nil {
		receivedAt = sl.ReceivedAt
	}
	if err := s.st.UpdateSliceStatus(id, sl.Status, to, receivedAt); err != nil {
		return nil, err
	}
	sl.Status = to
	if receivedAt != nil {
		sl.ReceivedAt = receivedAt
	}
	return sl, nil
}

// ContaminateSlices 批量标记污染切片（发布前排除用）。
func (s *Service) ContaminateSlices(ids []string, reason string) (int, error) {
	n := 0
	for _, id := range ids {
		sl, err := s.st.GetSlice(id)
		if err != nil {
			return n, err
		}
		if sl.Status == model.SliceStatusContaminated {
			continue
		}
		if !model.ValidSliceTransitions(sl.Status)[model.SliceStatusContaminated] {
			return n, model.NewInvalidStateMsg("切片 %s 状态 %s 不能标记为污染", id, sl.Status)
		}
		if err := s.st.UpdateSliceStatus(id, sl.Status, model.SliceStatusContaminated, nil); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
