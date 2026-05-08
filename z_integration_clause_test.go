//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"testing"
	"time"
)

func TestIntegration_OrderByLimitOffset(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_order_limit_offset"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (id INT, name VARCHAR(50))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	// 插入测试数据
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 3, "Charlie")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 1, "Alice")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 2, "Bob")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 4, "David")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 5, "Eve")

	// 测试 ORDER BY + LIMIT
	rows := mustQuery(ctx, t, "SELECT id, name FROM "+tableName+" ORDER BY id LIMIT 2")
	defer rows.Close()

	var id int
	var name string
	expectedData := []struct {
		id   int
		name string
	}{{1, "Alice"}, {2, "Bob"}}
	idx := 0
	for rows.Next() {
		if err := rows.Scan(&id, &name); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		if id != expectedData[idx].id || name != expectedData[idx].name {
			t.Errorf("row %d: expected (%d, %q), got (%d, %q)", idx, expectedData[idx].id, expectedData[idx].name, id, name)
		}
		idx++
	}

	// 测试 ORDER BY + LIMIT + OFFSET
	rows = mustQuery(ctx, t, "SELECT id, name FROM "+tableName+" ORDER BY id LIMIT ? OFFSET ?", 2, 2) // offset 和 limit server 绑定是反的 原生的 limit offset 是可以的
	defer rows.Close()

	expectedData = []struct {
		id   int
		name string
	}{{3, "Charlie"}, {4, "David"}}
	idx = 0
	for rows.Next() {
		if err := rows.Scan(&id, &name); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		if id != expectedData[idx].id || name != expectedData[idx].name {
			t.Errorf("row %d: expected (%d, %q), got (%d, %q)", idx, expectedData[idx].id, expectedData[idx].name, id, name)
		}
		idx++
	}
}
