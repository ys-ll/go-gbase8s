// dbopen.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type DBOpen struct {
	Conn util.Transport
}

func (d *DBOpen) Handle(dbname string) error {
	err := NewPipeline(d.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewDBOpenMsg(dbname),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("dbopen_handle", util.KindProtocol,
			"failed to execute database open", err, false, map[string]interface{}{
				"database_name": dbname,
			})
	}
	return nil
}
