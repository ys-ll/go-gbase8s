// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/parser"
)

func (l *LargeData) HandleWriteData(param string) ([]byte, error) {
	handerCreate, err := l.handerID(constants.LO_CREATE)
	lofd, data, err := l.createLoSpec(handerCreate)

	err = l.writeLo(lofd, constants.LO_WRITEWITHSEEK, param)

	handerClose, err := l.handerID(constants.LO_CLOSE)
	err = l.closeLo(lofd, handerClose)

	return data, err
}

func (l *LargeData) HandleReadData(param []byte) ([]byte, error) {
	handerOpen, err := l.handerID(constants.LO_OPEN)
	lofd, err := l.openLoSpec(handerOpen, param)

	handerStat, err := l.handerID(constants.LO_STAT)
	respData, err := l.statLoSpec(handerStat, lofd)

	var arr10 [10]byte
	copy(arr10[:], respData[4:14])
	dlen := parser.ParseGbsInt8(arr10)
	data, err := l.readLo(lofd, constants.LO_READWITHSEEK, int32(dlen))

	handerClose, err := l.handerID(constants.LO_CLOSE)
	err = l.closeLo(lofd, handerClose)
	return data, err
}
