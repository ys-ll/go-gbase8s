// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/asf"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type ASF struct {
	Conn util.Transport
	PF   asf.PF
	SL   *asf.SL
}

func NewASF(conn util.Transport) *ASF {
	return &ASF{
		Conn: conn,
		SL:   &asf.SL{},
		PF:   asf.PF{},
	}
}

func (a *ASF) Handle() error {
	msgPF, err := a.PF.EncodeReq()
	if err != nil {
		return util.Wrap("asf_handle", util.KindProtocol, "failed to encode PF request", err)
	}

	msgSL := a.SL.EncodeReq(uint16(len(msgPF)))

	msg := append(msgSL, msgPF...)
	err = a.Conn.WriteMessage(msg)
	if err != nil {
		return util.Wrap("asf_handle", util.KindIO, "failed to write message", err)
	}

	_, err = a.SL.DecodeResp(a.Conn)
	if err != nil {
		return util.Wrap("asf_handle", util.KindProtocol, "failed to decode SL response", err)
	}

	_, err = a.PF.DecodeResp(a.Conn)
	if err != nil {
		return util.Wrap("asf_handle", util.KindProtocol, "failed to decode PF response", err)
	}
	return nil
}
