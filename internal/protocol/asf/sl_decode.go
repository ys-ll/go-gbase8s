package asf

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
)

func (s *SL) DecodeResp(conn internal.Transport) (*SLResponse, error) {
	len, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("failed to read SL message length: %w", err)
	}
	stype, err := conn.ReadN(1)
	if err != nil {
		return nil, fmt.Errorf("failed to read SL message type: %w", err)
	}
	if int(stype[0]) != SLTYPE_CONACC {
		return nil, fmt.Errorf("unexpected SL message type: expected CONACC(%d), got (%d)", SLTYPE_CONACC, int(stype[0]))
	}
	attr, err := conn.ReadN(1)
	if err != nil {
		return nil, fmt.Errorf("failed to read SL attributes: %w", err)
	}
	option, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("failed to read SL options: %w", err)
	}
	return &SLResponse{
		Len:    binary.BigEndian.Uint16(len),
		Type:   stype[0],
		Attr:   attr[0],
		Option: binary.BigEndian.Uint16(option),
	}, nil
}
