// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/parser"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type LargeData struct {
	Conn util.Transport
}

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

func (l *LargeData) handerID(signature string) (uint32, error) {
	if hander, ok := LoMap[signature]; ok {
		return hander, nil
	}
	var hander uint32
	resp, err := NewPipeline(l.Conn).Execute(
		bidir.NewGetroutine(signature),
		bidir.NewEof(),
	)
	if err != nil {
		return hander, util.Wrap("query_handle", util.KindProtocol, "failed to execute query", err)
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
	loSpec, _ := parser.NewCreateLoSpec().ToBytes()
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
	resp, err := NewPipeline(l.Conn).Execute(
		cs.NewExfproutineMsg(handerID, createBindNum, false),
		cs.NewBindMsg([]any{loSpec, loWrOnly, bo}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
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
	resp, err := NewPipeline(l.Conn).Execute(
		cs.NewExfproutineMsg(handerID, openBindNum, false),
		cs.NewBindMsg([]any{b, loRdWr}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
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
	d, _ := parser.NewLoStat().ToBytes()
	resp, err := NewPipeline(l.Conn).Execute(
		cs.NewExfproutineMsg(handerID, openBindNum, false),
		cs.NewBindMsg([]any{lofd, d}, idesc, nil),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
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
		err = util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
		return
	}
	return
}

func (l *LargeData) writeLo(lofd int16, rwtype int16, param string) (err error) {
	err = NewPipeline(l.Conn).ExecuteSimple(
		bidir.NewLodata(rwtype, lofd, []byte(param)),
		bidir.NewEof(),
	)
	return err
}

func (l *LargeData) readLo(lofd int16, rwtype int16, dlen int32) (data []byte, err error) {
	resp, err := NewPipeline(l.Conn).Execute(
		bidir.NewLodataByCn(rwtype, lofd, dlen),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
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
	err = NewPipeline(l.Conn).ExecuteSimple(
		cs.NewExfproutineMsg(handerID, closeBindNum, false),
		cs.NewBindMsg([]any{lofd}, idesc, nil),
		bidir.NewEof(),
	)
	return err
}
