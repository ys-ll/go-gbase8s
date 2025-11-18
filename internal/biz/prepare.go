package biz

import (
	"fmt"
	"regexp"

	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Prepare struct {
	Conn util.Transport
}

func (p *Prepare) Handle(sql string) (*protocol.DescResponse, error) {
	bnum := countSQLPlaceholders(sql)
	resp, err := NewPipeline(p.Conn).Execute(
		ComposeMessages(
			cs.NewPrepareMsg(bnum, sql),
			cs.NewNdescribeMsg(),
			cs.NewWantdoneMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectDescribe(),
			expectOptIndoneAndDoneCostEof(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("prepare failed to execute pipeline: %w", err)
	}
	if len(resp) == 0 {
		return nil, fmt.Errorf("prepare: empty response array")
	}
	data, ok := resp[0].(*protocol.DescResponse)
	if !ok {
		return nil, fmt.Errorf("prepare: unexpected response type, expected *protocol.DescResponse")
	}
	data.BindNum = bnum
	return data, nil
}

func countSQLPlaceholders(sql string) uint16 {
	reString := regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`) // 去掉字符串字面量里的问号，以免干扰统计
	sqlNoString := reString.ReplaceAllString(sql, "")                    // 删除引号内问号
	re := regexp.MustCompile(`\?`)                                       // 匹配 ?
	matches := re.FindAllStringIndex(sqlNoString, -1)
	return uint16(len(matches))
}
