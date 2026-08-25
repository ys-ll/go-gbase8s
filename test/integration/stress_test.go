//go:build integration && stress

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ============================================================
// 表初始化
// ============================================================

var stressTableOnce sync.Once

// ensureStressTable 保证 stress_items 表在压测开始前是干净的。
// 用 sync.Once 保证整个测试进程只重建一次，
// 避免每个 Test/Benchmark 各自 DROP/CREATE 造成互相冲突或并发 DDL 报错。
// 注意：仅保证单进程内的幂等性；若 CI 并行跑多个测试二进制打同一个库，
// 需要额外的数据库级锁或独立表名，sync.Once 无法覆盖跨进程场景。
func ensureStressTable(t testing.TB) {
	stressTableOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// 表不存在时 DROP 会报错，这里忽略，只关心 CREATE 是否成功。
		_, _ = testDB.ExecContext(ctx, "DROP TABLE stress_items")

		_, err := testDB.ExecContext(ctx, `
			CREATE TABLE stress_items (
				id         SERIAL,
				name       VARCHAR(64),
				value      INT,
				created_at DATETIME YEAR TO SECOND
			)`)
		if err != nil {
			t.Fatalf("failed to recreate stress_items table: %v", err)
		}
	})
}

// ============================================================
// 统计工具
// ============================================================

type Metrics struct {
	Total       int64
	Success     int64
	Failed      int64
	TimeoutFail int64
	OtherFail   int64
	LatSumNs    int64
	MaxLatNs    int64

	mu       sync.Mutex
	errCount map[string]int // 按错误文本聚合计数
}

func (m *Metrics) Record(start time.Time, err error) {
	elapsed := time.Since(start).Nanoseconds()
	atomic.AddInt64(&m.Total, 1)
	atomic.AddInt64(&m.LatSumNs, elapsed)

	for {
		cur := atomic.LoadInt64(&m.MaxLatNs)
		if elapsed <= cur || atomic.CompareAndSwapInt64(&m.MaxLatNs, cur, elapsed) {
			break
		}
	}

	if err != nil {
		atomic.AddInt64(&m.Failed, 1)
		if errors.Is(err, context.DeadlineExceeded) {
			atomic.AddInt64(&m.TimeoutFail, 1)
		} else {
			atomic.AddInt64(&m.OtherFail, 1)
			m.mu.Lock()
			if m.errCount == nil {
				m.errCount = make(map[string]int)
			}
			m.errCount[err.Error()]++
			m.mu.Unlock()
		}
	} else {
		atomic.AddInt64(&m.Success, 1)
	}
}

func (m *Metrics) Report(t *testing.T, elapsed time.Duration) {
	total := atomic.LoadInt64(&m.Total)
	failed := atomic.LoadInt64(&m.Failed)
	avgMs := float64(atomic.LoadInt64(&m.LatSumNs)) / float64(total) / 1e6
	maxMs := float64(atomic.LoadInt64(&m.MaxLatNs)) / 1e6

	t.Logf("---- Report ----")
	t.Logf("Duration:  %v", elapsed)
	t.Logf("Total:     %d", total)
	t.Logf("Success:   %d", total-failed)
	t.Logf("Failed:    %d", failed)
	t.Logf("QPS:       %.2f", float64(total)/elapsed.Seconds())
	t.Logf("AvgLat:    %.2f ms", avgMs)
	t.Logf("MaxLat:    %.2f ms", maxMs)
	t.Logf("TimeoutFail: %d", atomic.LoadInt64(&m.TimeoutFail))
	t.Logf("OtherFail:   %d", atomic.LoadInt64(&m.OtherFail))

	stats := testDB.Stats()
	t.Logf("PoolStats: Open=%d InUse=%d Idle=%d WaitCount=%d WaitDur=%v",
		stats.OpenConnections, stats.InUse, stats.Idle,
		stats.WaitCount, stats.WaitDuration)

	if len(m.errCount) > 0 {
		t.Logf("---- Error Breakdown ----")
		m.mu.Lock()
		for msg, count := range m.errCount {
			t.Logf("[%d次] %s", count, msg)
		}
		m.mu.Unlock()
	}
}

// ============================================================
// 通用压测执行器
// ============================================================
func runConcurrentStress(
	t *testing.T,
	name string,
	concurrency int,
	duration time.Duration,
	op func(ctx context.Context) error,
) {
	t.Run(name, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), duration)
		defer cancel()

		var wg sync.WaitGroup
		metrics := &Metrics{}
		start := time.Now()

		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for {
					select {
					case <-ctx.Done():
						return
					default:
					}

					opCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
					opStart := time.Now()
					err := op(opCtx)
					cancel()

					// 整体 ctx 已经取消（测试收尾），大概率是 Close() 强制打断了
					// 正在阻塞的 I/O 导致的连锁失败，不算作真实失败，跳过统计。
					if err != nil && ctx.Err() != nil {
						continue
					}

					metrics.Record(opStart, err)
					if err != nil {
						t.Logf("worker %d error: %v", id, err)
					}
				}
			}(i)
		}

		wg.Wait()
		elapsed := time.Since(start)
		metrics.Report(t, elapsed)

		failed := atomic.LoadInt64(&metrics.Failed)
		total := atomic.LoadInt64(&metrics.Total)
		if total == 0 {
			t.Fatalf("no operations executed")
		}
		failRate := float64(failed) / float64(total)
		if failRate > 0.01 {
			t.Errorf("failure rate too high: %.2f%% (%d/%d)", failRate*100, failed, total)
		}
	})
}

