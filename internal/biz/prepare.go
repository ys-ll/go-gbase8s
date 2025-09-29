package biz

import (
	"fmt"
	"regexp"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
)

type Prepare struct {
	Conn internal.Transport
}

func countSQLPlaceholders(sql string) uint16 {
	// 去掉字符串字面量里的问号，以免干扰统计
	reString := regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`)
	sqlNoString := reString.ReplaceAllString(sql, "") // 删除引号内问号

	// 匹配 ?
	re := regexp.MustCompile(`\?`)
	matches := re.FindAllStringIndex(sqlNoString, -1)
	return uint16(len(matches))
}

func (p *Prepare) Handle(sql string) (*protocol.DescResponse, error) {
	bnum := countSQLPlaceholders(sql)
	msg := cs.NewPrepareMsg(bnum, sql).EncodeMsg()
	msg = append(msg, cs.NewNdescribeMsg().EncodeMsg()...)
	msg = append(msg, cs.NewWantdoneMsg().EncodeMsg()...)
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := p.Conn.WriteMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("prepare prepare write failed: %w", err)
	}

	if err = resRecvEof(p.Conn, "prepare"); err != nil {
		return nil, fmt.Errorf("prepare recv msg sqltype failed: %w", err)
	}

	// ... 接收消息 及处理
	data, err := sc.NewDescribeResp().DecodeMsg(p.Conn)
	if err != nil {
		return nil, fmt.Errorf("prepare describe read failed: %w", err)
	}
	_, err = doneToEof(p.Conn, "prepare")
	if err != nil {
		return nil, fmt.Errorf("prepare protocol read failed: %w", err)
	}
	data.BindNum = bnum
	return data, err
}
