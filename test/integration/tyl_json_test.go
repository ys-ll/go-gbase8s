//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestJSON(t *testing.T) {
	// JSON 语义等值判定辅助函数
	assertJSONEqual := func(t *testing.T, gotRaw, wantRaw string) {
		t.Helper()
		var gotMap, wantMap map[string]any
		if err := json.Unmarshal([]byte(gotRaw), &gotMap); err != nil {
			t.Fatalf("returned value is not valid JSON: %v, raw=%q", err, gotRaw)
		}
		if err := json.Unmarshal([]byte(wantRaw), &wantMap); err != nil {
			t.Fatalf("want JSON invalid: %v, raw=%q", err, wantRaw)
		}
		if !reflect.DeepEqual(gotMap, wantMap) {
			t.Fatalf("JSON mismatch:\n want: %v\n  got: %v", wantMap, gotMap)
		}
	}

	// 公共的建表与清理函数，确保每个子测试独立运行前表结构是完整的
	setupTable := func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS test_json`)
		_, err := db.Exec(`
            CREATE TABLE test_json
            (
                id INT PRIMARY KEY,
                value JSON
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Exec(`DROP TABLE IF EXISTS test_json`)
		})
	}

	// ------------------------------------------------------------
	// 2. 插入：普通值 + 空对象 + 嵌套数组 + 大值（>200,000 字符）
	t.Run("Insert", func(t *testing.T) {
		setupTable(t)

		t.Run("normal", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, ?)`,
				1, `{"name":"妙公子","age":30,"active":true}`,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("empty_object", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, ?)`,
				2, `{}`,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("nested_array", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, ?)`,
				3, `{"list":[1,2,3],"nested":{"a":1,"b":[true,false,null]}}`,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("large_over_200000", func(t *testing.T) {
			var sb strings.Builder
			sb.WriteString(`{"items":[`)
			for i := 0; i < 20000; i++ {
				if i > 0 {
					sb.WriteByte(',')
				}
				sb.WriteString(fmt.Sprintf(`{"id":%d,"name":"item-%d"}`, i, i))
			}
			sb.WriteString(`]}`)
			payload := sb.String()
			if len(payload) <= 200000 {
				t.Fatalf("test payload too small, want >200000 got %d", len(payload))
			}
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, ?)`,
				4, payload,
			); err != nil {
				t.Fatal(err)
			}
		})
	})

	// ------------------------------------------------------------
	// 3. 查询：普通值原样读回并校验 JSON 结构
	t.Run("Select", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			1, `{"name":"妙公子","age":30,"active":true}`,
		); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_json WHERE id=1`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		assertJSONEqual(t, value, `{"name":"妙公子","age":30,"active":true}`)
	})

	// ------------------------------------------------------------
	// 4. Scan 类型转换扩展：验证支持绑定到 []byte
	t.Run("ScanToBytes", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			1, `{"name":"妙公子","age":30,"active":true}`,
		); err != nil {
			t.Fatal(err)
		}

		var rawBytes []byte
		err := db.QueryRow(
			`SELECT value FROM test_json WHERE id=1`,
		).Scan(&rawBytes)
		if err != nil {
			t.Fatal(err)
		}
		assertJSONEqual(t, string(rawBytes), `{"name":"妙公子","age":30,"active":true}`)
	})

	// ------------------------------------------------------------
	// 5. WHERE：JSON 列参与等值比较
	// 说明：JSON 的等值比较通常是"文本层面"的比较，不是语义等价比较，
	// 即 {"a":1,"b":2} 和 {"b":2,"a":1} 未必判等；这里传入的比较串和
	// 插入串保持字节级一致，避免把"字段顺序不同"误判为驱动 bug。
	t.Run("Where", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			1, `{"name":"妙公子","age":30,"active":true}`,
		); err != nil {
			t.Fatal(err)
		}

		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM test_json WHERE value=?`,
			`{"name":"妙公子","age":30,"active":true}`,
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// 6. 大对象读回：>200,000 字符完整性校验（按结构而非字节比对，JSON 可能重排/重新序列化）
	t.Run("LargeRead", func(t *testing.T) {
		setupTable(t)
		var sb strings.Builder
		sb.WriteString(`{"items":[`)
		for i := 0; i < 20000; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(fmt.Sprintf(`{"id":%d,"name":"item-%d"}`, i, i))
		}
		sb.WriteString(`]}`)
		payload := sb.String()
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			4, payload,
		); err != nil {
			t.Fatal(err)
		}

		var value string
		err := db.QueryRow(
			`SELECT value FROM test_json WHERE id=4`,
		).Scan(&value)
		if err != nil {
			t.Fatal(err)
		}
		if len(value) <= 200000 {
			t.Fatalf("want len>200000 got %d", len(value))
		}
		var parsed struct {
			Items []struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			} `json:"items"`
		}
		if err := json.Unmarshal([]byte(value), &parsed); err != nil {
			t.Fatalf("returned large value is not valid JSON: %v", err)
		}
		if len(parsed.Items) != 20000 {
			t.Fatalf("want 20000 items got %d", len(parsed.Items))
		}
		if parsed.Items[0].ID != 0 || parsed.Items[19999].ID != 19999 {
			t.Fatalf("item id mismatch: first=%d last=%d", parsed.Items[0].ID, parsed.Items[19999].ID)
		}
	})

	// ------------------------------------------------------------
	// 7. 兼容性验证：数据库对非标准 JSON 字符串的兼容存储与读回
	t.Run("NonStrictInput", func(t *testing.T) {
		setupTable(t)
		invalidJSON := `{"broken": `
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			201, invalidJSON,
		); err != nil {
			t.Fatalf("failed to insert non-strict json: %v", err)
		}

		var value string
		if err := db.QueryRow(
			`SELECT value FROM test_json WHERE id=201`,
		).Scan(&value); err != nil {
			t.Fatalf("failed to read non-strict json: %v", err)
		}

		if strings.TrimSpace(value) != strings.TrimSpace(invalidJSON) {
			t.Fatalf("want raw %q got %q", invalidJSON, value)
		}
	})

	// ------------------------------------------------------------
	// 8. NULL 处理：通过参数绑定 nil 插入、获取、WHERE IS NULL 与 UPDATE
	t.Run("Null", func(t *testing.T) {
		setupTable(t)

		t.Run("insert_via_bound_nil", func(t *testing.T) {
			var nilStr *string
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, ?)`,
				100, nilStr,
			); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_json VALUES(?, NULL)`, 101); err != nil {
				t.Fatal(err)
			}
			var value sql.NullString
			err := db.QueryRow(
				`SELECT value FROM test_json WHERE id=100`,
			).Scan(&value)
			if err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO test_json VALUES(?, NULL)`, 103); err != nil {
				t.Fatal(err)
			}
			var count int
			err := db.QueryRow(
				`SELECT COUNT(*) FROM test_json WHERE id=103 AND value IS NULL`,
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
				`INSERT INTO test_json VALUES(?, ?)`, 300, `{"k":"v"}`,
			); err != nil {
				t.Fatal(err)
			}
			var nilStr *string
			if _, err := db.Exec(
				`UPDATE test_json SET value=? WHERE id=?`, nilStr, 300,
			); err != nil {
				t.Fatal(err)
			}
			var got sql.NullString
			if err := db.QueryRow(
				`SELECT value FROM test_json WHERE id=300`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got.Valid {
				t.Fatal("expect null after update")
			}
		})

		t.Run("update_null_to_value", func(t *testing.T) {
			if _, err := db.Exec(
				`INSERT INTO test_json VALUES(?, NULL)`, 301,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(
				`UPDATE test_json SET value=? WHERE id=?`, `{"k":"v2"}`, 301,
			); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := db.QueryRow(
				`SELECT value FROM test_json WHERE id=301`,
			).Scan(&got); err != nil {
				t.Fatal(err)
			}
			assertJSONEqual(t, got, `{"k":"v2"}`)
		})
	})

	// ------------------------------------------------------------
	// 9. 更新操作：普通 JSON 值更新
	t.Run("Update", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`, 301, `{"stage":"before"}`,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`UPDATE test_json SET value=? WHERE id=?`, `{"stage":"after"}`, 301,
		); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := db.QueryRow(
			`SELECT value FROM test_json WHERE id=301`,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		assertJSONEqual(t, got, `{"stage":"after"}`)
	})

	// ------------------------------------------------------------
	// 10. 列元数据查询
	t.Run("ColumnType", func(t *testing.T) {
		setupTable(t)
		if _, err := db.Exec(
			`INSERT INTO test_json VALUES(?, ?)`,
			1, `{"name":"妙公子","age":30,"active":true}`,
		); err != nil {
			t.Fatal(err)
		}

		rows, err := db.Query(`SELECT id, value FROM test_json WHERE id=1`)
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
