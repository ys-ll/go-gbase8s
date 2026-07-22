//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"

	"gitee.com/GBase8s/go-gbase8s"
)

var (
	testQuery  = "SELECT tabname FROM systables WHERE tabid = 1"
	defaultDSN = fmt.Sprintf("gbase8s://gbasedbt:%s@192.168.139.83:9088/c11?PROTOCOL=onsoctcp&timeout=30s&wiretrace=false&DBDATE=Y4MD-&ParseTime=true", "gbasedbt123") //&wiretrace=true
	// defaultDSN = fmt.Sprintf("gbase8s://gbasedbt:%s@192.168.139.83:9086/x_my_frame?sqlmode=mysql&PROTOCOL=onsoctcp&timeout=30s&wiretrace=false&DBDATE=Y4MD-&ParseTime=true", "gbasedbt123")
	testDSN    string
	testConfig *gbase8s.Config
)

func init() {
	testDSN = os.Getenv("GBASE_DSN")
	if testDSN == "" {
		testDSN = defaultDSN
	}

	// var testConfig = &gbase8s.Config{
	// 	User:           "gbasedbt",
	// 	Passwd:         "gbasedbt123",
	// 	Addr:           "192.168.139.83:9088",
	// 	DBName:         "c11",
	// 	Sqlmode:        "oracle",
	// 	Protocol:       "onsoctcp",
	// 	GbasedbtServer: "G363_3X2_1_783c8d",
	// }
	testConfig = parseDSNToConfig(testDSN)

}

func parseDSNToConfig(dsn string) *gbase8s.Config {
	u, _ := url.Parse(dsn)
	q := u.Query()
	pwd, _ := u.User.Password()
	config := &gbase8s.Config{
		User:     u.User.Username(),
		Passwd:   pwd,
		Addr:     u.Host,
		DBName:   u.Path[1:],
		Protocol: q.Get("PROTOCOL"),
		Sqlmode:  q.Get("SQLMODE"),
	}
	if server := q.Get("GBASEDBTSERVER"); server != "" {
		config.GbasedbtServer = server
	}
	return config
}

func queryCurrentTime(t *testing.T, db *sql.DB) string {
	t.Helper()
	var now string
	if err := db.QueryRow(testQuery).Scan(&now); err != nil {
		t.Fatalf("query failed: %v", err)
	}
	return now
}

// 通过 DSN 字符串连接
func TestConnectByDSN(t *testing.T) {
	db, err := sql.Open("gbase8s", testDSN)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer db.Close()

	t.Log("current0:", queryCurrentTime(t, db))
}

// 通过 Config.FormatDSN 连接
func TestConnectByConfig(t *testing.T) {
	db, err := sql.Open("gbase8s", testConfig.FormatDSN())
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer db.Close()

	t.Log("current1:", queryCurrentTime(t, db))
}

// 通过 NewConnector 连接
func TestConnectByConnector(t *testing.T) {
	connector, err := gbase8s.NewConnector(testConfig)
	if err != nil {
		t.Fatalf("NewConnector failed: %v", err)
	}
	db := sql.OpenDB(connector)
	defer db.Close()

	t.Log("current2:", queryCurrentTime(t, db))
}

// NewConnector nil config 防御
func TestNewConnectorNilConfig(t *testing.T) {
	_, err := gbase8s.NewConnector(nil)
	if err == nil {
		t.Fatal("expected error for nil config, got nil")
	}
}
