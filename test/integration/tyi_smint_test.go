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

// SMALLINT：2 字节有符号整数，有效范围为 -32767 ~ 32767 (-math.MaxInt16 ~ math.MaxInt16)
func TestSmallInt(t *testing.T) {
	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_smallint`)
		_, err := db.Exec(`
            CREATE TABLE test_smallint
            (
                id INT PRIMARY KEY,
                value SMALLINT
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_smallint`)
		})
	}

	// ------------------------------------------------------------
	// 1. 插入：基本值 + 边界值
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)
		cases := []struct {
			name  string
			id    int
			value int16
		}{
			{name: "zero", id: 1, value: 0},
			{name: "positive", id: 2, value: 123},
			{name: "negative", id: 3, value: -123},
			{name: "max", id: 4, value: math.MaxInt16},
			{name: "min", id: 5, value: -math.MaxInt16},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := db.Exec(
					`INSERT INTO test_smallint VALUES(?, ?)`,
					tc.id, tc.value,
				)
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 2. 查询：基本 Select + WHERE
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 2, 123); err != nil {
			t.Fatal(err)
		}

		var value int64
		err := db.QueryRow(
			`SELECT value FROM test_smallint WHERE id=2`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value != 123 {
			t.Fatalf("want 123 got %d", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 2, 123); err != nil {
			t.Fatal(err)
		}

		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM test_smallint WHERE value=?`, 123,
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 3. 边界值获取验证
	t.Run("BoundaryRead", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 4, math.MaxInt16); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 5, -math.MaxInt16); err != nil {
			t.Fatal(err)
		}

		t.Run("max", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=4`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MaxInt16 {
				t.Fatalf("want %d got %d", math.MaxInt16, v)
			}
		})
		t.Run("min", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=5`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != -math.MaxInt16 {
				t.Fatalf("want %d got %d", -math.MaxInt16, v)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. 超出范围：SMALLINT 边界是 -32767 ~ 32767 (-math.MaxInt16 ~ math.MaxInt16)
	t.Run("OutOfRange", func(t *testing.T) {
		setupTable(t)

		t.Run("above_max", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_smallint VALUES(?, ?)`,
				200, int(math.MaxInt16)+1,
			)
			if err == nil {
				t.Fatal("want error for value above SMALLINT max, got nil")
			}
		})
		t.Run("below_min", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_smallint VALUES(?, ?)`,
				201, -int(math.MaxInt16)-1,
			)
			if err == nil {
				t.Fatal("want error for value below SMALLINT min, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 5. 错误输入：非数字字符串
	t.Run("InvalidInput", func(t *testing.T) {
		setupTable(t)
		_, err := db.Exec(
			`INSERT INTO test_smallint VALUES(?, ?)`,
			202, "abc",
		)
		if err == nil {
			t.Fatal("want error inserting non-numeric string into SMALLINT column, got nil")
		}
	})

	// ------------------------------------------------------------
	// 6. NULL：插入、获取、WHERE、更新
	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_and_get", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_smallint VALUES(100, NULL)`,
			)
			if err != nil {
				t.Fatal(err)
			}
			var value sql.NullInt64
			err = db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=100`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_equals_null_never_matches", func(t *testing.T) {
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_smallint WHERE value = ?`, nil,
			).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("want 0 (NULL should never equal NULL) got %d", count)
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_smallint VALUES(101, NULL)`); err != nil {
				t.Fatal(err)
			}
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_smallint WHERE id=101 AND value IS NULL`,
			).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})

		t.Run("update_value_to_null", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_smallint VALUES(?, ?)`, 300, 50,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_smallint SET value=NULL WHERE id=?`, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullInt64
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_smallint VALUES(?, NULL)`, 301,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_smallint SET value=? WHERE id=?`, 999, 301,
			); err != nil {
				t.Fatal(err)
			}
			var got int
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != 999 {
				t.Fatalf("want 999 got %d", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新：正 -> 负
	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_smallint VALUES(?, ?)`, 301, 50,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_smallint SET value=? WHERE id=?`, -50, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := db.QueryRow(
			`SELECT value FROM test_smallint WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != -50 {
			t.Fatalf("want -50 got %d", got)
		}
	})

	// ------------------------------------------------------------
	// 8. 类型查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 2, 123); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_smallint WHERE id=2`)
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
	// 9. Scan 转换能力验证
	t.Run("ScanConversion", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 2, 123); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 3, -123); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO test_smallint VALUES(?, ?)`, 4, math.MaxInt16); err != nil {
			t.Fatal(err)
		}

		t.Run("to_int", func(t *testing.T) {
			var v int
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("to_int16", func(t *testing.T) {
			var v int16
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("to_int64", func(t *testing.T) {
			var v int64
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123 {
				t.Fatalf("want 123 got %d", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=2`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != "123" {
				t.Fatalf("want \"123\" got %q", v)
			}
		})

		t.Run("negative_to_uint_should_error", func(t *testing.T) {
			var v uint
			err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=3`, // -123
			).Scan(&v)
			if err == nil {
				t.Fatalf("want error scanning negative value into uint, got value=%d", v)
			}
		})

		t.Run("max_to_int16_no_overflow", func(t *testing.T) {
			var v int16
			if err := db.QueryRow(
				`SELECT value FROM test_smallint WHERE id=4`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != math.MaxInt16 {
				t.Fatalf("want %d got %d", math.MaxInt16, v)
			}
		})
	})
}
