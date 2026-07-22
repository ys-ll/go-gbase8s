// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
)

func (l *LargeData) HandleWriteData(param string) ([]byte, error) {
	handerCreate, err := l.handerID(constants.LO_CREATE)
	if err != nil {
		return nil, err
	}
	lofd, data, err := l.createLoSpec(handerCreate)
	if err != nil {
		return nil, err
	}

	err = l.writeLo(lofd, constants.LO_WRITEWITHSEEK, param)
	if err != nil {
		return nil, err
	}

	handerClose, err := l.handerID(constants.LO_CLOSE)
	if err != nil {
		return nil, err
	}

	err = l.closeLo(lofd, handerClose)
	return data, err
}

func (l *LargeData) HandleReadData(param []byte) ([]byte, error) {
	handerOpen, err := l.handerID(constants.LO_OPEN)
	if err != nil {
		return nil, err
	}
	lofd, err := l.openLoSpec(handerOpen, param)
	if err != nil {
		return nil, err
	}

	handerStat, err := l.handerID(constants.LO_STAT)
	if err != nil {
		return nil, err
	}
	respData, err := l.statLoSpec(handerStat, lofd)
	if err != nil {
		return nil, err
	}

	var arr10 [10]byte
	copy(arr10[:], respData[4:14])
	dlen := typeconv.ParseGbsInt8(arr10)
	data, err := l.readLo(lofd, constants.LO_READWITHSEEK, int32(dlen))
	if err != nil {
		return nil, err
	}

	handerClose, err := l.handerID(constants.LO_CLOSE)
	if err != nil {
		return nil, err
	}

	err = l.closeLo(lofd, handerClose)
	return data, err
}
