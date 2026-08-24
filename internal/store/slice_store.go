package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateSlice 插入切片；同深度段重复返回重复冲突。
func (s *Store) CreateSlice(sl *model.Slice) error {
	_, err := s.db.Exec(
		`INSERT INTO slices (id, core_id, seq, top_depth_cm, bottom_depth_cm, thickness_cm, status, received_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sl.ID, sl.CoreID, sl.Seq, sl.TopDepthCM, sl.BottomDepthCM, sl.ThicknessCM,
		string(sl.Status), nilIfTimeNil(sl.ReceivedAt), sl.CreatedAt.Format(time.RFC3339Nano),
	)
	if isUniqueViolation(err) {
		return model.ErrDuplicateSlice
	}
	return err
}

// GetSlice 按 ID 查询切片。
func (s *Store) GetSlice(id string) (*model.Slice, error) {
	row := s.db.QueryRow(
		`SELECT id, core_id, seq, top_depth_cm, bottom_depth_cm, thickness_cm, status, received_at, created_at
		 FROM slices WHERE id = ?`, id,
	)
	return scanSlice(row)
}

// ListSlicesByCore 列出某冰芯全部切片，按深度（seq）升序。
func (s *Store) ListSlicesByCore(coreID string) ([]*model.Slice, error) {
	rows, err := s.db.Query(
		`SELECT id, core_id, seq, top_depth_cm, bottom_depth_cm, thickness_cm, status, received_at, created_at
		 FROM slices WHERE core_id = ? ORDER BY seq ASC`, coreID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Slice
	for rows.Next() {
		sl, err := scanSlice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sl)
	}
	return out, rows.Err()
}

// UpdateSliceStatus 更新切片状态（乐观校验当前状态）。
// receivedAt 非 nil 时写入首次接收时间，COALESCE 保证已存在的值不被覆盖，
// 从而在状态流转与持久化重载后都保留首次接收时间。
func (s *Store) UpdateSliceStatus(id string, from, to model.SliceStatus, receivedAt *time.Time) error {
	res, err := s.db.Exec(
		`UPDATE slices SET status = ?, received_at = COALESCE(received_at, ?) WHERE id = ? AND status = ?`,
		string(to), nilIfTimeNil(receivedAt), id, string(from),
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

// CountSlicesByCore 统计某冰芯切片数。
func (s *Store) CountSlicesByCore(coreID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM slices WHERE core_id = ?`, coreID).Scan(&n)
	return n, err
}

// HasSlicesWithStatus 判断冰芯是否存在处于给定状态的切片。
func (s *Store) HasSlicesWithStatus(coreID string, status model.SliceStatus) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM slices WHERE core_id = ? AND status = ?`, coreID, string(status)).Scan(&n)
	return n > 0, err
}

func scanSlice(row scanner) (*model.Slice, error) {
	var sl model.Slice
	var status string
	var receivedAt sql.NullString
	var createdAt string
	if err := row.Scan(&sl.ID, &sl.CoreID, &sl.Seq, &sl.TopDepthCM, &sl.BottomDepthCM,
		&sl.ThicknessCM, &status, &receivedAt, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	sl.Status = model.SliceStatus(status)
	if receivedAt.Valid {
		t, err := time.Parse(time.RFC3339Nano, receivedAt.String)
		if err != nil {
			return nil, err
		}
		sl.ReceivedAt = &t
	}
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	sl.CreatedAt = t
	return &sl, nil
}

func nilIfTimeNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339Nano)
}
