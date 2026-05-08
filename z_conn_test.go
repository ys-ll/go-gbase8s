package gbase8s_test

import (
	"database/sql"
	"testing"

	"gitee.com/GBase8s/go-gbase8s"
)

const (
	testDSN   = "gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&glog=false&DBDATE=Y4MD-&ParseTime=true"
	testQuery = "SELECT CURRENT FROM systables WHERE tabid = 1"
)

var testConfig = &gbase8s.Config{
	User:           "gbasedbt",
	Passwd:         "gbasedbt123",
	Addr:           "192.168.139.83:9088",
	DBName:         "c11",
	Sqlmode:        "oracle",
	Protocol:       "onsoctcp",
	GbasedbtServer: "G363_3X2_1_783c8d",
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

	t.Log("current:", queryCurrentTime(t, db))
}

// 通过 Config.FormatDSN 连接
func TestConnectByConfig(t *testing.T) {
	db, err := sql.Open("gbase8s", testConfig.FormatDSN())
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer db.Close()

	t.Log("current:", queryCurrentTime(t, db))
}

// 通过 NewConnector 连接
func TestConnectByConnector(t *testing.T) {
	connector, err := gbase8s.NewConnector(testConfig)
	if err != nil {
		t.Fatalf("NewConnector failed: %v", err)
	}
	db := sql.OpenDB(connector)
	defer db.Close()

	t.Log("current:", queryCurrentTime(t, db))
}

// NewConnector nil config 防御
func TestNewConnectorNilConfig(t *testing.T) {
	_, err := gbase8s.NewConnector(nil)
	if err == nil {
		t.Fatal("expected error for nil config, got nil")
	}
}
