//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"bytes"
	"fmt"
	"testing"
)

func TestByte(t *testing.T) {
	// 1. 顶层建表与幂等清理
	db.Exec(`DROP TABLE IF EXISTS test_byte`)
	_, err := db.Exec(`
		CREATE TABLE test_byte
		(
			id INT PRIMARY KEY,
			value BYTE
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_byte`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试
	t.Run("Insert", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_byte VALUES(?, ?)`,
				1, []byte{0x00, 0x01, 0xFF, 0x7F, 0x80},
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_byte VALUES(?, ?)`,
				2, []byte{},
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("large_200000", func(t *testing.T) {
			big := make([]byte, 200000)
			for i := range big {
				big[i] = byte(i % 256)
			}
			if _, err := db.Exec(
				`INSERT INTO test_byte VALUES(?, ?)`,
				3, big,
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：独立准备数据
	t.Run("Select", func(t *testing.T) {
		want := []byte{0x00, 0x01, 0xFF, 0x7F, 0x80}
		if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 10, want); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_byte WHERE id=10`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(value, want) {
			t.Fatalf("want %x got %x", want, value)
		}
	})

	t.Run("SelectEmpty", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 11, []byte{}); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_byte WHERE id=11`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 0 {
			t.Fatalf("want empty got %x (len=%d)", value, len(value))
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：独立准备数据
	t.Run("ScanToString", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 20, []byte("hello byte")); err != nil {
			t.Fatal(err)
		}
		var str string
		if err := db.QueryRow(`SELECT value FROM test_byte WHERE id=20`).Scan(&str); err != nil {
			t.Fatal(err)
		}
		if str != "hello byte" {
			t.Fatalf("want %q got %q", "hello byte", str)
		}
	})

	// ------------------------------------------------------------
	// 5. 大对象读回：独立准备 200,000 字节数据
	t.Run("LargeRead", func(t *testing.T) {
		big := make([]byte, 200000)
		for i := range big {
			big[i] = byte(i % 256)
		}
		if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 30, big); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_byte WHERE id=30`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 200000 {
			t.Fatalf("want len=200000 got %d", len(value))
		}
		for i, b := range value {
			if b != byte(i%256) {
				t.Fatalf("byte mismatch at offset %d: want %x got %x", i, byte(i%256), b)
			}
		}
	})

	// ------------------------------------------------------------
	// 6. NULL 处理：独立主键隔离
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilBytes []byte
			if _, err := db.Exec(
				`INSERT INTO test_byte VALUES(?, ?)`,
				100, nilBytes,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			var nilBytes []byte
			if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 101, nilBytes); err != nil {
				t.Fatal(err)
			}

			var value []byte
			err := db.QueryRow(
				`SELECT value FROM test_byte WHERE id=101`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value != nil {
				t.Fatalf("expect nil got %x (len=%d)", value, len(value))
			}
		})

		t.Run("update_value_to_null_via_bound_nil", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_byte VALUES(?, ?)`, 102, []byte{0x01, 0x02},
			); err != nil {
				fmt.Print(err, err)
				t.Fatal(err)
			}
			var nilBytes []byte
			if _, err := db.Exec(
				`UPDATE test_byte SET value=? WHERE id=?`, nilBytes, 102,
			); err != nil {
				t.Fatal(err)
			}
			var got []byte
			if err := db.QueryRow(
				`SELECT value FROM test_byte WHERE id=102`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != nil {
				t.Fatalf("expect nil after update got %x (len=%d)", got, len(got))
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			var nilBytes []byte
			if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 103, nilBytes); err != nil {
				t.Fatal(err)
			}

			if _, err := db.Exec(
				`UPDATE test_byte SET value=? WHERE id=?`, []byte{0x0A, 0x0B, 0x0C}, 103,
			); err != nil {
				t.Fatal(err)
			}
			var got []byte
			if err := db.QueryRow(
				`SELECT value FROM test_byte WHERE id=103`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			want := []byte{0x0A, 0x0B, 0x0C}
			if !bytes.Equal(got, want) {
				t.Fatalf("want %x got %x", want, got)
			}
		})
	})

	// ------------------------------------------------------------
	// 7. 更新操作：独立准备数据
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(
			`INSERT INTO test_byte VALUES(?, ?)`, 301, []byte{0x11, 0x22},
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_byte SET value=? WHERE id=?`, []byte{0x33, 0x44, 0x55}, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got []byte
		if err := db.QueryRow(
			`SELECT value FROM test_byte WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		want := []byte{0x33, 0x44, 0x55}
		if !bytes.Equal(got, want) {
			t.Fatalf("want %x got %x", want, got)
		}
	})

	// ------------------------------------------------------------
	// 8. 列元数据查询：独立准备数据
	t.Run("ColumnType", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_byte VALUES(?, ?)`, 400, []byte{0x01}); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_byte WHERE id=400`)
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
