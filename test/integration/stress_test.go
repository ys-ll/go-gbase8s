//go:build integration && stress

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"os/signal"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	stressDuration    = 10 * time.Second
	operationTimeout  = 3 * time.Second
	soakDuration      = 30 * time.Minute
	soakConcurrency   = 30
	poolMaxOpenConns  = 10
	poolMaxIdleConns  = 10
	poolConcurrency   = 200
	stressFailureRate = 0.01
)

// Metrics 记录一次 stress 测试期间的 Total/Success/Failed/延迟分布等数据。
// 完整保留 latency 数组，仅适合秒级~分钟级测试，长时间 soak 测试不建议这样做。
type Metrics struct {
	Total       int64
	Success     int64
	Failed      int64
	TimeoutFail int64
	OtherFail   int64

	LatSumNs int64
	MaxLatNs int64

	mu        sync.Mutex
	latencies []int64
	errCount  map[string]int
}

/*
go test -timeout 30s -run '^TestStress_Ping$' -v -tags="integration stress"
go test -timeout 30s -run '^TestStress_SimpleQuery$' -v -tags="integration stress"
go test -timeout 30s -run '^TestStress_PreparedQuery$' -v -tags="integration stress"
go test -timeout 30s -run '^TestStress_Insert$' -v -tags="integration stress"
go test -timeout 30s -run '^TestStress_Transaction$' -v -tags="integration stress"
go test -timeout 30s -run '^TestStress_PoolExhaustion$' -v -tags="integration stress"

go test -run='^$' -bench='^BenchmarkPingParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
go test -run='^$' -bench='^BenchmarkQueryParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
go test -run='^$' -bench='^BenchmarkInsertParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
*/

func (m *Metrics) Record(start time.Time, err error) {
	elapsed := time.Since(start).Nanoseconds()

	atomic.AddInt64(&m.Total, 1)
	atomic.AddInt64(&m.LatSumNs, elapsed)

	for {
		current := atomic.LoadInt64(&m.MaxLatNs)
		if elapsed <= current {
			break
		}
		if atomic.CompareAndSwapInt64(&m.MaxLatNs, current, elapsed) {
			break
		}
	}

	m.mu.Lock()
	m.latencies = append(m.latencies, elapsed)
	if err != nil {
		if m.errCount == nil {
			m.errCount = make(map[string]int)
		}
		// 归一化 key，避免动态内容（地址/参数/时间戳等）把同类错误拆散成大量
		// 各出现 1 次的记录，导致 Error Breakdown 失去统计意义。
		key := normalizeErrKey(err.Error())
		m.errCount[key]++
	}
	m.mu.Unlock()

	if err == nil {
		atomic.AddInt64(&m.Success, 1)
		return
	}

	atomic.AddInt64(&m.Failed, 1)
	if errors.Is(err, context.DeadlineExceeded) {
		atomic.AddInt64(&m.TimeoutFail, 1)
	} else {
		atomic.AddInt64(&m.OtherFail, 1)
	}
}

// normalizeErrKey 对错误信息做长度截断，避免包含动态内容的错误信息
// 把本该聚合的同类错误拆散成大量各出现 1 次的记录。
// 如需更精细的分类，建议改用 errors.Is/errors.As 判断错误类型。
func normalizeErrKey(msg string) string {
	const maxLen = 120
	if len(msg) > maxLen {
		return msg[:maxLen] + "..."
	}
	return msg
}

// percentile 使用 nearest-rank 方法，sorted 必须已升序排列。
func percentile(sorted []int64, p float64) int64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}

	index := int(math.Ceil(p*float64(n))) - 1
	if index < 0 {
		index = 0
	} else if index >= n {
		index = n - 1
	}

	return sorted[index]
}

func logPoolStats(t *testing.T, label string) {
	t.Helper()
	stats := testDB.Stats()
	t.Logf(
		"PoolStats(%s): Open=%d InUse=%d Idle=%d WaitCount=%d WaitDur=%v",
		label,
		stats.OpenConnections,
		stats.InUse,
		stats.Idle,
		stats.WaitCount,
		stats.WaitDuration,
	)
}

