//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChar(t *testing.T) {
	const colLen = 40 // CHAR(40)，定长列

	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_char`)
		_, err := db.Exec(fmt.Sprintf(`
            CREATE TABLE test_char
            (
                id INT PRIMARY KEY,
                value CHAR(%d)
            )
        `, colLen))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_char`)
		})
	}

	// ------------------------------------------------------------
	// 2. 插入：ASCII / 中文 / emoji / 混合，均控制在列宽字节数以内
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)
		cases := []struct {
			name  string
			id    int
			value string
		}{
			{name: "ascii", id: 1, value: testASCII},
			{name: "chinese", id: 2, value: testChinese},
			{name: "emoji", id: 3, value: testEmoji},
			{name: "mixed", id: 4, value: testMixed},
			{name: "empty", id: 5, value: ""},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if utf8ByteLen(tc.value) > colLen {
					t.Fatalf("test data too long: %d bytes > col len %d", utf8ByteLen(tc.value), colLen)
				}
				if _, err := db.Exec(
					`INSERT INTO test_char VALUES(?, ?)`,
					tc.id, tc.value,
				); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：分别验证 ASCII / 中文 / emoji 原样读回
	// 说明：CHAR 是定长类型，短值在存储层通常会被空格右填充到声明宽度。
	// 这里通过 TrimRight 做右侧空格剪裁比较，同时保留 raw 长度日志输出方便排查驱动行为。
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		for _, tc := range []struct {
			id    int
			value string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{4, testMixed},
		} {
			if _, err := db.Exec(`INSERT INTO test_char VALUES(?, ?)`, tc.id, tc.value); err != nil {
				t.Fatal(err)
			}
		}

		for _, tc := range []struct {
			id   int
			want string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{4, testMixed},
		} {
			var value string
			if err := db.QueryRow(
				`SELECT value FROM test_char WHERE id=?`, tc.id,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			t.Logf("id=%d raw_len=%d raw=%q", tc.id, len(value), value)
			trimmed := strings.TrimRight(value, " ")
			if trimmed != tc.want {
				t.Fatalf("id=%d want %q got %q (raw=%q)", tc.id, tc.want, trimmed, value)
			}
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证定长 CHAR 可以绑定读取为 []byte
	t.Run("ScanToBytes", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_char VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		if err := db.QueryRow(
			`SELECT value FROM test_char WHERE id=1`,
		).Scan(&rawBytes); err != nil {
			t.Fatal(err)
		}
		trimmed := strings.TrimRight(string(rawBytes), " ")
		if trimmed != testASCII {
			t.Fatalf("want %q got %q", testASCII, trimmed)
		}
	})

	// ------------------------------------------------------------
	// 5. WHERE：定长比较校验
	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_char VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM test_char WHERE value=?`, testASCII,
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 6. 边界：恰好 colLen 字节（纯 ASCII，字节数无歧义）
	t.Run("BoundaryExactLength", func(t *testing.T) {
		setupTable(t)
		exact := repeatASCII(colLen)
		if _, err := db.Exec(
			`INSERT INTO test_char VALUES(?, ?)`, 10, exact,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_char WHERE id=10`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("exact-length raw_len=%d raw=%q", len(got), got)
		if strings.TrimRight(got, " ") != exact {
			t.Fatalf("want %d bytes of 'X' got %q", colLen, got)
		}
	})

	// ------------------------------------------------------------
	// 7. 边界诊断：超长输入行为观察（记录是自动截断还是返回异常）
	t.Run("BoundaryOverLength_Diagnostic", func(t *testing.T) {
		setupTable(t)
		over := repeatASCII(colLen + 10)
		_, err := db.Exec(
			`INSERT INTO test_char VALUES(?, ?)`, 11, over,
		)
		if err != nil {
			t.Logf("over-length insert returned error (possible expected behavior): %v", err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_char WHERE id=11`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("over-length insert succeeded, raw_len=%d (input was %d bytes)", len(got), len(over))
	})

	// ------------------------------------------------------------
	// 8. NULL 处理：绑定 nil 插入、获取、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_char VALUES(?, ?)`, 100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_char VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_char WHERE id=101`,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_char VALUES(?, NULL)`, 102); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(
				`SELECT COUNT(*) FROM test_char WHERE id=102 AND value IS NULL`,
			).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_char VALUES(?, ?)`, 300, "before null",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_char SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_char WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_char VALUES(?, NULL)`, 301); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_char SET value=? WHERE id=?`, "no longer null", 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_char WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if strings.TrimRight(got, " ") != "no longer null" {
				t.Fatalf("want %q got %q", "no longer null", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 9. 更新操作：ASCII -> 中文 -> emoji
	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_char VALUES(?, ?)`, 301, testASCII,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_char SET value=? WHERE id=?`, testChinese, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_char WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if strings.TrimRight(got, " ") != testChinese {
			t.Fatalf("want %q got %q", testChinese, got)
		}
	})

	// ------------------------------------------------------------
	// 10. 列元数据查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_char VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_char WHERE id=1`)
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
			length, ok := ct.Length()
			t.Logf("column %s: DatabaseTypeName=%s Length=%d(ok=%v)", ct.Name(), ct.DatabaseTypeName(), length, ok)
		}
	})
}

