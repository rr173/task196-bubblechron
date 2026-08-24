package store

import (
	"encoding/json"
	"testing"
	"time"

	"task196-bubblechron/internal/model"
)

// seedTask 创建冰芯+剖面并插入一个 running 推断任务，返回任务 ID。
func seedTask(t *testing.T, st *Store, coreID, profileID, taskID string) {
	t.Helper()
	core, err := model.NewCore(coreID, "site", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.ID = coreID
	if err := st.CreateCore(core); err != nil {
		t.Fatal(err)
	}
	prof, err := model.NewChronologyProfile(coreID, 1, "{}")
	if err != nil {
		t.Fatal(err)
	}
	prof.ID = profileID
	prof.CreatedAt = time.Now().UTC()
	if err := st.CreateProfile(prof); err != nil {
		t.Fatal(err)
	}
	task := model.NewInferenceTask(profileID, "{}")
	task.ID = taskID
	if err := st.CreateInferenceTask(task); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateTaskStatus(taskID, model.TaskStatusQueued, model.TaskStatusRunning); err != nil {
		t.Fatal(err)
	}
}

// TestSaveTaskResumeStatePersistsCursor 验证断点游标持久化链路：
// 保存的断点在重新读取任务后必须随之推进——这是服务重启依据已处理层号续算的前提。
func TestSaveTaskResumeStatePersistsCursor(t *testing.T) {
	st, err := Open(Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	seedTask(t, st, "core-x", "profile-x", "task-1")

	// 初始游标：processed_seq=0。
	got, err := st.GetInferenceTask("task-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ResumeState == "" {
		t.Fatal("初始游标不应为空")
	}
	before := got.ResumeState

	// 保存断点：处理到第 7 片。
	if err := st.SaveTaskResumeState("task-1",
		`{"phase":"solve","processed_seq":7,"global_min_ka":12.5,"accumulated_ka":13.0,"last_slice_id":"slice-7"}`,
	); err != nil {
		t.Fatalf("SaveTaskResumeState 失败: %v", err)
	}

	// 重新读取：游标必须已推进，与初始值不同。
	got, err = st.GetInferenceTask("task-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ResumeState == before {
		t.Fatalf("保存的断点游标在重新读取任务后没有变化（before=%q after=%q），重启无法依据已处理层号恢复",
			before, got.ResumeState)
	}
	var rs struct {
		ProcessedSeq int     `json:"processed_seq"`
		GlobalMinKA  float64 `json:"global_min_ka"`
		LastSliceID  string  `json:"last_slice_id"`
	}
	if err := json.Unmarshal([]byte(got.ResumeState), &rs); err != nil {
		t.Fatalf("重新读取的断点 JSON 非法: %v", err)
	}
	if rs.ProcessedSeq != 7 || rs.GlobalMinKA != 12.5 || rs.LastSliceID != "slice-7" {
		t.Fatalf("重新读取的断点字段错误: %+v", rs)
	}
}

// TestSaveTaskResumeStateFrozenAfterTerminal 验证已 done/failed 的任务游标冻结：
// 续算游标只属于运行中的任务，终态任务回写应被拒绝（避免回放覆盖）。
func TestSaveTaskResumeStateFrozenAfterTerminal(t *testing.T) {
	st, err := Open(Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	seedTask(t, st, "core-y", "profile-y", "task-2")
	// 推进一个断点后完成任务。
	if err := st.SaveTaskResumeState("task-2", `{"processed_seq":5,"global_min_ka":8.0,"phase":"solve"}`); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateTaskStatus("task-2", model.TaskStatusRunning, model.TaskStatusDone); err != nil {
		t.Fatal(err)
	}
	frozen, err := st.GetInferenceTask("task-2")
	if err != nil {
		t.Fatal(err)
	}
	// done 后再写游标必须被拒绝，且不影响已冻结的值。
	if err := st.SaveTaskResumeState("task-2", `{"processed_seq":99}`); err != model.ErrInvalidState {
		t.Fatalf("已完成任务的游标应冻结，回写应返回 ErrInvalidState，实际 err=%v", err)
	}
	again, err := st.GetInferenceTask("task-2")
	if err != nil {
		t.Fatal(err)
	}
	if again.ResumeState != frozen.ResumeState {
		t.Fatalf("已完成任务游标被回写覆盖：frozen=%q again=%q", frozen.ResumeState, again.ResumeState)
	}
}
