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
// 每处理一个切片调用一次，把断点写入 resume_state；重新读取任务时游标随之推进，
// 服务重启即可依据 processed_seq 从断点层号续算。
// 仅更新仍处于 queued/running 的任务——已 done/failed 的任务游标冻结，避免回写。
func (s *Store) SaveTaskResumeState(id, resumeState string) error {
	if resumeState == "" {
		resumeState = "{}"
	}
	res, err := s.db.Exec(
		`UPDATE inference_tasks SET resume_state = ?
		 WHERE id = ? AND status IN ('queued','running')`,
		resumeState, id,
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

// MarkTaskFailed 记录任务失败原因。
func (s *Store) MarkTaskFailed(id, errMsg string) error {
	_, err := s.db.Exec(
		`UPDATE inference_tasks SET status = 'failed', error = ?, finished_at = ?
		 WHERE id = ? AND status IN ('queued','running')`,
		errMsg, nowUTC(), id,
	)
	return err
}

// CountRunningTasks 统计运行中的任务数（用于并发约束）。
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
