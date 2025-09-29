package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Fetch struct {
	Conn internal.Transport
}

func (f *Fetch) Handle(stmtID uint16, data []protocol.DescFieldInfo) error {
	msg := cs.NewIdMsg(stmtID).EncodeMsg()
	msg = append(msg, cs.NewRetTypeMsg().EncodeMsg(data)...)
	msg = append(msg, cs.NewNfetchMsg().EncodeMsg()...)
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := f.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("handshake protocols write failed: %w", err)
	}
	// ... 接收消息 及处理
	if err = resRecvEof(f.Conn, "fetch"); err != nil {
		return fmt.Errorf("fetch recv msg sqltype failed: %w", err)
	}

	// todo 结果集处理接收
	_, err = doneToEof(f.Conn, "fetch")
	if err != nil {
		return fmt.Errorf("fetch protocol read failed: %w", err)
	}
	return err
}