func (m *Metrics) Report(t *testing.T, elapsed time.Duration) {
	t.Helper()

	total := atomic.LoadInt64(&m.Total)
	success := atomic.LoadInt64(&m.Success)
	failed := atomic.LoadInt64(&m.Failed)

	t.Log("---- Report ----")

	if total == 0 {
		t.Log("No operations completed")
		logPoolStats(t, "after")
		return
	}

	m.mu.Lock()
	latencies := append([]int64(nil), m.latencies...)
	errCount := make(map[string]int, len(m.errCount))
	for msg, count := range m.errCount {
		errCount[msg] = count
	}
	m.mu.Unlock()

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	latSumNs := atomic.LoadInt64(&m.LatSumNs)
	maxLatNs := atomic.LoadInt64(&m.MaxLatNs)

	avgMs := float64(latSumNs) / float64(total) / 1e6
	p50Ms := float64(percentile(latencies, 0.50)) / 1e6
	p90Ms := float64(percentile(latencies, 0.90)) / 1e6
	p95Ms := float64(percentile(latencies, 0.95)) / 1e6
	p99Ms := float64(percentile(latencies, 0.99)) / 1e6
	p999Ms := float64(percentile(latencies, 0.999)) / 1e6
	maxMs := float64(maxLatNs) / 1e6

	t.Logf("Duration:    %v", elapsed)
	t.Logf("Total:       %d", total)
	t.Logf("Success:     %d", success)
	t.Logf("Failed:      %d", failed)

	if elapsed > 0 {
		t.Logf("QPS:         %.2f", float64(total)/elapsed.Seconds())
	}

	t.Logf("AvgLat:      %.2f ms", avgMs)
	t.Logf("P50Lat:      %.2f ms", p50Ms)
	t.Logf("P90Lat:      %.2f ms", p90Ms)
	t.Logf("P95Lat:      %.2f ms", p95Ms)
	t.Logf("P99Lat:      %.2f ms", p99Ms)
	t.Logf("P999Lat:     %.2f ms", p999Ms)
	t.Logf("MaxLat:      %.2f ms", maxMs)
	t.Logf("TimeoutFail: %d", atomic.LoadInt64(&m.TimeoutFail))
	t.Logf("OtherFail:   %d", atomic.LoadInt64(&m.OtherFail))

	logPoolStats(t, "after")

	if len(errCount) > 0 {
		t.Log("---- Error Breakdown ----")

		type errorStat struct {
			msg   string
			count int
		}

		errorsList := make([]errorStat, 0, len(errCount))
		for msg, count := range errCount {
			errorsList = append(errorsList, errorStat{msg: msg, count: count})
		}

		sort.Slice(errorsList, func(i, j int) bool {
			return errorsList[i].count > errorsList[j].count
		})

		for _, item := range errorsList {
			t.Logf("[%d次] %s", item.count, item.msg)
		}
	}
}

// recreateStressTable 每次测试使用独立表名，避免测试间数据互相污染。
func recreateStressTable(t testing.TB, table string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, _ = testDB.ExecContext(ctx, "DROP TABLE "+table)

	createSQL := fmt.Sprintf(`
		CREATE TABLE %s (
			id         SERIAL,
			name       VARCHAR(64),
			value      INT,
			created_at DATETIME YEAR TO SECOND
		)
	`, table)

	if _, err := testDB.ExecContext(ctx, createSQL); err != nil {
		t.Fatalf("failed to recreate %s: %v", table, err)
	}
}

