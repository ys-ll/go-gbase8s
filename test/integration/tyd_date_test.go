//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

// date： 0001-01-01 9999-12-31

func TestDate(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_date`)
	_, err := db.Exec(`
		CREATE TABLE test_date
		(
			id INT PRIMARY KEY,
			value DATE
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_date`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		cases := []struct {
			name  string
			id    int
			value string
		}{
			{name: "normal", id: 1, value: "2024-06-15"},
			{name: "year_start", id: 2, value: "2024-01-01"},
			{name: "year_end", id: 3, value: "2024-12-31"},
			{name: "leap_day", id: 4, value: "2024-02-29"},
			{name: "epoch_like_min", id: 5, value: "0001-01-01"},
			{name: "far_future", id: 6, value: "9999-12-31"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := db.Exec(
					`INSERT INTO test_date VALUES(?, ?)`,
					tc.id, tc.value,
				)
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 10, "2024-06-15"); err != nil {
			t.Fatal(err)
		}

		var value time.Time
		err := db.QueryRow(
			`SELECT value FROM test_date WHERE id=10`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if value.Year() != 2024 || value.Month() != time.June || value.Day() != 15 {
			t.Fatalf("want 2024-06-15 got %v", value)
		}
	})

	t.Run("Where", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 11, "2024-06-15"); err != nil {
			t.Fatal(err)
		}

		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM test_date WHERE id=? AND value=?`, 11, "2024-06-15",
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("RangeQuery", func(t *testing.T) {
		// 独立准备 2024 年内 4 条数据及 1 条外围数据
		records := []struct {
			id int
			v  string
		}{
			{12, "2024-06-15"},
			{13, "2024-01-01"},
			{14, "2024-12-31"},
			{15, "2024-02-29"},
			{16, "2023-12-31"},
		}
		for _, r := range records {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, r.id, r.v); err != nil {
				t.Fatal(err)
			}
		}

		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM test_date WHERE id IN (12, 13, 14, 15, 16) AND value BETWEEN ? AND ?`,
			"2024-01-01", "2024-12-31",
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 4 {
			t.Fatalf("want 4 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 4. 边界值获取验证：独立准备数据
	t.Run("BoundaryRead", func(t *testing.T) {
		t.Run("min", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 20, "0001-01-01"); err != nil {
				t.Fatal(err)
			}

			var v time.Time
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=20`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v.Year() != 1 || v.Month() != time.January || v.Day() != 1 {
				t.Fatalf("want 0001-01-01 got %v", v)
			}
		})

		t.Run("max", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 21, "9999-12-31"); err != nil {
				t.Fatal(err)
			}

			var v time.Time
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=21`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v.Year() != 9999 || v.Month() != time.December || v.Day() != 31 {
				t.Fatalf("want 9999-12-31 got %v", v)
			}
		})
	})

	// ------------------------------------------------------------
	// 5. 非法输入：无效日期（2 月 30 日不存在）、非日期字符串
	t.Run("InvalidInput", func(t *testing.T) {
		t.Run("nonexistent_date", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_date VALUES(?, ?)`,
				200, "2024-02-30",
			)
			if err == nil {
				t.Fatal("want error for nonexistent date 2024-02-30, got nil")
			}
		})

		t.Run("garbage_string", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_date VALUES(?, ?)`,
				201, "not-a-date",
			)
			if err == nil {
				t.Fatal("want error inserting garbage string into DATE column, got nil")
			}
		})
	})

	// ------------------------------------------------------------
	// 6. NULL：独立主键隔离
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			_, err := db.Exec(
				`INSERT INTO test_date VALUES(?, ?)`, 100, nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			var value sql.NullTime
			err = db.QueryRow(
				`SELECT value FROM test_date WHERE id=100`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}

			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_date WHERE id=101 AND value IS NULL`,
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
				`INSERT INTO test_date VALUES(?, ?)`, 300, "2024-03-01",
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_date SET value=NULL WHERE id=?`, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullTime
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 302, nil); err != nil {
				t.Fatal(err)
			}

			if _, err := db.Exec(
				`UPDATE test_date SET value=? WHERE id=?`, "2024-03-15", 302,
			); err != nil {
				t.Fatal(err)
			}
			var got time.Time
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=302`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Year() != 2024 || got.Month() != time.March || got.Day() != 15 {
				t.Fatalf("want 2024-03-15 got %v", got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新：独立准备数据
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(
			`INSERT INTO test_date VALUES(?, ?)`, 301, "2024-05-01",
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_date SET value=? WHERE id=?`, "2024-05-20", 301,
		); err != nil {
			t.Fatal(err)
		}
		var got time.Time
		if err := db.QueryRow(
			`SELECT value FROM test_date WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got.Year() != 2024 || got.Month() != time.May || got.Day() != 20 {
			t.Fatalf("want 2024-05-20 got %v", got)
		}
	})

	// ------------------------------------------------------------
	// 8. 类型查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 400, "2024-01-01"); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_date WHERE id=400`)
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
	// 9. Scan 转换：独立准备数据
	t.Run("ScanConversion", func(t *testing.T) {
		t.Run("to_time_zero_clock", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 500, "2024-06-15"); err != nil {
				t.Fatal(err)
			}

			var v time.Time
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=500`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v.Year() != 2024 || v.Month() != time.June || v.Day() != 15 {
				t.Fatalf("date mismatch: got %v", v)
			}
			if v.Hour() != 0 || v.Minute() != 0 || v.Second() != 0 || v.Nanosecond() != 0 {
				t.Fatalf("want zero clock got %v", v)
			}
		})

		t.Run("to_string", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_date VALUES(?, ?)`, 501, "2024-06-15"); err != nil {
				t.Fatal(err)
			}

			var v string
			if err := db.QueryRow(
				`SELECT value FROM test_date WHERE id=501`,
			).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(v, "2024-06-15") {
				t.Fatalf("want string starting with \"2024-06-15\" got %q", v)
			}
		})
	})
}
