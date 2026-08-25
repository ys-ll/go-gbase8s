//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"math"
	"testing"
)

// BIGINT 范围：[math.MinInt64 + 1, math.MaxInt64]

func TestBigInt(t *testing.T) {
	// 1. 顶层统一建表与清理（不要放在 t.Run("DDL") 里）
	db.Exec(`DROP TABLE IF EXISTS test_bigint`)
	_, err := db.Exec(`
		CREATE TABLE test_bigint
		(
			id INT PRIMARY KEY,
			value BIGINT
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_bigint`)
	})

	// 2. 插入全局只读基线数据（只供 Read/Scan 类测试共享读取）
	seedData := []struct {
		id    int
		value int64
	}{
		{id: 1, value: 0},
		{id: 2, value: 123},
		{id: 3, value: -123},
		{id: 4, value: math.MaxInt64},     //  9223372036854775807
		{id: 5, value: math.MinInt64 + 1}, // -9223372036854775808 (注意：标准二进制最小值末尾是8)
	}
	for _, sd := range seedData {
		if _, err := db.Exec(`INSERT INTO test_bigint VALUES(?,?)`, sd.id, sd.value); err != nil {
			t.Fatalf("failed to seed baseline data: %v", err)
		}
	}

	// ------------------------------------------------------------
	// 独立子测试 1：独立验证自定义数据的插入
	t.Run("Insert", func(t *testing.T) {
		// 使用基线数据以外的 ID (比如 10+)
		if _, err := db.Exec(`INSERT INTO test_bigint VALUES(?,?)`, 10, int64(9999)); err != nil {
			t.Fatal(err)
		}
	})

	// ------------------------------------------------------------
	// 独立子测试 2：读取基线数据（可独立运行！）
	t.Run("Select", func(t *testing.T) {
		var value int64
		if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=2`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != 123 {
			t.Fatalf("want 123 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_bigint WHERE value=?`, 123).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 独立子测试 3：边界值读取验证
	t.Run("BoundaryRead", func(t *testing.T) {
		t.Run("max", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=4`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MaxInt64 {
				t.Fatalf("want %d got %d", int64(math.MaxInt64), v)
			}
		})
		t.Run("min", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=5`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MinInt64+1 {
				t.Fatalf("want %d got %d", int64(math.MinInt64), v)
			}
		})
	})

	// ------------------------------------------------------------
	// 独立子测试 4：溢出测试
	t.Run("OutOfRange", func(t *testing.T) {
		t.Run("above_max", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_bigint VALUES(200, 9223372036854775808)`)
			if err == nil {
				t.Fatal("want error for value above BIGINT max, got nil")
			}
		})
		t.Run("below_min", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_bigint VALUES(201, -9223372036854775809)`)
			if err == nil {
				t.Fatal("want error for value below BIGINT min, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 独立子测试 5：非法输入
	t.Run("InvalidInput", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO test_bigint VALUES(?,?)`, 202, "abc")
		if err == nil {
			t.Fatal("want error inserting non-numeric string into BIGINT column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 独立子测试 6：NULL 操作（自包含环境，不污染基线）
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bigint VALUES(300, NULL)`); err != nil {
				t.Fatal(err)
			}
			var value sql.NullInt64
			if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=300`).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_equals_null_never_matches", func(t *testing.T) {
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_bigint WHERE value = ?`, nil).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("want 0 got %d", count)
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			// 先插入一条 NULL 记录（隔离环境）
			if _, err := db.Exec(`INSERT INTO test_bigint VALUES(301, NULL)`); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_bigint WHERE id=301 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bigint VALUES(302, 50)`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE test_bigint SET value=NULL WHERE id=302`); err != nil {
				t.Fatal(err)
			}
			var got sql.NullInt64
			if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=302`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})
	})

	// ------------------------------------------------------------
	// 独立子测试 7：更新数据（自包含环境）
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_bigint VALUES(400, 50)`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE test_bigint SET value=? WHERE id=?`, -50, 400); err != nil {
			t.Fatal(err)
		}
		var got int64
		if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=400`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != -50 {
			t.Fatalf("want -50 got %d", got)
		}
	})

	// ------------------------------------------------------------
	// 独立子测试 8：Scan 类型转换测试（直接读取基线数据）
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_int64", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("negative_to_uint_should_error", func(t *testing.T) {
			var v uint
			// id=3 是 -123
			err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=3`).Scan(&v)
			if err == nil {
				t.Fatalf("want error scanning negative value into uint, got value=%d", v)
			}
		})

		t.Run("max_to_int32_should_error", func(t *testing.T) {
			var v int32
			// id=4 是 math.MaxInt64
			err := db.QueryRow(`SELECT value FROM test_bigint WHERE id=4`).Scan(&v)
			if err == nil {
				t.Fatalf("want error scanning BIGINT max into int32, got value=%d", v)
			}
		})
	})
}
