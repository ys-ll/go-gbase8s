//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"testing"
)

func TestBool(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_bool`)
	_, err := db.Exec(`
        CREATE TABLE test_bool
        (
            id INT PRIMARY KEY,
            value BOOLEAN
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_bool`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		t.Run("true_literal", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 1, true); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("false_literal", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 2, false); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("int_conversion_one", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 3, 1); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("int_conversion_zero", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 4, 0); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("string_conversion_true", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 5, "true"); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("string_conversion_false", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 6, "false"); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		t.Run("scan_to_bool", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 10, true); err != nil {
				t.Fatal(err)
			}

			var v bool
			if err := db.QueryRow(`SELECT value FROM test_bool WHERE id=10`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if !v {
				t.Fatalf("want true got %v", v)
			}
		})

		t.Run("scan_to_string", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 11, true); err != nil {
				t.Fatal(err)
			}

			var v string
			if err := db.QueryRow(`SELECT value FROM test_bool WHERE id=11`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "true" && v != "1" && v != "t" && v != "T" {
				t.Fatalf("unexpected string representation for true: %q", v)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. Where 条件筛选：独立准备数据并精确校验
	t.Run("Where", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 20, true); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_bool WHERE id = ? AND value = ?`, 20, true).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 5. NULL 处理：独立主键隔离
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			var nilBool *bool
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 100, nilBool); err != nil {
				t.Fatal(err)
			}
			var val sql.NullBool
			if err := db.QueryRow(`SELECT value FROM test_bool WHERE id=100`).Scan(&val); err != nil {
				t.Fatal(err)
			}
			if val.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			var nilBool *bool
			if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 101, nilBool); err != nil {
				t.Fatal(err)
			}

			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM test_bool WHERE id = ? AND value IS NULL`, 101).Scan(&count); err != nil {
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
		if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 301, false); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE test_bool SET value=? WHERE id=?`, true, 301); err != nil {
			t.Fatal(err)
		}
		var got bool
		if err := db.QueryRow(`SELECT value FROM test_bool WHERE id=301`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !got {
			t.Fatalf("want true after update got %v", got)
		}
	})

	// ------------------------------------------------------------
	// 7. 列元数据查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_bool VALUES(?, ?)`, 400, true); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_bool WHERE id=400`)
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
