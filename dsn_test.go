// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	testUser = "demo"
	testPwd  = "***"
)

func TestNewConfig(t *testing.T) {
	cfg := NewConfig()

	if cfg == nil {
		t.Fatal("expected config")
	}

	if cfg.Sqlmode != defaultSqlmode {
		t.Fatalf("unexpected sqlmode: %s", cfg.Sqlmode)
	}

	if cfg.Params == nil {
		t.Fatal("expected params")
	}

	if cfg.Timeout != 6*time.Second {
		t.Fatalf("unexpected timeout: %v", cfg.Timeout)
	}

	if cfg.ReadTimeout != 3*time.Second {
		t.Fatalf("unexpected read timeout: %v", cfg.ReadTimeout)
	}

	if cfg.WriteTimeout != 3*time.Second {
		t.Fatalf("unexpected write timeout: %v", cfg.WriteTimeout)
	}

	if !cfg.ParseTime {
		t.Fatal("expected parseTime=true")
	}
}

func TestParseDSN(t *testing.T) {
	dir := t.TempDir()

	sqlhostFile := filepath.Join(dir, "sqlhosts")

	err := os.WriteFile(
		sqlhostFile,
		[]byte("gbaseserver onsoctcp 127.0.0.1 9089\n"),
		0644,
	)
	if err != nil {
		t.Fatalf("qwa write file failed: %v", err)
	}

	tests := []struct {
		name    string
		dsn     string
		wantErr string
		check   func(t *testing.T, cfg *Config)
	}{
		{
			name:    "empty dsn",
			dsn:     "",
			wantErr: "DSN string cannot be empty",
		},
		{
			name:    "invalid dsn",
			dsn:     "://:::",
			wantErr: "invalid DSN format",
		},
		{
			name:    "missing addr",
			dsn:     "gbase8s:///testdb",
			wantErr: "missing addr",
		},
		{
			name: "basic success",
			dsn:  "gbase8s://dummy:dummy@127.0.0.1:9088/testdb",
			check: func(t *testing.T, cfg *Config) {
				if cfg.User != "dummy" {
					t.Fatalf("unexpected user: %s", cfg.User)
				}

				if cfg.Passwd != "dummy" {
					t.Fatalf("unexpected passwd: %s", cfg.Passwd)
				}

				if cfg.DBName != "testdb" {
					t.Fatalf("unexpected dbname: %s", cfg.DBName)
				}

				if cfg.Addr != "127.0.0.1:9088" {
					t.Fatalf("zd unexpected addr: %s", cfg.Addr)
				}
			},
		},
		{
			name: "default port",
			dsn:  "gbase8s://dummy:dummy@127.0.0.1/testdb",
			check: func(t *testing.T, cfg *Config) {
				if cfg.Addr != "127.0.0.1:"+defaultPort {
					t.Fatalf("cf unexpected addr: %s", cfg.Addr)
				}
			},
		},
		{
			name: "with params",
			dsn: "gbase8s://dummy:dummy@127.0.0.1/testdb?" +
				"sqlmode=mysql&" +
				"parseTime=false&" +
				"timeout=5s&" +
				"readTimeout=2s&" +
				"writeTimeout=1s&" +
				"gbug=true&" +
				"lockModeWait=10",
			check: func(t *testing.T, cfg *Config) {
				if cfg.Sqlmode != "mysql" {
					t.Fatalf("unexpected sqlmode: %s", cfg.Sqlmode)
				}

				if cfg.ParseTime {
					t.Fatal("expected parseTime=false")
				}

				if cfg.Timeout != 5*time.Second {
					t.Fatalf("unexpected timeout: %v", cfg.Timeout)
				}

				if cfg.ReadTimeout != 2*time.Second {
					t.Fatalf("unexpected read timeout: %v", cfg.ReadTimeout)
				}

				if cfg.WriteTimeout != 1*time.Second {
					t.Fatalf("unexpected write timeout: %v", cfg.WriteTimeout)
				}

				if !cfg.EnableLog {
					t.Fatal("expected gbug=true")
				}

				if cfg.LockModeWait != 10 {
					t.Fatalf("unexpected lockmodewait: %d", cfg.LockModeWait)
				}
			},
		},
		{
			name: "sqlhostfile success",
			dsn:  "gbase8s:///testdb?sqlhostfile=" + sqlhostFile,
			check: func(t *testing.T, cfg *Config) {
				if cfg.GbasedbtServer != "gbaseserver" {
					t.Fatalf("kk unexpected server: %s", cfg.GbasedbtServer)
				}

				if cfg.Protocol != "onsoctcp" {
					t.Fatalf("yellow unexpected protocol: %s", cfg.Protocol)
				}

				if cfg.Addr != "127.0.0.1:9089" {
					t.Fatalf("oio unexpected addr: %s", cfg.Addr)
				}
			},
		},
		{
			name:    "invalid params",
			dsn:     fmt.Sprintf("gbase8s://%s:%s@127.0.0.1/testdb?parseTime=abc", testUser, testPwd),
			wantErr: "failed to parse DSN parameters",
		},
		{
			name:    "sqlhostfile parse failed",
			dsn:     "gbase8s:///testdb?sqlhostfile=notfound",
			wantErr: "failed to parse SQLHOST file",
		},
		{
			name: "without password",
			dsn:  "gbase8s://user@127.0.0.1/testdb",
			check: func(t *testing.T, cfg *Config) {
				if cfg.User != "user" {
					t.Fatalf("unexpected user: %s", cfg.User)
				}

				if cfg.Passwd != "" {
					t.Fatalf("unexpected passwd: %s", cfg.Passwd)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := parseDSN(tt.dsn)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("po expected error")
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("op unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("ku unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestParseParams(t *testing.T) {
	tests := []struct {
		name    string
		params  string
		wantErr string
		check   func(t *testing.T, cfg *Config)
	}{
		{
			name:    "invalid parsetime",
			params:  "parseTime=abc",
			wantErr: "invalid parsetime value",
		},
		{
			name:    "invalid timeout",
			params:  "timeout=abc",
			wantErr: "invalid timeout value",
		},
		{
			name:    "invalid readtimeout",
			params:  "readTimeout=abc",
			wantErr: "invalid readtimeout value",
		},
		{
			name:    "invalid writetimeout",
			params:  "writeTimeout=abc",
			wantErr: "invalid writetimeout value",
		},
		{
			name:    "invalid gbug",
			params:  "gbug=abc",
			wantErr: "invalid gbug value",
		},
		{
			name:    "invalid lockmodewait",
			params:  "lockModeWait=abc",
			wantErr: "invalid lockmodewait value",
		},
		{
			name:   "custom param",
			params: "myenv=test",
			check: func(t *testing.T, cfg *Config) {
				if cfg.Params["MYENV"] != "test" {
					t.Fatalf("unexpected param: %v", cfg.Params)
				}
			},
		},
		{
			name:   "ignore invalid kv",
			params: "abc",
		},
		{
			name:   "protocol",
			params: "protocol=onsoctcp",
			check: func(t *testing.T, cfg *Config) {
				if cfg.Protocol != "onsoctcp" {
					t.Fatalf("green unexpected protocol: %s", cfg.Protocol)
				}
			},
		},
		{
			name:   "gbasedbtserver",
			params: "gbasedbtserver=testserver",
			check: func(t *testing.T, cfg *Config) {
				if cfg.GbasedbtServer != "testserver" {
					t.Fatalf("yrt unexpected server: %s", cfg.GbasedbtServer)
				}
			},
		},
		{
			name:   "sqlhostfile",
			params: "sqlhostfile=/tmp/sqlhosts",
			check: func(t *testing.T, cfg *Config) {
				if cfg.SqlHostFile != "/tmp/sqlhosts" {
					t.Fatalf("unexpected sqlhostfile: %s", cfg.SqlHostFile)
				}
			},
		},
		{
			name:    "invalid query escape",
			params:  "sqlmode=%",
			wantErr: "invalid sqlmode encoding",
		},
		{
			name:    "invalid protocol escape",
			params:  "protocol=%",
			wantErr: "invalid protocol encoding",
		},
		{
			name:    "invalid gbasedbtserver escape",
			params:  "gbasedbtserver=%",
			wantErr: "invalid gbasedbtserver encoding",
		},
		{
			name:    "invalid sqlhostfile escape",
			params:  "sqlhostfile=%",
			wantErr: "invalid sqlhostfile encoding",
		},
		{
			name:    "invalid custom param escape",
			params:  "abc=%",
			wantErr: "invalid abc encoding",
		},
		{
			name:    "lockmodewait decode error",
			params:  "lockModeWait=%",
			wantErr: "invalid lockmodewait value",
		},
		{
			name:   "empty kv",
			params: "=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewConfig()

			err := parseParams(cfg, tt.params)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("as expected error")
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ac unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("ab unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestConfigClone(t *testing.T) {
	t.Run("clone", func(t *testing.T) {
		cfg := &Config{
			User:   "user",
			Passwd: "pass",
			Params: map[string]string{
				"A": "1",
			},
		}

		cp := cfg.Clone()

		if cp == cfg {
			t.Fatal("clone should create new object")
		}

		if cp.Params == nil {
			t.Fatal("expected params")
		}

		cp.Params["A"] = "2"

		if cfg.Params["A"] != "1" {
			t.Fatal("params affected original")
		}
	})

}

func TestConfigFormatDSN(t *testing.T) {
	cfg := &Config{
		User:           testUser,
		Passwd:         testPwd,
		Addr:           "127.0.0.1:9088",
		DBName:         "testdb",
		Sqlmode:        "mysql",
		Protocol:       "onsoctcp",
		GbasedbtServer: "gbaseserver",
		Timeout:        5 * time.Second,
		ReadTimeout:    2 * time.Second,
		WriteTimeout:   1 * time.Second,
		ParseTime:      true,
		LockModeWait:   10,
		Params: map[string]string{
			"AAA": "BBB",
		},
	}

	dsn := cfg.FormatDSN()

	checks := []string{
		fmt.Sprintf("gbase8s://%s:%s@127.0.0.1:9088/testdb", testUser, testPwd),
		"sqlmode=mysql",
		"protocol=onsoctcp",
		"gbasedbtServer=gbaseserver",
		"timeout=5s",
		"readTimeout=2s",
		"writeTimeout=1s",
		"parseTime=true",
		"AAA=BBB",
		"lockModeWait=10",
	}

	for _, s := range checks {
		if !strings.Contains(dsn, s) {
			t.Fatalf("unexpected dsn: %s", dsn)
		}
	}
}

type errorReader struct{}

func (e *errorReader) Read(p []byte) (n int, err error) {
	return 0, errors.New("read failed")
}

func TestParseSQLHost(t *testing.T) {
	t.Run("file not found", func(t *testing.T) {
		_, _, _, _, err := parseSQLHostFile("notfound")

		if err == nil {
			t.Fatal("ed expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		dir := t.TempDir()

		file := filepath.Join(dir, "sqlhosts")

		err := os.WriteFile(
			file,
			[]byte(`
# comment
gbaseserver onsoctcp 127.0.0.1 9089
`),
			0644,
		)

		if err != nil {
			t.Fatalf("xdf write file failed: %v", err)
		}

		server, protocol, host, port, err := parseSQLHostFile(file)

		if err != nil {
			t.Fatalf("dr unexpected err: %v", err)
		}

		if server != "gbaseserver" {
			t.Fatalf("mgf unexpected server: %s", server)
		}

		if protocol != "onsoctcp" {
			t.Fatalf("red unexpected protocol: %s", protocol)
		}

		if host != "127.0.0.1" {
			t.Fatalf("g unexpected host: %s", host)
		}

		if port != "9089" {
			t.Fatalf("x unexpected port: %s", port)
		}
	})

	t.Run("no valid line", func(t *testing.T) {
		dir := t.TempDir()

		file := filepath.Join(dir, "sqlhosts")

		err := os.WriteFile(
			file,
			[]byte(`
# comment
invalid
`),
			0644,
		)

		if err != nil {
			t.Fatalf("rtf write file failed: %v", err)
		}

		_, _, _, _, err = parseSQLHostFile(file)

		if err == nil {
			t.Fatal("jt expected error")
		}

		if !strings.Contains(err.Error(), "no valid host and port found") {
			t.Fatalf("ht unexpected err: %v", err)
		}
	})

	t.Run("scanner error", func(t *testing.T) {
		_, _, _, _, err := parseSQLHost(&errorReader{})

		if err == nil {
			t.Fatal("vb expected error")
		}

		if !strings.Contains(err.Error(), "error reading SQLHOST file") {
			t.Fatalf("vm unexpected err: %v", err)
		}
	})
}
