// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"testing"
)

// TestLastInsertId 测试正常返回 insertId
func TestLastInsertId(t *testing.T) {
	res := &result{
		affectedRow: 1,
		insertId:    100,
	}

	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() 返回了意外的错误: %v", err)
	}
	if id != 100 {
		t.Errorf("LastInsertId() = %d, want %d", id, 100)
	}
}

// TestRowsAffected 测试正常返回 affectedRow
func TestRowsAffected(t *testing.T) {
	res := &result{
		affectedRow: 5,
		insertId:    0,
	}

	rows, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("RowsAffected() 返回了意外的错误: %v", err)
	}
	if rows != 5 {
		t.Errorf("RowsAffected() = %d, want %d", rows, 5)
	}
}

// TestZeroValues 测试零值情况
func TestZeroValues(t *testing.T) {
	res := &result{}

	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() 返回了意外的错误: %v", err)
	}
	if id != 0 {
		t.Errorf("LastInsertId() = %d, want 0", id)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("RowsAffected() 返回了意外的错误: %v", err)
	}
	if rows != 0 {
		t.Errorf("RowsAffected() = %d, want 0", rows)
	}
}

// TestNegativeValues 测试负值（如批量删除场景）
func TestNegativeValues(t *testing.T) {
	res := &result{
		affectedRow: -1,
		insertId:    -1,
	}

	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() 返回了意外的错误: %v", err)
	}
	if id != -1 {
		t.Errorf("LastInsertId() = %d, want -1", id)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("RowsAffected() 返回了意外的错误: %v", err)
	}
	if rows != -1 {
		t.Errorf("RowsAffected() = %d, want -1", rows)
	}
}

// TestLargeValues 测试大数值（int64 边界）
func TestLargeValues(t *testing.T) {
	const maxInt64 = int64(^uint64(0) >> 1)

	res := &result{
		affectedRow: maxInt64,
		insertId:    maxInt64,
	}

	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() 返回了意外的错误: %v", err)
	}
	if id != maxInt64 {
		t.Errorf("LastInsertId() = %d, want %d", id, maxInt64)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("RowsAffected() 返回了意外的错误: %v", err)
	}
	if rows != maxInt64 {
		t.Errorf("RowsAffected() = %d, want %d", rows, maxInt64)
	}
}

// TestResultImplementsDriverResult 验证 result 实现了 driver.Result 接口
func TestResultImplementsDriverResult(t *testing.T) {
	// 编译期检查：若未实现接口，编译直接报错
	var _ interface {
		LastInsertId() (int64, error)
		RowsAffected() (int64, error)
	} = (*result)(nil)
}

// --- Table-Driven Tests（推荐写法）---

func TestLastInsertId_TableDriven(t *testing.T) {
	tests := []struct {
		name     string
		insertId int64
		want     int64
	}{
		{"正常插入", 1, 1},
		{"零值", 0, 0},
		{"大ID", 9999999, 9999999},
		{"负值", -1, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &result{insertId: tt.insertId}
			got, err := res.LastInsertId()
			if err != nil {
				t.Fatalf("LastInsertId() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("LastInsertId() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRowsAffected_TableDriven(t *testing.T) {
	tests := []struct {
		name        string
		affectedRow int64
		want        int64
	}{
		{"插入1行", 1, 1},
		{"批量插入100行", 100, 100},
		{"无影响行", 0, 0},
		{"未知行数", -1, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &result{affectedRow: tt.affectedRow}
			got, err := res.RowsAffected()
			if err != nil {
				t.Fatalf("RowsAffected() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("RowsAffected() = %v, want %v", got, tt.want)
			}
		})
	}
}