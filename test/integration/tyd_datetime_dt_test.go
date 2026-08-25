//go:build integration

// Copyright (c) 2026-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"testing"
	"time"
)

// TestDateTimeToTime Only tests DATETIME types starting from YEAR and ending at SECOND or FRACTION,
// which map fully and unambiguously to Go's time.Time.
func TestDateTimeToTime(t *testing.T) {
	// YEAR TO DAY
	t.Run("YEAR_TO_DAY", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO DAY",
			105,
			"2026-08-10",
			time.Date(2026, 8, 10, 0, 0, 0, 0, time.Local),
		)
	})

	// YEAR TO HOUR
	t.Run("YEAR_TO_HOUR", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO HOUR",
			106,
			"2026-08-10 14",
			time.Date(2026, 8, 10, 14, 0, 0, 0, time.Local),
		)
	})

	// YEAR TO MINUTE
	t.Run("YEAR_TO_MINUTE", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO MINUTE",
			107,
			"2026-08-10 14:30",
			time.Date(2026, 8, 10, 14, 30, 0, 0, time.Local),
		)
	})

	// YEAR TO SECOND
	t.Run("YEAR_TO_SECOND", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO SECOND",
			101,
			"2026-08-10 14:30:45",
			time.Date(2026, 8, 10, 14, 30, 45, 0, time.Local),
		)
	})

	// YEAR TO FRACTION(1) - 精度 0.1s (100,000,000 ns)
	t.Run("YEAR_TO_FRACTION_1", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO FRACTION(1)",
			102,
			"2026-08-10 14:30:45.1",
			time.Date(2026, 8, 10, 14, 30, 45, 100000000, time.Local),
		)
	})

	// YEAR TO FRACTION(2)
	t.Run("YEAR_TO_FRACTION_2", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO FRACTION(2)",
			108,
			"2026-08-10 14:30:45.12",
			time.Date(2026, 8, 10, 14, 30, 45, 120000000, time.Local),
		)
	})

	// YEAR TO FRACTION(3) - 默认毫秒 0.001s (123,000,000 ns)
	t.Run("YEAR_TO_FRACTION_3", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO FRACTION(3)",
			103,
			"2026-08-10 14:30:45.123",
			time.Date(2026, 8, 10, 14, 30, 45, 123000000, time.Local),
		)
	})

	// YEAR TO FRACTION(4)
	t.Run("YEAR_TO_FRACTION_4", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO FRACTION(4)",
			109,
			"2026-08-10 14:30:45.1234",
			time.Date(2026, 8, 10, 14, 30, 45, 123400000, time.Local),
		)
	})

	// YEAR TO FRACTION(5) - 微秒 0.00001s (123450000 ns)
	t.Run("YEAR_TO_FRACTION_5", func(t *testing.T) {
		execFullDTTimeTest(
			t,
			"DATETIME YEAR TO FRACTION(5)",
			104,
			"2026-08-10 14:30:45.12345",
			time.Date(2026, 8, 10, 14, 30, 45, 123450000, time.Local),
		)
	})
}

