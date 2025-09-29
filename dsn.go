package gbase8s

import (
	"errors"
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
	Addr         string //"127.0.0.1:9086" for "tcp" and "/tmp/mysql.sock" for "unix"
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
}

func NewConfig() *Config {
	cfg := &Config{
		Sqlmode: defaultSqlmode,
		Logger:  defaultLogger,
		Params:  make(map[string]string),
	}
	return cfg
}

// ParseDSN parses the DSN string to a Config
func ParseDSN(dsn string) (cfg *Config, err error) {
	if dsn == "" {
		return nil, errors.New("ParseDSN: empty DSN string")
	}
	cfg = NewConfig()
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, fmt.Errorf("ParseDSN: invalid DSN: %w", err)
	}

	if u.User != nil {
		cfg.User = u.User.Username()
		if pass, set := u.User.Password(); set {
			cfg.Passwd = pass
		}
	}

	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return nil, fmt.Errorf("ParseDSN: invalid host: %w", err)
	}
	if port == "" {
		port = defaultPort

	}
	cfg.Addr = net.JoinHostPort(host, port)

	cfg.DBName = strings.TrimPrefix(u.Path, "/")

	// Parse query parameters
	if u.RawQuery != "" {
		if err := parseParams(cfg, u.RawQuery); err != nil {
			return nil, fmt.Errorf("ParseDSN: %w", err)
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
				return fmt.Errorf("parseParams: invalid value for sqlmode: %v", err)
			}
			cfg.Sqlmode = name
		case "protocol":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("parseParams: invalid value for protocol: %v", err)
			}
			cfg.Protocol = name
		case "gbasedbtserver":
			name, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("parseParams: invalid value for gbasedbtServer: %v", err)
			}
			cfg.GbasedbtServer = name
		case "delimident":
			var isBool bool
			cfg.Delimident, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("parseParams: invalid bool value for delimident: %s", value)
			}
		// time.Time parsing
		case "parsetime":
			var isBool bool
			cfg.ParseTime, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("parseParams: invalid bool value for parseTime: %s", value)
			}
		// Dial Timeout
		case "timeout":
			cfg.Timeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("parseParams: invalid value for timeout: %v", err)
			}
		// I/O read Timeout
		case "readtimeout":
			cfg.ReadTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("parseParams: invalid value for readTimeout: %v", err)
			}
		// I/O write Timeout
		case "writetimeout":
			cfg.WriteTimeout, err = time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("parseParams: invalid value for writeTimeout: %v", err)
			}
		default: // 保留原始 key
			val, err := url.QueryUnescape(value)
			if err != nil {
				return fmt.Errorf("parseParams: failed to decode parameter '%s': %v", key, err)
			}
			cfg.Params[key] = val
		}
	}
	return
}
