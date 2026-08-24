package store

import (
	"database/sql"
	"errors"
	"time"

	"task196-bubblechron/internal/model"
)

// CreateInferenceTask 插入推断任务。
func (s *Store) CreateInferenceTask(t *model.InferenceTask) error {
	_, err := s.db.Exec(
		`INSERT INTO inference_tasks (id, profile_id, status, params, resume_state, started_at, finished_at, error)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.ProfileID, string(t.Status), t.ParamsJSON, t.ResumeState,
		nilIfTimeNil(t.StartedAt), nilIfTimeNil(t.FinishedAt), sqlNullString(t.Error),
	)
	return err
}

// ClaimInferenceTask 原子地声明一个推断任务：仅当同一剖面当前没有 queued/running
// 任务时才插入新任务，否则不插入任何行并返回 ErrInferInProgress。
// 检查与插入发生在同一条语句内，依赖 Store 单写者串行（SetMaxOpenConns(1)），
// 消除"先查后插"的 TOCTOU 竞态，保证同一剖面并发请求恰有一个被接受。
func (s *Store) ClaimInferenceTask(t *model.InferenceTask) error {
	res, err := s.db.Exec(
		`INSERT INTO inference_tasks (id, profile_id, status, params, resume_state, started_at, finished_at, error)
		 SELECT ?, ?, ?, ?, ?, ?, ?, ?
		 WHERE NOT EXISTS (
		   SELECT 1 FROM inference_tasks
		   WHERE profile_id = ? AND status IN ('queued','running')
		 )`,
		t.ID, t.ProfileID, string(t.Status), t.ParamsJSON, t.ResumeState,
		nilIfTimeNil(t.StartedAt), nilIfTimeNil(t.FinishedAt), sqlNullString(t.Error),
		t.ProfileID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrInferInProgress
	}
	return nil
}

// GetInferenceTask 按 ID 查询任务。
func (s *Store) GetInferenceTask(id string) (*model.InferenceTask, error) {
	row := s.db.QueryRow(
		`SELECT id, profile_id, status, params, resume_state, started_at, finished_at, error
		 FROM inference_tasks WHERE id = ?`, id,
	)
	return scanTask(row)
}

// LatestTaskByProfile 返回某剖面最近一次推断任务。
func (s *Store) LatestTaskByProfile(profileID string) (*model.InferenceTask, error) {
	row := s.db.QueryRow(
		`SELECT id, profile_id, status, params, resume_state, started_at, finished_at, error
		 FROM inference_tasks WHERE profile_id = ? ORDER BY rowid DESC LIMIT 1`, profileID,
	)
	return scanTask(row)
}

// UpdateTaskStatus 更新任务状态并记录开始/结束时间。
func (s *Store) UpdateTaskStatus(id string, from, to model.TaskStatus) error {
	started, finished := nilIfTimeNil(nil), nilIfTimeNil(nil)
	switch to {
	case model.TaskStatusRunning:
		started = nowUTC()
	case model.TaskStatusDone, model.TaskStatusFailed:
		finished = nowUTC()
	}
	res, err := s.db.Exec(
		`UPDATE inference_tasks
		 SET status = ?,
		     started_at = COALESCE(started_at, ?),
		     finished_at = COALESCE(finished_at, ?)
		 WHERE id = ? AND status = ?`,
		string(to), started, finished, id, string(from),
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

// SaveTaskResumeState 持久化任务游标（重启恢复关键路径）。
func (s *Store) SaveTaskResumeState(id, resumeState string) error {
	_, err := s.db.Exec(
		`UPDATE inference_tasks SET resume_state = ? WHERE id = ?`, resumeState, id)
	return err
}

// MarkTaskFailed 记录任务失败原因。
func (s *Store) MarkTaskFailed(id, errMsg string) error {
	_, err := s.db.Exec(
		`UPDATE inference_tasks SET status = 'failed', error = ?, finished_at = ?
		 WHERE id = ? AND status IN ('queued','running')`,
		errMsg, nowUTC(), id,
	)
	return err
}

// CountRunningTasks 统计 queued/running 状态的任务数（用于并发约束观察）。
func (s *Store) CountRunningTasks() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM inference_tasks WHERE status IN ('queued','running')`).Scan(&n)
	return n, err
}

func scanTask(row scanner) (*model.InferenceTask, error) {
	var t model.InferenceTask
	var status, createdAt string
	var startedAt, finishedAt, errMsg sql.NullString
	if err := row.Scan(&t.ID, &t.ProfileID, &status, &t.ParamsJSON, &t.ResumeState,
		&startedAt, &finishedAt, &errMsg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	_ = createdAt
	t.Status = model.TaskStatus(status)
	if startedAt.Valid {
		ts, err := time.Parse(time.RFC3339Nano, startedAt.String)
		if err != nil {
			return nil, err
		}
		t.StartedAt = &ts
	}
	if finishedAt.Valid {
		ts, err := time.Parse(time.RFC3339Nano, finishedAt.String)
		if err != nil {
			return nil, err
		}
		t.FinishedAt = &ts
	}
	if errMsg.Valid {
		t.Error = errMsg.String
	}
	return &t, nil
}

func sqlNullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
