//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

var dtStrDB *sql.DB

func DtAsString(t *testing.T) {
	dsn := strings.Replace(defaultDSN, "ParseTime=true", "ParseTime=false", 1)
	var err error
	dtStrDB, err = sql.Open("gbase8s", dsn)
	if err != nil {
		t.Fatal(err)
	}

	if err := dtStrDB.Ping(); err != nil {
		t.Fatal(err)
	}
}

// TestDateTimeQualifier 覆盖 Informix (GBase 8s) 全部 DATETIME 精度限定符组合
func TestDateTimeQualifier(t *testing.T) {
	DtAsString(t)
	// defer dtStrDB.Close()
	// ------------------------------------------------------------
	// 1. YEAR 开始的 11 种组合
	// ------------------------------------------------------------
	t.Run("YEAR_TO_YEAR", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO YEAR", 101, "2026", "2026")
	})

	t.Run("YEAR_TO_MONTH", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO MONTH", 102, "2026-08", "2026-08")
	})

	t.Run("YEAR_TO_DAY", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO DAY", 103, "2026-08-10", "2026-08-10")
	})

	t.Run("YEAR_TO_HOUR", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO HOUR", 104, "2026-08-10 14", "2026-08-10 14")
	})

	t.Run("YEAR_TO_MINUTE", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO MINUTE", 105, "2026-08-10 14:30", "2026-08-10 14:30")
	})

	t.Run("YEAR_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO SECOND", 106, "2026-08-10 14:30:45", "2026-08-10 14:30:45")
	})

	t.Run("YEAR_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO FRACTION(1)", 109, "2026-08-10 14:30:45.1", "2026-08-10 14:30:45.1")
	})

	t.Run("YEAR_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO FRACTION(2)", 110, "2026-08-10 14:30:45.12", "2026-08-10 14:30:45.12")
	})

	t.Run("YEAR_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO FRACTION(3)", 107, "2026-08-10 14:30:45.123", "2026-08-10 14:30:45.123")
	})

	t.Run("YEAR_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO FRACTION(4)", 111, "2026-08-10 14:30:45.1234", "2026-08-10 14:30:45.1234")
	})

	t.Run("YEAR_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME YEAR TO FRACTION(5)", 108, "2026-08-10 14:30:45.12345", "2026-08-10 14:30:45.12345")
	})

	// ------------------------------------------------------------
	// 2. MONTH 开始的 10 种组合
	// ------------------------------------------------------------
	t.Run("MONTH_TO_MONTH", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO MONTH", 201, "08", "08")
	})

	t.Run("MONTH_TO_DAY", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO DAY", 202, "08-10", "08-10")
	})

	t.Run("MONTH_TO_HOUR", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO HOUR", 203, "08-10 14", "08-10 14")
	})

	t.Run("MONTH_TO_MINUTE", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO MINUTE", 204, "08-10 14:30", "08-10 14:30")
	})

	t.Run("MONTH_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO SECOND", 205, "08-10 14:30:45", "08-10 14:30:45")
	})

	t.Run("MONTH_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO FRACTION(1)", 207, "08-10 14:30:45.1", "08-10 14:30:45.1")
	})

	t.Run("MONTH_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO FRACTION(2)", 208, "08-10 14:30:45.12", "08-10 14:30:45.12")
	})

	t.Run("MONTH_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO FRACTION(3)", 206, "08-10 14:30:45.123", "08-10 14:30:45.123")
	})

	t.Run("MONTH_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO FRACTION(4)", 209, "08-10 14:30:45.1234", "08-10 14:30:45.1234")
	})

	t.Run("MONTH_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME MONTH TO FRACTION(5)", 210, "08-10 14:30:45.12345", "08-10 14:30:45.12345")
	})

	// ------------------------------------------------------------
	// 3. DAY 开始的 9 种组合
	// ------------------------------------------------------------
	t.Run("DAY_TO_DAY", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO DAY", 301, "10", "10")
	})

	t.Run("DAY_TO_HOUR", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO HOUR", 302, "10 14", "10 14")
	})

	t.Run("DAY_TO_MINUTE", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO MINUTE", 303, "10 14:30", "10 14:30")
	})

	t.Run("DAY_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO SECOND", 304, "10 14:30:45", "10 14:30:45")
	})

	t.Run("DAY_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO FRACTION(1)", 306, "10 14:30:45.1", "10 14:30:45.1")
	})

	t.Run("DAY_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO FRACTION(2)", 307, "10 14:30:45.12", "10 14:30:45.12")
	})

	t.Run("DAY_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO FRACTION(3)", 305, "10 14:30:45.123", "10 14:30:45.123")
	})

	t.Run("DAY_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO FRACTION(4)", 308, "10 14:30:45.1234", "10 14:30:45.1234")
	})

	t.Run("DAY_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME DAY TO FRACTION(5)", 309, "10 14:30:45.12345", "10 14:30:45.12345")
	})

	// ------------------------------------------------------------
	// 4. HOUR 开始的 8 种组合
	// ------------------------------------------------------------
	t.Run("HOUR_TO_HOUR", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO HOUR", 401, "14", "14")
	})

	t.Run("HOUR_TO_MINUTE", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO MINUTE", 402, "14:30", "14:30")
	})

	t.Run("HOUR_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO SECOND", 403, "14:30:45", "14:30:45")
	})

	t.Run("HOUR_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO FRACTION(1)", 405, "14:30:45.1", "14:30:45.1")
	})

	t.Run("HOUR_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO FRACTION(2)", 406, "14:30:45.12", "14:30:45.12")
	})

	t.Run("HOUR_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO FRACTION(3)", 404, "14:30:45.123", "14:30:45.123")
	})

	t.Run("HOUR_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO FRACTION(4)", 407, "14:30:45.1234", "14:30:45.1234")
	})

	t.Run("HOUR_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME HOUR TO FRACTION(5)", 408, "14:30:45.12345", "14:30:45.12345")
	})

	// ------------------------------------------------------------
	// 5. MINUTE 开始的 7 种组合
	// ------------------------------------------------------------
	t.Run("MINUTE_TO_MINUTE", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO MINUTE", 501, "30", "30")
	})

	t.Run("MINUTE_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO SECOND", 502, "30:45", "30:45")
	})

	t.Run("MINUTE_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO FRACTION(1)", 504, "30:45.1", "30:45.1")
	})

	t.Run("MINUTE_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO FRACTION(2)", 505, "30:45.12", "30:45.12")
	})

	t.Run("MINUTE_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO FRACTION(3)", 503, "30:45.123", "30:45.123")
	})

	t.Run("MINUTE_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO FRACTION(4)", 506, "30:45.1234", "30:45.1234")
	})

	t.Run("MINUTE_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME MINUTE TO FRACTION(5)", 507, "30:45.12345", "30:45.12345")
	})

	// ------------------------------------------------------------
	// 6. SECOND 开始的 6 种组合
	// ------------------------------------------------------------
	t.Run("SECOND_TO_SECOND", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO SECOND", 601, "45", "45")
	})

	t.Run("SECOND_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO FRACTION(1)", 603, "45.1", "45.1")
	})

	t.Run("SECOND_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO FRACTION(2)", 604, "45.12", "45.12")
	})

	t.Run("SECOND_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO FRACTION(3)", 602, "45.123", "45.123")
	})

	t.Run("SECOND_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO FRACTION(4)", 605, "45.1234", "45.1234")
	})

	t.Run("SECOND_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME SECOND TO FRACTION(5)", 606, "45.12345", "45.12345")
	})

	// ------------------------------------------------------------
	// 7. FRACTION 开始的 5 种组合
	// ------------------------------------------------------------
	t.Run("FRACTION_TO_FRACTION_1", func(t *testing.T) {
		execDTTest(t, "DATETIME FRACTION TO FRACTION(1)", 702, ".1", ".1")
	})

	t.Run("FRACTION_TO_FRACTION_2", func(t *testing.T) {
		execDTTest(t, "DATETIME FRACTION TO FRACTION(2)", 703, ".12", ".12")
	})

	t.Run("FRACTION_TO_FRACTION_3", func(t *testing.T) {
		execDTTest(t, "DATETIME FRACTION TO FRACTION(3)", 701, ".123", ".123")
	})

	t.Run("FRACTION_TO_FRACTION_4", func(t *testing.T) {
		execDTTest(t, "DATETIME FRACTION TO FRACTION(4)", 704, ".1234", ".1234")
	})

	t.Run("FRACTION_TO_FRACTION_5", func(t *testing.T) {
		execDTTest(t, "DATETIME FRACTION TO FRACTION(5)", 705, ".12345", ".12345")
	})
}

