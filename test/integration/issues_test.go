//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"log"
	"testing"
	"time"
)

// TestDebugInsertThenSelect 独立复现：
// 建表 -> 插入一条 -> 立刻 SELECT ... ORDER BY id DESC LIMIT 1
// 用于验证这个操作序列本身（脱离 xorm）是否会在 GBase 上超时。
// 直接用包级别的 db（假设和 TestDebug2 共用同一个 *sql.DB，写法保持一致）。
func _TestDebugInsertThenSelect(t *testing.T) {
	// 1. 建表：故意贴近原始报错场景的字段结构（自增主键 + 几个普通字段 + 带默认值的时间字段）
	if _, err := db.Exec("drop table if exists default_insert2_repro"); err != nil {
		log.Fatalf("删表失败: %v", err)
	}
	if _, err := db.Exec(`
		create table default_insert2_repro (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(255),
			url TEXT,
    		-- check_time DATETIME YEAR TO SECOND DEFAULT DATETIME(2000-01-01 00:00:00) YEAR TO SECOND NOT NULL
			check_time TIMESTAMP DEFAULT '2000-01-01 00:00:00' NOT NULL
		)
	`); err != nil {
		log.Fatalf("建表失败: %v", err)
	}
	fmt.Println("建表成功")

	// 2. 插入一条数据，记录耗时
	t1 := time.Now()
	if _, err := db.Exec("INSERT INTO default_insert2_repro (name, url) VALUES (?, ?)", "test", ""); err != nil {
		log.Fatalf("插入失败: %v", err)
	}
	fmt.Printf("插入数据成功, cost=%v\n", time.Since(t1))

	// 3. 立刻查询，复现原始超时场景
	t2 := time.Now()
	var (
		id        int64
		name, url string
		checkTime time.Time
	)
	err := db.QueryRow("SELECT id, name, url, check_time FROM default_insert2_repro ORDER BY id DESC LIMIT 1").
		Scan(&id, &name, &url, &checkTime)
	if err == sql.ErrNoRows {
		fmt.Println("没有查到数据")
	} else if err != nil {
		fmt.Printf("查询失败, cost=%v, err=%v\n", time.Since(t2), err)
	} else {
		fmt.Printf("查询成功, cost=%v, id=%d, name=%s, url=%s, check_time=%v\n",
			time.Since(t2), id, name, url, checkTime)
	}

	// 5. 清理
	if _, err := db.Exec("drop table if exists default_insert2_repro"); err != nil {
		fmt.Printf("清理表失败（不影响结果判断）: %v\n", err)
	}
}
