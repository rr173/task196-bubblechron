// Package version 负责年代剖面的版本化生命周期：
// 创建版本、发布冻结（排除清单）、快照与版本差异对比。
package version

import (
	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// Service 剖面版本服务。
type Service struct {
	st *store.Store
}

// NewService 构造版本服务。
func NewService(st *store.Store) *Service {
	return &Service{st: st}
}

// CreateProfile 为冰芯创建下一个版本的待推断剖面。
func (s *Service) CreateProfile(coreID string, params model.InferParams) (*model.ChronologyProfile, error) {
	if _, err := s.st.GetCore(coreID); err != nil {
		return nil, err
	}
	if _, err := s.st.ListSlicesByCore(coreID); err != nil {
		return nil, err
	}
	version, err := s.st.NextProfileVersion(coreID)
	if err != nil {
		return nil, err
	}
	paramsJSON, err := params.Marshal()
	if err != nil {
		return nil, err
	}
	p, err := model.NewChronologyProfile(coreID, version, paramsJSON)
	if err != nil {
		return nil, err
	}
	p.ID = model.NewID()
	if err := s.st.CreateProfile(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetProfile 查询剖面。
func (s *Service) GetProfile(id string) (*model.ChronologyProfile, error) {
	return s.st.GetProfile(id)
}

// ListProfiles 列出某冰芯全部剖面。
func (s *Service) ListProfiles(coreID string) ([]*model.ChronologyProfile, error) {
	return s.st.ListProfilesByCore(coreID)
}

// LatestProfile 返回某冰芯最新剖面。
func (s *Service) LatestProfile(coreID string) (*model.ChronologyProfile, error) {
	return s.st.LatestProfileByCore(coreID)
}

// LayerEstimates 返回剖面层估计。
func (s *Service) LayerEstimates(profileID string) ([]*model.LayerEstimate, error) {
	return s.st.ListLayersByProfile(profileID)
}

// Conflicts 返回剖面冲突列表。
func (s *Service) Conflicts(profileID string) ([]*model.Conflict, error) {
	return s.st.ListConflictsByProfile(profileID)
}
