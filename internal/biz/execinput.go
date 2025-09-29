package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
)

type ExecInput struct {
	Conn internal.Transport
}

func (e *ExecInput) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	msg := cs.NewIdMsg(stmtID).EncodeMsg()
	msg = append(msg, cs.NewCidescribeMsg().EncodeMsg()...)
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := e.Conn.WriteMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("handshake protocols write failed: %w", err)
	}

	// ... 接收消息 及处理
	resp, err := sc.NewIdescribeResp().DecodeMsg(e.Conn)
	if err != nil {
		return nil, fmt.Errorf("idescribe read failed: %w", err)
	}
	err = bidir.NewEof().DecodeMsg(e.Conn)
	if err != nil {
		return nil, fmt.Errorf("%s eof read failed: %w", "exec-input", err)
	}
	return resp, err
}
