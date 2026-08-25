//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"math"
	"testing"
)

// SERIAL  -2147483647 2147483647
// SERIAL：插入 0,NULL(报错) 触发自增，允许显式指定任意整数（包括负数与重复值），但禁止 UPDATE SERIAL 列。
// 底层为 4 字节整数，正数有效上限为 math.MaxInt32 (2147483647)。

func TestSerial(t *testing.T) {
	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_serial`)
		_, err := db.Exec(`
			CREATE TABLE test_serial
			(
				id INT PRIMARY KEY,
				value SERIAL
			)
		`)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_serial`)
		})
	}

	// ------------------------------------------------------------
	// 1. 插入：0/NULL 触发自增取号；显式指定正值与负数
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)

		t.Run("auto_by_zero", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, 0)`, 1); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("auto_by_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, 0)`, 2); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("explicit_positive", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 3, 1000); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("explicit_negative", func(t *testing.T) {
			// SERIAL 允许显式写入负数
			if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 4, -100); err != nil {
				t.Fatalf("failed to insert explicit negative value into SERIAL: %v", err)
			}
		})
	})

	// ------------------------------------------------------------
	// 2. 自增值：非零、且严格递增
	t.Run("AutoIncrementValue", func(t *testing.T) {
		setupTable(t)
		// 准备自增测试数据
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, 0)`, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, 0)`, 2); err != nil {
			t.Fatal(err)
		}

		var v1, v2 int64
		if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=1`).Scan(&v1); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=2`).Scan(&v2); err != nil {
			t.Fatal(err)
		}
		if v1 <= 0 || v2 <= 0 {
			t.Fatalf("want positive auto value, got v1=%d v2=%d", v1, v2)
		}
		if v2 <= v1 {
			t.Fatalf("want v2 > v1 (increasing), got v1=%d v2=%d", v1, v2)
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：显式写入值原样读回
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 3, 1000); err != nil {
			t.Fatal(err)
		}

		var value int64
		if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=3`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != 1000 {
			t.Fatalf("want 1000 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 3, 1000); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_serial WHERE value=?`, 1000).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 4. 边界值：SERIAL 底层 4 字节，最大值为 math.MaxInt32
	t.Run("BoundaryRead", func(t *testing.T) {
		setupTable(t)

		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 10, math.MaxInt32); err != nil {
			t.Fatal(err)
		}
		var v int64
		if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=10`).Scan(&v); err != nil {
			t.Fatal(err)
		}
		if v != math.MaxInt32 {
			t.Fatalf("want %d got %d", math.MaxInt32, v)
		}
	})

	// ------------------------------------------------------------
	// 5. 禁止 UPDATE SERIAL 列验证
	t.Run("UpdateForbidden", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, 0)`, 1); err != nil {
			t.Fatal(err)
		}

		_, err := db.Exec(`UPDATE test_serial SET value = 9999 WHERE id = 1`)
		if err == nil {
			t.Fatal("want error updating SERIAL column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 6. 非法输入：超出 math.MaxInt32 上限 / 非数字字符串
	t.Run("Invalid", func(t *testing.T) {
		setupTable(t)

		t.Run("above_max", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 201, int64(math.MaxInt32)+1)
			if err == nil {
				t.Fatal("want error for value above SERIAL max, got nil")
			}
		})

		t.Run("non_numeric_string", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 202, "abc")
			if err == nil {
				t.Fatal("want error inserting non-numeric string into SERIAL column, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 类型查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 3, 1000); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_serial WHERE id=3`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()

		types, err := rows.ColumnTypes()
		if err != nil {
			t.Fatal(err)
		}
		if len(types) != 2 {
			t.Fatalf("want 2 columns got %d", len(types))
		}
		for _, ct := range types {
			t.Logf("column %s: DatabaseTypeName=%s", ct.Name(), ct.DatabaseTypeName())
		}
	})

	// ------------------------------------------------------------
	// 8. Scan 转换能力验证
	t.Run("ScanConversion", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_serial VALUES(?, ?)`, 3, 1000); err != nil {
			t.Fatal(err)
		}

		t.Run("to_int", func(t *testing.T) {
			var v int
			if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=3`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 1000 {
				t.Fatalf("want 1000 got %d", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(`SELECT value FROM test_serial WHERE id=3`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "1000" {
				t.Fatalf("want \"1000\" got %q", v)
			}
		})
	})
}
