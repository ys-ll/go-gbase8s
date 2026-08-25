// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"regexp"
	"strings"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type StmtInputHandler interface {
	Handle(stmtID uint16) (*protocol.IdescResponse, error)
}
type Prepare struct {
	executor  PipeExecutor
	op        util.ErrCtx
	StmtInput StmtInputHandler
}

func NewPrepare(conn transport.Transport) *Prepare {
	return &Prepare{
		executor:  NewPipeline(conn),
		StmtInput: NewStmtInput(conn),
		op:        util.Op("prepare_handle"),
	}
}

func (p *Prepare) Handle(sql string) (desc *protocol.DescResponse, idesc *protocol.IdescResponse, err error) {
	bnum := countSQLPlaceholders(sql)
	resp, err := p.executor.Execute(
		cs.NewPrepareMsg(bnum, sql),
		cs.NewNdescribeMsg(),
		cs.NewWantdoneMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		err = p.op.Wrap(util.KindProtocol, "failed to execute pipeline", err)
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
		err = p.op.New(util.KindTypeMismatch, "get desc response error")
		return
	}

	desc.BindNum = bnum
	if bnum > 0 {
		idesc, err = p.StmtInput.Handle(desc.StmtID)
		if err != nil {
			err = p.op.Wrap(util.KindProtocol, "get stmt input result response error", err)
			return
		}
	}
	return
}

// todo 效率问题
// func countSQLPlaceholders(sql string) uint16 {
// 	reString := regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`) // 去掉字符串字面量里的问号，以免干扰统计
// 	sqlNoString := reString.ReplaceAllString(sql, "")                    // 删除引号内问号
// 	re := regexp.MustCompile(`\?`)                                       // 匹配 ?
// 	matches := re.FindAllStringIndex(sqlNoString, -1)
// 	return uint16(len(matches))
// }

var (
	// 匹配字符串字面量('...'和"..."），用于剥离引号内的问号，避免误判为占位符
	sqlStringLiteralRe = regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`)
)

func countSQLPlaceholders(sql string) uint16 {
	sqlNoString := sqlStringLiteralRe.ReplaceAllString(sql, "") // 删除引号内问号，避免干扰统计
	return uint16(strings.Count(sqlNoString, "?"))
}
