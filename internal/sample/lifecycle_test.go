package sample

import (
	"path/filepath"
	"testing"
	"time"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// TestTransitionSlicePreservesFirstReceivedAtAfterReload 覆盖报告的 bug：
// 切片从待测变为已接收后，接收时间必须被保存；
// 关闭并重新打开数据库后该时间不为空，且经污染→恢复流转仍保留首次接收时间。
func TestTransitionSlicePreservesFirstReceivedAtAfterReload(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "received.db")

	st, err := store.Open(store.Options{Path: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(st)

	core, _, err := svc.CreateCore("core-received", "site-a", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	sl, err := svc.CreateSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}

	before := time.Now().UTC()
	got, err := svc.TransitionSlice(sl.ID, model.SliceStatusAccepted)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.SliceStatusAccepted {
		t.Fatalf("status = %s, want accepted", got.Status)
	}
	if got.ReceivedAt == nil {
		t.Fatal("流转到已接收后 ReceivedAt 为空")
	}
	if got.ReceivedAt.Before(before) {
		t.Fatalf("ReceivedAt %v 早于流转时刻 %v", *got.ReceivedAt, before)
	}
	firstReceived := *got.ReceivedAt

	// 重新读取记录：接收时间应仍存在。
	reloaded, err := svc.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ReceivedAt == nil {
		t.Fatal("重新读取记录时 ReceivedAt 为空")
	}

	// 经污染→恢复流转：首次接收时间必须保留。
	if _, err := svc.TransitionSlice(sl.ID, model.SliceStatusContaminated); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TransitionSlice(sl.ID, model.SliceStatusAccepted); err != nil {
		t.Fatal(err)
	}
	recovered, err := svc.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.ReceivedAt == nil {
		t.Fatal("污染恢复后 ReceivedAt 为空")
	}
	if !recovered.ReceivedAt.Equal(firstReceived) {
		t.Fatalf("污染恢复后 ReceivedAt 变更: got %v, want %v", *recovered.ReceivedAt, firstReceived)
	}

	// 持久化重载：关闭并重新打开同一文件库，断言接收时间保留。
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st2, err := store.Open(store.Options{Path: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	svc2 := NewService(st2)
	after, err := svc2.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != model.SliceStatusAccepted {
		t.Fatalf("重载后 status = %s, want accepted", after.Status)
	}
	if after.ReceivedAt == nil {
		t.Fatal("持久化重载后 ReceivedAt 为空")
	}
	if !after.ReceivedAt.Equal(firstReceived) {
		t.Fatalf("持久化重载后 ReceivedAt 变更: got %v, want %v", *after.ReceivedAt, firstReceived)
	}
}