// warmUpPool 在压测正式开始前，主动申请 n 条连接再立即归还，
// 让连接池提前打到目标大小。
//
// 背景：database/sql 的连接是懒创建的——只有当前空闲连接不够用时才会新开一条。
// 如果不预热，从 0 连接冷启动时，实际打开多少条连接取决于 goroutine 调度的
// 随机时序（哪个 worker 先抢到哪条空闲连接），导致同一份代码、同样的并发数，
// 每次跑出来的 PoolStats.Open 可能截然不同（例如 1、10、15），
// 压测结果因此不具备可比性。预热后 Open 应稳定等于目标并发数。
func warmUpPool(ctx context.Context, n int) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conns := make([]*sql.Conn, 0, n)
	for i := 0; i < n; i++ {
		c, err := testDB.Conn(ctx)
		if err != nil {
			break
		}
		conns = append(conns, c)
	}
	for _, c := range conns {
		_ = c.Close()
	}
}

func runConcurrentStress(
	t *testing.T,
	name string,
	concurrency int,
	duration time.Duration,
	op func(context.Context) error,
) {
	t.Run(name, func(t *testing.T) {
		signalCtx, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stopSignal()

		warmUpPool(context.Background(), concurrency)
		logPoolStats(t, "before")

		ctx, cancel := context.WithTimeout(signalCtx, duration)
		defer cancel()

		var wg sync.WaitGroup
		metrics := &Metrics{}
		start := time.Now()

		for i := 0; i < concurrency; i++ {
			wg.Add(1)

			go func() {
				defer wg.Done()

				for {
					select {
					case <-ctx.Done():
						return
					default:
					}

					// 关键改动：opCtx 不再从 ctx 派生，避免测试整体到期时
					// 正在执行中的操作被强制 cancel，进而被 database/sql
					// 判定为连接状态不可靠而关闭，而不是正常归还为 idle。
					opCtx, opCancel := context.WithTimeout(context.Background(), operationTimeout)
					opStart := time.Now()
					err := op(opCtx)
					opCancel()

					if err != nil && ctx.Err() != nil {
						return
					}

					metrics.Record(opStart, err)
				}
			}()
		}

		wg.Wait()
		elapsed := time.Since(start)

		metrics.Report(t, elapsed)

		total := atomic.LoadInt64(&metrics.Total)
		failed := atomic.LoadInt64(&metrics.Failed)

		if total == 0 {
			t.Fatalf("no operations executed")
		}

		failRate := float64(failed) / float64(total)
		if failRate > stressFailureRate {
			t.Errorf(
				"failure rate too high: %.2f%% (%d/%d)",
				failRate*100,
				failed,
				total,
			)
		}

		if errors.Is(signalCtx.Err(), context.Canceled) {
			t.Log("stress test stopped by interrupt")
		}
	})
}

// go test -timeout 30s -run '^TestStress_Ping$' -v -tags="integration stress"
func TestStress_Ping(t *testing.T) {
	runConcurrentStress(t, "Ping", 50, stressDuration, func(ctx context.Context) error {
		return testDB.PingContext(ctx)
	})
}

// go test -timeout 30s -run '^TestStress_SimpleQuery$' -v -tags="integration stress"
func TestStress_SimpleQuery(t *testing.T) {
	runConcurrentStress(t, "SimpleQuery", 50, stressDuration, func(ctx context.Context) error {
		var one int
		return testDB.QueryRowContext(ctx, "SELECT 1 FROM dual").Scan(&one)
	})
}

// go test -timeout 30s -run '^TestStress_PreparedQuery$' -v -tags="integration stress"

func TestStress_PreparedQuery(t *testing.T) {
	stmt, err := testDB.PrepareContext(context.Background(), "SELECT 1 FROM dual")
	if err != nil {
		t.Fatalf("prepare failed: %v", err)
	}
	defer stmt.Close()

	runConcurrentStress(t, "PreparedQuery", 50, stressDuration, func(ctx context.Context) error {
		var one int
		return stmt.QueryRowContext(ctx).Scan(&one)
	})
}

// go test -timeout 30s -run '^TestStress_Insert$' -v -tags="integration stress"
func TestStress_Insert(t *testing.T) {
	const table = "stress_items_insert"
	recreateStressTable(t, table)

	sql := fmt.Sprintf(`INSERT INTO %s (name, value, created_at) VALUES (?, ?, ?)`, table)

	runConcurrentStress(t, "Insert", 30, stressDuration, func(ctx context.Context) error {
		_, err := testDB.ExecContext(ctx, sql, "item", 1, time.Now())
		return err
	})
}

