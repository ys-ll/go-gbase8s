package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type blobResponse struct {
}

func NewBlobResp() *blobResponse {
	return &blobResponse{}
}

func (c *blobResponse) DecodeMsg(conn util.Transport) (*protocol.BlobResponse, error) {
	var res []byte
	var sqType constants.ProtocolType
	for {
		buf, err := conn.ReadN(4)
		sqType = constants.ProtocolType(binary.BigEndian.Uint16(buf[0:2]))
		if sqType != constants.SQ_BLOB {
			break
		}
		dataLen := binary.BigEndian.Uint16(buf[2:4])
		if dataLen <= 0 {
			break
		}
		originLen := dataLen
		if dataLen%2 != 0 {
			dataLen++
		}
		buf, err = conn.ReadN(int(dataLen))
		if err != nil {
			return &protocol.BlobResponse{}, util.Wrap("decode_insert_done", util.KindIO,
				"failed to read insert done response data", err, false, nil)
		}
		res = append(res, buf[:originLen]...)
	}

	return &protocol.BlobResponse{
		SqType: sqType,
		Data:   res,
	}, nil
}
