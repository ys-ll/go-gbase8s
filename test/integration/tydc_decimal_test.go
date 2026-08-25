//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"testing"
)

func TestDecimal(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_decimal`)
	_, err := db.Exec(`
        CREATE TABLE test_decimal
        (
            id INT PRIMARY KEY,
            value DECIMAL(10, 2)
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_decimal`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		cases := []struct {
			name  string
			id    int
			value string
		}{
			{name: "standard", id: 1, value: "12345.67"},
			{name: "negative", id: 2, value: "-89.10"},
			{name: "integer", id: 3, value: "1000"},
			{name: "zero", id: 4, value: "0.00"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, tc.id, tc.value); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		t.Run("scan_to_string", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 10, "12345.67"); err != nil {
				t.Fatal(err)
			}

			var v string
			if err := db.QueryRow(`SELECT value FROM test_decimal WHERE id=10`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "12345.67" {
				t.Fatalf("want \"12345.67\" got %q", v)
			}
		})

		t.Run("scan_to_float64", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 11, "12345.67"); err != nil {
				t.Fatal(err)
			}

			var v float64
			if err := db.QueryRow(`SELECT value FROM test_decimal WHERE id=11`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 12345.67 {
				t.Fatalf("want 12345.67 got %v", v)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. Where 条件筛选：独立准备数据
	t.Run("Where", func(t *testing.T) {
		// 插入 12345.67 (>100)、1000 (>100)、50.00 (<=100)
		records := []struct {
			id int
			v  string
		}{
			{20, "12345.67"},
			{21, "1000.00"},
			{22, "50.00"},
		}
		for _, r := range records {
			if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, r.id, r.v); err != nil {
				t.Fatal(err)
			}
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_decimal WHERE id IN (20, 21, 22) AND value > ?`, 100.0).Scan(&count); err != nil {
			t.Fatal(err)
		}
		// id=20, 21 满足条件
		if count != 2 {
			t.Fatalf("want 2 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 5. NULL 处理：独立主键隔离
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 100, nil); err != nil {
				t.Fatal(err)
			}
			var val sql.NullString
			if err := db.QueryRow(`SELECT value FROM test_decimal WHERE id=100`).Scan(&val); err != nil {
				t.Fatal(err)
			}
			if val.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}

			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_decimal WHERE id=101 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})
	})

	// ------------------------------------------------------------
	// 6. 更新操作：独立准备数据
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 301, "55.55"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE test_decimal SET value=? WHERE id=?`, "88.88", 301); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(`SELECT value FROM test_decimal WHERE id=301`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != "88.88" {
			t.Fatalf("want \"88.88\" got %q", got)
		}
	})

	// ------------------------------------------------------------
	// 7. 列元数据查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_decimal VALUES(?, ?)`, 400, "123.45"); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_decimal WHERE id=400`)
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
}
