// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSqlmode = "gbase"
	defaultPort    = "9088"
)

type Config struct {
	User         string
	Passwd       string
	Addr         string // ip:port
	SqlHostFile  string
	DBName       string
	Params       map[string]string
	Timeout      time.Duration // Dial timeout
	ReadTimeout  time.Duration // I/O read timeout
	WriteTimeout time.Duration // I/O write timeout

	Sqlmode        string
	Protocol       string
	GbasedbtServer string
	LockModeWait   int

	// boolean fields
	ParseTime bool
	WireTrace bool
	Loc       *time.Location

	TLSConfig *tls.Config // nil 表示不用 TLS，仅支持gbase8s.NewConnector(cfg); sql.OpenDB(connector)
}

func NewConfig() *Config {
	cfg := &Config{
		Sqlmode:      defaultSqlmode,
		Params:       make(map[string]string),
		Timeout:      6 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		ParseTime:    true,
		Loc:          time.UTC,
	}
	return cfg
}

func parseDSN(dsn string) (cfg *Config, err error) {
	if dsn == "" {
		return nil, fmt.Errorf("%w: string cannot be empty", ErrInvalidDSN)
	}
	cfg = NewConfig()
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, fmt.Errorf("%w: parse URL failed: %v", ErrInvalidDSN, err)
	}

	if u.User != nil {
		cfg.User = u.User.Username()
		if pass, set := u.User.Password(); set {
			cfg.Passwd = pass
		}
	}

	cfg.DBName = strings.TrimPrefix(u.Path, "/")

	if u.RawQuery != "" {
		if err := parseParams(cfg, u.RawQuery); err != nil {
			return nil, err
		}
	}

	if cfg.SqlHostFile != "" {
		servername, protocol, host, port, err := parseSQLHostFile(cfg.SqlHostFile)
		if err != nil {
			return nil, err
		}
		cfg.GbasedbtServer = servername
		cfg.Protocol = protocol
		cfg.Addr = net.JoinHostPort(host, port)
	} else if u.Host != "" {
		host, port := u.Hostname(), u.Port()
		if port == "" {
			port = defaultPort
		}
		cfg.Addr = net.JoinHostPort(host, port)
	}
	if cfg.Addr == "" {
		return nil, fmt.Errorf("%w: missing target address (host:port or SQLHOST file)", ErrInvalidDSN)
	}
	return
}

func parseParams(cfg *Config, params string) (err error) {
	for _, v := range strings.Split(params, "&") {
		key, value, found := strings.Cut(v, "=")
		if !found {
			continue
		}

		// key为了兼容 不区分大小写
		lowKey := strings.ToLower(key)
		switch lowKey {
		case "sqlmode":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'sqlmode' failed: %v", ErrInvalidDSNParam, err)
			}
			cfg.Sqlmode = name
			cfg.Params["GBASE_DBACCESS_RUN_MODE"] = name // export GBASE_DBACCESS_RUN_MODE=mysql
		case "protocol":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'protocol' failed: %v", ErrInvalidDSNParam, err)
			}
			cfg.Protocol = name
		case "gbasedbtserver":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'gbasedbtserver' failed: %v", ErrInvalidDSNParam, err)
			}
			cfg.GbasedbtServer = name
		case "sqlhostfile":
			hostFile, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'sqlhostfile' failed: %v", ErrInvalidDSNParam, err)
			}
			cfg.SqlHostFile = hostFile
		case "parsetime":
			var isBool bool
			cfg.ParseTime, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("%w: invalid 'parseTime' value %q (expected true/false/1/0)", ErrInvalidDSNParam, value)
			}
		case "loc":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'loc' failed: %v", ErrInvalidDSNParam, err)
			}
			loc, err := time.LoadLocation(name)
			if err != nil {
				return fmt.Errorf("invalid loc %q: %w", name, err)
			}
			cfg.Loc = loc
		case "timeout":
			cfg.Timeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("%w: invalid 'timeout' duration %q: %v", ErrInvalidDSNParam, value, err)
			}
		case "readtimeout":
			cfg.ReadTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("%w: invalid 'readTimeout' duration %q: %v", ErrInvalidDSNParam, value, err)
			}
		case "writetimeout":
			cfg.WriteTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("%w: invalid 'writeTimeout' duration %q: %v", ErrInvalidDSNParam, value, err)
			}
		case "wiretrace":
			var isBool bool
			cfg.WireTrace, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("%w: invalid 'wiretrace' value %q (expected true/false/1/0)", ErrInvalidDSNParam, value)
			}
		case "lockmodewait":
			lockdecoded, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape 'lockModeWait' failed: %v", ErrInvalidDSNParam, err)
			}
			cfg.LockModeWait, err = strconv.Atoi(lockdecoded)
			if err != nil {
				return fmt.Errorf("%w: invalid 'lockModeWait' integer %q: %v", ErrInvalidDSNParam, value, err)
			}
		default: // 环境变量 默认大写
			val, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("%w: unescape custom parameter %q failed: %v", ErrInvalidDSNParam, key, err)
			}
			key = strings.ToUpper(key)
			cfg.Params[key] = val
		}
	}
	return
}

