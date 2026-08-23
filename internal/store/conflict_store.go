package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateConflict 插入一条冲突记录。
func (s *Store) CreateConflict(c *model.Conflict) error {
	sliceIDs, err := json.Marshal(c.SliceIDs)
	if err != nil {
		return err
	}
	markerIDs, err := json.Marshal(c.MarkerIDs)
	if err != nil {
		return err
	}
	blocking := 0
	if c.Blocking {
		blocking = 1
	}
	_, err = s.db.Exec(
		`INSERT INTO conflicts (id, profile_id, conflict_type, blocking, description, slice_ids, marker_ids, detail_json, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.ProfileID, string(c.Type), blocking, c.Description, string(sliceIDs), string(markerIDs),
		c.DetailJSON, c.CreatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// ReplaceConflicts 清空并重写某剖面的冲突（重跑推断语义）。
func (s *Store) ReplaceConflicts(profileID string, conflicts []*model.Conflict) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM conflicts WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	for _, c := range conflicts {
		sliceIDs, err := json.Marshal(c.SliceIDs)
		if err != nil {
			return err
		}
		markerIDs, err := json.Marshal(c.MarkerIDs)
		if err != nil {
			return err
		}
		blocking := 0
		if c.Blocking {
			blocking = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO conflicts (id, profile_id, conflict_type, blocking, description, slice_ids, marker_ids, detail_json, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.ID, profileID, string(c.Type), blocking, c.Description, string(sliceIDs), string(markerIDs),
			c.DetailJSON, c.CreatedAt.Format(time.RFC3339Nano),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListConflictsByProfile 列出某剖面全部冲突。
func (s *Store) ListConflictsByProfile(profileID string) ([]*model.Conflict, error) {
	rows, err := s.db.Query(
		`SELECT id, profile_id, conflict_type, blocking, description, slice_ids, marker_ids, detail_json, created_at
		 FROM conflicts WHERE profile_id = ? ORDER BY blocking DESC, created_at ASC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Conflict
	for rows.Next() {
		c, err := scanConflict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// HasBlockingConflicts 判断某剖面是否存在阻塞性冲突。
func (s *Store) HasBlockingConflicts(profileID string) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM conflicts WHERE profile_id = ? AND blocking = 1`, profileID).Scan(&n)
	return n > 0, err
}

func scanConflict(row scanner) (*model.Conflict, error) {
	var c model.Conflict
	var typ string
	var blocking int
	var sliceIDs, markerIDs, createdAt string
	if err := row.Scan(&c.ID, &c.ProfileID, &typ, &blocking, &c.Description,
		&sliceIDs, &markerIDs, &c.DetailJSON, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	c.Type = model.ConflictType(typ)
	c.Blocking = blocking == 1
	_ = json.Unmarshal([]byte(sliceIDs), &c.SliceIDs)
	_ = json.Unmarshal([]byte(markerIDs), &c.MarkerIDs)
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	c.CreatedAt = t
	return &c, nil
}
