package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Handshake struct {
	Conn internal.Transport
}

func (h *Handshake) Handle() error {
	// protocols
	msg := bidir.NewProtocols().EncodeMsg()
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := h.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("handshake protocols write failed: %w", err)
	}

	// ... 接收消息 及处理
	_, err = bidir.NewProtocols().DecodeMsg(h.Conn)
	if err != nil {
		return fmt.Errorf("handshake protocol read failed: %w", err)
	}
	err = bidir.NewEof().DecodeMsg(h.Conn)
	if err != nil {
		return fmt.Errorf("handshake eof read failed: %w", err)
	}

	// info
	msg = cs.NewInfoMsg().EncodeMsg()
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err = h.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("handshake info write failed: %w", err)
	}

	// ... 接收消息 及处理
	err = bidir.NewEof().DecodeMsg(h.Conn)
	if err != nil {
		return fmt.Errorf("handshake eof read failed: %w", err)
	}
	return nil
}
