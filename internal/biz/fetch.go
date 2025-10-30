package biz

import (
	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Fetch struct {
	Conn internal.Transport
}

func (f *Fetch) Handle(stmtID uint16, data []protocol.DescFieldInfo) error {
	resp, err := NewPipeline(f.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewRetTypeMsg(data),
			cs.NewNfetchMsg(),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			// todo 结果集处理接收 还没实现

			// insertdone //todo
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)

	_ = resp
	return err
}
