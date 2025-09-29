package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Query struct {
	Conn internal.Transport
}

func (q *Query) Handle(stmtID uint16) error {
	msg := cs.NewIdMsg(stmtID).EncodeMsg()
	msg = append(msg, cs.NewCurnameMsg().EncodeMsg()...)
	msg = append(msg, cs.NewOpenMsg().EncodeMsg()...)
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := q.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("handshake protocols write failed: %w", err)
	}

	// ... 接收消息 及处理
	if err = resRecvEof(q.Conn, "execute"); err != nil {
		return fmt.Errorf("execute recv msg sqltype failed: %w", err)
	}
	err = bidir.NewEof().DecodeMsg(q.Conn)
	if err != nil {
		return fmt.Errorf("%s eof read failed: %w", "exec-input", err)
	}
	return err
}
