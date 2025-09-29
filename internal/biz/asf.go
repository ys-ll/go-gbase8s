package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/asf"
)

type ASF struct {
	Conn internal.Transport
	asf.PF
}

func (a *ASF) Handle() error {
	pf := &a.PF
	msgPF, err := pf.EncodeReq()
	if err != nil {
		return err
	}
	sl := &asf.SL{}
	msgSL := sl.EncodeReq(uint16(len(msgPF)))
	msg := append(msgSL, msgPF...)
	err = a.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("asf write failed: %w", err)
	}

	_, err = sl.DecodeResp(a.Conn)
	if err != nil {
		return fmt.Errorf("asf: encodeAsfRequest failed: %w", err)
	}

	_, err = pf.DecodeResp(a.Conn)
	if err != nil {
		return fmt.Errorf("asf: encodeAsfRequest failed: %w", err)
	}
	return nil
}
