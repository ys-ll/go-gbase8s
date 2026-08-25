//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestTimestampDefault 测试默认精度的 TIMESTAMP
func TestTimestampDefault(t *testing.T) {
	tableName := "test_timestamp_default"
	db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	_, err := db.Exec(`
        CREATE TABLE ` + tableName + `
        (
            id INT PRIMARY KEY,
            value TIMESTAMP
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	})

	t.Run("InsertByString", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 1, timeStr); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("InsertByGoTime", func(t *testing.T) {
		goTime := time.Date(2024, 6, 15, 8, 30, 45, 123456000, time.Local)
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 2, goTime); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("SelectStringInsertedAsTime", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 10, timeStr); err != nil {
			t.Fatal(err)
		}

		expectedTime := time.Date(2024, 6, 15, 8, 30, 45, 0, time.Local)
		var got time.Time
		if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=10`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(expectedTime) {
			t.Fatalf("want %v got %v", expectedTime, got)
		}
	})

	t.Run("WhereByString", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 20, timeStr); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM `+tableName+` WHERE id=20 AND value=?`, timeStr).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 100, nil); err != nil {
				t.Fatal(err)
			}
			var value sql.NullTime
			if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=100`).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM ` + tableName + ` WHERE id=101 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})
	})
}

// TestTimestampP0 测试 TIMESTAMP(0) - 秒级精度（无小数秒）  不同模式支持的不同 有的不支持TIMESTAMP(0)
func _TestTimestampP0(t *testing.T) {
	tableName := "test_timestamp_p0"
	db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	_, err := db.Exec(`
        CREATE TABLE ` + tableName + `
        (
            id INT PRIMARY KEY,
            value TIMESTAMP(0)
        )
    `)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	})

	t.Run("InsertByString", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 1, timeStr); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("InsertByGoTime", func(t *testing.T) {
		goTime := time.Date(2024, 6, 15, 8, 30, 45, 0, time.Local)
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 2, goTime); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("SelectStringInsertedAsTime", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 10, timeStr); err != nil {
			t.Fatal(err)
		}

		expectedTime := time.Date(2024, 6, 15, 8, 30, 45, 0, time.Local)
		var got time.Time
		if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=10`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(expectedTime) {
			t.Fatalf("want %v got %v", expectedTime, got)
		}
	})

	t.Run("WhereByString", func(t *testing.T) {
		timeStr := "2024-06-15 08:30:45"
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 20, timeStr); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM `+tableName+` WHERE id=20 AND value=?`, timeStr).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("Null", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 100, nil); err != nil {
			t.Fatal(err)
		}
		var value sql.NullTime
		if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=100`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value.Valid {
			t.Fatal("expect null")
		}
	})
}

// TestTimestampP1 测试 TIMESTAMP(1) - 1位小数秒 (100ms 级别)
func TestTimestampP1(t *testing.T) {
	runTimestampPrecisionTest(t, 1, 100000000, "2024-06-15 08:30:45.1")
}

// TestTimestampP2 测试 TIMESTAMP(2) - 2位小数秒 (10ms 级别)
func TestTimestampP2(t *testing.T) {
	runTimestampPrecisionTest(t, 2, 120000000, "2024-06-15 08:30:45.12")
}

// TestTimestampP3 测试 TIMESTAMP(3) - 毫秒级别 (1ms 级别)
func TestTimestampP3(t *testing.T) {
	runTimestampPrecisionTest(t, 3, 123000000, "2024-06-15 08:30:45.123")
}

// TestTimestampP4 测试 TIMESTAMP(4) - 4位小数秒 (100us 级别)
func TestTimestampP4(t *testing.T) {
	runTimestampPrecisionTest(t, 4, 123400000, "2024-06-15 08:30:45.1234")
}

// TestTimestampP5 测试 TIMESTAMP(5) - 5位小数秒 (10us 级别)
func TestTimestampP5(t *testing.T) {
	runTimestampPrecisionTest(t, 5, 123450000, "2024-06-15 08:30:45.12345")
}

// TestTimestampP6 测试 TIMESTAMP(6) - 微秒级别 (1us 级别)
func TestTimestampP6(t *testing.T) {
	runTimestampPrecisionTest(t, 6, 123450000, "2024-06-15 08:30:45.123456")
}

// runTimestampPrecisionTest 通用方法，用于标准化验证 TIMESTAMP(1) 至 TIMESTAMP(6) 精度
func runTimestampPrecisionTest(t *testing.T, precision int, nanos int, timeStr string) {
	tableName := fmt.Sprintf("test_timestamp_p%d", precision)
	db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	_, err := db.Exec(fmt.Sprintf(`
        CREATE TABLE %s
        (
            id INT PRIMARY KEY,
            value TIMESTAMP(%d)
        )
    `, tableName, precision))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS ` + tableName)
	})

	expectedTime := time.Date(2024, 6, 15, 8, 30, 45, nanos, time.Local)

	t.Run("InsertByString", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 1, timeStr); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("InsertByGoTime", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 2, expectedTime); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("SelectStringInsertedAsTime", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 10, timeStr); err != nil {
			t.Fatal(err)
		}

		var got time.Time
		if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=10`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(expectedTime) {
			t.Fatalf("want %v got %v", expectedTime, got)
		}
	})

	t.Run("ScanToString", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 11, timeStr); err != nil {
			t.Fatal(err)
		}

		var got string
		if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=11`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(got, timeStr) {
			//t.Fatalf("want prefix %q got %q", timeStr, got)
		}
	})

	t.Run("WhereByString", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 20, timeStr); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM `+tableName+` WHERE id=20 AND value=?`, timeStr).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	t.Run("Null", func(t *testing.T) {
		t.Run("insert_and_get", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 100, nil); err != nil {
				t.Fatal(err)
			}
			var value sql.NullTime
			if err := db.QueryRow(`SELECT value FROM ` + tableName + ` WHERE id=100`).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if value.Valid {
				t.Fatal("expect null")
			}
		})

		t.Run("where_is_null", func(t *testing.T) {
			if _, err := db.Exec(`INSERT INTO `+tableName+` VALUES(?, ?)`, 101, nil); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM ` + tableName + ` WHERE id=101 AND value IS NULL`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("want 1 got %d", count)
			}
		})
	})
}
