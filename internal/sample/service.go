// Package sample 负责冰芯与切片的生命周期管理、气泡观测写入与指纹幂等。
package sample

import (
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// Service 样本管理服务：组合 store 提供领域操作。
type Service struct {
	st *store.Store
}

// NewService 构造样本服务。
func NewService(st *store.Store) *Service {
	return &Service{st: st}
}

// CreateCore 创建冰芯；同名幂等：已存在则直接返回既有记录。
func (s *Service) CreateCore(name, site string, top, bottom float64) (*model.Core, bool, error) {
	if existing, err := s.st.GetCoreByName(name); err == nil {
		return existing, true, nil
	}
	c, err := model.NewCore(name, site, top, bottom)
	if err != nil {
		return nil, false, err
	}
	c.ID = model.NewID()
	if err := s.st.CreateCore(c); err != nil {
		return nil, false, err
	}
	return c, false, nil
}

// GetCore 查询冰芯。
func (s *Service) GetCore(id string) (*model.Core, error) {
	return s.st.GetCore(id)
}

// ListCores 列出全部冰芯。
func (s *Service) ListCores() ([]*model.Core, error) {
	return s.st.ListCores()
}

// TransitionCore 流转冰芯状态（校验合法转移）。
func (s *Service) TransitionCore(id string, to model.CoreStatus) (*model.Core, error) {
	c, err := s.st.GetCore(id)
	if err != nil {
		return nil, err
	}
	if !model.ValidCoreTransitions(c.Status)[to] {
		return nil, model.NewInvalidStateMsg("冰芯状态 %s 不允许流转到 %s", c.Status, to)
	}
	if err := s.st.UpdateCoreStatus(id, c.Status, to); err != nil {
		return nil, err
	}
	c.Status = to
	return c, nil
}
