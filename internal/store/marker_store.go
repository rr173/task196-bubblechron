package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateAgeMarker 插入年龄标记。
func (s *Store) CreateAgeMarker(m *model.AgeMarker) error {
	_, err := s.db.Exec(
		`INSERT INTO age_markers (id, core_id, depth_cm, age_ka, age_lower_ka, age_upper_ka, source, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.CoreID, m.DepthCM, m.AgeKA, m.AgeLowerKA, m.AgeUpperKA, m.Source,
		string(m.Status), m.CreatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// GetAgeMarker 按 ID 查询标记。
func (s *Store) GetAgeMarker(id string) (*model.AgeMarker, error) {
	row := s.db.QueryRow(
		`SELECT id, core_id, depth_cm, age_ka, age_lower_ka, age_upper_ka, source, status, created_at
		 FROM age_markers WHERE id = ?`, id,
	)
	return scanMarker(row)
}

// ListMarkersByCore 列出某冰芯全部标记，按深度升序。
func (s *Store) ListMarkersByCore(coreID string) ([]*model.AgeMarker, error) {
	rows, err := s.db.Query(
		`SELECT id, core_id, depth_cm, age_ka, age_lower_ka, age_upper_ka, source, status, created_at
		 FROM age_markers WHERE core_id = ? ORDER BY depth_cm ASC`, coreID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.AgeMarker
	for rows.Next() {
		m, err := scanMarker(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListLockedMarkersByCore 列出某冰芯锁定的硬锚点标记，按深度升序。
func (s *Store) ListLockedMarkersByCore(coreID string) ([]*model.AgeMarker, error) {
	rows, err := s.db.Query(
		`SELECT id, core_id, depth_cm, age_ka, age_lower_ka, age_upper_ka, source, status, created_at
		 FROM age_markers WHERE core_id = ? AND status = 'locked' ORDER BY depth_cm ASC`, coreID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.AgeMarker
	for rows.Next() {
		m, err := scanMarker(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpdateMarkerStatus 更新标记状态（乐观校验）。
func (s *Store) UpdateMarkerStatus(id string, from, to model.MarkerStatus) error {
	res, err := s.db.Exec(
		`UPDATE age_markers SET status = ? WHERE id = ? AND status = ?`,
		string(to), id, string(from),
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrInvalidState
	}
	return nil
}

// CountMarkersByCore 统计某冰芯标记数（含状态过滤）。
func (s *Store) CountMarkersByCore(coreID string, status model.MarkerStatus) (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM age_markers WHERE core_id = ? AND status = ?`, coreID, string(status)).Scan(&n)
	return n, err
}

func scanMarker(row scanner) (*model.AgeMarker, error) {
	var m model.AgeMarker
	var status, createdAt string
	if err := row.Scan(&m.ID, &m.CoreID, &m.DepthCM, &m.AgeKA, &m.AgeLowerKA, &m.AgeUpperKA,
		&m.Source, &status, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	m.Status = model.MarkerStatus(status)
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	m.CreatedAt = t
	return &m, nil
}
