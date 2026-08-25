//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"testing"
)

func TestMoney(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_money`)
	_, err := db.Exec(`
		CREATE TABLE test_money
		(
			id INT PRIMARY KEY,
			value MONEY
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_money`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		cases := []struct {
			name  string
			id    int
			value string
		}{
			{name: "positive", id: 1, value: "123.45"},
			{name: "negative", id: 2, value: "-99.99"},
			{name: "zero", id: 3, value: "0.00"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, tc.id, tc.value); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		t.Run("scan_to_string", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, 10, "123.45"); err != nil {
				t.Fatal(err)
			}

			var v string
			if err := db.QueryRow(`SELECT value FROM test_money WHERE id=10`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			// 货币类型驱动返回通常带有符号或格式化，这里进行非空校验
			if v == "" {
				t.Fatal("expected value, got empty string")
			}
			// t.Logf("money value: %s", v)
		})

		t.Run("scan_to_float64", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, 11, "123.45"); err != nil {
				t.Fatal(err)
			}

			var v float64
			if err := db.QueryRow(`SELECT value FROM test_money WHERE id=11`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			if v != 123.45 {
				t.Fatalf("want 123.45 got %f", v)
			}
		})
	})

	// ------------------------------------------------------------
	// 4. Where 条件筛选：独立准备数据
	t.Run("Where", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, 20, "123.45"); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM test_money WHERE id = ? AND value = ?`, 20, 123.45).Scan(&count); err != nil {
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
			if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, 100, nil); err != nil {
				t.Fatal(err)
			}
			var val sql.NullString
			if err := db.QueryRow(`SELECT value FROM test_money WHERE id=100`).Scan(&val); err != nil {
				t.Fatal(err)
			}
			if val.Valid {
				t.Fatal("expect null")
			}
		})
	})

	// ------------------------------------------------------------
	// 6. 列元数据查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_money VALUES(?, ?)`, 200, "88.88"); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_money WHERE id=200`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()

		types, err := rows.ColumnTypes()
		if err != nil {
			t.Fatal(err)
		}
		for _, ct := range types {
			t.Logf("column %s: DatabaseTypeName=%s", ct.Name(), ct.DatabaseTypeName())
		}
	})
}
