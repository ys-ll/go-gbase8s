// prepare.go
package biz

import (
	"regexp"

	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Prepare struct {
	Conn util.Transport
}

func (p *Prepare) Handle(sql string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
	var desc, idesc = &protocol.DescResponse{}, &protocol.IdescResponse{}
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
			expectInsertDone(),
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, nil, util.Wrap("prepare_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"sql": sql,
			})
	}
	if len(resp) == 0 {
		return nil, nil, util.New("prepare_handle", util.KindProtocol,
			"empty response array")
	}
	desc, ok := resp[0].(*protocol.DescResponse)
	if !ok {
		return nil, nil, util.Newf("prepare_handle", util.KindTypeMismatch,
			"unexpected response type, expected *protocol.DescResponse, got %T", resp[0])
	}
	desc.BindNum = bnum

	if bnum > 0 { //todo 验证数据个数是否相同 还没写 绑定了数据
		idesc, err = (&StmtInput{Conn: p.Conn}).Handle(desc.StmtID)
		if err != nil {
			return nil, nil, util.Wrap("prepare_handle", util.KindProtocol,
				"get stmt input result response error", err, false, map[string]interface{}{
					"stmt_id": desc.StmtID,
				})
		}
	}
	return desc, idesc, nil
}

func countSQLPlaceholders(sql string) uint16 {
	reString := regexp.MustCompile(`'(?:''|[^'])*'|"(?:[^"]|"""|\\")*"`) // 去掉字符串字面量里的问号，以免干扰统计
	sqlNoString := reString.ReplaceAllString(sql, "")                    // 删除引号内问号
	re := regexp.MustCompile(`\?`)                                       // 匹配 ?
	matches := re.FindAllStringIndex(sqlNoString, -1)
	return uint16(len(matches))
}
