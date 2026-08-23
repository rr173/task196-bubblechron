package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateObservation 插入观测记录；指纹重复时返回幂等冲突（调用方可按指纹查询已有记录）。
func (s *Store) CreateObservation(o *model.Observation) error {
	_, err := s.db.Exec(
		`INSERT INTO observations (id, slice_id, bubble_count, density_g_cm3, gas_volume_ml, pressure_mbar, temp_c, fingerprint, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.ID, o.SliceID, o.BubbleCount, o.DensityGCM3, o.GasVolumeML, o.PressureMbar, o.TempC,
		o.Fingerprint, o.CreatedAt.Format(time.RFC3339Nano),
	)
	if isUniqueViolation(err) {
		return model.NewConflictError("观测指纹重复，记录已存在（幂等）")
	}
	return err
}

// GetObservationByFingerprint 按指纹查询已有观测（幂等路径）。
func (s *Store) GetObservationByFingerprint(fp string) (*model.Observation, error) {
	row := s.db.QueryRow(
		`SELECT id, slice_id, bubble_count, density_g_cm3, gas_volume_ml, pressure_mbar, temp_c, fingerprint, created_at
		 FROM observations WHERE fingerprint = ?`, fp,
	)
	o, err := scanObservation(row)
	if errors.Is(err, model.ErrNotFound) {
		return nil, nil
	}
	return o, err
}

// ListObservationsBySlice 列出某切片全部观测，按时间升序。
func (s *Store) ListObservationsBySlice(sliceID string) ([]*model.Observation, error) {
	rows, err := s.db.Query(
		`SELECT id, slice_id, bubble_count, density_g_cm3, gas_volume_ml, pressure_mbar, temp_c, fingerprint, created_at
		 FROM observations WHERE slice_id = ? ORDER BY created_at ASC`, sliceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Observation
	for rows.Next() {
		o, err := scanObservation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// LatestObservationBySlice 返回某切片最近一次观测；无观测时返回 model.ErrNotFound。
func (s *Store) LatestObservationBySlice(sliceID string) (*model.Observation, error) {
	row := s.db.QueryRow(
		`SELECT id, slice_id, bubble_count, density_g_cm3, gas_volume_ml, pressure_mbar, temp_c, fingerprint, created_at
		 FROM observations WHERE slice_id = ? ORDER BY created_at DESC LIMIT 1`, sliceID,
	)
	return scanObservation(row)
}

// CountObservations 统计观测总数。
func (s *Store) CountObservations() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM observations`).Scan(&n)
	return n, err
}

func scanObservation(row scanner) (*model.Observation, error) {
	var o model.Observation
	var createdAt string
	if err := row.Scan(&o.ID, &o.SliceID, &o.BubbleCount, &o.DensityGCM3, &o.GasVolumeML,
		&o.PressureMbar, &o.TempC, &o.Fingerprint, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	o.CreatedAt = t
	return &o, nil
}
