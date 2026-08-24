package sample

import (
	"testing"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// newServiceWithSlice 构造一个带单切片的样本服务，供观测写入测试复用。
func newServiceWithSlice(t *testing.T) (*Service, *model.Slice) {
	t.Helper()
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := NewService(st)
	core, _, err := svc.CreateCore("core-obs", "site", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	sl, err := svc.CreateSlice(core.ID, 1, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TransitionSlice(sl.ID, model.SliceStatusAccepted); err != nil {
		t.Fatal(err)
	}
	return svc, sl
}

// TestRecordObservationWritesOnFirstSubmit 验证正常写入路径：
// 首次提交返回新记录且 dup=false，观测落库。
func TestRecordObservationWritesOnFirstSubmit(t *testing.T) {
	svc, sl := newServiceWithSlice(t)
	o, dup, err := svc.RecordObservation(sl.ID, 120, 0.85, 4.2, 1013, -45)
	if err != nil {
		t.Fatal(err)
	}
	if dup {
		t.Fatal("首次提交不应判定为重复")
	}
	if o == nil || o.ID == "" || o.Fingerprint == "" {
		t.Fatalf("首次提交返回的观测不完整: %+v", o)
	}
	if o.SliceID != sl.ID {
		t.Fatalf("观测关联切片错误: got %s want %s", o.SliceID, sl.ID)
	}
	if n, err := svc.st.CountObservations(); err != nil || n != 1 {
		t.Fatalf("期望落库 1 条观测，实际 %d (err=%v)", n, err)
	}
}

// TestRecordObservationIdempotentOnDuplicateSubmit 验证幂等路径：
// 相同内容重复提交必须返回既有记录、dup=true，且不新增观测，不触发 nil panic。
func TestRecordObservationIdempotentOnDuplicateSubmit(t *testing.T) {
	svc, sl := newServiceWithSlice(t)
	first, _, err := svc.RecordObservation(sl.ID, 120, 0.85, 4.2, 1013, -45)
	if err != nil {
		t.Fatal(err)
	}
	dup, dupFlag, err := svc.RecordObservation(sl.ID, 120, 0.85, 4.2, 1013, -45)
	if err != nil {
		t.Fatalf("重复提交不应报错: %v", err)
	}
	if !dupFlag {
		t.Fatal("重复提交应判定为重复")
	}
	if dup == nil {
		t.Fatal("重复提交返回 nil 观测，调用方解引用会 panic")
	}
	if dup.ID != first.ID {
		t.Fatalf("重复提交应返回既有记录: got %s want %s", dup.ID, first.ID)
	}
	if dup.Fingerprint != first.Fingerprint {
		t.Fatalf("指纹不一致: got %s want %s", dup.Fingerprint, first.Fingerprint)
	}
	if n, err := svc.st.CountObservations(); err != nil || n != 1 {
		t.Fatalf("重复提交不应新增观测，期望 1 条实际 %d (err=%v)", n, err)
	}
}

// TestRecordObservationDistinguishesByContent 验证指纹对内容敏感：
// 同一切片不同内容必须各自写入，不误判为重复。
func TestRecordObservationDistinguishesByContent(t *testing.T) {
	svc, sl := newServiceWithSlice(t)
	if _, _, err := svc.RecordObservation(sl.ID, 120, 0.85, 4.2, 1013, -45); err != nil {
		t.Fatal(err)
	}
	o2, dup, err := svc.RecordObservation(sl.ID, 121, 0.85, 4.2, 1013, -45)
	if err != nil {
		t.Fatal(err)
	}
	if dup {
		t.Fatal("不同内容不应判重")
	}
	if o2 == nil || o2.ID == "" {
		t.Fatalf("新内容观测应正常写入: %+v", o2)
	}
	if n, err := svc.st.CountObservations(); err != nil || n != 2 {
		t.Fatalf("两条不同观测应各落库，期望 2 条实际 %d (err=%v)", n, err)
	}
}
