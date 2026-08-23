// Package constraint 维护年龄先验（硬锚点标记）与单调性约束，
// 在推断前校验数据合法性，并向推断求解器提供锚点区间。
package constraint

import (
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// Service 约束服务：标记管理、单调性预检、锚点区间提取。
type Service struct {
	st *store.Store
}

// NewService 构造约束服务。
func NewService(st *store.Store) *Service {
	return &Service{st: st}
}

// CreateMarker 登记年龄标记。
func (s *Service) CreateMarker(coreID string, depth, age, lower, upper float64, source string) (*model.AgeMarker, error) {
	core, err := s.st.GetCore(coreID)
	if err != nil {
		return nil, err
	}
	if !core.DepthContains(depth) {
		return nil, model.NewInvalidInput("标记深度 %v 超出冰芯范围 [%v, %v]", depth, core.TopDepthCM, core.BottomDepthCM)
	}
	m, err := model.NewAgeMarker(coreID, depth, age, lower, upper, source)
	if err != nil {
		return nil, err
	}
	m.ID = model.NewID()
	if err := s.st.CreateAgeMarker(m); err != nil {
		return nil, err
	}
	return m, nil
}

// ListMarkers 列出某冰芯全部标记。
func (s *Service) ListMarkers(coreID string) ([]*model.AgeMarker, error) {
	return s.st.ListMarkersByCore(coreID)
}

// TransitionMarker 流转标记状态（候选 → 锁定 → 撤销）。
func (s *Service) TransitionMarker(id string, to model.MarkerStatus) (*model.AgeMarker, error) {
	m, err := s.st.GetAgeMarker(id)
	if err != nil {
		return nil, err
	}
	if !model.ValidMarkerTransitions(m.Status)[to] {
		return nil, model.NewInvalidStateMsg("标记状态 %s 不允许流转到 %s", m.Status, to)
	}
	if err := s.st.UpdateMarkerStatus(id, m.Status, to); err != nil {
		return nil, err
	}
	m.Status = to
	return m, nil
}

// LockedMarkers 返回某冰芯全部锁定硬锚点，按深度升序。
func (s *Service) LockedMarkers(coreID string) ([]*model.AgeMarker, error) {
	return s.st.ListLockedMarkersByCore(coreID)
}
