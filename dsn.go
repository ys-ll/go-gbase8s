package gbase8s

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

// Constants for default values and parameter keys
const (
	defaultSqlmode = "gbase"
	defaultPort    = "9086"
)

type Config struct {
	User         string
	Passwd       string
	Addr         string //"127.0.0.1:9086" for "tcp"
	DBName       string
	Params       map[string]string
	Timeout      time.Duration // Dial timeout
	ReadTimeout  time.Duration // I/O read timeout
	WriteTimeout time.Duration // I/O write timeout
	Logger       Logger

	Sqlmode        string
	Protocol       string
	GbasedbtServer string

	// boolean fields
	Delimident bool
	ParseTime  bool
	EnableLog  bool
}

func NewConfig() *Config {
	cfg := &Config{
		Sqlmode:      defaultSqlmode,
		Logger:       defaultLogger,
		Params:       make(map[string]string),
		Timeout:      6 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}
	return cfg
}

// ParseDSN parses the DSN string to a Config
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

	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return nil, fmt.Errorf("failed to host and port parameters: %w", err)
	}
	if port == "" {
		port = defaultPort

	}
	cfg.Addr = net.JoinHostPort(host, port)

	cfg.DBName = strings.TrimPrefix(u.Path, "/")

	// Parse query parameters
	if u.RawQuery != "" {
		if err := parseParams(cfg, u.RawQuery); err != nil {
			return nil, fmt.Errorf("failed to parse DSN parameters: %w", err)
		}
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
				return fmt.Errorf("invalid URL encoding for sqlmode parameter '%s': %w", value, err)
			}
			cfg.Sqlmode = name
			cfg.Params["GBASE_DBACCESS_RUN_MODE"] = name // export GBASE_DBACCESS_RUN_MODE=mysql
		case "protocol":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid URL encoding for protocol parameter '%s': %w", value, err)
			}
			cfg.Protocol = name
		case "gbasedbtserver":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid URL encoding for gbasedbtserver parameter '%s': %w", value, err)
			}
			cfg.GbasedbtServer = name
		case "delimident":
			var isBool bool
			cfg.Delimident, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid boolean value for delimident parameter: %s (expected true/false/1/0)", value)
			}
			cfg.Params[key] = value

		// time.Time parsing
		case "parsetime":
			var isBool bool
			cfg.ParseTime, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid boolean value for parsetime parameter: %s (expected true/false/1/0)", value)
			}
		// Dial Timeout
		case "timeout":
			cfg.Timeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid duration format for timeout parameter '%s': must include unit (e.g., '3s', '5ms'). Details: %w", value, err)
			}
		// I/O read Timeout
		case "readtimeout":
			cfg.ReadTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid duration format for readtimeout parameter '%s': must include unit (e.g., '3s', '5ms'). Details: %w", value, err)
			}
		// I/O write Timeout
		case "writetimeout":
			cfg.WriteTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid duration format for writetimeout parameter '%s': must include unit (e.g., '3s', '5ms'). Details: %w", value, err)
			}

		case "log":
			var isBool bool
			cfg.EnableLog, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid boolean value for log parameter: %s (expected true/false/1/0)", value)
			}
		default: // 保留原始 key
			val, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("invalid URL encoding for parameter '%s': %w", key, err)
			}
			cfg.Params[key] = val
		}
	}
	return
}

func (cfg *Config) Clone() *Config {
	cp := *cfg
	if len(cp.Params) > 0 {
		cp.Params = make(map[string]string, len(cfg.Params))
		for k, v := range cfg.Params {
			cp.Params[k] = v
		}
	}

	if cfg.Logger == nil {
		cfg.Logger = defaultLogger
	}
	return &cp
}

// "gbase8s://user:pwd@127.0.0.1:9086/testdb?gbasedbtServer=gbase8s&protocol=onsoctcp&delimident=1&sqlmode=oracle"
func (cfg *Config) FormatDSN() string {
	var sb strings.Builder
	sb.WriteString("gbase8s://")
	// 用户信息
	if cfg.User != "" {
		sb.WriteString(cfg.User)
		if cfg.Passwd != "" {
			sb.WriteString(":")
			sb.WriteString(cfg.Passwd)
		}
		sb.WriteString("@")
	}

	// 协议和地址
	if cfg.Addr != "" {
		sb.WriteString(cfg.Addr)
	}

	// 数据库名
	sb.WriteString("/")
	sb.WriteString(cfg.DBName)

	params := make([]string, 0)

	// 写入结构体显式字段
	if cfg.Delimident {
		params = append(params, "delimident=true")
	}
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
	if len(params) > 0 {
		sb.WriteString("?")
		sb.WriteString(strings.Join(params, "&"))
	}
	return sb.String()
}
