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
	"time"
)

//  INTERVAL 只有两大类，且两类之间绝对不能混用：
// 1. YEAR TO MONTH 类（年月系）：表示“几年几个月”。格式："年-月" 或 "-年-月"（如 "3-6" 表示 3年6个月，"-1-2" 表示 负1年2个月）。
// 2. DAY TO FRACTION 类（日时分秒系）：表示“几天几小时几分几秒及小数秒”。 格式："天 时:分:秒.小数"（如 "5 12:30:45.123"，负数前面加 -）。

func TestInterval(t *testing.T) {
	tableName := "t_interval_exhaustive"

	// ------------------------------------------------------------
	// 前置准备：建表并准备基准数据（所有子测试共享此初始化表）
	// ------------------------------------------------------------
	db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))

	createSQL := fmt.Sprintf(`
		CREATE TABLE %s (
			id            INT PRIMARY KEY,

			-- [第一类：YEAR TO MONTH 系] 3 种组合
			ivl_y_m       INTERVAL YEAR(4) TO MONTH,        -- 年到月 (如 0003-06)
			ivl_y_y       INTERVAL YEAR(9) TO YEAR,         -- 纯年 (最高支持 9 位年数)
			ivl_m_m       INTERVAL MONTH(4) TO MONTH,       -- 纯月 (超越12个月，如 36 个月)

			-- [第二类：DAY 系]
			ivl_d_d       INTERVAL DAY(5) TO DAY,           -- 纯天数
			ivl_d_h       INTERVAL DAY(3) TO HOUR,          -- 日到时
			ivl_d_mi      INTERVAL DAY(3) TO MINUTE,        -- 日到分
			ivl_d_s       INTERVAL DAY(3) TO SECOND,        -- 日到秒 (如 365 23:59:59)
			ivl_d_f1      INTERVAL DAY(2) TO FRACTION(1),   -- 日到小数秒(1位)
			ivl_d_f2      INTERVAL DAY(2) TO FRACTION(2),   -- 日到小数秒(2位)
			ivl_d_f3      INTERVAL DAY(2) TO FRACTION(3),   -- 日到小数秒(3位)
			ivl_d_f4      INTERVAL DAY(2) TO FRACTION(4),   -- 日到小数秒(4位)
			ivl_d_f5      INTERVAL DAY(2) TO FRACTION(5),   -- 日到小数秒(5位)

			-- [第三类：HOUR 系]
			ivl_h_h       INTERVAL HOUR(3) TO HOUR,         -- 纯时数
			ivl_h_m       INTERVAL HOUR(3) TO MINUTE,       -- 纯时分 (如 800:59)
			ivl_h_s       INTERVAL HOUR(3) TO SECOND,       -- 时到秒
			ivl_h_f3      INTERVAL HOUR(2) TO FRACTION(3),  -- 时到小数秒(3位)
			ivl_h_f5      INTERVAL HOUR(2) TO FRACTION(5),  -- 时到小数秒(5位)

			-- [第四类：MINUTE 系]
			ivl_mi_mi     INTERVAL MINUTE(4) TO MINUTE,     -- 纯分数
			ivl_mi_s      INTERVAL MINUTE(4) TO SECOND,     -- 分到秒
			ivl_mi_f3     INTERVAL MINUTE(3) TO FRACTION(3),-- 分到小数秒(3位)
			ivl_mi_f5     INTERVAL MINUTE(3) TO FRACTION(5),-- 分到小数秒(5位)

			-- [第五类：SECOND 系]
			ivl_s_s       INTERVAL SECOND(5) TO SECOND,     -- 纯秒数
			ivl_s_f1      INTERVAL SECOND(5) TO FRACTION(1),-- 秒到小数秒(1位)
			ivl_s_f2      INTERVAL SECOND(5) TO FRACTION(2),-- 秒到小数秒(2位)
			ivl_s_f3      INTERVAL SECOND(5) TO FRACTION(3),-- 秒到小数秒(3位)
			ivl_s_f4      INTERVAL SECOND(5) TO FRACTION(4),-- 秒到小数秒(4位)
			ivl_s_f5      INTERVAL SECOND(5) TO FRACTION(5),-- 秒到 5 位小数秒

			-- [第六类：纯 FRACTION 系] 说明：Informix 语法中纯小数秒起点必须是 FRACTION
			ivl_f_f1      INTERVAL FRACTION TO FRACTION(1),
			ivl_f_f2      INTERVAL FRACTION TO FRACTION(2),
			ivl_f_f3      INTERVAL FRACTION TO FRACTION(3),
			ivl_f_f4      INTERVAL FRACTION TO FRACTION(4),
			ivl_f_f5      INTERVAL FRACTION TO FRACTION(5)
		)
	`, tableName)

	if _, err := db.Exec(createSQL); err != nil {
		t.Fatalf("setup: create table failed: %v", err)
	}

	t.Cleanup(func() {
		db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	})

	insertSQL := fmt.Sprintf(`
		INSERT INTO %s (
			id, ivl_y_m, ivl_y_y, ivl_m_m,
			ivl_d_d, ivl_d_h, ivl_d_mi, ivl_d_s, ivl_d_f1, ivl_d_f2, ivl_d_f3, ivl_d_f4, ivl_d_f5,
			ivl_h_h, ivl_h_m, ivl_h_s, ivl_h_f3, ivl_h_f5,
			ivl_mi_mi, ivl_mi_s, ivl_mi_f3, ivl_mi_f5,
			ivl_s_s, ivl_s_f1, ivl_s_f2, ivl_s_f3, ivl_s_f4, ivl_s_f5,
			ivl_f_f1, ivl_f_f2, ivl_f_f3, ivl_f_f4, ivl_f_f5
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	// ID 101: 极大/正常正数数据
	_, err := db.Exec(insertSQL,
		101,
		"2026-11",   // ivl_y_m
		"999999999", // ivl_y_y
		"9999",      // ivl_m_m

		"99999",             // ivl_d_d
		"10 12",             // ivl_d_h
		"10 12:30",          // ivl_d_mi
		"365 23:59:59",      // ivl_d_s
		"10 12:30:45.1",     // ivl_d_f1
		"10 12:30:45.12",    // ivl_d_f2
		"10 12:30:45.123",   // ivl_d_f3
		"10 12:30:45.1234",  // ivl_d_f4
		"10 12:30:45.12345", // ivl_d_f5

		"999",            // ivl_h_h
		"800:59",         // ivl_h_m
		"120:30:45",      // ivl_h_s
		"12:30:45.123",   // ivl_h_f3
		"12:30:45.12345", // ivl_h_f5

		"9999",         // ivl_mi_mi
		"1234:45",      // ivl_mi_s
		"123:45.123",   // ivl_mi_f3
		"123:45.12345", // ivl_mi_f5

		"86400",       // ivl_s_s
		"86400.1",     // ivl_s_f1
		"86400.12",    // ivl_s_f2
		"86400.123",   // ivl_s_f3
		"86400.1234",  // ivl_s_f4
		"86400.12345", // ivl_s_f5

		".1",     // ivl_f_f1
		".12",    // ivl_f_f2
		".123",   // ivl_f_f3
		".1234",  // ivl_f_f4
		".12345", // ivl_f_f5
	)
	if err != nil {
		t.Fatalf("setup: insert row 101 failed: %v", err)
	}

	// ID 102: 极小/负数数据 (修正了和小数位数不匹配的非法值)
	_, err = db.Exec(insertSQL,
		102,
		"-0099-11", // ivl_y_m
		"-999999",  // ivl_y_y
		"-0120",    // ivl_m_m

		"-00100",             // ivl_d_d
		"-10 12",             // ivl_d_h
		"-10 12:30",          // ivl_d_mi
		"-030 12:00:00",      // ivl_d_s
		"-10 12:30:45.1",     // ivl_d_f1
		"-10 12:30:45.12",    // ivl_d_f2
		"-10 12:30:45.123",   // ivl_d_f3
		"-10 12:30:45.1234",  // ivl_d_f4
		"-10 12:30:45.12345", // ivl_d_f5

		"-999",            // ivl_h_h
		"-048:30",         // ivl_h_m
		"-120:30:45",      // ivl_h_s
		"-12:30:45.123",   // ivl_h_f3
		"-12:30:45.12345", // ivl_h_f5

		"-9999",         // ivl_mi_mi
		"-1234:45",      // ivl_mi_s
		"-123:45.123",   // ivl_mi_f3
		"-123:45.12345", // ivl_mi_f5

		"-86400",       // ivl_s_s
		"-86400.1",     // ivl_s_f1
		"-86400.12",    // ivl_s_f2
		"-86400.123",   // ivl_s_f3 (已修正为 3 位小数，原 -10000.99999 超出 FRACTION(3) 限制)
		"-86400.1234",  // ivl_s_f4
		"-86400.12345", // ivl_s_f5

		"-.1",     // ivl_f_f1
		"-.12",    // ivl_f_f2
		"-.987",   // ivl_f_f3 (已修正为 3 位小数，原 -.98765 超出 FRACTION(3) 限制)
		"-.1234",  // ivl_f_f4
		"-.12345", // ivl_f_f5
	)
	if err != nil {
		t.Fatalf("setup: insert row 102 failed: %v", err)
	}

	// 1. 读取正数与负数校验 (精确断言全字段)
	t.Run("Select_And_Assert_Strings", func(t *testing.T) {
		type row struct {
			id                                                                  int
			ivlYM, ivlYY, ivlMM                                                 string
			ivlDD, ivlDH, ivlDMi, ivlDS, ivlDF1, ivlDF2, ivlDF3, ivlDF4, ivlDF5 string
			ivlHH, ivlHM, ivlHS, ivlHF3, ivlHF5                                 string
			ivlMiMi, ivlMiS, ivlMiF3, ivlMiF5                                   string
			ivlSS, ivlSF1, ivlSF2, ivlSF3, ivlSF4, ivlSF5                       string
			ivlFF1, ivlFF2, ivlFF3, ivlFF4, ivlFF5                              string
		}

		selectSQL := fmt.Sprintf(`
			SELECT id, ivl_y_m, ivl_y_y, ivl_m_m,
				ivl_d_d, ivl_d_h, ivl_d_mi, ivl_d_s, ivl_d_f1, ivl_d_f2, ivl_d_f3, ivl_d_f4, ivl_d_f5,
				ivl_h_h, ivl_h_m, ivl_h_s, ivl_h_f3, ivl_h_f5,
				ivl_mi_mi, ivl_mi_s, ivl_mi_f3, ivl_mi_f5,
				ivl_s_s, ivl_s_f1, ivl_s_f2, ivl_s_f3, ivl_s_f4, ivl_s_f5,
				ivl_f_f1, ivl_f_f2, ivl_f_f3, ivl_f_f4, ivl_f_f5
			FROM %s WHERE id = ?
		`, tableName)

		scanRow := func(id int) row {
			var r row
			err := db.QueryRow(selectSQL, id).Scan(
				&r.id, &r.ivlYM, &r.ivlYY, &r.ivlMM,
				&r.ivlDD, &r.ivlDH, &r.ivlDMi, &r.ivlDS, &r.ivlDF1, &r.ivlDF2, &r.ivlDF3, &r.ivlDF4, &r.ivlDF5,
				&r.ivlHH, &r.ivlHM, &r.ivlHS, &r.ivlHF3, &r.ivlHF5,
				&r.ivlMiMi, &r.ivlMiS, &r.ivlMiF3, &r.ivlMiF5,
				&r.ivlSS, &r.ivlSF1, &r.ivlSF2, &r.ivlSF3, &r.ivlSF4, &r.ivlSF5,
				&r.ivlFF1, &r.ivlFF2, &r.ivlFF3, &r.ivlFF4, &r.ivlFF5,
			)
			if err != nil {
				t.Fatalf("scan row %d failed: %v", id, err)
			}
			return r
		}

		assertField := func(label string, got, want string, altWant ...string) {
			got = strings.TrimSpace(got)
			if got == want {
				return
			}
			for _, alt := range altWant {
				if got == alt {
					return
				}
			}
			t.Errorf("%s: want %q, got %q", label, want, got)
		}

		// ------------------------------------------------------------
		// A. 验证 ID 101 (正数全字段精确断言)
		// ------------------------------------------------------------
		r101 := scanRow(101)
		assertField("ivl_y_m (101)", r101.ivlYM, "2026-11")
		assertField("ivl_y_y (101)", r101.ivlYY, "999999999")
		assertField("ivl_m_m (101)", r101.ivlMM, "9999")

		assertField("ivl_d_d (101)", r101.ivlDD, "99999")
		assertField("ivl_d_h (101)", r101.ivlDH, "010 12")
		assertField("ivl_d_mi (101)", r101.ivlDMi, "010 12:30")
		assertField("ivl_d_s (101)", r101.ivlDS, "365 23:59:59")
		assertField("ivl_d_f1 (101)", r101.ivlDF1, "10 12:30:45.1")
		assertField("ivl_d_f2 (101)", r101.ivlDF2, "10 12:30:45.12")
		assertField("ivl_d_f3 (101)", r101.ivlDF3, "10 12:30:45.123")
		assertField("ivl_d_f4 (101)", r101.ivlDF4, "10 12:30:45.1234")
		assertField("ivl_d_f5 (101)", r101.ivlDF5, "10 12:30:45.12345")

		assertField("ivl_h_h (101)", r101.ivlHH, "999")
		assertField("ivl_h_m (101)", r101.ivlHM, "800:59")
		assertField("ivl_h_s (101)", r101.ivlHS, "120:30:45")
		assertField("ivl_h_f3 (101)", r101.ivlHF3, "12:30:45.123")
		assertField("ivl_h_f5 (101)", r101.ivlHF5, "12:30:45.12345")

		assertField("ivl_mi_mi (101)", r101.ivlMiMi, "9999")
		assertField("ivl_mi_s (101)", r101.ivlMiS, "1234:45")
		assertField("ivl_mi_f3 (101)", r101.ivlMiF3, "123:45.123")
		assertField("ivl_mi_f5 (101)", r101.ivlMiF5, "123:45.12345")

		assertField("ivl_s_s (101)", r101.ivlSS, "86400")
		assertField("ivl_s_f1 (101)", r101.ivlSF1, "86400.1")
		assertField("ivl_s_f2 (101)", r101.ivlSF2, "86400.12")
		assertField("ivl_s_f3 (101)", r101.ivlSF3, "86400.123")
		assertField("ivl_s_f4 (101)", r101.ivlSF4, "86400.1234")
		assertField("ivl_s_f5 (101)", r101.ivlSF5, "86400.12345")

		assertField("ivl_f_f1 (101)", r101.ivlFF1, ".1", "0.1")
		assertField("ivl_f_f2 (101)", r101.ivlFF2, ".12", "0.12")
		assertField("ivl_f_f3 (101)", r101.ivlFF3, ".123", "0.123")
		assertField("ivl_f_f4 (101)", r101.ivlFF4, ".1234", "0.1234")
		assertField("ivl_f_f5 (101)", r101.ivlFF5, ".12345", "0.12345")

		// ------------------------------------------------------------
		// B. 验证 ID 102 (负数全字段精确断言)
		// ------------------------------------------------------------
		r102 := scanRow(102)
		assertField("ivl_y_m (102)", r102.ivlYM, "-0099-11", "-99-11")
		assertField("ivl_y_y (102)", r102.ivlYY, "-000999999")
		assertField("ivl_m_m (102)", r102.ivlMM, "-0120", "-120")

		assertField("ivl_d_d (102)", r102.ivlDD, "-00100", "-100")
		assertField("ivl_d_h (102)", r102.ivlDH, "-010 12")
		assertField("ivl_d_mi (102)", r102.ivlDMi, "-010 12:30")
		assertField("ivl_d_s (102)", r102.ivlDS, "-030 12:00:00", "-30 12:00:00")
		assertField("ivl_d_f1 (102)", r102.ivlDF1, "-10 12:30:45.1")
		assertField("ivl_d_f2 (102)", r102.ivlDF2, "-10 12:30:45.12")
		assertField("ivl_d_f3 (102)", r102.ivlDF3, "-10 12:30:45.123")
		assertField("ivl_d_f4 (102)", r102.ivlDF4, "-10 12:30:45.1234")
		assertField("ivl_d_f5 (102)", r102.ivlDF5, "-10 12:30:45.12345")

		assertField("ivl_h_h (102)", r102.ivlHH, "-999")
		assertField("ivl_h_m (102)", r102.ivlHM, "-048:30", "-48:30")
		assertField("ivl_h_s (102)", r102.ivlHS, "-120:30:45")
		assertField("ivl_h_f3 (102)", r102.ivlHF3, "-12:30:45.123")
		assertField("ivl_h_f5 (102)", r102.ivlHF5, "-12:30:45.12345")

		assertField("ivl_mi_mi (102)", r102.ivlMiMi, "-9999")
		assertField("ivl_mi_s (102)", r102.ivlMiS, "-1234:45")
		assertField("ivl_mi_f3 (102)", r102.ivlMiF3, "-123:45.123")
		assertField("ivl_mi_f5 (102)", r102.ivlMiF5, "-123:45.12345")

		assertField("ivl_s_s (102)", r102.ivlSS, "-86400")
		assertField("ivl_s_f1 (102)", r102.ivlSF1, "-86400.1")
		assertField("ivl_s_f2 (102)", r102.ivlSF2, "-86400.12")
		assertField("ivl_s_f3 (102)", r102.ivlSF3, "-86400.123")
		assertField("ivl_s_f4 (102)", r102.ivlSF4, "-86400.1234")
		assertField("ivl_s_f5 (102)", r102.ivlSF5, "-86400.12345")

		assertField("ivl_f_f1 (102)", r102.ivlFF1, "-.1", "-0.1")
		assertField("ivl_f_f2 (102)", r102.ivlFF2, "-.12", "-0.12")
		assertField("ivl_f_f3 (102)", r102.ivlFF3, "-.987", "-0.987")
		assertField("ivl_f_f4 (102)", r102.ivlFF4, "-.1234", "-0.1234")
		assertField("ivl_f_f5 (102)", r102.ivlFF5, "-.12345", "-0.12345")
	})

	// 2. 数据库端加减法算术运算
	t.Run("SQL_Arithmetic_Operation", func(t *testing.T) {
		queryAddSQL := fmt.Sprintf(
			"SELECT DATETIME(2026-01-01 00:00:00) YEAR TO SECOND + ivl_y_m FROM %s WHERE id = 101",
			tableName,
		)
		var addCalculated time.Time
		if err := db.QueryRow(queryAddSQL).Scan(&addCalculated); err != nil {
			t.Fatalf("INTERVAL arithmetic addition failed: %v", err)
		}

		if addCalculated.Year() != 4052 || addCalculated.Month() != 12 {
			t.Fatalf("addition arithmetic result mismatch: got %v", addCalculated)
		}

		querySubSQL := fmt.Sprintf(
			"SELECT DATETIME(2026-01-01 00:00:00) YEAR TO SECOND - ivl_y_m FROM %s WHERE id = 102",
			tableName,
		)
		var subCalculated time.Time
		if err := db.QueryRow(querySubSQL).Scan(&subCalculated); err != nil {
			t.Fatalf("INTERVAL arithmetic subtraction failed: %v", err)
		}
		if subCalculated.Year() != 2125 || subCalculated.Month() != 12 {
			t.Fatalf("subtraction arithmetic result mismatch: got %v", subCalculated)
		}
	})

	// 3. WHERE 条件匹配
	t.Run("Where_Filter", func(t *testing.T) {
		var count int
		whereSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE ivl_y_m = ?", tableName)
		if err := db.QueryRow(whereSQL, "2026-11").Scan(&count); err != nil {
			t.Fatalf("WHERE filter with INTERVAL failed: %v", err)
		}
		if count != 1 {
			t.Fatalf("expect count 1 for INTERVAL WHERE query, got %d", count)
		}
	})

	// 4. Update 与 NULL 处理
	t.Run("Update_And_Null", func(t *testing.T) {
		insertLocalSQL := fmt.Sprintf("INSERT INTO %s (id, ivl_y_m) VALUES (201, '0005-02')", tableName)
		if _, err := db.Exec(insertLocalSQL); err != nil {
			t.Fatalf("insert row 201 failed: %v", err)
		}

		updateSQL := fmt.Sprintf("UPDATE %s SET ivl_y_m = NULL WHERE id = 201", tableName)
		if _, err := db.Exec(updateSQL); err != nil {
			t.Fatalf("UPDATE INTERVAL to NULL failed: %v", err)
		}

		var nullVal sql.NullString
		checkSQL := fmt.Sprintf("SELECT ivl_y_m FROM %s WHERE id = 201", tableName)
		if err := db.QueryRow(checkSQL).Scan(&nullVal); err != nil {
			t.Fatalf("Scan NULL INTERVAL failed: %v", err)
		}
		if nullVal.Valid {
			t.Fatalf("expect NULL, got %q", nullVal.String)
		}
	})
}