func TestNChar(t *testing.T) {
	const colLen = 40 // NCHAR(40)

	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_nchar`)
		_, err := db.Exec(fmt.Sprintf(`
            CREATE TABLE test_nchar
            (
                id INT PRIMARY KEY,
                value NCHAR(%d)
            )
        `, colLen))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_nchar`)
		})
	}

	// ------------------------------------------------------------
	// 2. 插入：验证多字节 Unicode 字符（中文/emoji）在国家字符集下的正确写入
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)
		cases := []struct {
			name  string
			id    int
			value string
		}{
			{name: "ascii", id: 1, value: testASCII},
			{name: "chinese", id: 2, value: testChinese},
			{name: "emoji", id: 3, value: testEmoji},
			{name: "mixed", id: 4, value: testMixed},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if utf8ByteLen(tc.value) > colLen {
					t.Fatalf("test data too long: %d bytes > col len %d", utf8ByteLen(tc.value), colLen)
				}
				if _, err := db.Exec(
					`INSERT INTO test_nchar VALUES(?, ?)`,
					tc.id, tc.value,
				); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：原样读回与剪裁比对
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		for _, tc := range []struct {
			id    int
			value string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{4, testMixed},
		} {
			if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, ?)`, tc.id, tc.value); err != nil {
				t.Fatal(err)
			}
		}

		for _, tc := range []struct {
			id   int
			want string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{4, testMixed},
		} {
			var value string
			if err := db.QueryRow(
				`SELECT value FROM test_nchar WHERE id=?`, tc.id,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			t.Logf("id=%d raw_len=%d raw=%q", tc.id, len(value), value)
			trimmed := strings.TrimRight(value, " ")
			if trimmed != tc.want {
				t.Fatalf("id=%d want %q got %q (raw=%q)", tc.id, tc.want, trimmed, value)
			}
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证 NCHAR 可以绑定读取为 []byte
	t.Run("ScanToBytes", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, ?)`, 2, testChinese); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		if err := db.QueryRow(
			`SELECT value FROM test_nchar WHERE id=2`,
		).Scan(&rawBytes); err != nil {
			t.Fatal(err)
		}
		trimmed := strings.TrimRight(string(rawBytes), " ")
		if trimmed != testChinese {
			t.Fatalf("want %q got %q", testChinese, trimmed)
		}
	})

	// ------------------------------------------------------------
	// 5. WHERE 条件匹配
	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, ?)`, 2, testChinese); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM test_nchar WHERE value=?`, testChinese,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 6. 边界诊断：试探 NCHAR 在中文字符数与字节数计算上的差异
	t.Run("BoundaryChineseLength_Diagnostic", func(t *testing.T) {
		setupTable(t)
		manyChinese := strings.Repeat("汉", 45) // 45 字符 * 3 字节 = 135 字节
		_, err := db.Exec(
			`INSERT INTO test_nchar VALUES(?, ?)`, 12, manyChinese,
		)
		if err != nil {
			t.Logf("45-char (135-byte) Chinese string insert error: %v", err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nchar WHERE id=12`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("45-char Chinese string insert succeeded, raw_len(bytes)=%d, rune_count=%d",
			len(got), utf8.RuneCountInString(got))
	})

	// ------------------------------------------------------------
	// 7. NULL 处理：绑定 nil 插入、获取、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_nchar VALUES(?, ?)`, 100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_nchar WHERE id=101`,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, NULL)`, 102); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(
				`SELECT COUNT(*) FROM test_nchar WHERE id=102 AND value IS NULL`,
			).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nchar VALUES(?, ?)`, 300, testASCII,
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_nchar SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_nchar WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, NULL)`, 301); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_nchar SET value=? WHERE id=?`, testEmoji, 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_nchar WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if strings.TrimRight(got, " ") != testEmoji {
				t.Fatalf("want %q got %q", testEmoji, got)
			}
		})
	})

	// ------------------------------------------------------------
	// 8. 更新操作
	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_nchar VALUES(?, ?)`, 301, testASCII,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_nchar SET value=? WHERE id=?`, testMixed, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nchar WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if strings.TrimRight(got, " ") != testMixed {
			t.Fatalf("want %q got %q", testMixed, got)
		}
	})

	// ------------------------------------------------------------
	// 9. 列元数据查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_nchar VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_nchar WHERE id=1`)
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
			length, ok := ct.Length()
			t.Logf("column %s: DatabaseTypeName=%s Length=%d(ok=%v)", ct.Name(), ct.DatabaseTypeName(), length, ok)
		}
	})
}
