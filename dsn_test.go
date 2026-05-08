// dsn_test.go
// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"os"
	"strings"
	"testing"
	"time"
)

// ────────────────────────────────────────────────────────────────────────────
// helpers
// ────────────────────────────────────────────────────────────────────────────

// writeTempSQLHostFile writes content to a temp file and returns its path.
// The caller is responsible for cleanup (use t.Cleanup).
func writeTempSQLHostFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "sqlhosts_*.cfg")
	if err != nil {
		t.Fatalf("createTemp: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("writeTempFile: %v", err)
	}
	return f.Name()
}

// ────────────────────────────────────────────────────────────────────────────
// NewConfig
// ────────────────────────────────────────────────────────────────────────────

func TestNewConfig_Defaults(t *testing.T) {
	cfg := NewConfig()

	if cfg.Sqlmode != defaultSqlmode {
		t.Errorf("Sqlmode: got %q, want %q", cfg.Sqlmode, defaultSqlmode)
	}
	if cfg.Timeout != 6*time.Second {
		t.Errorf("Timeout: got %v, want 6s", cfg.Timeout)
	}
	if cfg.ReadTimeout != 3*time.Second {
		t.Errorf("ReadTimeout: got %v, want 3s", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 3*time.Second {
		t.Errorf("WriteTimeout: got %v, want 3s", cfg.WriteTimeout)
	}
	if !cfg.ParseTime {
		t.Error("ParseTime: expected true by default")
	}
	if cfg.Params == nil {
		t.Error("Params: expected non-nil map")
	}
	if cfg.Logger == nil {
		t.Error("Logger: expected non-nil default logger")
	}
}

// ────────────────────────────────────────────────────────────────────────────
// ParseDSN — error cases
// ────────────────────────────────────────────────────────────────────────────

func TestParseDSN_EmptyString_ReturnsError(t *testing.T) {
	_, err := ParseDSN("")
	if err == nil {
		t.Fatal("expected error for empty DSN, got nil")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Errorf("error message should mention 'empty', got %q", err.Error())
	}
}

func TestParseDSN_InvalidParam_ReturnsError(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
	}{
		{"bad parsetime", "gbase8s://u:p@127.0.0.1:9086/db?parsetime=maybe"},
		{"bad timeout", "gbase8s://u:p@127.0.0.1:9086/db?timeout=notaduration"},
		{"bad readtimeout", "gbase8s://u:p@127.0.0.1:9086/db?readtimeout=xyz"},
		{"bad writetimeout", "gbase8s://u:p@127.0.0.1:9086/db?writetimeout=abc"},
		{"bad glog", "gbase8s://u:p@127.0.0.1:9086/db?glog=yes"},
		{"bad lockmodewait", "gbase8s://u:p@127.0.0.1:9086/db?lockmodewait=notanint"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseDSN(tc.dsn)
			if err == nil {
				t.Errorf("ParseDSN(%q): expected error, got nil", tc.dsn)
			}
		})
	}
}

// ────────────────────────────────────────────────────────────────────────────
// ParseDSN — success cases
// ────────────────────────────────────────────────────────────────────────────

func TestParseDSN_UserAndPassword(t *testing.T) {
	cfg, err := ParseDSN("gbase8s://alice:secret@127.0.0.1:9086/mydb?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "alice" {
		t.Errorf("User: got %q, want %q", cfg.User, "alice")
	}
	if cfg.Passwd != "secret" {
		t.Errorf("Passwd: got %q, want %q", cfg.Passwd, "secret")
	}
}

func TestParseDSN_NoPassword(t *testing.T) {
	cfg, err := ParseDSN("gbase8s://bob@127.0.0.1:9086/mydb?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "bob" {
		t.Errorf("User: got %q, want %q", cfg.User, "bob")
	}
	if cfg.Passwd != "" {
		t.Errorf("Passwd: expected empty, got %q", cfg.Passwd)
	}
}

func TestParseDSN_DBName(t *testing.T) {
	cfg, err := ParseDSN("gbase8s://u:p@127.0.0.1:9086/testdb?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DBName != "testdb" {
		t.Errorf("DBName: got %q, want %q", cfg.DBName, "testdb")
	}
}

