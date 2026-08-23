package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateCore 插入一根冰芯；重名返回冲突错误。
func (s *Store) CreateCore(c *model.Core) error {
	_, err := s.db.Exec(
		`INSERT INTO cores (id, name, site, top_depth_cm, bottom_depth_cm, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.Site, c.TopDepthCM, c.BottomDepthCM, string(c.Status), c.CreatedAt.Format(time.RFC3339Nano),
	)
	if isUniqueViolation(err) {
		return model.NewConflictError("冰芯名称 %q 已存在", c.Name)
	}
	return err
}

// GetCore 按 ID 查询冰芯。
func (s *Store) GetCore(id string) (*model.Core, error) {
	row := s.db.QueryRow(
		`SELECT id, name, site, top_depth_cm, bottom_depth_cm, status, created_at FROM cores WHERE id = ?`, id,
	)
	return scanCore(row)
}

// GetCoreByName 按名称查询冰芯（用于幂等创建）。
func (s *Store) GetCoreByName(name string) (*model.Core, error) {
	row := s.db.QueryRow(
		`SELECT id, name, site, top_depth_cm, bottom_depth_cm, status, created_at FROM cores WHERE name = ?`, name,
	)
	return scanCore(row)
}

// ListCores 列出全部冰芯，按创建时间倒序。
func (s *Store) ListCores() ([]*model.Core, error) {
	rows, err := s.db.Query(
		`SELECT id, name, site, top_depth_cm, bottom_depth_cm, status, created_at FROM cores ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Core
	for rows.Next() {
		c, err := scanCore(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateCoreStatus 更新冰芯状态（含乐观校验：仅当当前状态一致时更新）。
func (s *Store) UpdateCoreStatus(id string, from, to model.CoreStatus) error {
	res, err := s.db.Exec(
		`UPDATE cores SET status = ? WHERE id = ? AND status = ?`,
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

// CountCores 统计冰芯数量。
func (s *Store) CountCores() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM cores`).Scan(&n)
	return n, err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCore(row scanner) (*model.Core, error) {
	var c model.Core
	var status, createdAt string
	if err := row.Scan(&c.ID, &c.Name, &c.Site, &c.TopDepthCM, &c.BottomDepthCM, &status, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	c.Status = model.CoreStatus(status)
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	c.CreatedAt = t
	return &c, nil
}
