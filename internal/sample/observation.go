package sample

import (
	"fmt"

	"task196-bubblechron/internal/model"
)

// RecordObservation 写入气泡观测：指纹幂等——相同内容重复提交返回既有记录。
func (s *Service) RecordObservation(sliceID string, count int64, density, gasVol, pressure, temp float64) (*model.Observation, bool, error) {
	if _, err := s.st.GetSlice(sliceID); err != nil {
		return nil, false, err
	}
	o, err := model.NewObservation(sliceID, count, density, gasVol, pressure, temp)
	if err != nil {
		return nil, false, err
	}
	fp := Fingerprint(sliceID, count, density, gasVol, pressure, temp)
	o.Fingerprint = fp
	if existing, err := s.st.GetObservationByFingerprint(fp); err == nil || model.AsDomainError(err) != nil {
		return existing, true, nil
	}
	o.ID = model.NewID()
	if err := s.st.CreateObservation(o); err != nil {
		return nil, false, err
	}
	return o, false, nil
}

// ListObservations 列出某切片全部观测。
func (s *Service) ListObservations(sliceID string) ([]*model.Observation, error) {
	return s.st.ListObservationsBySlice(sliceID)
}

// HasObservation 判断切片是否已有观测。
func (s *Service) HasObservation(sliceID string) (bool, error) {
	_, err := s.st.LatestObservationBySlice(sliceID)
	if err != nil {
		if model.AsDomainError(err) != nil {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Fingerprint 计算观测内容指纹：切片 + 五项物理量。
func Fingerprint(sliceID string, count int64, density, gasVol, pressure, temp float64) string {
	raw := fmt.Sprintf("slice=%s|count=%d|density=%.6f|gas=%.6f|pressure=%.6f|temp=%.6f",
		sliceID, count, density, gasVol, pressure, temp)
	return hashString(raw)
}

// LatestObservation 返回切片最近一次观测；无观测返回 model.ErrNotFound。
func (s *Service) LatestObservation(sliceID string) (*model.Observation, error) {
	return s.st.LatestObservationBySlice(sliceID)
}