func (cfg *Config) Clone() *Config {
	cp := *cfg
	if cfg.Params != nil {
		cp.Params = make(map[string]string, len(cfg.Params))
		for k, v := range cfg.Params {
			cp.Params[k] = v
		}
	}
	return &cp
}

func (cfg *Config) FormatDSN() string {
	var sb strings.Builder
	sb.WriteString("gbase8s://")
	if cfg.User != "" {
		sb.WriteString(cfg.User)
		if cfg.Passwd != "" {
			sb.WriteString(":")
			sb.WriteString(cfg.Passwd)
		}
		sb.WriteString("@")
	}

	if cfg.Addr != "" {
		sb.WriteString(cfg.Addr)
	}

	sb.WriteString("/")
	sb.WriteString(cfg.DBName)

	params := make([]string, 0)
	if cfg.ParseTime {
		params = append(params, "parseTime=true")
	}
	if cfg.Loc != nil {
		params = append(params, "loc="+url.QueryEscape(cfg.Loc.String()))
	}
	if len(cfg.Sqlmode) > 0 {
		params = append(params, "sqlmode="+url.QueryEscape(cfg.Sqlmode))
	}
	if len(cfg.Protocol) > 0 {
		params = append(params, "protocol="+url.QueryEscape(cfg.Protocol))
	}
	if len(cfg.GbasedbtServer) > 0 {
		params = append(params, "gbasedbtServer="+url.QueryEscape(cfg.GbasedbtServer))
	}
	if cfg.Timeout > 0 {
		params = append(params, "timeout="+cfg.Timeout.String())
	}
	if cfg.ReadTimeout > 0 {
		params = append(params, "readTimeout="+cfg.ReadTimeout.String())
	}
	if cfg.WriteTimeout > 0 {
		params = append(params, "writeTimeout="+cfg.WriteTimeout.String())
	}
	// 再写 Params（覆盖前面的）
	for k, v := range cfg.Params {
		params = append(params, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
	}
	if cfg.LockModeWait > 0 {
		params = append(params, fmt.Sprintf("lockModeWait=%d", cfg.LockModeWait))
	}
	if len(params) > 0 {
		sb.WriteString("?")
		sb.WriteString(strings.Join(params, "&"))
	}
	return sb.String()
}

func parseSQLHostFile(filepath string) (sername, protocol, host, port string, err error) {
	file, err := os.Open(filepath)
	if err != nil {
		err = fmt.Errorf("%w: open file %q failed: %v", ErrInvalidSQLHost, filepath, err)
		return
	}
	defer file.Close()
	return parseSQLHost(file)
}

func parseSQLHost(r io.Reader) (sername, protocol, host, port string, err error) {
	scanner := bufio.NewScanner(r)
	// gbaseserver onsoctcp 127.0.0.1 9089
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			return parts[0], parts[1], parts[2], parts[3], nil
		}
	}

	err = scanner.Err()
	if err != nil {
		err = fmt.Errorf("%w: read file failed: %v", ErrInvalidSQLHost, err)
	} else {
		err = fmt.Errorf("%w: no valid host and port configuration found", ErrInvalidSQLHost)
	}
	return
}

func readBool(input string) (value bool, valid bool) {
	switch input {
	case "1", "true", "TRUE", "True":
		return true, true
	case "0", "false", "FALSE", "False":
		return false, true
	}
	return
}