func TestParseDSN_DefaultPort(t *testing.T) {
	// No port specified → defaultPort ("9086") should be used.
	cfg, err := ParseDSN("gbase8s://u:p@127.0.0.1/db?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(cfg.Addr, ":"+defaultPort) {
		t.Errorf("Addr: got %q, expected suffix :%s", cfg.Addr, defaultPort)
	}
}

func TestParseDSN_ExplicitPort(t *testing.T) {
	cfg, err := ParseDSN("gbase8s://u:p@10.0.0.1:9099/db?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(cfg.Addr, ":9099") {
		t.Errorf("Addr: got %q, want suffix :9099", cfg.Addr)
	}
}

func TestParseDSN_NoUserInfo(t *testing.T) {
	cfg, err := ParseDSN("gbase8s://127.0.0.1:9086/db?GBASEDBTSERVER=g")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "" || cfg.Passwd != "" {
		t.Errorf("expected empty User/Passwd, got %q/%q", cfg.User, cfg.Passwd)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// parseParams — individual keys
// ────────────────────────────────────────────────────────────────────────────

func mustParseParams(t *testing.T, params string) *Config {
	t.Helper()
	cfg := NewConfig()
	if err := parseParams(cfg, params); err != nil {
		t.Fatalf("parseParams(%q): unexpected error: %v", params, err)
	}
	return cfg
}

func TestParseParams_Sqlmode(t *testing.T) {
	cfg := mustParseParams(t, "sqlmode=mysql")
	if cfg.Sqlmode != "mysql" {
		t.Errorf("Sqlmode: got %q, want %q", cfg.Sqlmode, "mysql")
	}
	if cfg.Params["GBASE_DBACCESS_RUN_MODE"] != "mysql" {
		t.Errorf("GBASE_DBACCESS_RUN_MODE not set correctly: %v", cfg.Params)
	}
}

func TestParseParams_SqlmodeCaseInsensitiveKey(t *testing.T) {
	cfg := mustParseParams(t, "SQLMODE=mysql")
	if cfg.Sqlmode != "mysql" {
		t.Errorf("Sqlmode (uppercase key): got %q, want %q", cfg.Sqlmode, "mysql")
	}
}

func TestParseParams_Protocol(t *testing.T) {
	cfg := mustParseParams(t, "protocol=onsoctcp")
	if cfg.Protocol != "onsoctcp" {
		t.Errorf("Protocol: got %q, want %q", cfg.Protocol, "onsoctcp")
	}
}

func TestParseParams_GbasedbtServer(t *testing.T) {
	cfg := mustParseParams(t, "gbasedbtserver=gbase01")
	if cfg.GbasedbtServer != "gbase01" {
		t.Errorf("GbasedbtServer: got %q, want %q", cfg.GbasedbtServer, "gbase01")
	}
}

func TestParseParams_ParseTime_TrueAndFalse(t *testing.T) {
	for _, v := range []string{"true", "1", "TRUE", "True"} {
		cfg := mustParseParams(t, "parsetime="+v)
		if !cfg.ParseTime {
			t.Errorf("ParseTime(%q): expected true", v)
		}
	}
	for _, v := range []string{"false", "0", "FALSE", "False"} {
		cfg := mustParseParams(t, "parsetime="+v)
		if cfg.ParseTime {
			t.Errorf("ParseTime(%q): expected false", v)
		}
	}
}

func TestParseParams_ParseTime_Invalid(t *testing.T) {
	cfg := NewConfig()
	err := parseParams(cfg, "parsetime=yes")
	if err == nil {
		t.Error("expected error for invalid parsetime value, got nil")
	}
}

func TestParseParams_Timeout(t *testing.T) {
	cfg := mustParseParams(t, "timeout=10s")
	if cfg.Timeout != 10*time.Second {
		t.Errorf("Timeout: got %v, want 10s", cfg.Timeout)
	}
}

func TestParseParams_ReadTimeout(t *testing.T) {
	cfg := mustParseParams(t, "readtimeout=500ms")
	if cfg.ReadTimeout != 500*time.Millisecond {
		t.Errorf("ReadTimeout: got %v, want 500ms", cfg.ReadTimeout)
	}
}

func TestParseParams_WriteTimeout(t *testing.T) {
	cfg := mustParseParams(t, "writetimeout=2s")
	if cfg.WriteTimeout != 2*time.Second {
		t.Errorf("WriteTimeout: got %v, want 2s", cfg.WriteTimeout)
	}
}

func TestParseParams_Glog_TrueAndFalse(t *testing.T) {
	cfg := mustParseParams(t, "glog=true")
	if !cfg.EnableLog {
		t.Error("EnableLog: expected true")
	}
	cfg2 := mustParseParams(t, "glog=0")
	if cfg2.EnableLog {
		t.Error("EnableLog: expected false")
	}
}

func TestParseParams_Glog_Invalid(t *testing.T) {
	cfg := NewConfig()
	if err := parseParams(cfg, "glog=maybe"); err == nil {
		t.Error("expected error for invalid glog value, got nil")
	}
}

func TestParseParams_LockModeWait(t *testing.T) {
	cfg := mustParseParams(t, "lockmodewait=5")
	if cfg.LockModeWait != 5 {
		t.Errorf("LockModeWait: got %d, want 5", cfg.LockModeWait)
	}
}

func TestParseParams_LockModeWait_Invalid(t *testing.T) {
	cfg := NewConfig()
	if err := parseParams(cfg, "lockmodewait=abc"); err == nil {
		t.Error("expected error for non-integer lockmodewait, got nil")
	}
}

func TestParseParams_UnknownKey_StoredUppercase(t *testing.T) {
	cfg := mustParseParams(t, "client_locale=en_US")
	if cfg.Params["CLIENT_LOCALE"] != "en_US" {
		t.Errorf("unknown key not stored uppercase: %v", cfg.Params)
	}
}

func TestParseParams_MissingEquals_Skipped(t *testing.T) {
	// A fragment without "=" should be silently skipped, not error.
	cfg := mustParseParams(t, "nodatahere&timeout=1s")
	if cfg.Timeout != 1*time.Second {
		t.Errorf("Timeout after malformed fragment: got %v, want 1s", cfg.Timeout)
	}
}

func TestParseParams_MultipleParams(t *testing.T) {
	cfg := mustParseParams(t, "sqlmode=mysql&timeout=4s&glog=true&lockmodewait=3")
	if cfg.Sqlmode != "mysql" {
		t.Errorf("Sqlmode: got %q", cfg.Sqlmode)
	}
	if cfg.Timeout != 4*time.Second {
		t.Errorf("Timeout: got %v", cfg.Timeout)
	}
	if !cfg.EnableLog {
		t.Error("EnableLog: expected true")
	}
	if cfg.LockModeWait != 3 {
		t.Errorf("LockModeWait: got %d", cfg.LockModeWait)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Config.Clone
// ────────────────────────────────────────────────────────────────────────────

func TestClone_IsShallowCopyOfScalars(t *testing.T) {
	orig := NewConfig()
	orig.User = "alice"
	orig.Passwd = "pw"
	orig.DBName = "db"
	orig.Timeout = 10 * time.Second

	cp := orig.Clone()

	if cp.User != orig.User {
		t.Errorf("User: got %q, want %q", cp.User, orig.User)
	}
	if cp.Timeout != orig.Timeout {
		t.Errorf("Timeout: got %v, want %v", cp.Timeout, orig.Timeout)
	}
}

func TestClone_ParamsAreDeepCopied(t *testing.T) {
	orig := NewConfig()
	orig.Params["KEY"] = "value"

	cp := orig.Clone()
	cp.Params["KEY"] = "mutated"

	if orig.Params["KEY"] != "value" {
		t.Error("Clone did not deep-copy Params: original was mutated")
	}
}

func TestClone_NewParamInClone_DoesNotAffectOriginal(t *testing.T) {
	orig := NewConfig()
	cp := orig.Clone()
	cp.Params["NEW"] = "new"

	if _, exists := orig.Params["NEW"]; exists {
		t.Error("adding to Clone's Params leaked into original")
	}
}

func TestClone_NilLogger_FallsBackToDefault(t *testing.T) {
	orig := NewConfig()
	orig.Logger = nil

	cp := orig.Clone()
	if cp.Logger == nil {
		t.Error("Clone should set Logger to defaultLogger when original is nil")
	}
}

func TestClone_OriginalAndCloneAreDistinctPointers(t *testing.T) {
	orig := NewConfig()
	cp := orig.Clone()
	if orig == cp {
		t.Error("Clone returned the same pointer as original")
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Config.FormatDSN
// ────────────────────────────────────────────────────────────────────────────

func TestFormatDSN_SchemePrefix(t *testing.T) {
	cfg := NewConfig()
	dsn := cfg.FormatDSN()
	if !strings.HasPrefix(dsn, "gbase8s://") {
		t.Errorf("FormatDSN: expected prefix 'gbase8s://', got %q", dsn)
	}
}

func TestFormatDSN_IncludesUserAndPassword(t *testing.T) {
	cfg := NewConfig()
	cfg.User = "alice"
	cfg.Passwd = "pw"
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "alice:pw@") {
		t.Errorf("FormatDSN: expected 'alice:pw@' in %q", dsn)
	}
}

func TestFormatDSN_NoPasswordOmitsColon(t *testing.T) {
	cfg := NewConfig()
	cfg.User = "bob"
	cfg.Passwd = ""
	dsn := cfg.FormatDSN()
	if strings.Contains(dsn, "bob:@") {
		t.Errorf("FormatDSN: should not include 'bob:@' when no password, got %q", dsn)
	}
	if !strings.Contains(dsn, "bob@") {
		t.Errorf("FormatDSN: expected 'bob@' in %q", dsn)
	}
}

func TestFormatDSN_IncludesAddr(t *testing.T) {
	cfg := NewConfig()
	cfg.Addr = "10.0.0.1:9086"
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "10.0.0.1:9086") {
		t.Errorf("FormatDSN: expected addr in %q", dsn)
	}
}

func TestFormatDSN_IncludesDBName(t *testing.T) {
	cfg := NewConfig()
	cfg.DBName = "mydb"
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "/mydb") {
		t.Errorf("FormatDSN: expected '/mydb' in %q", dsn)
	}
}

func TestFormatDSN_IncludesTimeout(t *testing.T) {
	cfg := NewConfig()
	cfg.Timeout = 8 * time.Second
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "timeout=8s") {
		t.Errorf("FormatDSN: expected 'timeout=8s' in %q", dsn)
	}
}

func TestFormatDSN_LockModeWait_OmittedWhenZero(t *testing.T) {
	cfg := NewConfig()
	cfg.LockModeWait = 0
	dsn := cfg.FormatDSN()
	if strings.Contains(dsn, "lockModeWait") {
		t.Errorf("FormatDSN: lockModeWait should be omitted when 0, got %q", dsn)
	}
}

func TestFormatDSN_LockModeWait_IncludedWhenNonZero(t *testing.T) {
	cfg := NewConfig()
	cfg.LockModeWait = 7
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "lockModeWait=7") {
		t.Errorf("FormatDSN: expected 'lockModeWait=7' in %q", dsn)
	}
}

func TestFormatDSN_ExtraParams_Included(t *testing.T) {
	cfg := NewConfig()
	cfg.Params["CLIENT_LOCALE"] = "en_US"
	dsn := cfg.FormatDSN()
	if !strings.Contains(dsn, "CLIENT_LOCALE=en_US") {
		t.Errorf("FormatDSN: expected extra param in %q", dsn)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// parseSQLHostFile
// ────────────────────────────────────────────────────────────────────────────

func TestParseSQLHostFile_ValidLine(t *testing.T) {
	content := "gbase01 onsoctcp 192.168.1.10 9089\n"
	path := writeTempSQLHostFile(t, content)

	srv, proto, host, port, err := parseSQLHostFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srv != "gbase01" {
		t.Errorf("servername: got %q, want %q", srv, "gbase01")
	}
	if proto != "onsoctcp" {
		t.Errorf("protocol: got %q, want %q", proto, "onsoctcp")
	}
	if host != "192.168.1.10" {
		t.Errorf("host: got %q, want %q", host, "192.168.1.10")
	}
	if port != "9089" {
		t.Errorf("port: got %q, want %q", port, "9089")
	}
}

func TestParseSQLHostFile_SkipsComments(t *testing.T) {
	content := "# this is a comment\n# another comment\ngbase02 onsoctcp 10.0.0.1 9090\n"
	path := writeTempSQLHostFile(t, content)

	srv, _, host, port, err := parseSQLHostFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srv != "gbase02" || host != "10.0.0.1" || port != "9090" {
		t.Errorf("unexpected parsed values: srv=%q host=%q port=%q", srv, host, port)
	}
}

func TestParseSQLHostFile_SkipsBlankLines(t *testing.T) {
	content := "\n\n\ngbase03 onsoctcp 172.16.0.1 9091\n"
	path := writeTempSQLHostFile(t, content)

	srv, _, _, _, err := parseSQLHostFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srv != "gbase03" {
		t.Errorf("servername: got %q, want %q", srv, "gbase03")
	}
}

func TestParseSQLHostFile_ReturnsFirstValidLine(t *testing.T) {
	content := "first  onsoctcp 1.1.1.1 9001\nsecond onsoctcp 2.2.2.2 9002\n"
	path := writeTempSQLHostFile(t, content)

	srv, _, host, port, err := parseSQLHostFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srv != "first" || host != "1.1.1.1" || port != "9001" {
		t.Errorf("expected first valid line, got srv=%q host=%q port=%q", srv, host, port)
	}
}

func TestParseSQLHostFile_EmptyFile_ReturnsError(t *testing.T) {
	path := writeTempSQLHostFile(t, "")
	_, _, _, _, err := parseSQLHostFile(path)
	if err == nil {
		t.Error("expected error for empty file, got nil")
	}
}

func TestParseSQLHostFile_OnlyComments_ReturnsError(t *testing.T) {
	path := writeTempSQLHostFile(t, "# just a comment\n# another\n")
	_, _, _, _, err := parseSQLHostFile(path)
	if err == nil {
		t.Error("expected error when no valid host line, got nil")
	}
}

func TestParseSQLHostFile_ShortLine_Skipped(t *testing.T) {
	// Lines with fewer than 4 fields should be skipped.
	content := "gbase01 onsoctcp\ngbase02 onsoctcp 10.0.0.1 9090\n"
	path := writeTempSQLHostFile(t, content)

	srv, _, _, _, err := parseSQLHostFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srv != "gbase02" {
		t.Errorf("expected skip of short line, got srv=%q", srv)
	}
}

func TestParseSQLHostFile_NonExistentFile_ReturnsError(t *testing.T) {
	_, _, _, _, err := parseSQLHostFile("/nonexistent/path/sqlhosts.cfg")
	if err == nil {
		t.Error("expected error for non-existent file, got nil")
	}
}

// ────────────────────────────────────────────────────────────────────────────
// ParseDSN + SqlHostFile integration
// ────────────────────────────────────────────────────────────────────────────

func TestParseDSN_WithSqlHostFile_SetsAddr(t *testing.T) {
	content := "gbase01 onsoctcp 192.168.10.1 9089\n"
	path := writeTempSQLHostFile(t, content)

	dsn := "gbase8s://user:pw@/mydb?sqlhostfile=" + path
	cfg, err := ParseDSN(dsn)
	if err != nil {
		t.Fatalf("ParseDSN with sqlhostfile: unexpected error: %v", err)
	}
	if !strings.Contains(cfg.Addr, "192.168.10.1") {
		t.Errorf("Addr: expected 192.168.10.1, got %q", cfg.Addr)
	}
	if !strings.Contains(cfg.Addr, "9089") {
		t.Errorf("Addr: expected port 9089, got %q", cfg.Addr)
	}
	if cfg.GbasedbtServer != "gbase01" {
		t.Errorf("GbasedbtServer: got %q, want %q", cfg.GbasedbtServer, "gbase01")
	}
	if cfg.Protocol != "onsoctcp" {
		t.Errorf("Protocol: got %q, want %q", cfg.Protocol, "onsoctcp")
	}
}

func TestParseDSN_WithSqlHostFile_NotFound_ReturnsError(t *testing.T) {
	dsn := "gbase8s://u:p@/db?sqlhostfile=/no/such/file.cfg"
	_, err := ParseDSN(dsn)
	if err == nil {
		t.Error("expected error for missing sqlhostfile, got nil")
	}
}
