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

type RawExecute struct {
	Executor PipeExecutor
}

func NewRawExecute(conn util.Transport) *RawExecute {
	return &RawExecute{
		Executor: NewPipeline(conn),
	}
}

// describe + insertdone + xactstat + done + cost + eof
func (r *RawExecute) Handle(sql string) (affectedRow int64, insertId int64, err error) {
	resp, err := r.Executor.Execute(
		cs.NewCommandMsg(sql),
		cs.NewNdescribeMsg(),
		cs.NewExecuteMsg(),
		cs.NewReleaseMsg(),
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
