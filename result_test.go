// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import "testing"

func TestResultLastInsertId(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		res := &result{
			insertId: 12345,
		}

		id, err := res.LastInsertId()

		if err != nil {
			t.Fatalf("case:success unexpected err: %v", err)
		}

		if id != 12345 {
			t.Fatalf("case:success want %d got %d", 12345, id)
		}
	})

	t.Run("zero value", func(t *testing.T) {
		res := &result{}

		id, err := res.LastInsertId()

		if err != nil {
			t.Fatalf("case:zero unexpected err: %v", err)
		}

		if id != 0 {
			t.Fatalf("case:zero want %d got %d", 0, id)
		}
	})

	t.Run("negative value", func(t *testing.T) {
		res := &result{
			insertId: -1,
		}

		id, err := res.LastInsertId()

		if err != nil {
			t.Fatalf("case:negative unexpected err: %v", err)
		}

		if id != -1 {
			t.Fatalf("case:negative want %d got %d", -1, id)
		}
	})
}

func TestResultRowsAffected(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		res := &result{
			affectedRow: 888,
		}

		rows, err := res.RowsAffected()

		if err != nil {
			t.Fatalf("case:Rsuccess unexpected err: %v", err)
		}

		if rows != 888 {
			t.Fatalf("case:Rsuccess want %d got %d", 888, rows)
		}
	})

	t.Run("zero value", func(t *testing.T) {
		res := &result{}

		rows, err := res.RowsAffected()

		if err != nil {
			t.Fatalf("case:Rzero unexpected err: %v", err)
		}

		if rows != 0 {
			t.Fatalf("case:Rzero want %d got %d", 0, rows)
		}
	})

	t.Run("negative value", func(t *testing.T) {
		res := &result{
			affectedRow: -1,
		}

		rows, err := res.RowsAffected()

		if err != nil {
			t.Fatalf("case:Rnegative unexpected err: %v", err)
		}

		if rows != -1 {
			t.Fatalf("case:Rnegative want %d got %d", -1, rows)
		}
	})
}
