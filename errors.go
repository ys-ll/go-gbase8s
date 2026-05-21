// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import "errors"

var (
	ErrInvalidConn = errors.New("invalid connection")

	ErrBadConnNoWrite = errors.New("bad connection")
)
