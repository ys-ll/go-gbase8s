//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"bytes"
	"database/sql"
	"testing"
)

func TestBlob(t *testing.T) {
	// 1. 顶层建表与清理
	db.Exec(`DROP TABLE IF EXISTS test_blob`)
	_, err := db.Exec(`
        CREATE TABLE test_blob
        (
            id INT PRIMARY KEY,
            value BLOB
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS test_blob`)
	})

	// ------------------------------------------------------------
	// 2. 插入测试：普通二进制值（含 0x00/0xFF 特殊字节）、空切片、大对象（>200,000 字节）
	t.Run("Insert", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_blob VALUES(?, ?)`,
				1, []byte{0x00, 0x01, 0xFF, 0x7F, 0x80},
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_blob VALUES(?, ?)`,
				2, []byte{},
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("large_over_200000", func(t *testing.T) {
			big := make([]byte, 200001)
			for i := range big {
				big[i] = byte(i % 256)
			}
			if _, err := db.Exec(
				`INSERT INTO test_blob VALUES(?, ?)`,
				3, big,
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：普通值原样读回为 []byte，逐字节比对
	t.Run("Select", func(t *testing.T) {
		want := []byte{0x00, 0x01, 0xFF, 0x7F, 0x80}
		if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 10, want); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_blob WHERE id=10`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(value, want) {
			t.Fatalf("want %x got %x", want, value)
		}
	})

	t.Run("SelectEmpty", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 11, []byte{}); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_blob WHERE id=11`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 0 {
			t.Fatalf("want empty got %x (len=%d)", value, len(value))
		}
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证 BLOB 可以绑定读取为 string
	t.Run("ScanToString", func(t *testing.T) {
		raw := []byte{0x00, 0x01, 0xFF, 0x7F, 0x80}
		if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 20, raw); err != nil {
			t.Fatal(err)
		}

		var str string
		err := db.QueryRow(
			`SELECT value FROM test_blob WHERE id=20`,
		).Scan(&str)
		if err != nil {
			t.Fatal(err)
		}
		want := string(raw)
		if str != want {
			t.Fatalf("want %q got %q", want, str)
		}
	})

	// ------------------------------------------------------------
	// 5. 大对象读回：>200,000 字节完整性校验
	t.Run("LargeRead", func(t *testing.T) {
		big := make([]byte, 200001)
		for i := range big {
			big[i] = byte(i % 256)
		}
		if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 30, big); err != nil {
			t.Fatal(err)
		}

		var value []byte
		err := db.QueryRow(
			`SELECT value FROM test_blob WHERE id=30`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) != 200001 {
			t.Fatalf("want len=200001 got %d", len(value))
		}
		for i, b := range value {
			if b != byte(i%256) {
				t.Fatalf("byte mismatch at offset %d: want %x got %x", i, byte(i%256), b)
			}
		}
	})

	// ------------------------------------------------------------
	// 6. NULL 处理：参数绑定 nil 插入、[]byte/sql.NullString 接收、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilBytes []byte
			if _, err := db.Exec(
				`INSERT INTO test_blob VALUES(?, ?)`,
				100, nilBytes,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get_raw_slice", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}

			var value []byte
			err := db.QueryRow(
				`SELECT value FROM test_blob WHERE id=101`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value != nil {
				t.Fatalf("expect nil got %x", value)
			}
		})

		t.Run("get_null_string", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 102, nil); err != nil {
				t.Fatal(err)
			}

			var value sql.NullString
			err := db.QueryRow(
				`SELECT value FROM test_blob WHERE id=102`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatalf("expect Valid=false, got %v", value)
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 103, nil); err != nil {
				t.Fatal(err)
			}

			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_blob WHERE id=103 AND value IS NULL`,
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
				`INSERT INTO test_blob VALUES(?, ?)`, 200, []byte{0x01, 0x02},
			); err != nil {
				t.Fatal(err)
			}
			var nilBytes []byte
			if _, err := db.Exec(
				`UPDATE test_blob SET value=? WHERE id=?`, nilBytes, 200,
			); err != nil {
				t.Fatal(err)
			}
			var got []byte
			if err := db.QueryRow(
				`SELECT value FROM test_blob WHERE id=200`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != nil {
				t.Fatalf("expect nil after update got %x", got)
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_blob VALUES(?, ?)`, 201, nil,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_blob SET value=? WHERE id=?`, []byte{0x0A, 0x0B, 0x0C}, 201,
			); err != nil {
				t.Fatal(err)
			}
			var got []byte
			if err := db.QueryRow(
				`SELECT value FROM test_blob WHERE id=201`,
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
	// 7. 更新操作：普通二进制值更新
	t.Run("Update", func(t *testing.T) {
		if _, err := db.Exec(
			`INSERT INTO test_blob VALUES(?, ?)`, 301, []byte{0x11, 0x22},
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_blob SET value=? WHERE id=?`, []byte{0x33, 0x44, 0x55}, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got []byte
		if err := db.QueryRow(
			`SELECT value FROM test_blob WHERE id=301`,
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
		if _, err := db.Exec(`INSERT INTO test_blob VALUES(?, ?)`, 400, []byte{0x01}); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_blob WHERE id=400`)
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
