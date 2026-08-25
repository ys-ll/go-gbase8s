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

func TestClob2(t *testing.T) {
	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_clob2`)
		_, err := db.Exec(`
            CREATE TABLE test_clob2
            (
                id INT PRIMARY KEY,
                value CLOB2
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_clob2`)
		})
	}

	// ------------------------------------------------------------
	// 2. 插入：普通值（含 UTF-8 多字节字符） + 空字符串 + 大文本（>200,000 字符）
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)

		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob2 VALUES(?, ?)`,
				1, "hello, 世界! 妙公子",
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob2 VALUES(?, ?)`,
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
			payload := sb.String()
			if _, err := db.Exec(
				`INSERT INTO test_clob2 VALUES(?, ?)`,
				3, payload,
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：普通值原样读回为 string
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`,
			1, "hello, 世界! 妙公子",
		); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_clob2 WHERE id=1`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != "hello, 世界! 妙公子" {
			t.Fatalf("want %q got %q", "hello, 世界! 妙公子", value)
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证支持绑定到 []byte
	t.Run("ScanToBytes", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`,
			1, "hello, 世界! 妙公子",
		); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		err := db.QueryRow(
			`SELECT value FROM test_clob2 WHERE id=1`,
		).Scan(&rawBytes)
		if err != nil {
			t.Fatal(err)
		}
		if string(rawBytes) != "hello, 世界! 妙公子" {
			t.Fatalf("want %q got %q", "hello, 世界! 妙公子", string(rawBytes))
		}
	})

	// ------------------------------------------------------------
	// 5. WHERE：CLOB2 列参与精确匹配与 LIKE 模糊检索
	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`,
			1, "hello, 世界! 妙公子",
		); err != nil {
			t.Fatal(err)
		}

		t.Run("exact_match", func(t *testing.T) {
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_clob2 WHERE value=?`, "hello, 世界! 妙公子",
			).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("like_search", func(t *testing.T) {
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_clob2 WHERE value LIKE ?`, "%世界%",
			).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})
	})

	// ------------------------------------------------------------
	// 6. 大对象读回：>200,000 字符完整性校验
	t.Run("LargeRead", func(t *testing.T) {
		setupTable(t)
		var sb strings.Builder
		sb.Grow(200001)
		for i := 0; i < 200001; i++ {
			sb.WriteByte(byte('a' + i%26))
		}
		payload := sb.String()
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`,
			3, payload,
		); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_clob2 WHERE id=3`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 200001 {
			t.Fatalf("want len=200001 got %d", len(value))
		}
		for i := 0; i < len(value); i++ {
			want := byte('a' + i%26)
			if value[i] != want {
				t.Fatalf("char mismatch at offset %d: want %q got %q", i, want, value[i])
			}
		}
	})

	// ------------------------------------------------------------
	// 7. NULL 处理：通过参数绑定 nil 插入、获取、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_clob2 VALUES(?, ?)`,
				100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_clob2 VALUES(?, NULL)`, 102); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			err := db.QueryRow(
				`SELECT value FROM test_clob2 WHERE id=100`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_clob2 VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_clob2 WHERE id=101 AND value IS NULL`,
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
				`INSERT INTO test_clob2 VALUES(?, ?)`, 300, "will be nulled",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_clob2 SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_clob2 WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_clob2 VALUES(?, NULL)`, 301,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_clob2 SET value=? WHERE id=?`, "no longer null", 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_clob2 WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != "no longer null" {
				t.Fatalf("want %q got %q", "no longer null", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 8. 更新操作：普通字符串变更
	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`, 301, "before update",
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_clob2 SET value=? WHERE id=?`, "after update", 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_clob2 WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != "after update" {
			t.Fatalf("want %q got %q", "after update", got)
		}
	})

	// ------------------------------------------------------------
	// 9. 列元数据查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_clob2 VALUES(?, ?)`,
			1, "hello, 世界! 妙公子",
		); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_clob2 WHERE id=1`)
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
