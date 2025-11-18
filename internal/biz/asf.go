package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal/protocol/asf"
	"github.com/maktub/go-gbase8s/internal/util"
)

type ASF struct {
	Conn util.Transport
	asf.PF
}

func (a *ASF) Handle() error {
	pf := &a.PF
	msgPF, err := pf.EncodeReq()
	if err != nil {
		return fmt.Errorf("asf: failed to encode PF request: %w", err)
	}

	sl := &asf.SL{}
	msgSL := sl.EncodeReq(uint16(len(msgPF)))

	msg := append(msgSL, msgPF...)
	err = a.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("asf: failed to write message: %w", err)
	}

	_, err = sl.DecodeResp(a.Conn)
	if err != nil {
		return fmt.Errorf("asf: failed to decode SL response: %w", err)
	}

	_, err = pf.DecodeResp(a.Conn)
	if err != nil {
		return fmt.Errorf("asf: failed to decode PF response: %w", err)
	}
	return nil
}