// ============================================================
// 压测场景（Test 形式，跑固定时长 + 断言失败率）
// ============================================================

//  go test -test.fullpath=true -timeout 30s -run ^TestStress_Ping$ -test.fullpath=false -v -tags="integration stress"
func TestStress_Ping(t *testing.T) {
	runConcurrentStress(t, "Ping", 50, 10*time.Second, func(ctx context.Context) error {
		return testDB.PingContext(ctx)
	})
}

// go test -test.fullpath=true -timeout 30s -run ^TestStress_SimpleQuery$ -test.fullpath=false -v -tags="integration stress"
func TestStress_SimpleQuery(t *testing.T) {
	runConcurrentStress(t, "SimpleQuery", 50, 10*time.Second, func(ctx context.Context) error {
		var one int
		return testDB.QueryRowContext(ctx, "SELECT 1 from dual").Scan(&one)
	})
}

// go test -test.fullpath=true -timeout 30s -run ^TestStress_Insert$ -test.fullpath=false -v -tags="integration stress"
func TestStress_Insert(t *testing.T) {
	ensureStressTable(t)
	runConcurrentStress(t, "Insert", 30, 10*time.Second, func(ctx context.Context) error {
		_, err := testDB.ExecContext(ctx,
			"INSERT INTO stress_items (name, value, created_at) VALUES (?, ?, ?)",
			"item", 1, time.Now())
		return err
	})
}

// go test -test.fullpath=true -timeout 30s -run ^TestStress_Transaction$ -test.fullpath=false -v -tags="integration stress"
func TestStress_Transaction(t *testing.T) {
	ensureStressTable(t)
	runConcurrentStress(t, "Transaction", 20, 10*time.Second, func(ctx context.Context) error {
		tx, err := testDB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx,
			"INSERT INTO stress_items (name, value, created_at) VALUES (?, ?, ?)",
			"tx", 1, time.Now()); err != nil {
			return err
		}
		return tx.Commit()
	})
}

// go test -test.fullpath=true -timeout 30s -run ^TestStress_PoolExhaustion$ -test.fullpath=false -v -tags="integration stress"
func TestStress_PoolExhaustion(t *testing.T) {
	runConcurrentStress(t, "PoolExhaustion", 200, 10*time.Second, func(ctx context.Context) error {
		conn, err := testDB.Conn(ctx)
		if err != nil {
			return err
		}
		defer conn.Close()
		return conn.PingContext(ctx)
	})
}

// go test -test.fullpath=true -timeout 30s -run ^TestStress_Soak$ -test.fullpath=false -v -tags="integration stress"
func TestStress_Soak(t *testing.T) {
	if testing.Short() {
		t.Skip("skip soak test in short mode")
	}
	runConcurrentStress(t, "Soak", 30, 30*time.Minute, func(ctx context.Context) error {
		var one int
		return testDB.QueryRowContext(ctx, "SELECT 1 from dual").Scan(&one)
	})
}

// ============================================================
// Benchmark（找不同并发下的性能曲线，配合 -cpu=1,4,16,64 使用）
// 注意：这些 Benchmark 依赖 testDB，只能通过 -tags=integration 跑，
// 不会出现在 make bench（纯 ./... 无tag）的结果里。
// ============================================================

// go test -test.fullpath=true -benchmem -run=^$ -bench ^BenchmarkPingParallel$ -test.fullpath=false -v -tags="integration stress"
func BenchmarkPingParallel(b *testing.B) {
	ctx := context.Background()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if err := testDB.PingContext(ctx); err != nil {
				b.Fatalf("ping failed: %v", err)
			}
		}
	})
}

// go test -test.fullpath=true -benchmem -run=^$ -bench ^BenchmarkQueryParallel$ -test.fullpath=false -v -tags="integration stress"
func BenchmarkQueryParallel(b *testing.B) {
	ctx := context.Background()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			var one int
			if err := testDB.QueryRowContext(ctx, "SELECT 1 from dual").Scan(&one); err != nil {
				b.Fatalf("query failed: %v", err)
			}
		}
	})
}

// go test -test.fullpath=true -benchmem -run=^$ -bench ^BenchmarkInsertParallel$ -test.fullpath=false -v -tags="integration stress"
func BenchmarkInsertParallel(b *testing.B) {
	ensureStressTable(b)
	ctx := context.Background()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := testDB.ExecContext(ctx,
				"INSERT INTO stress_items (name, value, created_at) VALUES (?, ?, ?)",
				"bench", 1, time.Now())
			if err != nil {
				b.Fatalf("insert failed: %v", err)
			}
		}
	})
}
