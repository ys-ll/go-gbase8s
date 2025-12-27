// begin.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/parser"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type largeData struct {
	Conn util.Transport
}

const (
	createBindNum = 3
	closeBindNum  = 1

	loAppend = 1
	loWrOnly = 2
	loRdOnly = 4
	loRdWr   = 8

	blobSize = 72
)

var LoMap = make(map[string]uint32)

func (l *largeData) handleBlob(param string) (string, error) {
	return l.productLO(param)
}

func (l *largeData) productLO(param string) (string, error) {
	handerCreate, err := l.handerID(constants.LO_CREATE)
	lofd, data, err := l.createLoSpec(handerCreate)

	err = l.writeLo(lofd, param)

	handerClose, err := l.handerID(constants.LO_CLOSE)
	err = l.closeLo(lofd, handerClose)

	return data, err
}

func (l *largeData) handerID(signature string) (uint32, error) {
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

func (l *largeData) createLoSpec(handerID uint32) (lofd int16, data string, err error) {
	bo := make([]byte, blobSize)
	loSpec, _ := parser.NewCreateLoSpec().ToBytes()
	idesc := &protocol.IdescResponse{
		FieldCnt: createBindNum,
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLSENDRECV, Length: 596,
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
					if valueStr, ok := v.Value.(string); ok {
						data = valueStr
					}
				}
			}
		default:
			continue
		}
	}
	return
}

func (l *largeData) closeLo(lofd int16, handerID uint32) (err error) {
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

func (l *largeData) writeLo(lofd int16, param string) (err error) {
	err = NewPipeline(l.Conn).ExecuteSimple(
		bidir.NewLodata(constants.LO_WRITEWITHSEEK, lofd, []byte(param)),
		bidir.NewEof(),
	)
	return err
}
