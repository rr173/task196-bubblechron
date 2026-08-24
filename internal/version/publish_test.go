package version

import (
	"testing"
	"time"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// newTestStore 打开内存库。
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// seedCore 插入一根冰芯并返回。
func seedCore(t *testing.T, st *store.Store, name string) *model.Core {
	t.Helper()
	core, err := model.NewCore(name, "site", 0, 200)
	if err != nil {
		t.Fatalf("构造冰芯失败: %v", err)
	}
	core.ID = model.NewID()
	if err := st.CreateCore(core); err != nil {
		t.Fatalf("插入冰芯失败: %v", err)
	}
	return core
}

// seedInferredProfile 构造一根 inferred 剖面（绕过推断直接落库，用于隔离发布路径）。
func seedInferredProfile(t *testing.T, st *store.Store, coreID string, version int) *model.ChronologyProfile {
	t.Helper()
	params, err := model.DefaultInferParams().Marshal()
	if err != nil {
		t.Fatalf("序列化参数失败: %v", err)
	}
	p := &model.ChronologyProfile{
		ID:         model.NewID(),
		CoreID:     coreID,
		Version:    version,
		Status:     model.ProfileStatusInferred,
		ParamsJSON: params,
		CreatedAt:  time.Now().UTC(),
	}
	if err := st.CreateProfile(p); err != nil {
		t.Fatalf("插入剖面失败: %v", err)
	}
	return p
}

// seedSlice 插入一片切片（状态默认 pending）。
func seedSlice(t *testing.T, st *store.Store, coreID string, seq int, top, bottom float64, status model.SliceStatus) *model.Slice {
	t.Helper()
	sl, err := model.NewSlice(coreID, seq, top, bottom)
	if err != nil {
		t.Fatalf("构造切片失败: %v", err)
	}
	sl.ID = model.NewID()
	sl.Status = status
	if err := st.CreateSlice(sl); err != nil {
		t.Fatalf("插入切片失败: %v", err)
	}
	return sl
}

// TestPublishEmptyProfileReturnsDomainError 复现 panic 场景：
// 一根没有任何切片的空剖面被错误地推进到发布路径。
// 修复前 Publish 在 slices[:len(slices)-1] 处 panic（slice bounds out of range [:-1]）；
// 修复后必须返回可处理的领域错误（INVALID_STATE）且不改变剖面状态。
func TestPublishEmptyProfileReturnsDomainError(t *testing.T) {
	st := newTestStore(t)
	core := seedCore(t, st, "EMPTY-PUBLISH")
	profile := seedInferredProfile(t, st, core.ID, 1)

	svc := NewService(st)
	result, err := svc.Publish(profile.ID)
	if err == nil {
		t.Fatalf("空剖面发布应失败，实际成功: %+v", result)
	}
	de := model.AsDomainError(err)
	if de == nil {
		t.Fatalf("空剖面发布应返回领域错误，实际得到: %v", err)
	}
	if de.Code != model.ErrCodeInvalidState {
		t.Fatalf("错误码 = %s，期望 %s", de.Code, model.ErrCodeInvalidState)
	}

	// 发布被拒绝后剖面必须仍为 inferred（未副作用推进到 published）。
	got, err := st.GetProfile(profile.ID)
	if err != nil {
		t.Fatalf("重新查询剖面失败: %v", err)
	}
	if got.Status != model.ProfileStatusInferred {
		t.Fatalf("剖面状态 = %s，期望仍为 inferred（发布应被拒绝且无副作用）", got.Status)
	}

	// 不应冻结任何排除条目。
	if n, err := st.CountExclusionsByProfile(profile.ID); err != nil || n != 0 {
		t.Fatalf("排除条目数 = %d（err=%v），期望 0", n, err)
	}
}

// TestPublishSingleNonContaminatedSliceFreezesNoneAndSucceeds 单片非污染剖面：
// slices[:len(slices)-1] 恰好为空（保留最末片不冻结的语义），无污染切片可冻结，
// 发布应正常完成而非 panic。
func TestPublishSingleNonContaminatedSliceFreezesNoneAndSucceeds(t *testing.T) {
	st := newTestStore(t)
	core := seedCore(t, st, "SINGLE-SLICE")
	seedSlice(t, st, core.ID, 1, 0, 10, model.SliceStatusAccepted)
	profile := seedInferredProfile(t, st, core.ID, 1)

	svc := NewService(st)
	result, err := svc.Publish(profile.ID)
	if err != nil {
		t.Fatalf("单片非污染剖面发布应成功，实际失败: %v", err)
	}
	if result == nil {
		t.Fatal("发布结果为空")
	}
	if len(result.FrozenSlices) != 0 {
		t.Fatalf("冻结切片数 = %d，期望 0", len(result.FrozenSlices))
	}
	if result.Profile.Status != model.ProfileStatusPublished {
		t.Fatalf("发布后状态 = %s，期望 published", result.Profile.Status)
	}
}

// TestPublishFreezesContaminatedSlices 正常路径回归：
// 多切片且含污染片时冻结污染切片（排除最末片不冻结的语义），并完成发布。
func TestPublishFreezesContaminatedSlices(t *testing.T) {
	st := newTestStore(t)
	core := seedCore(t, st, "MULTI-SLICE")
	// seq 1..4，其中 seq 2 为污染；最末片 seq 4 即便污染也不应被冻结（发布快照语义）。
	seedSlice(t, st, core.ID, 1, 0, 10, model.SliceStatusAccepted)
	seedSlice(t, st, core.ID, 2, 10, 20, model.SliceStatusContaminated)
	seedSlice(t, st, core.ID, 3, 20, 30, model.SliceStatusAccepted)
	seedSlice(t, st, core.ID, 4, 30, 40, model.SliceStatusContaminated)
	profile := seedInferredProfile(t, st, core.ID, 1)

	svc := NewService(st)
	result, err := svc.Publish(profile.ID)
	if err != nil {
		t.Fatalf("多切片剖面发布应成功，实际失败: %v", err)
	}
	// 仅 seq 2 被冻结；最末污染片 seq 4 因 slices[:len-1] 语义排除。
	if len(result.FrozenSlices) != 1 {
		t.Fatalf("冻结切片数 = %d，期望 1（最末片不冻结）", len(result.FrozenSlices))
	}
	if result.FrozenSlices[0].SliceID == "" {
		t.Fatal("冻结条目缺少 SliceID")
	}
	if result.Profile.Status != model.ProfileStatusPublished {
		t.Fatalf("发布后状态 = %s，期望 published", result.Profile.Status)
	}
}