// go test -timeout 30s -run '^TestStress_Transaction$' -v -tags="integration stress"
func TestStress_Transaction(t *testing.T) {
	const table = "stress_items_tx"
	recreateStressTable(t, table)

	sql := fmt.Sprintf(`INSERT INTO %s (name, value, created_at) VALUES (?, ?, ?)`, table)

	runConcurrentStress(t, "Transaction", 20, stressDuration, func(ctx context.Context) error {
		tx, err := testDB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		// Commit 成功后 Rollback 返回 sql.ErrTxDone，database/sql 会自动处理。
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx, sql, "tx", 1, time.Now()); err != nil {
			return err
		}

		return tx.Commit()
	})
}

// TestStress_PoolExhaustion 用 200 并发 worker 打 MaxOpenConns=10 的连接池，
// 观察 WaitCount/WaitDuration/超时/连接复用情况。
// testDB 是全局 *sql.DB，此测试会修改全局连接池配置，建议单独执行：
// go test -timeout 30s -run '^TestStress_PoolExhaustion$' -v -tags="integration stress"
func TestStress_PoolExhaustion(t *testing.T) {
	testDB.SetMaxOpenConns(poolMaxOpenConns)
	testDB.SetMaxIdleConns(poolMaxIdleConns)

	// 用 t.Cleanup 而不是裸 defer：即使测试中途 Fatal/panic 也能保证执行，
	// 且相比 defer 语义更清晰、执行时机更明确，避免污染同一进程内后续测试用例
	// 的全局连接池配置。
	// 0 表示不限制，如项目默认配置不同，请改成实际值。
	t.Cleanup(func() {
		testDB.SetMaxOpenConns(0)
		testDB.SetMaxIdleConns(0)
	})

	runConcurrentStress(t, "PoolExhaustion", poolConcurrency, stressDuration, func(ctx context.Context) error {
		conn, err := testDB.Conn(ctx)
		if err != nil {
			return err
		}
		defer conn.Close()

		return conn.PingContext(ctx)
	})
}

// TestStress_Soak 长时间稳定性测试（默认 30 分钟），
// 关注 goroutine/连接/内存/FD 泄漏及长时间运行下的错误情况，而非峰值 QPS。
// go test -timeout 35m -run '^TestStress_Soak$' -v -tags="integration stress"
// 默认不跑 太耗时 默认跑 30 分钟
func _TestStress_Soak(t *testing.T) {
	if testing.Short() {
		t.Skip("skip soak test in short mode")
	}

	runConcurrentStress(t, "Soak", soakConcurrency, soakDuration, func(ctx context.Context) error {
		var one int
		return testDB.QueryRowContext(ctx, "SELECT 1 FROM dual").Scan(&one)
	})
}

// go test -run='^$' -bench='^BenchmarkPingParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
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

// go test -run='^$' -bench='^BenchmarkQueryParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
func BenchmarkQueryParallel(b *testing.B) {
	ctx := context.Background()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			var one int
			if err := testDB.QueryRowContext(ctx, "SELECT 1 FROM dual").Scan(&one); err != nil {
				b.Fatalf("query failed: %v", err)
			}
		}
	})
}

// BenchmarkInsertParallel 会真实写入数据库，主要用于观察 driver 性能，
// 不适合当作纯 CPU benchmark。
// go test -run='^$' -bench='^BenchmarkInsertParallel$' -benchmem -benchtime=10s -cpu=1,4,16,64 -tags="integration stress"
func BenchmarkInsertParallel(b *testing.B) {
	const table = "stress_items_bench"
	recreateStressTable(b, table)

	sql := fmt.Sprintf(`INSERT INTO %s (name, value, created_at) VALUES (?, ?, ?)`, table)
	ctx := context.Background()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := testDB.ExecContext(ctx, sql, "bench", 1, time.Now())
			if err != nil {
				b.Fatalf("insert failed: %v", err)
			}
		}
	})
}
