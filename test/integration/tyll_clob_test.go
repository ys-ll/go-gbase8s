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

func TestClob(t *testing.T) {
	// 1. 顶层建表与清理
	db.Exec(`DROP TABLE IF EXISTS test_clob`)
	_, err := db.Exec(`
        CREATE TABLE test_clob
        (
            id INT PRIMARY KEY,
            value CLOB
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_clob`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试：普通值（含多字节字符） + 空字符串 + 大文本（>200,000 字符）
	t.Run("Insert", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`,
				1, "hello, 世界! 妙公子",
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`,
				2, "",
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("large_over_200000", func(t *testing.T) {
			var sb strings.Builder
			sb.Grow(200001)
			for i := 0; i < 200001; i++ {
				sb.WriteByte(byte('a' + i%26))
			}
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`,
				3, sb.String(),
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：普通值原样读回为 string
	t.Run("Select", func(t *testing.T) {
		want := "hello, 世界! 妙公子"
		if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 10, want); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_clob WHERE id=10`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != want {
			t.Fatalf("want %q got %q", want, value)
		}
	})

	t.Run("SelectEmpty", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 11, ""); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_clob WHERE id=11`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != "" {
			t.Fatalf("want empty string got %q", value)
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证 CLOB 可以绑定读取为 []byte
	t.Run("ScanToBytes", func(t *testing.T) {
		want := "hello, 世界! 妙公子"
		if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 20, want); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		err := db.QueryRow(
			`SELECT value FROM test_clob WHERE id=20`,
		).Scan(&rawBytes)
		if err != nil {
			t.Fatal(err)
		}
		if string(rawBytes) != want {
			t.Fatalf("want %q got %q", want, string(rawBytes))
		}
	})

	// ------------------------------------------------------------
	// 5. 大对象读回：>200,000 字符完整性校验
	t.Run("LargeRead", func(t *testing.T) {
		var sb strings.Builder
		sb.Grow(200001)
		for i := 0; i < 200001; i++ {
			sb.WriteByte(byte('a' + i%26))
		}
		bigText := sb.String()

		if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 30, bigText); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_clob WHERE id=30`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 200001 {
			t.Fatalf("want len=200001 got %d", len(value))
		}
		for i := 0; i < len(value); i++ {
			wantChar := byte('a' + i%26)
			if value[i] != wantChar {
				t.Fatalf("char mismatch at offset %d: want %q got %q", i, wantChar, value[i])
			}
		}
	})

	// ------------------------------------------------------------
	// 6. NULL 处理：通过参数绑定 nil 插入、获取、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`,
				100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}

			var value sql.NullString
			err := db.QueryRow(
				`SELECT value FROM test_clob WHERE id=101`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 102, nil); err != nil {
				t.Fatal(err)
			}

			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_clob WHERE id=102 AND value IS NULL`,
			).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`, 200, "will be nulled",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_clob SET value=? WHERE id=?`, nilStr, 200,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_clob WHERE id=200`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob VALUES(?, ?)`, 201, nil,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_clob SET value=? WHERE id=?`, "no longer null", 201,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_clob WHERE id=201`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != "no longer null" {
				t.Fatalf("want %q got %q", "no longer null", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新操作：普通字符串变更
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(
			`INSERT INTO test_clob VALUES(?, ?)`, 301, "before update",
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_clob SET value=? WHERE id=?`, "after update", 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_clob WHERE id=301`,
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
		if _, err := db.Exec(`INSERT INTO test_clob VALUES(?, ?)`, 400, "metadata test"); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_clob WHERE id=400`)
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
