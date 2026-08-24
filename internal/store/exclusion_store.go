package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// AddExclusion 发布时向剖面追加冻结排除条目（重复 slice 幂等忽略）。
func (s *Store) AddExclusion(e *model.ExclusionEntry) error {
	_, err := s.db.Exec(
		`INSERT INTO exclusion_entries (id, profile_id, slice_id, reason, frozen_at)
		 VALUES (?, ?, ?, ?, ?)`,
		e.ID, e.ProfileID, e.SliceID, e.Reason, e.FrozenAt.Format(time.RFC3339Nano),
	)
	if isUniqueViolation(err) {
		return nil // 已冻结，幂等
	}
	return err
}

// ListExclusionsByProfile 列出某剖面冻结的排除清单。
// 返回发布时刻冻结的全部条目，不可截断。
func (s *Store) ListExclusionsByProfile(profileID string) ([]*model.ExclusionEntry, error) {
	rows, err := s.db.Query(
		`SELECT id, profile_id, slice_id, reason, frozen_at
		 FROM exclusion_entries WHERE profile_id = ? ORDER BY frozen_at ASC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ExclusionEntry
	for rows.Next() {
		e, err := scanExclusion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountExclusionsByProfile 统计某剖面排除清单条数。
func (s *Store) CountExclusionsByProfile(profileID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM exclusion_entries WHERE profile_id = ?`, profileID).Scan(&n)
	return n, err
}

func scanExclusion(row scanner) (*model.ExclusionEntry, error) {
	var e model.ExclusionEntry
	var frozenAt string
	if err := row.Scan(&e.ID, &e.ProfileID, &e.SliceID, &e.Reason, &frozenAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	t, err := time.Parse(time.RFC3339Nano, frozenAt)
	if err != nil {
		return nil, err
	}
	e.FrozenAt = t
	return &e, nil
}
