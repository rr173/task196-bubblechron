package store

import (
	"testing"
	"time"

	"task196-bubblechron/internal/model"
)

func TestSliceStorePersistsFirstReceivedAtAcrossReload(t *testing.T) {
	st, err := Open(Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	core, err := model.NewCore("core-received", "site-a", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.ID = "core-received"
	if err := st.CreateCore(core); err != nil {
		t.Fatal(err)
	}

	sl, err := model.NewSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	sl.ID = "slice-received"
	if err := st.CreateSlice(sl); err != nil {
		t.Fatal(err)
	}

	// 第一次接收：从 pending 流转到 accepted，写入首次接收时间。
	firstReceived := time.Now().UTC()
	if err := st.UpdateSliceStatus(sl.ID, model.SliceStatusPending, model.SliceStatusAccepted, &firstReceived); err != nil {
		t.Fatalf("accept transition: %v", err)
	}
	got, err := st.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.SliceStatusAccepted {
		t.Fatalf("status = %s, want accepted", got.Status)
	}
	if got.ReceivedAt == nil {
		t.Fatal("接收后 received_at 为空")
	}
	if !got.ReceivedAt.Equal(firstReceived) {
		t.Fatalf("received_at = %v, want %v", *got.ReceivedAt, firstReceived)
	}

	// 状态流转到污染再恢复：首次接收时间必须保留，不被覆盖或清空。
	if err := st.UpdateSliceStatus(sl.ID, model.SliceStatusAccepted, model.SliceStatusContaminated, nil); err != nil {
		t.Fatalf("contaminate transition: %v", err)
	}
	// 恢复时传入新的时间戳，COALESCE 必须保留首次时间而非覆盖。
	laterReceived := firstReceived.Add(time.Hour)
	if err := st.UpdateSliceStatus(sl.ID, model.SliceStatusContaminated, model.SliceStatusAccepted, &laterReceived); err != nil {
		t.Fatalf("recover transition: %v", err)
	}
	got, err = st.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReceivedAt == nil {
		t.Fatal("污染恢复后 received_at 为空")
	}
	if !got.ReceivedAt.Equal(firstReceived) {
		t.Fatalf("污染恢复后 received_at 变更: got %v, want %v", *got.ReceivedAt, firstReceived)
	}
}

func TestSliceStoreReloadPreservesReceivedAt(t *testing.T) {
	core, err := model.NewCore("core-reload", "site-a", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.ID = "core-reload"

	dir := t.TempDir()
	st, err := Open(Options{Path: dir + "/reload.db"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateCore(core); err != nil {
		t.Fatal(err)
	}
	sl, err := model.NewSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	sl.ID = "slice-reload"
	if err := st.CreateSlice(sl); err != nil {
		t.Fatal(err)
	}
	want := time.Now().UTC()
	if err := st.UpdateSliceStatus(sl.ID, model.SliceStatusPending, model.SliceStatusAccepted, &want); err != nil {
		t.Fatalf("accept transition: %v", err)
	}

	// 关闭并重新打开同一文件库，断言 received_at 在持久化重载后保留。
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st2, err := Open(Options{Path: dir + "/reload.db"})
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	after, err := st2.GetSlice(sl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.ReceivedAt == nil {
		t.Fatal("持久化重载后 received_at 为空")
	}
	if !after.ReceivedAt.Equal(want) {
		t.Fatalf("持久化重载后 received_at 变更: got %v, want %v", *after.ReceivedAt, want)
	}
}
