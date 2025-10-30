package biz

import (
	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Handshake struct {
	Conn internal.Transport
}

// protocols + info
func (h *Handshake) Handle() error {
	err := NewPipeline(h.Conn).ExecuteSimple(
		ComposeMessages(
			bidir.NewProtocols(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectProtocols(),
			expectEof(),
		},
	)
	if err != nil {
		return err
	}

	return NewPipeline(h.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewInfoMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectEof(),
		},
	)
}
