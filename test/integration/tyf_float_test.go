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

func TestFloat(t *testing.T) {
	// 1. 顶层建表与清理（移除 DDL 子测试，确保任何子测试单独运行时表结构都已就绪）
	db.Exec(`DROP TABLE IF EXISTS test_float`)
	_, err := db.Exec(`
		CREATE TABLE test_float
		(
			id INT PRIMARY KEY,
			value FLOAT
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_float`)
	})

	// 2. 写入全局只读基线数据（专门供 Select / BoundaryRead / ScanConversion 等读取断言使用）
	seedData := []struct {
		id    int
		value float64
	}{
		{id: 1, value: 0},
		{id: 2, value: 123.456789012345},
		{id: 3, value: -123.456789012345},
		{id: 4, value: 0.000001234567},
		{id: 5, value: 1.0e300},  // 极大大值（IEEE 754 双精度）
		{id: 6, value: 1.0e-300}, // 极小小值
	}
	for _, sd := range seedData {
		if _, err := db.Exec(`INSERT INTO test_float VALUES(?,?)`, sd.id, sd.value); err != nil {
			t.Fatalf("failed to seed baseline data: %v", err)
		}
	}

	// ------------------------------------------------------------
	// 1. 独立验证 Insert（使用基线以外的 ID 10+）
	t.Run("Insert", func(t *testing.T) {
		cases := []struct {
			name  string
			id    int
			value float64
		}{
			{name: "zero", id: 10, value: 0},
			{name: "positive", id: 11, value: 987.654321098765},
			{name: "negative", id: 12, value: -987.654321098765},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := db.Exec(`INSERT INTO test_float VALUES(?,?)`, tc.id, tc.value); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 2. 高精度 Select 验证（读取基线数据 id=2）
	t.Run("Select", func(t *testing.T) {
		var value float64
		if err := db.QueryRow(`SELECT value FROM test_float WHERE id=2`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if math.Abs(value-123.456789012345) > 1e-9 {
			t.Fatalf("want ~123.456789012345 got %v", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_float WHERE value=?`, 123.456789012345).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 3. 边界与高精度读取验证（读取基线数据）
	t.Run("BoundaryRead", func(t *testing.T) {
		t.Run("large", func(t *testing.T) {
			var v float64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=5`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if math.IsInf(v, 0) || v <= 0 {
				t.Fatalf("want large positive finite value got %v", v)
			}
			relErr := math.Abs(v-1.0e300) / 1.0e300
			if relErr > 1e-9 {
				t.Fatalf("want ~1e300 got %v (relErr=%v)", v, relErr)
			}
		})

		t.Run("tiny", func(t *testing.T) {
			var v float64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=6`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v <= 0 {
				t.Fatalf("want small positive value got %v", v)
			}
		})

		t.Run("small_decimal_precision", func(t *testing.T) {
			var v float64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=4`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			relErr := math.Abs(v-0.000001234567) / 0.000001234567
			if relErr > 1e-9 {
				t.Fatalf("want ~0.000001234567 got %v (relErr=%v)", v, relErr)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. 非法输入验证
	t.Run("InvalidInput", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO test_float VALUES(?,?)`, 202, "abc")
		if err == nil {
			t.Fatal("want error inserting non-numeric string into FLOAT column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 5. NULL 操作（完全自包含）
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_float VALUES(100, ?)`, nil); err != nil {
				t.Fatal(err)
			}
			var value sql.NullFloat64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=100`).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			// 独立插入 NULL 记录，并精准断言 id=101
			if _, err := db.Exec(`INSERT INTO test_float VALUES(101, ?)`, nil); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_float WHERE id=101 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_float VALUES(300, 50.123456789)`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE test_float SET value=NULL WHERE id=300`); err != nil {
				t.Fatal(err)
			}
			var got sql.NullFloat64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=300`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			// 独占 id=301，独立初始化后更新验证
			if _, err := db.Exec(`INSERT INTO test_float VALUES(301, NULL)`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE test_float SET value=? WHERE id=301`, 99.987654321); err != nil {
				t.Fatal(err)
			}
			var got float64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=301`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-99.987654321) > 1e-9 {
				t.Fatalf("want ~99.987654321 got %v", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 6. 更新操作（自包含 id=400）
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_float VALUES(400, 50.5)`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE test_float SET value=? WHERE id=400`, -50.5); err != nil {
			t.Fatal(err)
		}
		var got float64
		if err := db.QueryRow(`SELECT value FROM test_float WHERE id=400`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if math.Abs(got-(-50.5)) > 1e-9 {
			t.Fatalf("want ~-50.5 got %v", got)
		}
	})

	// ------------------------------------------------------------
	// 7. 列类型查询（读取基线数据 id=2）
	t.Run("ColumnType", func(t *testing.T) {
		rows, err := db.Query(`SELECT id, value FROM test_float WHERE id=2`)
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
	// 8. Scan 转换（读取基线数据 id=2）
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_float64", func(t *testing.T) {
			var v float64
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if math.Abs(v-123.456789012345) > 1e-9 {
				t.Fatalf("want ~123.456789012345 got %v", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(`SELECT value FROM test_float WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v == "" {
				t.Fatal("want non-empty string representation")
			}
		})
	})
}
