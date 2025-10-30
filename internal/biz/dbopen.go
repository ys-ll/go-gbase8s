package biz

import (
	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type DBOpen struct {
	Conn internal.Transport
}

func (d *DBOpen) Handle(dbname string) error {
	return NewPipeline(d.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewDBOpenMsg(dbname),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectOptIndoneAndDoneCostEof(),
		},
	)
}
