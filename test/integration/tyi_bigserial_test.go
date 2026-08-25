//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import "testing"

// BIGSERIAL  [math.MinInt64, math.MaxInt64]
// BIGSERIAL 插入 0 自动生成 max+1，NULL 不允许，可以指定任意整数（包括负数），允许重复，但不能 UPDATE SERIAL 列。

func TestBigSerial(t *testing.T) {
	// 1. 顶层建表与清理（确保任何子测试单独运行时表结构都已就绪）
	db.Exec(`DROP TABLE IF EXISTS test_bigserial`)
	_, err := db.Exec(`
		CREATE TABLE test_bigserial
		(
			id INT PRIMARY KEY,
			value BIGSERIAL
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_bigserial`)
	})

	// 2. 预播种全局只读基线数据（供 Select / Where / BoundaryRead / ColumnType / ScanConversion 独立断言使用）
	seedData := []struct {
		id    int
		value int64
	}{
		{id: 3, value: 9000000000},
		{id: 4, value: 9223372036854775807}, // BIGSERIAL int64 最大值
	}
	for _, sd := range seedData {
		if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,?)`, sd.id, sd.value); err != nil {
			t.Fatalf("failed to seed baseline data: %v", err)
		}
	}

	// ------------------------------------------------------------
	// 1. 插入验证（独占 id = 10..12）
	t.Run("Insert", func(t *testing.T) {
		t.Run("auto_by_zero", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,0)`, 10); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("auto_by_zero_secondary", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,0)`, 11); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("explicit_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,?)`, 12, int64(8000000000)); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 2. 自增值递增验证（自包含：独立插入 id=20, 21 并验证递增关系）
	t.Run("AutoIncrementValue", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,0)`, 20); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,0)`, 21); err != nil {
			t.Fatal(err)
		}

		var v1, v2 int64
		if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=20`).Scan(&v1); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=21`).Scan(&v2); err != nil {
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
	// 3. 查询（读取基线数据 id=3）
	t.Run("Select", func(t *testing.T) {
		var value int64
		if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=3`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != 9000000000 {
			t.Fatalf("want 9000000000 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_bigserial WHERE value=?`, int64(9000000000)).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 4. 边界值读取（直接读取基线数据 id=4）
	t.Run("BoundaryRead", func(t *testing.T) {
		var v int64
		if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=4`).Scan(&v); err != nil {
			t.Fatal(err)
		}
		if v != 9223372036854775807 {
			t.Fatalf("want 9223372036854775807 got %d", v)
		}
	})

	// ------------------------------------------------------------
	// 5. 非法/边界输入验证
	t.Run("Invalid", func(t *testing.T) {
		t.Run("negative", func(t *testing.T) {
			// BIGSERIAL 允许显示指定负数，应无报错插入
			_, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,?)`, 200, -1)
			if err != nil {
				t.Fatalf("unexpected error inserting negative value into BIGSERIAL: %v", err)
			}
		})

		t.Run("non_numeric_string", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_bigserial VALUES(?,?)`, 201, "abc")
			if err == nil {
				t.Fatal("want error inserting non-numeric string into BIGSERIAL column, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 6. 类型查询（验证 DatabaseTypeName）
	t.Run("ColumnType", func(t *testing.T) {
		rows, err := db.Query(`SELECT id, value FROM test_bigserial WHERE id=3`)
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
	// 7. Scan 转换
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_int64", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=3`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 9000000000 {
				t.Fatalf("want 9000000000 got %d", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=3`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "9000000000" {
				t.Fatalf("want \"9000000000\" got %q", v)
			}
		})

		t.Run("overflow_to_int32_should_error", func(t *testing.T) {
			var v int32
			err := db.QueryRow(`SELECT value FROM test_bigserial WHERE id=3`).Scan(&v)
			if err == nil {
				t.Fatalf("want error scanning overflowing value into int32, got value=%d", v)
			}
		})
	})
}
