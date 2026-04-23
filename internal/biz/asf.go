// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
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
		return util.Wrap("asf_handle", util.KindProtocol, "failed to encode PF request", err)
	}

	sl := &asf.SL{}
	msgSL := sl.EncodeReq(uint16(len(msgPF)))

	msg := append(msgSL, msgPF...)
	err = a.Conn.WriteMessage(msg)
	if err != nil {
		return util.Wrap("asf_handle", util.KindIO, "failed to write message", err)
	}

	_, err = sl.DecodeResp(a.Conn)
	if err != nil {
		return util.Wrap("asf_handle", util.KindProtocol, "failed to decode SL response", err)
	}

	_, err = pf.DecodeResp(a.Conn)
	if err != nil {
		return util.Wrap("asf_handle", util.KindProtocol, "failed to decode PF response", err)
	}
	return nil
}
