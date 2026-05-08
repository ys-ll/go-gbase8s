// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSqlmode = "gbase"
	defaultPort    = "9086"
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
	Logger       Logger

	Sqlmode        string
	Protocol       string
	GbasedbtServer string
	LockModeWait   int

	// boolean fields
	ParseTime bool
	EnableLog bool
}

func NewConfig() *Config {
	cfg := &Config{
		Sqlmode:      defaultSqlmode,
		Logger:       defaultLogger,
		Params:       make(map[string]string),
		Timeout:      6 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		ParseTime:    true,
	}
	return cfg
}

func ParseDSN(dsn string) (cfg *Config, err error) {
	if dsn == "" {
		return nil, fmt.Errorf("DSN string cannot be empty")
	}
	cfg = NewConfig()
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, fmt.Errorf("invalid DSN format: %w", err)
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
			return nil, fmt.Errorf("failed to parse DSN parameters: %w", err)
		}
	}

	if cfg.SqlHostFile != "" {
		servername, protocol, host, port, err := parseSQLHostFile(cfg.SqlHostFile)
		if err != nil {
			return nil, fmt.Errorf("failed to parse SQLHOST file: %w", err)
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
	if cfg.Addr == "" || cfg.GbasedbtServer == "" {
		return nil, fmt.Errorf("invalid DSN: missing addr or server")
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
				return fmt.Errorf("invalid sqlmode encoding: %w", err)
			}
			cfg.Sqlmode = name
			cfg.Params["GBASE_DBACCESS_RUN_MODE"] = name // export GBASE_DBACCESS_RUN_MODE=mysql
		case "protocol":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid protocol encoding: %w", err)
			}
			cfg.Protocol = name
		case "gbasedbtserver":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid gbasedbtserver encoding: %w", err)
			}
			cfg.GbasedbtServer = name
		case "sqlhostfile":
			hostFile, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid sqlhostfile encoding: %w", err)
			}
			cfg.SqlHostFile = hostFile
		case "parsetime":
			var isBool bool
			cfg.ParseTime, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid parsetime value: %s (expected true/false/1/0)", value)
			}
		case "timeout":
			cfg.Timeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid timeout value '%s': expected('3s', '5ms'...) Details: %w", value, err)
			}
		case "readtimeout":
			cfg.ReadTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid readtimeout value '%s': expected('3s', '5ms'...) Details: %w", value, err)
			}
		case "writetimeout":
			cfg.WriteTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid writetimeout value '%s': expected('3s', '5ms'...) Details: %w", value, err)
			}
		case "glog":
			var isBool bool
			cfg.EnableLog, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid glog value: %s (expected true/false/1/0)", value)
			}
		case "lockmodewait":
			lockdecoded, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid lockmodewait value '%s': expected('3', '5'...) Details: %w", value, err)
			}
			cfg.LockModeWait, err = strconv.Atoi(lockdecoded)
			if err != nil {
				return fmt.Errorf("invalid lockmodewait value '%s': expected('3', '5'...) Details: %w", value, err)
			}
		default: // 环境变量 默认大写
			val, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid %s encoding: %w", key, err)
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

	if cfg.Logger == nil {
		cp.Logger = defaultLogger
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
		params = append(params, fmt.Sprintf("%s=%s", k, v))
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
		err = fmt.Errorf("failed to open SQLHOST file: %w", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file) // gbaseserver onsoctcp 127.0.0.1 9089
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 4 { // 先 返回找到的第一个有效的主机和端口，后面可能有group啥的情况
			return parts[0], parts[1], parts[2], parts[3], nil
		}
	}

	err = scanner.Err()
	if err != nil {
		err = fmt.Errorf("error reading SQLHOST file: %w", err)
	} else {
		err = fmt.Errorf("no valid host and port found in SQLHOST file")
	}
	return
}
