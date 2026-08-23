package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateProfile 插入年代剖面；同冰芯同版本重复返回冲突。
func (s *Store) CreateProfile(p *model.ChronologyProfile) error {
	_, err := s.db.Exec(
		`INSERT INTO chronology_profiles (id, core_id, version, status, params, created_at, published_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.CoreID, p.Version, string(p.Status), p.ParamsJSON,
		p.CreatedAt.Format(time.RFC3339Nano), nilIfTimeNil(p.PublishedAt),
	)
	if isUniqueViolation(err) {
		return model.NewConflictError("冰芯 %s 的版本 %d 已存在", p.CoreID, p.Version)
	}
	return err
}

// GetProfile 按 ID 查询剖面。
func (s *Store) GetProfile(id string) (*model.ChronologyProfile, error) {
	row := s.db.QueryRow(
		`SELECT id, core_id, version, status, params, created_at, published_at
		 FROM chronology_profiles WHERE id = ?`, id,
	)
	return scanProfile(row)
}

// ListProfilesByCore 列出某冰芯全部剖面，按版本倒序。
func (s *Store) ListProfilesByCore(coreID string) ([]*model.ChronologyProfile, error) {
	rows, err := s.db.Query(
		`SELECT id, core_id, version, status, params, created_at, published_at
		 FROM chronology_profiles WHERE core_id = ? ORDER BY version DESC`, coreID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ChronologyProfile
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// LatestProfileByCore 返回某冰芯版本号最大的剖面。
func (s *Store) LatestProfileByCore(coreID string) (*model.ChronologyProfile, error) {
	row := s.db.QueryRow(
		`SELECT id, core_id, version, status, params, created_at, published_at
		 FROM chronology_profiles WHERE core_id = ? ORDER BY version DESC LIMIT 1`, coreID,
	)
	return scanProfile(row)
}

// NextProfileVersion 计算某冰芯下一个剖面版本号。
func (s *Store) NextProfileVersion(coreID string) (int, error) {
	var v int
	err := s.db.QueryRow(
		`SELECT COALESCE(MAX(version), 0) + 1 FROM chronology_profiles WHERE core_id = ?`, coreID).Scan(&v)
	return v, err
}

// UpdateProfileStatus 更新剖面状态（乐观校验）。
func (s *Store) UpdateProfileStatus(id string, from, to model.ProfileStatus) error {
	res, err := s.db.Exec(
		`UPDATE chronology_profiles SET status = ? WHERE id = ? AND status = ?`,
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

// MarkProfilePublished 原子地完成发布：状态置 published 并写入发布时间。
func (s *Store) MarkProfilePublished(id string) error {
	res, err := s.db.Exec(
		`UPDATE chronology_profiles SET status = 'published', published_at = ?
		 WHERE id = ? AND status = 'inferred'`,
		nowUTC(), id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.NewInvalidStateMsg("剖面 %s 不是 inferred 状态，无法发布", id)
	}
	return nil
}

func scanProfile(row scanner) (*model.ChronologyProfile, error) {
	var p model.ChronologyProfile
	var status, createdAt string
	var publishedAt sql.NullString
	if err := row.Scan(&p.ID, &p.CoreID, &p.Version, &status, &p.ParamsJSON, &createdAt, &publishedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	p.Status = model.ProfileStatus(status)
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	p.CreatedAt = t
	if publishedAt.Valid {
		pt, err := time.Parse(time.RFC3339Nano, publishedAt.String)
		if err != nil {
			return nil, err
		}
		p.PublishedAt = &pt
	}
	return &p, nil
}
