// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import "time"

type Transport interface {
	WriteMessage(msg []byte) error
	ReadN(n int) ([]byte, error)
	Close() error
	Unread(b []byte) error
	Location() *time.Location
	IsClosed() bool
}
