//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_text`)
	_, err := db.Exec(`
        CREATE TABLE test_text
        (
            id INT PRIMARY KEY,
            value TEXT
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_text`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_text VALUES(?, ?)`,
				1, "hello, 世界!  🀄️",
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_text VALUES(?, ?)`,
				2, "",
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("large_200000", func(t *testing.T) {
			var sb strings.Builder
			sb.Grow(200000)
			for i := 0; i < 200000; i++ {
				sb.WriteByte(byte('a' + i%26))
			}
			if _, err := db.Exec(
				`INSERT INTO test_text VALUES(?, ?)`,
				3, sb.String(),
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		want := "hello, 世界!  🀄️"
		if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 10, want); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_text WHERE id=10`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != want {
			t.Fatalf("want %q got %q", want, value)
		}
	})

	t.Run("SelectEmpty", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 11, ""); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_text WHERE id=11`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != "" {
			t.Fatalf("want empty string got %q", value)
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：独立准备数据
	t.Run("ScanToBytes", func(t *testing.T) {
		want := "hello, 世界!  🀄️"
		if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 20, want); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		if err := db.QueryRow(
			`SELECT value FROM test_text WHERE id=20`,
		).Scan(&rawBytes); err != nil {
			t.Fatal(err)
		}
		if string(rawBytes) != want {
			t.Fatalf("want %q got %q", want, string(rawBytes))
		}
	})

	// ------------------------------------------------------------
	// 5. 大对象读回：独立准备 200,000 字符数据
	t.Run("LargeRead", func(t *testing.T) {
		var sb strings.Builder
		sb.Grow(200000)
		for i := 0; i < 200000; i++ {
			sb.WriteByte(byte('a' + i%26))
		}
		if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 30, sb.String()); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_text WHERE id=30`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 200000 {
			t.Fatalf("want len=200000 got %d", len(value))
		}
		for i := 0; i < len(value); i++ {
			want := byte('a' + i%26)
			if value[i] != want {
				t.Fatalf("char mismatch at offset %d: want %q got %q", i, want, value[i])
			}
		}
	})

	// ------------------------------------------------------------
	// 6. NULL 处理：独立主键隔离
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_text VALUES(?, ?)`,
				100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 101, nilStr); err != nil {
				t.Fatal(err)
			}

			var value sql.NullString
			err := db.QueryRow(
				`SELECT value FROM test_text WHERE id=101`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_text VALUES(?, ?)`, 102, "will be nulled",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_text SET value=? WHERE id=?`, nilStr, 102,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_text WHERE id=102`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 103, nilStr); err != nil {
				t.Fatal(err)
			}

			if _, err := db.Exec(
				`UPDATE test_text SET value=? WHERE id=?`, "no longer null", 103,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_text WHERE id=103`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != "no longer null" {
				t.Fatalf("want %q got %q", "no longer null", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新操作：独立准备数据
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(
			`INSERT INTO test_text VALUES(?, ?)`, 301, "before update",
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_text SET value=? WHERE id=?`, "after update", 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_text WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != "after update" {
			t.Fatalf("want %q got %q", "after update", got)
		}
	})

	// ------------------------------------------------------------
	// 8. 列元数据查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_text VALUES(?, ?)`, 400, "meta test"); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_text WHERE id=400`)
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
