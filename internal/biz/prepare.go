// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"regexp"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type StmtInputHandler interface {
	Handle(stmtID uint16) (*protocol.IdescResponse, error)
}
type Prepare struct {
	Executor  PipeExecutor
	StmtInput StmtInputHandler
}

func NewPrepare(conn util.Transport) *Prepare {
	return &Prepare{
		Executor:  NewPipeline(conn),
		StmtInput: NewStmtInput(conn),
	}
}

// describe + insert done + done + cost + eof
func (p *Prepare) Handle(sql string) (desc *protocol.DescResponse, idesc *protocol.IdescResponse, err error) {
	bnum := countSQLPlaceholders(sql)
	resp, err := p.Executor.Execute(
		cs.NewPrepareMsg(bnum, sql),
		cs.NewNdescribeMsg(),
		cs.NewWantdoneMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("prepare_handle", util.KindProtocol, "failed to execute pipeline", err)
		return
	}

	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.DescResponse:
			desc = r
		default:
			continue
		}
	}
	if desc == nil {
		err = util.New("prepare_handle", util.KindTypeMismatch, "get desc response error")
		return
	}

	desc.BindNum = bnum
	if bnum > 0 {
		idesc, err = p.StmtInput.Handle(desc.StmtID)
		if err != nil {
			err = util.Wrap("prepare_handle", util.KindProtocol, "get stmt input result response error", err)
			return
		}
	}
	return
}

func countSQLPlaceholders(sql string) uint16 {
	reString := regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`) // 去掉字符串字面量里的问号，以免干扰统计
	sqlNoString := reString.ReplaceAllString(sql, "")                    // 删除引号内问号
	re := regexp.MustCompile(`\?`)                                       // 匹配 ?
	matches := re.FindAllStringIndex(sqlNoString, -1)
	return uint16(len(matches))
}
