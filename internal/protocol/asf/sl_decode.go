package asf

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/util"
)

func (s *SL) DecodeResp(conn util.Transport) (*SLResponse, error) {
	// 一次性读取所有字段 消息格式: len(2) + type(1) + attr(1) + option(2)
	buf, err := conn.ReadN(6)
	if err != nil {
		return nil, fmt.Errorf("sl decode: failed to read message header: %w", err)
	}

	msgType := buf[2]
	if msgType != SLTYPE_CONACC {
		return nil, fmt.Errorf("sl decode: unexpected message type: expected CONACC(%d), got (%d)", SLTYPE_CONACC, int(msgType))
	}
	resp := &SLResponse{
		Len:    binary.BigEndian.Uint16(buf[0:2]),
		Type:   msgType,
		Attr:   buf[3],
		Option: binary.BigEndian.Uint16(buf[4:6]),
	}
	return resp, nil
}
