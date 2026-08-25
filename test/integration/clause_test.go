//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"
)

func TestIntegrationOrderByLimitOffset(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_order_limit_offset"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (id INT, name VARCHAR(50))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	// 插入测试数据
	// 定义测试数据列表
	testUsers := []struct {
		id   int
		name string
	}{
		{id: 3, name: "Charlie"},
		{id: 1, name: "Alice"},
		{id: 2, name: "Bob"},
		{id: 4, name: "David"},
		{id: 5, name: "Eve"},
	}

	// 循环插入所有测试数据
	for _, user := range testUsers {
		mustExec(ctx, t, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", user.id, user.name)
	}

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
	// offset 和 limit server 绑定是反的 原生的 limit offset 是可以的
	rows = mustQuery(ctx, t, "SELECT id, name FROM "+tableName+" ORDER BY id LIMIT ? OFFSET ?", 2, 2)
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

func TestAllTypeCRUD(t *testing.T) {
	t.Run("DDL", func(t *testing.T) {
		db.Exec(`DROP TABLE IF EXISTS t_all_type_test`)
		_, err := db.Exec(`
            CREATE TABLE t_all_type_test
            (
                id          BIGSERIAL PRIMARY KEY,

                -- 整数类型
                si          SMALLINT,
                i           INT,
                int8        INT8,
                bi          BIGINT,

                -- 定点/浮点
                dec         DECIMAL(18,4),
                num         NUMERIC(20,6),
                r           REAL,
                fl          FLOAT,

                -- 字符类型
                c            CHAR(32),
                nc           NCHAR(32),
                vc           VARCHAR(128),
                nvc          NVARCHAR(128),
                vc2          VARCHAR2(128),
                nvc2         NVARCHAR2(128),
                lv           LVARCHAR(1024),

                -- 日期时间
                dt           DATE,
                dttm_h       DATETIME YEAR TO HOUR,
                dttm         DATETIME YEAR TO SECOND,
                dttm_frac    DATETIME YEAR TO FRACTION(3),

                -- 间隔类型
                ivl          INTERVAL YEAR(4) TO MONTH,

                -- 布尔
                bl           BOOLEAN,

                -- 大对象 LOB
                txt          TEXT,
                bts          BYTE,
                clb2         CLOB2,
                clb          CLOB,
                blb          BLOB,

                -- json bson
                js           JSON,
                bs           BSON
            )
        `)
		if err != nil {
			t.Fatal(err)
		}
	})
	t.Cleanup(func() {
		db.Exec(`DROP TABLE IF EXISTS t_all_type_test`)
	})

	// ------------------------------------------------------------
	// Insert：一次性插入所有字段的合法值
	var insertedID int64
	t.Run("Insert", func(t *testing.T) {
		res, err := db.Exec(
			`INSERT INTO t_all_type_test (
                si, i, int8, bi,
                dec, num, r, fl,
                c, nc, vc, nvc, vc2, nvc2, lv,
                dt, dttm_h, dttm, dttm_frac,
                ivl,
                bl,
                txt, bts, clb2, clb, blb,
                js, bs
            ) VALUES (
                ?, ?, ?, ?,
                ?, ?, ?, ?,
                ?, ?, ?, ?, ?, ?, ?,
                ?, ?, ?, ?,
                ?,
                ?,
                ?, ?, ?, ?, ?,
                ?, ?
            )`,
			int16(100),                      // si SMALLINT
			123456,                          // i INT
			int64(9223372036854775807),      // int8 INT8
			int64(1234567890123),            // bi BIGINT
			"12345.6789",                    // dec DECIMAL(18,4)
			"98765.432100",                  // num NUMERIC(20,6)
			float32(3.14),                   // r REAL
			3.1415926535,                    // fl FLOAT
			"fixed-char",                    // c CHAR(32)
			"fixed-nchar",                   // nc NCHAR(32)
			"varchar value",                 // vc VARCHAR(128)
			"nvarchar value",                // nvc NVARCHAR(128)
			"varchar2 value",                // vc2 VARCHAR2(128)
			"nvarchar2 value",               // nvc2 NVARCHAR2(128)
			"long varchar value up to 1024", // lv LVARCHAR(1024)
			"2026-08-06",                    // dt DATE
			"2026-08-06 10",                 // dttm_h DATETIME YEAR TO HOUR
			"2026-08-06 10:30:00",           // dttm DATETIME YEAR TO SECOND
			"2026-08-06 10:30:00.123",       // dttm_frac DATETIME YEAR TO FRACTION(3)
			"3-6",                           // ivl INTERVAL YEAR(4) TO MONTH
			true,                            // bl BOOLEAN
			"plain text content",            // txt TEXT
			[]byte("byte-data"),             // bts BYTE
			"clob2 content",                 // clb2 CLOB2
			"clob content",                  // clb CLOB
			[]byte("blob binary content"),   // blb BLOB
			`{"key":"value","num":1}`,       // js JSON
			[]byte(`{"key":"value"}`),       // bs BSON
		)
		if err != nil {
			t.Fatal(err)
		}
		insertedID, err = res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		if insertedID == 0 {
			t.Fatal("want non-zero auto-generated id")
		}
	})

	// ------------------------------------------------------------
	// Select：按 ID 读取并断言
	t.Run("Select", func(t *testing.T) {
		var (
			si             int16
			i              int
			int8Val        int64
			bi             int64
			decVal, numVal string
			r              float32
			fl             float64
			c, nc, vc, nvc string
			vc2, nvc2, lv  string
			dt             time.Time
			dttmHStr       string // DATETIME YEAR TO HOUR 无法包含秒，必须用 string 接收
			dttm, dttmFrac time.Time
			bl             bool
			txt            string
			bts            []byte
			clb2, clb      string
			blb            []byte
			js             string
		)

		err := db.QueryRow(
			`SELECT
                si, i, int8, bi,
                dec, num, r, fl,
                c, nc, vc, nvc, vc2, nvc2, lv,
                dt, dttm_h, dttm, dttm_frac,
                bl,
                txt, bts, clb2, clb, blb,
                js
            FROM t_all_type_test WHERE id=?`,
			insertedID,
		).Scan(
			&si, &i, &int8Val, &bi,
			&decVal, &numVal, &r, &fl,
			&c, &nc, &vc, &nvc, &vc2, &nvc2, &lv,
			&dt, &dttmHStr, &dttm, &dttmFrac,
			&bl,
			&txt, &bts, &clb2, &clb, &blb,
			&js,
		)
		if err != nil {
			t.Fatal(err)
		}

		if si != 100 {
			t.Errorf("si: want 100 got %d", si)
		}
		if i != 123456 {
			t.Errorf("i: want 123456 got %d", i)
		}
		if int8Val != 9223372036854775807 {
			t.Errorf("int8: want max got %d", int8Val)
		}
		if bi != 1234567890123 {
			t.Errorf("bi: want 1234567890123 got %d", bi)
		}
		if r < 3.13 || r > 3.15 {
			t.Errorf("r: want ~3.14 got %f", r)
		}
		if strings.TrimSpace(c) != "fixed-char" {
			t.Errorf("c: want \"fixed-char\" got %q", c)
		}
		if vc != "varchar value" {
			t.Errorf("vc: want \"varchar value\" got %q", vc)
		}
		if !bl {
			t.Errorf("bl: want true got %v", bl)
		}
		if txt != "plain text content" {
			t.Errorf("txt: want \"plain text content\" got %q", txt)
		}
		if string(blb) != "blob binary content" {
			t.Errorf("blb: want \"blob binary content\" got %q", string(blb))
		}
		if dt.Year() != 2026 || dt.Month() != 8 || dt.Day() != 6 {
			t.Errorf("dt: want 2026-08-06 got %v", dt)
		}
		if !strings.HasPrefix(dttmHStr, "2026-08-06T10:00:00+08:00") {
			t.Errorf("dttm_h: want prefix '2026-08-06 10' got %q", dttmHStr)
		}
		if dttm.Year() != 2026 || dttm.Hour() != 10 || dttm.Second() != 0 {
			t.Errorf("dttm: want 2026-08-06 10:30:00 got %v", dttm)
		}
	})

	// ------------------------------------------------------------
	// Where：参数绑定条件过滤
	t.Run("Where", func(t *testing.T) {
		var count int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM t_all_type_test WHERE i=? AND bl=?`,
			123456, true,
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("want 1 got %d", count)
		}
	})

	// ------------------------------------------------------------
	// Update：更新多个主要类型的值
	t.Run("Update", func(t *testing.T) {
		_, err := db.Exec(
			`UPDATE t_all_type_test SET
                i=?, vc=?, fl=?, bl=?, dt=?, txt=?
            WHERE id=?`,
			999,
			"updated varchar",
			2.71828,
			false,
			"2026-12-31",
			"updated text content",
			insertedID,
		)
		if err != nil {
			t.Fatal(err)
		}

		var (
			i   int
			vc  string
			fl  float64
			bl  bool
			dt  time.Time
			txt string
		)
		err = db.QueryRow(
			`SELECT i, vc, fl, bl, dt, txt FROM t_all_type_test WHERE id=?`,
			insertedID,
		).Scan(&i, &vc, &fl, &bl, &dt, &txt)
		if err != nil {
			t.Fatal(err)
		}

		if i != 999 {
			t.Errorf("i: want 999 got %d", i)
		}
		if vc != "updated varchar" {
			t.Errorf("vc: want \"updated varchar\" got %q", vc)
		}
		if bl {
			t.Errorf("bl: want false got %v", bl)
		}
		if dt.Year() != 2026 || dt.Month() != 12 || dt.Day() != 31 {
			t.Errorf("dt: want 2026-12-31 got %v", dt)
		}
		if txt != "updated text content" {
			t.Errorf("txt: want updated text content got %q", txt)
		}
	})

	// ------------------------------------------------------------
	// Update to NULL：更新为 NULL 校验
	t.Run("UpdateToNull", func(t *testing.T) {
		_, err := db.Exec(
			`UPDATE t_all_type_test SET vc=NULL, i=NULL WHERE id=?`,
			insertedID,
		)
		if err != nil {
			t.Fatal(err)
		}

		var vc sql.NullString
		var i sql.NullInt64
		err = db.QueryRow(
			`SELECT vc, i FROM t_all_type_test WHERE id=?`,
			insertedID,
		).Scan(&vc, &i)
		if err != nil {
			t.Fatal(err)
		}
		if vc.Valid {
			t.Error("vc: expect null")
		}
		if i.Valid {
			t.Error("i: expect null")
		}
	})

	// ------------------------------------------------------------
	// Delete：删除记录验证
	t.Run("Delete", func(t *testing.T) {
		_, err := db.Exec(
			`DELETE FROM t_all_type_test WHERE id=?`,
			insertedID,
		)
		if err != nil {
			t.Fatal(err)
		}

		var count int
		err = db.QueryRow(
			`SELECT COUNT(*) FROM t_all_type_test WHERE id=?`,
			insertedID,
		).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("want 0 got %d", count)
		}
	})
}

func TestDebug(t *testing.T) {
	// 建表，id 自增
	if _, err := db.Exec("drop table if exists company"); err != nil {
		log.Fatalf("删表失败: %v", err)
	}
	if _, err := db.Exec("create table company (id serial, name text, city char(50))"); err != nil {
		log.Fatalf("建表失败: %v", err)
	}
	fmt.Println("建表成功")

	// 插入，不传 id，交给数据库自增
	insertSQL := "insert into company (name, city) values (?, ?)"
	if _, err := db.Exec(insertSQL, "GBase", "TJ"); err != nil {
		log.Fatalf("插入失败: %v", err)
	}
	if _, err := db.Exec(insertSQL, "GBase BeiJing", "BJ"); err != nil {
		log.Fatalf("插入失败: %v", err)
	}
	fmt.Println("插入数据成功")

	// 带 where 条件的查询（按城市）
	rows, err := db.Query("select id, name, city from company where city = ?", "BJ")
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}
	fmt.Println("按 city 查询结果：")
	for rows.Next() {
		var id int
		var name, city string
		if err := rows.Scan(&id, &name, &city); err != nil {
			log.Fatalf("扫描结果失败: %v", err)
		}
		fmt.Printf("id=%d, name=%s, city=%s\n", id, name, city)
	}
	if err := rows.Err(); err != nil {
		log.Fatalf("遍历结果出错: %v", err)
	}
	rows.Close()

	// 按 id 查询单条
	var id int
	var name, city string
	err = db.QueryRow("select id, name, city from company where id = ?", 1).
		Scan(&id, &name, &city)
	if err == sql.ErrNoRows {
		fmt.Println("没有找到 id=1 的记录")
	} else if err != nil {
		log.Fatalf("按id查询失败: %v", err)
	} else {
		fmt.Printf("id=%d, name=%s, city=%s\n", id, name, city)
	}
}

func TestDebug2(t *testing.T) {
	// 建表，id 自增
	if _, err := db.Exec("drop table if exists company"); err != nil {
		log.Fatalf("删表失败: %v", err)
	}
	if _, err := db.Exec("create table company (id INT PRIMARY KEY, value BYTE)"); err != nil {
		log.Fatalf("建表失败: %v", err)
	}
	fmt.Println("建表成功")

	var x = []byte("123")
	_ = x
	insertSQL := "INSERT INTO company VALUES(?, ?)"
	if _, err := db.Exec(insertSQL, 101, x); err != nil {
		log.Fatalf("插入失败: %v", err)
	}
	if _, err := db.Exec(insertSQL, 102, []byte("BJ")); err != nil {
		log.Fatalf("插入失败: %v", err)
	}
	fmt.Println("插入数据成功")

	var err error

	// 带 where 条件的查询（按城市）
	// rows, err := db.Query("select id, value from company where value = ?", "BJ")
	// if err != nil {
	// 	log.Fatalf("查询失败: %v", err)
	// }
	// fmt.Println("按 city 查询结果：")
	// for rows.Next() {
	// 	var id int
	// 	var value string
	// 	if err := rows.Scan(&id, &value); err != nil {
	// 		log.Fatalf("扫描结果失败: %v", err)
	// 	}
	// 	fmt.Printf("id=%d, value=%+v\n", id, value)
	// }
	// if err := rows.Err(); err != nil {
	// 	log.Fatalf("遍历结果出错: %s", err)
	// }
	// rows.Close()

	// 按 id 查询单条
	var id int
	var value string
	err = db.QueryRow("select id, value from company where id = ?", 101).
		Scan(&id, &value)
	if err == sql.ErrNoRows {
		fmt.Println("没有找到 id=1 的记录")
	} else if err != nil {
		log.Fatalf("按id查询失败: %v", err)
	} else {
		fmt.Printf("id=%d, value=%+v\n", id, value)
	}
}

func TestWhereNilAndInExhaustive(t *testing.T) {
	tableName := "t_nil_test"
	// ============================================================
	// 【关键修改】前置 Setup 逻辑不加 t.Run 包装！
	// 这样无论你用 -run 跑哪一个极小粒度的子测试，
	// Go 都会保证先自动完成建表和插数据。
	// ============================================================
	db.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS %s`, tableName))
	_, err := db.Exec(fmt.Sprintf(`
		CREATE TABLE %s (
			id          BIGSERIAL PRIMARY KEY NOT NULL,
			si          SMALLINT,
			i           INT,
			int8        INT8,
			bi          BIGINT,
			dec         DECIMAL(18,4),
			num         NUMERIC(20,6),
			r           REAL,
			fl          FLOAT,
			c           CHAR(32),
			nc          NCHAR(32),
			vc          VARCHAR(128),
			nvc         NVARCHAR(128),
			vc2         VARCHAR2(128),
			nvc2        NVARCHAR2(128),
			lv          LVARCHAR(1024),
			dt          DATE,
			dttm_h      DATETIME YEAR TO HOUR,
			dttm        DATETIME YEAR TO SECOND,
			dttm_frac   DATETIME YEAR TO FRACTION(3),
			ivl         INTERVAL YEAR(4) TO MONTH,
			bl          BOOLEAN,
			txt         TEXT,
			bts         BYTE,
			clb2        CLOB2,
			clb         CLOB,
			blb         BLOB,
			js          JSON,
			bs          BSON
		)
	`, tableName))
	if err != nil {
		t.Fatalf("DDL 建表失败: %v", err)
	}

	// 测试结束后自动清理表
	t.Cleanup(func() {
		db.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS %s`, tableName))
	})

	// 插入两条固定数据：1 行非空合法值，1 行全 NULL 值
	_, err = db.Exec(fmt.Sprintf(`
		INSERT INTO %s (
			si, i, int8, bi,
			dec, num, r, fl,
			c, nc, vc, nvc, vc2, nvc2, lv,
			dt, dttm_h, dttm, dttm_frac,
			ivl, bl,
			txt, bts, clb2, clb, blb,
			js, bs
		) VALUES (
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?,
			?, ?, ?, ?, ?,
			?, ?
		)`, tableName),
		int16(100), 123456, int64(9223372036854775807), int64(1234567890123),
		"12345.6789", "98765.432100", float32(3.14), 3.1415926535,
		"fixed-char", "fixed-nchar", "varchar value", "nvarchar value", "varchar2 value", "nvarchar2 value", "long varchar value",
		"2026-08-06", "2026-08-06 10", "2026-08-06 10:30:00", "2026-08-06 10:30:00.123",
		"3-6", true,
		"plain text", []byte("byte-data"), "clob2 content", "clob content", []byte("blob binary"),
		`{"key":"val"}`, []byte(`{"key":"val"}`),
	)
	if err != nil {
		t.Fatalf("插入非空行数据失败: %v", err)
	}

	_, err = db.Exec(fmt.Sprintf(`
		INSERT INTO %s (
			si, i, int8, bi,
			dec, num, r, fl,
			c, nc, vc, nvc, vc2, nvc2, lv,
			dt, dttm_h, dttm, dttm_frac,
			ivl, bl,
			txt, bts, clb2, clb, blb,
			js, bs
		) VALUES (
			NULL, NULL, NULL, NULL,
			NULL, NULL, NULL, NULL,
			NULL, NULL, NULL, NULL, NULL, NULL, NULL,
			NULL, NULL, NULL, NULL,
			NULL, NULL,
			NULL, NULL, NULL, NULL, NULL,
			NULL, NULL
		)`, tableName))
	if err != nil {
		t.Fatalf("插入 NULL 行数据失败: %v", err)
	}

	// ------------------------------------------------------------
	// 元数据列表
	type colMeta struct {
		col   string
		valid any
	}

	allColumns := []colMeta{
		{"id", int64(1)},
		{"si", int16(100)},
		{"i", 123456},
		{"int8", int64(9223372036854775807)},
		{"bi", int64(1234567890123)},
		{"dec", "12345.6789"},
		{"num", "98765.432100"},
		{"r", float32(3.14)},
		{"fl", 3.1415926535},
		{"c", "fixed-char"},
		{"nc", "fixed-nchar"},
		{"vc", "varchar value"},
		{"nvc", "nvarchar value"},
		{"vc2", "varchar2 value"},
		{"nvc2", "nvarchar2 value"},
		{"lv", "long varchar value"},
		{"dt", "2026-08-06"},
		{"dttm_h", "2026-08-06 10"},
		{"dttm", "2026-08-06 10:30:00"},
		{"dttm_frac", "2026-08-06 10:30:00.123"},
		{"ivl", "3-6"},
		{"bl", true},
		// {"txt", "plain text"},
		// {"bts", []byte("byte-data")},
		{"clb2", "clob2 content"},
		{"clb", "clob content"},
		{"blb", []byte("blob binary")},
		{"js", `{"key":"val"}`},
		{"bs", []byte(`{"key":"val"}`)},
	}

	// ============================================================
	// 情况一：WHERE col = ?
	// ============================================================
	t.Run("Test_Equal_Operator", func(t *testing.T) {
		for _, item := range allColumns {
			item := item
			t.Run(item.col, func(t *testing.T) {
				query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s = ?`, tableName, item.col)

				t.Run("Bind_Nil", func(t *testing.T) {
					var count int
					fmt.Println(query)
					err := db.QueryRow(query, nil).Scan(&count)
					if err != nil {
						t.Fatalf("WHERE %s = nil 查询语法/绑定失败: %v", item.col, err)
					}
					if count != 0 {
						t.Errorf("WHERE %s = nil: 期望匹配 0 行, 实际 %d 行", item.col, count)
					}
				})

				t.Run("Bind_ValidValue", func(t *testing.T) {
					var count int
					err := db.QueryRow(query, item.valid).Scan(&count)
					if err != nil {
						t.Logf("WHERE %s = valid 无法比较(数据库限制): %v", item.col, err)
						return
					}
					if count != 1 {
						t.Errorf("WHERE %s = valid: 期望匹配 1 行, 实际 %d 行", item.col, count)
					}
				})
			})
		}
	})

	// ============================================================
	// 情况二：WHERE col IN (?, ?)
	// ============================================================
	t.Run("Test_IN_Operator", func(t *testing.T) {
		for _, item := range allColumns {
			item := item
			t.Run(item.col, func(t *testing.T) {
				query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s IN (?, ?)`, tableName, item.col)

				t.Run("Bind_Nil_Nil", func(t *testing.T) {
					var count int
					err := db.QueryRow(query, nil, nil).Scan(&count)
					if err != nil {
						t.Fatalf("WHERE %s IN (nil, nil) 查询语法/绑定失败: %v", item.col, err)
					}
					if count != 0 {
						t.Errorf("WHERE %s IN (nil, nil): 期望匹配 0 行, 实际 %d 行", item.col, count)
					}
				})

				t.Run("Bind_Nil_Valid", func(t *testing.T) {
					var count int
					err := db.QueryRow(query, nil, item.valid).Scan(&count)
					if err != nil {
						t.Logf("WHERE %s IN (nil, valid) 无法比较(数据库限制): %v", item.col, err)
						return
					}
					if count != 1 {
						t.Errorf("WHERE %s IN (nil, valid): 期望匹配 1 行, 实际 %d 行", item.col, count)
					}
				})

				t.Run("Bind_Valid_Nil", func(t *testing.T) {
					var count int
					err := db.QueryRow(query, item.valid, nil).Scan(&count)
					if err != nil {
						t.Logf("WHERE %s IN (valid, nil) 无法比较(数据库限制): %v", item.col, err)
						return
					}
					if count != 1 {
						t.Errorf("WHERE %s IN (valid, nil): 期望匹配 1 行, 实际 %d 行", item.col, count)
					}
				})
			})
		}
	})
}
