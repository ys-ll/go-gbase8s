package biz

import (
	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Query struct {
	Conn internal.Transport
}

func (q *Query) Handle(stmtID uint16) error {
	return q.HandleBind(stmtID, nil)
}

func (q *Query) HandleBind(stmtID uint16, args []any) error {
	return NewPipeline(q.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewCurnameMsg(),
			cs.NewBindMsg(args),
			cs.NewOpenMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectEof(),
		},
	)
}
