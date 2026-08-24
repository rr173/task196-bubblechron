package service

import (
	"sync"
	"testing"
	"time"

	"task196-bubblechron/internal/model"
	"task196-bubblechron/internal/store"
)

// TestRunInferenceConcurrentInvariant 验证并发不变量：同一剖面同时收到多个推断请求时，
// 只有一个请求实际运行并成功，其余请求必须收到并发冲突错误（ErrInferInProgress）。
// 通过放慢第一个推断，确保其余请求在第一个推断仍在运行期间并发到达。
func TestRunInferenceConcurrentInvariant(t *testing.T) {
	st, err := store.Open(store.Options{Path: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := NewApp(st)

	core, _, _, _, err := app.BuildDemoCore("CONC-INV")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := app.Version.CreateProfile(core.ID, model.DefaultInferParams())
	if err != nil {
		t.Fatal(err)
	}

	// 放慢第一个抢占槽位的推断：goroutine 占住槽位后，先 sleep 一小段，
	// 确保其余请求在该推断运行期间到达、被 try-lock 拒绝为并发冲突。
	app.slowInfer = 120 * time.Millisecond

	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	var succMu sync.Mutex
	successCount := 0
	taskIDs := make(map[string]struct{})
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(idx int) {
			defer wg.Done()
			taskID, _, err := app.RunInference(profile.ID, model.DefaultInferParams())
			if err != nil {
				errs[idx] = err
				return
			}
			errs[idx] = nil
			succMu.Lock()
			successCount++
			taskIDs[taskID] = struct{}{}
			succMu.Unlock()
		}(i)
	}

	// 等待至少有一个请求进入"执行中"占住槽位，此时其余请求正在并发争抢。
	for {
		if app.inflightStarted.Load() {
			break
		}
		time.Sleep(time.Millisecond)
	}
	// 多等一会让并发请求全部完成 try-lock 判定。
	time.Sleep(40 * time.Millisecond)
	wg.Wait()
	app.slowInfer = 0

	if successCount != 1 {
		var failed []string
		for _, e := range errs {
			if e != nil {
				failed = append(failed, e.Error())
			} else {
				failed = append(failed, "ok")
			}
		}
		t.Fatalf("并发不变量被破坏：成功推断任务数=%d（期望 1），各请求结果=%v", successCount, failed)
	}

	// 其余请求必须收到并发冲突错误（剖面未发布，故应为并发冲突而非冻结）。
	conflictCount := 0
	for _, e := range errs {
		if e == nil {
			continue
		}
		if de := model.AsDomainError(e); de != nil && de.Code == model.ErrCodeConflict {
			conflictCount++
		}
	}
	if conflictCount != n-1 {
		t.Fatalf("期望 %d 个请求收到并发冲突，实际 %d", n-1, conflictCount)
	}
}