// execDTTest 封装单次 DATETIME 类型的完整自包含生命周期测试（创建表、插入值、查询值、NULL 处理、表清理）
func execDTTest(t *testing.T, dtTypeSQL string, baseID int, inputVal, wantVal string) {
	t.Helper()

	tableName := fmt.Sprintf("test_dt_%d", baseID)

	// 1. 独立建表与清理
	dtStrDB.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	createSQL := fmt.Sprintf("CREATE TABLE %s (id INT PRIMARY KEY, val %s)", tableName, dtTypeSQL)
	if _, err := dtStrDB.Exec(createSQL); err != nil {
		t.Fatalf("[%s] create table failed: %v", dtTypeSQL, err)
	}
	t.Cleanup(func() {
		dtStrDB.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	})

	// 2. 正常读取校验 (Select & Scan)
	t.Run("normal_insert_and_select", func(t *testing.T) {
		id := baseID
		insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := dtStrDB.Exec(insertSQL, id, inputVal); err != nil {
			t.Fatalf("[%s] insert normal value failed: %v", dtTypeSQL, err)
		}

		var got string
		selectSQL := fmt.Sprintf("SELECT val FROM %s WHERE id = ?", tableName)
		if err := dtStrDB.QueryRow(selectSQL, id).Scan(&got); err != nil {
			t.Fatalf("[%s] scan normal value failed: %v", dtTypeSQL, err)
		}

		if got != wantVal {
			t.Fatalf("[%s] value mismatch: want %q, got %q", dtTypeSQL, wantVal, got)
		}
	})

	// 3. NULL 处理 (Insert NULL & Scan NullString)
	t.Run("null_value_handling", func(t *testing.T) {
		id := baseID + 1000
		var nilStr *string
		insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := dtStrDB.Exec(insertSQL, id, nilStr); err != nil {
			t.Fatalf("[%s] insert null value failed: %v", dtTypeSQL, err)
		}

		// 验证可以通过 sql.NullString 正常读取为 NULL
		var nullGot sql.NullString
		selectSQL := fmt.Sprintf("SELECT val FROM %s WHERE id = ?", tableName)
		if err := dtStrDB.QueryRow(selectSQL, id).Scan(&nullGot); err != nil {
			t.Fatalf("[%s] scan null value failed: %v", dtTypeSQL, err)
		}
		if nullGot.Valid {
			t.Fatalf("[%s] expect valid=false for NULL, got %q", dtTypeSQL, nullGot.String)
		}

		// 验证 WHERE val IS NULL 精确匹配
		var count int
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = ? AND val IS NULL", tableName)
		if err := dtStrDB.QueryRow(countSQL, id).Scan(&count); err != nil {
			t.Fatalf("[%s] query IS NULL count failed: %v", dtTypeSQL, err)
		}
		if count != 1 {
			t.Fatalf("[%s] IS NULL query count mismatch: want 1, got %d", dtTypeSQL, count)
		}
	})

	// 4. Update 操作 (值更新为 NULL 及 NULL 更新为值)
	t.Run("update_handling", func(t *testing.T) {
		id := baseID + 2000
		insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (?, ?)", tableName)
		if _, err := dtStrDB.Exec(insertSQL, id, inputVal); err != nil {
			t.Fatalf("[%s] insert before update failed: %v", dtTypeSQL, err)
		}

		// 更新为 NULL
		var nilStr *string
		updateNullSQL := fmt.Sprintf("UPDATE %s SET val = ? WHERE id = ?", tableName)
		if _, err := dtStrDB.Exec(updateNullSQL, nilStr, id); err != nil {
			t.Fatalf("[%s] update to null failed: %v", dtTypeSQL, err)
		}

		var nullGot sql.NullString
		selectSQL := fmt.Sprintf("SELECT val FROM %s WHERE id = ?", tableName)
		if err := dtStrDB.QueryRow(selectSQL, id).Scan(&nullGot); err != nil {
			t.Fatalf("[%s] scan after update to null failed: %v", dtTypeSQL, err)
		}
		if nullGot.Valid {
			t.Fatalf("[%s] expect valid=false after update to NULL", dtTypeSQL)
		}

		// 从 NULL 更新回实际值
		updateValSQL := fmt.Sprintf("UPDATE %s SET val = ? WHERE id = ?", tableName)
		if _, err := dtStrDB.Exec(updateValSQL, inputVal, id); err != nil {
			t.Fatalf("[%s] update from null to value failed: %v", dtTypeSQL, err)
		}

		var got string
		if err := dtStrDB.QueryRow(selectSQL, id).Scan(&got); err != nil {
			t.Fatalf("[%s] scan after update from null failed: %v", dtTypeSQL, err)
		}
		if got != wantVal {
			t.Fatalf("[%s] value mismatch after update: want %q, got %q", dtTypeSQL, wantVal, got)
		}
	})
}
