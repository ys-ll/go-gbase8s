package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type doneResponse struct {
}

func NewDoneResp() *doneResponse {
	return &doneResponse{}
}

func (d *doneResponse) DecodeMsg(conn internal.Transport) (resp *protocol.DoneResponse, err error) {
	resp = new(protocol.DoneResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read sqType: %w", err)
	}
	warningCode, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read warning code: %w", err)
	}

	rows, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read rows: %w", err)
	}
	rowid, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read rowid: %w", err)
	}
	serial, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read serial: %w", err)
	}

	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.WarningCode = binary.BigEndian.Uint16(warningCode)
	resp.Rows = binary.BigEndian.Uint32(rows)
	resp.RowID = binary.BigEndian.Uint32(rowid)
	resp.SerialID = binary.BigEndian.Uint32(serial)
	return
}