// execFullDTTimeTest 执行单个完整的 DATETIME 到 time.Time 的生命周期测试
func execFullDTTimeTest(t *testing.T, dtTypeSQL string, baseID int, inputVal string, wantTime time.Time) {
	t.Helper()

	tableName := fmt.Sprintf("test_dttime_%d", baseID)

	// 1. 独立建表与清理
	db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	createSQL := fmt.Sprintf("CREATE TABLE %s (id INT PRIMARY KEY, val %s)", tableName, dtTypeSQL)
	if _, err := db.Exec(createSQL); err != nil {
		t.Fatalf("[%s] create table failed: %v", dtTypeSQL, err)
	}
	t.Cleanup(func() {
		db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	})

	// 2. 使用字符串与 time.Time 分别写入并以 time.Time 读回验证
	t.Run("scan_to_time", func(t *testing.T) {
		// A. 插入字面量字符串测试 Scan(time.Time)
		idString := baseID
		insertStrSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := db.Exec(insertStrSQL, idString, inputVal); err != nil {
			t.Fatalf("[%s] insert string failed: %v", dtTypeSQL, err)
		}

		var gotFromStr time.Time
		selectSQL := fmt.Sprintf("SELECT val FROM %s WHERE id = ?", tableName)
		if err := db.QueryRow(selectSQL, idString).Scan(&gotFromStr); err != nil {
			t.Fatalf("[%s] scan to time.Time from string failed: %v", dtTypeSQL, err)
		}

		if !gotFromStr.UTC().Equal(wantTime) {
			t.Fatalf("[%s] time mismatch from string insert:\n want: %v (nsec: %d)\n got:  %v (nsec: %d)",
				dtTypeSQL, wantTime, wantTime.Nanosecond(), gotFromStr, gotFromStr.Nanosecond())
		}

		// B. 绑定 time.Time 参数写入测试 Bind + Scan(time.Time)
		idTime := baseID + 100
		insertTimeSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := db.Exec(insertTimeSQL, idTime, wantTime); err != nil {
			t.Fatalf("[%s] insert time.Time failed: %v", dtTypeSQL, err)
		}

		var gotFromTime time.Time
		if err := db.QueryRow(selectSQL, idTime).Scan(&gotFromTime); err != nil {
			t.Fatalf("[%s] scan to time.Time from time.Time bind failed: %v", dtTypeSQL, err)
		}

		if !gotFromTime.UTC().Equal(wantTime) {
			t.Fatalf("[%s] time mismatch from time.Time bind:\n want: %v (nsec: %d)\n got:  %v (nsec: %d)",
				dtTypeSQL, wantTime, wantTime.Nanosecond(), gotFromTime, gotFromTime.Nanosecond())
		}
	})

	// 3. NULL 处理逻辑校验（nil 插入、sql.NullTime Scan、IS NULL 过滤、更新测试）
	t.Run("null_time_handling", func(t *testing.T) {
		idNull := baseID + 1000

		// A. 通过绑定 nil 插入 NULL
		var nilTime *time.Time
		insertNullSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := db.Exec(insertNullSQL, idNull, nilTime); err != nil {
			t.Fatalf("[%s] insert bound nil time failed: %v", dtTypeSQL, err)
		}

		// B. 使用 sql.NullTime 接收并验证 Valid == false
		var nullGot sql.NullTime
		selectSQL := fmt.Sprintf("SELECT val FROM %s WHERE id = ?", tableName)
		if err := db.QueryRow(selectSQL, idNull).Scan(&nullGot); err != nil {
			t.Fatalf("[%s] scan to sql.NullTime failed: %v", dtTypeSQL, err)
		}
		if nullGot.Valid {
			t.Fatalf("[%s] expect nullGot.Valid=false for NULL, got time: %v", dtTypeSQL, nullGot.Time)
		}

		// C. WHERE val IS NULL 精确条件匹配
		var count int
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = ? AND val IS NULL", tableName)
		if err := db.QueryRow(countSQL, idNull).Scan(&count); err != nil {
			t.Fatalf("[%s] count IS NULL failed: %v", dtTypeSQL, err)
		}
		if count != 1 {
			t.Fatalf("[%s] IS NULL count mismatch: want 1, got %d", dtTypeSQL, count)
		}

		// D. 从 NULL 更新为 time.Time 并读回验证
		updateSQL := fmt.Sprintf("UPDATE %s SET val = ? WHERE id = ?", tableName)
		if _, err := db.Exec(updateSQL, wantTime, idNull); err != nil {
			t.Fatalf("[%s] update from null to time.Time failed: %v", dtTypeSQL, err)
		}

		var updatedGot sql.NullTime
		if err := db.QueryRow(selectSQL, idNull).Scan(&updatedGot); err != nil {
			t.Fatalf("[%s] scan after update from null failed: %v", dtTypeSQL, err)
		}
		if !updatedGot.Valid {
			t.Fatalf("[%s] expect updatedGot.Valid=true after update", dtTypeSQL)
		}
		if !updatedGot.Time.UTC().Equal(wantTime) {
			t.Fatalf("[%s] updated time mismatch: want %v, got %v", dtTypeSQL, wantTime, updatedGot.Time.UTC())
		}
	})
}
