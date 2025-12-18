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

// describe + insert done + done + cost + eof
func (p *Prepare) Handle(sql string) (desc *protocol.DescResponse, idesc *protocol.IdescResponse, err error) {
	bnum := countSQLPlaceholders(sql)
	resp, err := NewPipeline(p.Conn).Execute(
		cs.NewPrepareMsg(bnum, sql),
		cs.NewNdescribeMsg(),
		cs.NewWantdoneMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("prepare_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"sql": sql,
			})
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
		idesc, err = (&StmtInput{Conn: p.Conn}).Handle(desc.StmtID)
		if err != nil {
			err = util.Wrap("prepare_handle", util.KindProtocol,
				"get stmt input result response error", err, false, map[string]interface{}{
					"stmt_id": desc.StmtID,
				})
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
