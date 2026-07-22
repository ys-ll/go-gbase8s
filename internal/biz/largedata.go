// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const (
	createBindNum = 3
	openBindNum   = 2
	closeBindNum  = 1

	loAppend = 1
	loWrOnly = 2
	loRdOnly = 4
	loRdWr   = 8

	blobSize = 72
)

var LoMap = make(map[string]uint32)

type LargeData struct {
	executor PipeExecutor
}

func NewLargeData(conn transport.Transport) *LargeData {
	return &LargeData{
		executor: NewPipeline(conn),
	}
}

func (l *LargeData) handerID(signature string) (uint32, error) {
	if hander, ok := LoMap[signature]; ok {
		return hander, nil
	}
	var hander uint32
	resp, err := l.executor.Execute(
		bidir.NewGetroutine(signature),
		bidir.NewEof(),
	)
	if err != nil {
		return hander, util.WrapError("query_handle", util.KindProtocol, "failed to execute query", err)
	}

	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.GetroutineResponse:
			hander = r.Handler
		default:
			continue
		}
	}
	LoMap[signature] = hander
	return hander, nil
}

func (l *LargeData) createLoSpec(handerID uint32) (lofd int16, data []byte, err error) {
	bo := make([]byte, blobSize)
	loSpec, _ := typeconv.NewCreateLoSpec().ToBytes()
	idesc := &protocol.IdescResponse{
		FieldCnt: createBindNum,
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLSENDRECV,
				Length:  596,
				ExtInfo: protocol.DescExtInfo{
					ExtID:       1,
					ExtTypeName: "ifx_lo_spec",
				},
			},
			{
				SqlType: constants.SQLINT,
			},
			{
				SqlType: constants.SQLSENDRECV, // Length:  72,
				ExtInfo: protocol.DescExtInfo{
					ExtID:       1,
					ExtTypeName: "blob",
				},
			},
		},
	}
	resp, err := l.executor.Execute(
		cs.NewExfproutineMsg(handerID, createBindNum, false),
		cs.NewBindMsg([]any{loSpec, loWrOnly, bo}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.WrapError("create_lo_spec", util.KindProtocol, "failed to execute create_lo_spec", err)
		return
	}
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.FproutineResponse:
			for _, v := range r.Valuser {
				switch v.SqType {
				case constants.SQLINT:
					if valueBytes, ok := v.Value.(int); ok {
						lofd = int16(valueBytes)
					}
				case constants.SQLUDTVAR:
					if valueByte, ok := v.Value.([]byte); ok {
						data = valueByte
					}
				}
			}
		default:
			continue
		}
	}
	return
}

func (l *LargeData) openLoSpec(handerID uint32, b []byte) (lofd int16, err error) {
	idesc := &protocol.IdescResponse{
		FieldCnt: openBindNum,
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLSENDRECV,
				ExtInfo: protocol.DescExtInfo{
					ExtID:       1,
					ExtTypeName: "blob",
				},
			},
			{
				SqlType: constants.SQLINT,
			},
		},
	}
	resp, err := l.executor.Execute(
		cs.NewExfproutineMsg(handerID, openBindNum, false),
		cs.NewBindMsg([]any{b, loRdWr}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.WrapError("open_lo_spec", util.KindProtocol, "failed to execute open_lo_spec", err)
		return
	}
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.FproutineResponse:
			for _, v := range r.Valuser {
				switch v.SqType {
				case constants.SQLINT:
					if valueBytes, ok := v.Value.(int); ok {
						lofd = int16(valueBytes)
					}
				}
			}
		default:
			continue
		}
	}
	return
}

func (l *LargeData) statLoSpec(handerID uint32, lofd int16) (data []byte, err error) {
	idesc := &protocol.IdescResponse{
		FieldCnt: openBindNum,
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLINT,
			},
			{
				SqlType: constants.SQLSENDRECV,
				ExtInfo: protocol.DescExtInfo{
					ExtID:       1,
					ExtTypeName: "ifx_lo_stat",
				},
			}, // 644
		},
	}
	d, _ := typeconv.NewLoStat().ToBytes()
	resp, err := l.executor.Execute(
		cs.NewExfproutineMsg(handerID, openBindNum, false),
		cs.NewBindMsg([]any{lofd, d}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.WrapError("stat_lo_spec", util.KindProtocol, "failed to execute stat_lo_spec", err)
		return
	}
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.FproutineResponse:
			for _, v := range r.Valuser {
				if v.SqType == constants.SQLUDTVAR {
					if valueByte, ok := v.Value.([]byte); ok {
						data = valueByte
					}
				}
			}
		default:
			continue
		}
	}
	if len(data) != 644 {
		err = util.WrapError("stat_lo_spec_size", util.KindProtocol, "failed to execute stat_lo_spec_size", err)
		return
	}
	return
}

func (l *LargeData) writeLo(lofd int16, rwtype int16, param string) (err error) {
	err = l.executor.ExecuteSimple(
		bidir.NewLodata(rwtype, lofd, []byte(param)),
		bidir.NewEof(),
	)
	return err
}

func (l *LargeData) readLo(lofd int16, rwtype int16, dlen int32) (data []byte, err error) {
	resp, err := l.executor.Execute(
		bidir.NewLodataByCn(rwtype, lofd, dlen),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.WrapError("read_lo", util.KindProtocol, "failed to execute read_lo", err)
		return
	}
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.LodataResponse:
			data = r.Data
		default:
			continue
		}
	}
	return
}

func (l *LargeData) closeLo(lofd int16, handerID uint32) (err error) {
	idesc := &protocol.IdescResponse{
		FieldCnt: closeBindNum,
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLINT,
			},
		},
	}
	err = l.executor.ExecuteSimple(
		cs.NewExfproutineMsg(handerID, closeBindNum, false),
		cs.NewBindMsg([]any{lofd}, idesc, nil),
		bidir.NewEof(),
	)
	return err
}
