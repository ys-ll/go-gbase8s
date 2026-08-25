//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"math"
	"testing"
)

// SERIAL8   -9223372036854775808 (绑定可以-9223372036854775808， 直接sql只能-9223372036854775807)   9223372036854775807 支持 where 查询
// SERIAL8 插入 0 自动生成 max+1，NULL 不允许，可以指定任意整数（包括负数），允许重复，但不能 UPDATE SERIAL 列。

func TestSerial8(t *testing.T) {
	// 1. 顶层建表与清理
	db.Exec(`DROP TABLE IF EXISTS test_serial8`)
	_, err := db.Exec(`
        CREATE TABLE test_serial8
        (
            id INT PRIMARY KEY,
            value SERIAL8
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_serial8`)
	})

	// 2. 预播种全局只读基线数据
	// id=1: 0 触发自增 (获取自增值 v1)
	// id=2: 0 触发自增 (获取自增值 v2)
	// id=3: 显式写入大整数 9000000000
	// id=4: 显式写入负数 -100
	// id=5: 显式写入边界值 math.MaxInt64
	if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, 0)`, 1); err != nil {
		t.Fatalf("failed to seed baseline data id=1: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, 0)`, 2); err != nil {
		t.Fatalf("failed to seed baseline data id=2: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 3, int64(9000000000)); err != nil {
		t.Fatalf("failed to seed baseline data id=3: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 4, -100); err != nil {
		t.Fatalf("failed to seed baseline data id=4: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 5, math.MaxInt64); err != nil {
		t.Fatalf("failed to seed baseline data id=5: %v", err)
	}

	// ------------------------------------------------------------
	// 1. 插入：验证 NULL 被拒绝、显式指定正值与负数（使用独立 id 避免污染基线）
	t.Run("Insert", func(t *testing.T) {
		t.Run("null_forbidden", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, NULL)`, 99); err == nil {
				t.Fatal("want error inserting NULL into SERIAL8, got nil")
			}
		})

		t.Run("explicit_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 103, int64(9000000001)); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("explicit_negative", func(t *testing.T) {
			// SERIAL8 允许显式写入负数
			if _, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 104, -100); err != nil {
				t.Fatalf("failed to insert explicit negative value into SERIAL8: %v", err)
			}
		})
	})

	// ------------------------------------------------------------
	// 2. 自增值：非零、且严格递增
	t.Run("AutoIncrementValue", func(t *testing.T) {
		var v1, v2 int64
		if err := db.QueryRow(`SELECT value FROM test_serial8 WHERE id=1`).Scan(&v1); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT value FROM test_serial8 WHERE id=2`).Scan(&v2); err != nil {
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
	// 3. 查询：显式写入的超 int32 大值原样读回
	t.Run("Select", func(t *testing.T) {
		var value int64
		if err := db.QueryRow(
			`SELECT value FROM test_serial8 WHERE id=3`,
		).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != 9000000000 {
			t.Fatalf("want 9000000000 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		var count int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM test_serial8 WHERE value=?`, int64(9000000000),
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 4. 边界值：SERIAL8 底层 8 字节，最大值应为 math.MaxInt64
	t.Run("BoundaryRead", func(t *testing.T) {
		var v int64
		if err := db.QueryRow(
			`SELECT value FROM test_serial8 WHERE id=5`,
		).Scan(&v); err != nil {
			t.Fatal(err)
		}
		if v != math.MaxInt64 {
			t.Fatalf("want %d got %d", math.MaxInt64, v)
		}
	})

	// ------------------------------------------------------------
	// 5. 禁止 UPDATE SERIAL 列验证
	t.Run("UpdateForbidden", func(t *testing.T) {
		_, err := db.Exec(`UPDATE test_serial8 SET value = ? WHERE id = 1`, int64(123456789012))
		if err == nil {
			t.Fatal("want error updating SERIAL8 column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 6. 非法输入：非数字字符串
	// 说明：上限已是 int64 最大值，驱动层用 Go int64 表示时无法再构造"超出上限"的正数值。
	t.Run("Invalid", func(t *testing.T) {
		t.Run("non_numeric_string", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_serial8 VALUES(?, ?)`, 201, "abc")
			if err == nil {
				t.Fatal("want error inserting non-numeric string into SERIAL8 column, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 类型查询
	t.Run("ColumnType", func(t *testing.T) {
		rows, err := db.Query(`SELECT id, value FROM test_serial8 WHERE id=3`)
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
	// 8. Scan 转换：int64 超出 int32 范围时 Scan 到 int32 应该报错
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_int64", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(
				`SELECT value FROM test_serial8 WHERE id=3`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 9000000000 {
				t.Fatalf("want 9000000000 got %d", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_serial8 WHERE id=3`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "9000000000" {
				t.Fatalf("want \"9000000000\" got %q", v)
			}
		})

		t.Run("overflow_to_int32_should_error", func(t *testing.T) {
			var v int32
			err := db.QueryRow(
				`SELECT value FROM test_serial8 WHERE id=3`, // 9000000000 超出 int32
			).Scan(&v)
			if err == nil {
				t.Fatalf("want error scanning overflowing value into int32, got value=%d", v)
			}
		})
	})
}
