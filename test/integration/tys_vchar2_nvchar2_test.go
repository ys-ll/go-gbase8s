//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestVarchar2(t *testing.T) {
	const colLen = 120

	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_varchar2`)
		_, err := db.Exec(`
            CREATE TABLE test_varchar2
            (
                id INT PRIMARY KEY,
                value VARCHAR2(120)
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_varchar2`)
		})
	}

	t.Run("Insert", func(t *testing.T) {
		setupTable(t)
		t.Run("ascii", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 1, testASCII,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("chinese", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 2, testChinese,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("emoji", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 3, testEmoji,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("mixed", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 4, testMixed,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 5, "",
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		for _, tc := range []struct {
			id    int
			value string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{5, ""},
		} {
			if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, ?)`, tc.id, tc.value); err != nil {
				t.Fatal(err)
			}
		}

		t.Run("ascii", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=1`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testASCII {
				t.Fatalf("want %q got %q", testASCII, v)
			}
		})
		t.Run("chinese", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testChinese {
				t.Fatalf("want %q got %q", testChinese, v)
			}
		})
		t.Run("emoji", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=3`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testEmoji {
				t.Fatalf("want %q got %q", testEmoji, v)
			}
		})
		t.Run("empty", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=5`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "" {
				t.Fatalf("want empty got %q", v)
			}
		})
	})

	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, ?)`, 2, testChinese); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM test_varchar2 WHERE value=?`, testChinese,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("BoundaryExactLength", func(t *testing.T) {
		setupTable(t)
		exact := repeatASCII(colLen)
		if _, err := db.Exec(
			`INSERT INTO test_varchar2 VALUES(?, ?)`, 10, exact,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_varchar2 WHERE id=10`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != exact {
			t.Fatalf("want %d bytes of 'X' got len=%d", colLen, len(got))
		}
	})

	t.Run("BoundaryOverLength_Diagnostic", func(t *testing.T) {
		setupTable(t)
		over := repeatASCII(colLen + 10)
		_, err := db.Exec(
			`INSERT INTO test_varchar2 VALUES(?, ?)`, 11, over,
		)
		if err != nil {
			t.Logf("over-length insert returned error: %v", err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_varchar2 WHERE id=11`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("over-length insert succeeded, raw_len=%d (input was %d bytes)", len(got), len(over))
	})

	t.Run("BoundaryMultibyte_Diagnostic", func(t *testing.T) {
		setupTable(t)
		charCount := colLen/3 + 5
		manyChinese := strings.Repeat("汉", charCount)
		_, err := db.Exec(
			`INSERT INTO test_varchar2 VALUES(?, ?)`, 12, manyChinese,
		)
		if err != nil {
			t.Logf("%d-char Chinese string (byte_len=%d) insert error: %v",
				charCount, len(manyChinese), err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_varchar2 WHERE id=12`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("%d-char Chinese string insert succeeded, raw_byte_len=%d rune_count=%d",
			charCount, len(got), utf8.RuneCountInString(got))
	})

	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=101`,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})
		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, NULL)`, 102); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(
				`SELECT COUNT(*) FROM test_varchar2 WHERE id=102 AND value IS NULL`,
			).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count < 1 {
				t.Fatalf("want at least 1 got %d", count)
			}
		})
		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_varchar2 VALUES(?, ?)`, 300, "before null",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_varchar2 SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})
		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, NULL)`, 301); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_varchar2 SET value=? WHERE id=?`, testMixed, 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_varchar2 WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != testMixed {
				t.Fatalf("want %q got %q", testMixed, got)
			}
		})
	})

	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_varchar2 VALUES(?, ?)`, 301, testASCII,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_varchar2 SET value=? WHERE id=?`, testEmoji, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_varchar2 WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != testEmoji {
			t.Fatalf("want %q got %q", testEmoji, got)
		}
	})

	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_varchar2 VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_varchar2 WHERE id=1`)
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

func TestNVarchar2(t *testing.T) {
	const colLen = 120

	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_nvarchar2`)
		_, err := db.Exec(`
            CREATE TABLE test_nvarchar2
            (
                id INT PRIMARY KEY,
                value NVARCHAR2(120)
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_nvarchar2`)
		})
	}

	t.Run("Insert", func(t *testing.T) {
		setupTable(t)
		t.Run("ascii", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 1, testASCII,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("chinese", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 2, testChinese,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("emoji", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 3, testEmoji,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("mixed", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 4, testMixed,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 5, "",
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		for _, tc := range []struct {
			id    int
			value string
		}{
			{1, testASCII},
			{2, testChinese},
			{3, testEmoji},
			{5, ""},
		} {
			if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, ?)`, tc.id, tc.value); err != nil {
				t.Fatal(err)
			}
		}

		t.Run("ascii", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=1`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testASCII {
				t.Fatalf("want %q got %q", testASCII, v)
			}
		})
		t.Run("chinese", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testChinese {
				t.Fatalf("want %q got %q", testChinese, v)
			}
		})
		t.Run("emoji", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=3`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != testEmoji {
				t.Fatalf("want %q got %q", testEmoji, v)
			}
		})
		t.Run("empty", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=5`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "" {
				t.Fatalf("want empty got %q", v)
			}
		})
	})

	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 2, testChinese); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM test_nvarchar2 WHERE value=?`, testChinese,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("BoundaryExactLength", func(t *testing.T) {
		setupTable(t)
		exact := repeatASCII(colLen)
		if _, err := db.Exec(
			`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 10, exact,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nvarchar2 WHERE id=10`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != exact {
			t.Fatalf("want %d bytes of 'X' got len=%d", colLen, len(got))
		}
	})

	t.Run("BoundaryOverLength_Diagnostic", func(t *testing.T) {
		setupTable(t)
		over := repeatASCII(colLen + 10)
		_, err := db.Exec(
			`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 11, over,
		)
		if err != nil {
			t.Logf("over-length insert returned error: %v", err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nvarchar2 WHERE id=11`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("over-length insert succeeded, raw_len=%d (input was %d bytes)", len(got), len(over))
	})

	t.Run("BoundaryMultibyte_Diagnostic", func(t *testing.T) {
		setupTable(t)
		charCount := colLen/3 + 5
		manyChinese := strings.Repeat("汉", charCount)
		_, err := db.Exec(
			`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 12, manyChinese,
		)
		if err != nil {
			t.Logf("%d-char Chinese string (byte_len=%d) insert error: %v",
				charCount, len(manyChinese), err)
			return
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nvarchar2 WHERE id=12`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		t.Logf("%d-char Chinese string insert succeeded, raw_byte_len=%d rune_count=%d",
			charCount, len(got), utf8.RuneCountInString(got))
	})

	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=101`,
			).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})
		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, NULL)`, 102); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(
				`SELECT COUNT(*) FROM test_nvarchar2 WHERE id=102 AND value IS NULL`,
			).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count < 1 {
				t.Fatalf("want at least 1 got %d", count)
			}
		})
		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 300, "before null",
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_nvarchar2 SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})
		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, NULL)`, 301); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_nvarchar2 SET value=? WHERE id=?`, testMixed, 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_nvarchar2 WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != testMixed {
				t.Fatalf("want %q got %q", testMixed, got)
			}
		})
	})

	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 301, testASCII,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_nvarchar2 SET value=? WHERE id=?`, testEmoji, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_nvarchar2 WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != testEmoji {
			t.Fatalf("want %q got %q", testEmoji, got)
		}
	})

	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_nvarchar2 VALUES(?, ?)`, 1, testASCII); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_nvarchar2 WHERE id=1`)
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
