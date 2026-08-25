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

// INT(INTEGER) 范围：[math.MinInt32 + 1, math.MaxInt32]
func TestInt(t *testing.T) {
	// 1. 顶层建表与清理
	db.Exec(`DROP TABLE IF EXISTS test_int`)
	_, err := db.Exec(`
		CREATE TABLE test_int
		(
			id INT PRIMARY KEY,
			value INT
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_int`)
	})

	// 2. 预播种全局只读基线数据
	seedData := []struct {
		id    int
		value int
	}{
		{id: 1, value: 0},
		{id: 2, value: 123},
		{id: 3, value: -123},
		{id: 4, value: math.MaxInt32},     // 2147483647
		{id: 5, value: math.MinInt32 + 1}, // -2147483647（Informix INTEGER 最小合法值）
	}
	for _, sd := range seedData {
		if _, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, sd.id, sd.value); err != nil {
			t.Fatalf("failed to seed baseline data: %v", err)
		}
	}

	// ------------------------------------------------------------
	// 1. 插入：基本值 + 边界值（独占 id = 10..14）
	t.Run("Insert", func(t *testing.T) {
		cases := []struct {
			name  string
			id    int
			value int
		}{
			{name: "zero", id: 10, value: 0},
			{name: "positive", id: 11, value: 1230},
			{name: "negative", id: 12, value: -123},
			{name: "max", id: 13, value: math.MaxInt32},
			{name: "min", id: 14, value: math.MinInt32 + 1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, tc.id, tc.value)
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 2. 查询：读取基线数据 id = 2
	t.Run("Select", func(t *testing.T) {
		var value int64
		err := db.QueryRow(`SELECT value FROM test_int WHERE id=2`).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != 123 {
			t.Fatalf("want 123 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		var count int
		err := db.QueryRow(`SELECT COUNT(*) FROM test_int WHERE value=?`, 123).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 3. 边界值读取验证：直接读取基线数据 id = 4, 5
	t.Run("BoundaryRead", func(t *testing.T) {
		t.Run("max", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=4`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MaxInt32 {
				t.Fatalf("want %d got %d", math.MaxInt32, v)
			}
		})
		t.Run("min", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=5`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MinInt32+1 {
				t.Fatalf("want %d got %d", math.MinInt32+1, v)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. 超出范围（独占 id = 200, 201）
	t.Run("OutOfRange", func(t *testing.T) {
		t.Run("above_max", func(t *testing.T) {
			_, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, 200, int64(math.MaxInt32)+1)
			if err == nil {
				t.Fatal("want error for value above INT max, got nil")
			}
		})
		t.Run("below_min", func(t *testing.T) {
			// math.MinInt32 (-2147483648) 为 Informix 保留的 NULL 标记值，插入应报错
			_, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, 201, int64(math.MinInt32))
			if err == nil {
				t.Fatal("want error for value below INT min, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 5. 错误输入（独占 id = 202）
	t.Run("InvalidInput", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, 202, "abc")
		if err == nil {
			t.Fatal("want error inserting non-numeric string into INT column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 6. NULL 相关操作（自包含）
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_int VALUES(100,NULL)`); err != nil {
				t.Fatal(err)
			}
			var value sql.NullInt64
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=100`).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_equals_null_never_matches", func(t *testing.T) {
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_int WHERE value = ?`, nil).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("want 0 (NULL should never equal NULL) got %d", count)
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_int VALUES(101, NULL)`); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_int WHERE id = 101 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, 300, 50); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE test_int SET value=NULL WHERE id=?`, 300); err != nil {
				t.Fatal(err)
			}
			var got sql.NullInt64
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=300`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`UPDATE test_int SET value=? WHERE id=?`, 999, 300); err != nil {
				t.Fatal(err)
			}
			var got int
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=300`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != 999 {
				t.Fatalf("want 999 got %d", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新操作（独占 id = 301）
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_int VALUES(?,?)`, 301, 50); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE test_int SET value=? WHERE id=?`, -50, 301); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := db.QueryRow(`SELECT value FROM test_int WHERE id=301`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != -50 {
			t.Fatalf("want -50 got %d", got)
		}
	})

	// ------------------------------------------------------------
	// 8. 元数据类型查询（读取基线数据 id = 2）
	t.Run("ColumnType", func(t *testing.T) {
		rows, err := db.Query(`SELECT id, value FROM test_int WHERE id=2`)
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
	// 9. Scan 转换能力验证（读取基线数据 id = 2 / 3）
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_int", func(t *testing.T) {
			var v int
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("to_int32", func(t *testing.T) {
			var v int32
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(`SELECT value FROM test_int WHERE id=2`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "123" {
				t.Fatalf("want \"123\" got %q", v)
			}
		})

		t.Run("negative_to_uint_should_error", func(t *testing.T) {
			var v uint
			err := db.QueryRow(`SELECT value FROM test_int WHERE id=3`).Scan(&v) // -123
			if err == nil {
				t.Fatalf("want error scanning negative value into uint, got value=%d", v)
			}
		})
	})
}
