// handshake.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Handshake struct {
	Conn util.Transport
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
		return util.Wrap("handshake_handle", util.KindProtocol,
			"failed to execute protocols handshake", err, false, nil)
	}

	err = NewPipeline(h.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewInfoMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("handshake_handle", util.KindProtocol,
			"failed to execute info handshake", err, false, nil)
	}
	return nil
}
