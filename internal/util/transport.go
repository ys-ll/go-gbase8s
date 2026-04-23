// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"encoding/binary"
)

// Transport 传输接口 - 这就是核心！
type Transport interface {
	WriteMessage(msg []byte) error
	ReadN(n int) ([]byte, error)
	ReadFull(buf []byte) error
	Close() error
	PeekN(n int) ([]byte, error)
	Unread(b []byte) error
}

func ReadLengthPrefixedByte(conn Transport, isBig bool) ([]byte, error) {
	var length int
	if isBig {
		lenBuf, err := conn.ReadN(4)
		if err != nil {
			return nil, Wrap("read_length_prefixed_string", KindIO, "failed to read length", err)
		}
		length = int(binary.BigEndian.Uint32(lenBuf))
	} else {
		lenBuf, err := conn.ReadN(2)
		if err != nil {
			return nil, Wrap("read_length_prefixed_string", KindIO, "failed to read length", err)
		}
		length = int(binary.BigEndian.Uint16(lenBuf))
	}

	// 如果长度为奇数，需要补齐到偶数（协议要求）
	alignedLength := length
	if length%2 != 0 {
		alignedLength++
	}

	strBuf, err := conn.ReadN(int(alignedLength))
	if err != nil {
		return nil, Wrap("read_length_prefixed_string", KindIO, "failed to read string content", err)
	}
	return strBuf[0:length], nil
}

func ReadLenPrefixedStringBy2(conn Transport) (string, error) {
	res, err := ReadLengthPrefixedByte(conn, false)
	return string(res), err
}
func ReadLenPrefixedByteBy4(conn Transport) ([]byte, error) {
	return ReadLengthPrefixedByte(conn, true)
}
