// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Execute struct {
	Executor    PipeExecutor
	LargeWriter func(string) ([]byte, error)
}

func NewExecute(conn util.Transport, writer func(string) ([]byte, error)) *Execute {
	return &Execute{
		Executor:    NewPipeline(conn),
		LargeWriter: writer,
	}
}

//	exec := NewExecute(conn, func(str string) ([]byte, error) {
//		return NewLargeData(conn).HandleWriteData(str)
//	})
//
// insertdone + xactstat + done + cost + eof
func (e *Execute) Handle(stmtID uint16, desc *protocol.IdescResponse, args []any) (affectedRow int64, insertId int64, err error) {
	cbackFunc := func(str string) ([]byte, error) {
		return e.LargeWriter(str)
	}
	resp, err := e.Executor.Execute(
		cs.NewIdMsg(stmtID),
		cs.NewBindMsg(args, desc, cbackFunc),
		cs.NewBBindMsg(args, desc),
		cs.NewExecuteMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("execute_handle", util.KindProtocol, "failed to execute pipeline", err)
		return
	}
	var refSerialID, serialID int64
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.InsertDoneResponse:
			refSerialID = int64(r.RefSerialID)
			if refSerialID == 0 {
				refSerialID = int64(r.SerialID)
			}
		case *protocol.DoneResponse:
			affectedRow = int64(r.Rows)
			serialID = int64(r.SerialID)
		default:
			continue
		}
	}
	if refSerialID != 0 {
		insertId = refSerialID
	} else {
		insertId = serialID
	}
	return
}
