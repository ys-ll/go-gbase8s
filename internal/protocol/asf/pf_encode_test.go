// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

import (
	"bytes"
	"os"
	"testing"
)

func TestPFEncodeReq(t *testing.T) {
	pf := &PF{
		Name:    "user1",
		Pwd:     "pass1",
		SrvName: "gbasesrv",
		DBName:  "testdb",
		Params: map[string]string{
			"CLIENT_LOCALE": "zh_CN.utf8",
			"DB_LOCALE":     "zh_CN.utf8",
		},
	}

	data, err := pf.EncodeReq()
	if err != nil {
		t.Fatalf("EncodeReq failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected encoded data, got empty")
	}

	if !bytes.Contains(data, []byte("user1")) {
		t.Fatal("encoded data missing username")
	}

	if !bytes.Contains(data, []byte("pass1")) {
		t.Fatal("encoded data missing password")
	}

	if !bytes.Contains(data, []byte("gbasesrv")) {
		t.Fatal("encoded data missing server name")
	}

	if !bytes.Contains(data, []byte("testdb")) {
		t.Fatal("encoded data missing database name")
	}

	if !bytes.Contains(data, []byte("CLIENT_LOCALE")) {
		t.Fatal("encoded data missing CLIENT_LOCALE")
	}

	if !bytes.Contains(data, []byte("DB_LOCALE")) {
		t.Fatal("encoded data missing DB_LOCALE")
	}
}

func TestSetAssoc(t *testing.T) {
	var buf bytes.Buffer

	err := setAssoc(&buf)
	if err != nil {
		t.Fatalf("setAssoc failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatal("expected data written")
	}
}

func TestSetAscBinary(t *testing.T) {
	var buf bytes.Buffer

	err := setAscBinary(&buf)
	if err != nil {
		t.Fatalf("setAscBinary failed: %v", err)
	}

	data := buf.Bytes()

	if len(data) == 0 {
		t.Fatal("expected encoded binary data")
	}

	if !bytes.Contains(data, []byte(FLTTYPE)) {
		t.Fatalf("expected FLTTYPE %q in output", FLTTYPE)
	}
}

func TestSetAscBparms(t *testing.T) {
	var buf bytes.Buffer

	err := setAscBparms(&buf, "userx", "pwdx")
	if err != nil {
		t.Fatalf("setAscBparms failed: %v", err)
	}

	data := buf.Bytes()

	if !bytes.Contains(data, []byte("userx")) {
		t.Fatal("expected username in encoded data")
	}

	if !bytes.Contains(data, []byte("pwdx")) {
		t.Fatal("expected password in encoded data")
	}

	if !bytes.Contains(data, []byte(applName)) {
		t.Fatal("expected applName in encoded data")
	}
}

func TestSetAscInitReq(t *testing.T) {
	var buf bytes.Buffer

	err := setAscInitReq(&buf, "srv1", "db1")
	if err != nil {
		t.Fatalf("setAscInitReq failed: %v", err)
	}

	data := buf.Bytes()

	if !bytes.Contains(data, []byte("srv1")) {
		t.Fatal("expected server name in encoded data")
	}

	if !bytes.Contains(data, []byte("db1")) {
		t.Fatal("expected database name in encoded data")
	}
}

func TestSetAscEnv(t *testing.T) {
	var buf bytes.Buffer

	envs := map[string]string{
		"A": "1",
		"B": "2",
	}

	err := setAscEnv(&buf, envs)
	if err != nil {
		t.Fatalf("setAscEnv failed: %v", err)
	}

	data := buf.Bytes()

	if !bytes.Contains(data, []byte("A")) {
		t.Fatal("expected env key A")
	}

	if !bytes.Contains(data, []byte("1")) {
		t.Fatal("expected env value 1")
	}

	if !bytes.Contains(data, []byte("B")) {
		t.Fatal("expected env key B")
	}

	if !bytes.Contains(data, []byte("2")) {
		t.Fatal("expected env value 2")
	}
}

func TestSetAscEnvEmpty(t *testing.T) {
	var buf bytes.Buffer

	err := setAscEnv(&buf, map[string]string{})
	if err != nil {
		t.Fatalf("setAscEnv empty failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatal("expected encoded env header")
	}
}

func TestSetAscProc(t *testing.T) {
	var buf bytes.Buffer

	err := setAscProc(&buf)
	if err != nil {
		t.Fatalf("setAscProc failed: %v", err)
	}

	data := buf.Bytes()

	if len(data) == 0 {
		t.Fatal("expected encoded process data")
	}

	if !bytes.Contains(data, []byte(os.Args[0])) {
		t.Fatal("expected program name in encoded data")
	}
}
