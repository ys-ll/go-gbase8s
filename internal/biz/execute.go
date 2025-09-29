package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Execute struct {
	Conn internal.Transport
}

func (e *Execute) Handle(stmtID uint16) (*protocol.DoneResponse, error) {
	return e.exec(stmtID, nil, nil)
}

func (e *Execute) HandleBind(stmtID uint16, fieldInfo []protocol.IdescFieldInfo, args []any) (*protocol.DoneResponse, error) {
	return e.exec(stmtID, fieldInfo, args)
}

func (e *Execute) exec(stmtID uint16, fieldInfo []protocol.IdescFieldInfo, args []any) (*protocol.DoneResponse, error) {
	msg := cs.NewIdMsg(stmtID).EncodeMsg()
	msg = append(msg, cs.NewExecuteMsg().EncodeMsg()...)
	if args != nil { // bind
		msg = append(msg, cs.NewBindMsg(fieldInfo, args).EncodeMsg()...)
	}
	// msg = append(msg, cs.NewReleaseMsg().EncodeMsg()...)
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := e.Conn.WriteMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("handshake protocols write failed: %w", err)
	}

	// ... 接收消息 及处理
	if err = resRecvEof(e.Conn, "execute"); err != nil {
		return nil, fmt.Errorf("execute recv msg sqltype failed: %w", err)
	}
	return doneToEof(e.Conn, "execute")
}
