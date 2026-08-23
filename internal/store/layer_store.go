package store

import (
	"database/sql"
	"errors"

	"task196-bubblechron/internal/model"
)

// ReplaceLayerEstimates 在单个事务中清空并重写某剖面的层估计（推断重跑语义）。
func (s *Store) ReplaceLayerEstimates(profileID string, layers []*model.LayerEstimate) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM layer_estimates WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	for _, l := range layers {
		if l.ID == "" {
			l.ID = model.NewID()
		}
		mono := 0
		if l.MonotonicOK {
			mono = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO layer_estimates
			 (id, profile_id, slice_id, seq, depth_top_cm, depth_bottom_cm,
			  age_min_ka, age_max_ka, rate_cm_ka, uncertainty_ka, monotonic_ok)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			l.ID, profileID, l.SliceID, l.Seq, l.DepthTopCM, l.DepthBottomCM,
			l.AgeMinKA, l.AgeMaxKA, l.RateCMKA, l.UncertaintyKA, mono,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListLayersByProfile 列出某剖面全部层估计，按深度序。
func (s *Store) ListLayersByProfile(profileID string) ([]*model.LayerEstimate, error) {
	rows, err := s.db.Query(
		`SELECT id, profile_id, slice_id, seq, depth_top_cm, depth_bottom_cm,
		        age_min_ka, age_max_ka, rate_cm_ka, uncertainty_ka, monotonic_ok
		 FROM layer_estimates WHERE profile_id = ? ORDER BY seq DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.LayerEstimate
	for rows.Next() {
		l, err := scanLayer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// CountLayersByProfile 统计某剖面层估计数。
func (s *Store) CountLayersByProfile(profileID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM layer_estimates WHERE profile_id = ?`, profileID).Scan(&n)
	return n, err
}

// DeleteLayerEstimates 删除某剖面全部层估计（用于重建）。
func (s *Store) DeleteLayerEstimates(profileID string) error {
	_, err := s.db.Exec(`DELETE FROM layer_estimates WHERE profile_id = ?`, profileID)
	return err
}

func scanLayer(row scanner) (*model.LayerEstimate, error) {
	var l model.LayerEstimate
	var mono int
	if err := row.Scan(&l.ID, &l.ProfileID, &l.SliceID, &l.Seq, &l.DepthTopCM, &l.DepthBottomCM,
		&l.AgeMinKA, &l.AgeMaxKA, &l.RateCMKA, &l.UncertaintyKA, &mono); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	l.MonotonicOK = mono == 1
	return &l, nil
}
