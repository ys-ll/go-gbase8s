package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/util"
)

type blobResponse struct {
}

func NewBlobResp() *blobResponse {
	return &blobResponse{}
}

func (c *blobResponse) DecodeMsg(conn util.Transport) ([]byte, error) {
	// 读取数据长度
	buf, err := conn.ReadN(2)
	if err != nil {
		return nil, util.Wrap("decode_blob_data", util.KindIO,
			"failed to read blob data length", err, false, nil)
	}

	dataLen := binary.BigEndian.Uint16(buf[0:2])
	if dataLen <= 0 {
		return []byte{}, nil // 返回空切片而不是 nil 更安全
	}

	originLen := dataLen
	if dataLen%2 != 0 {
		dataLen++
	}
	data, err := conn.ReadN(int(dataLen))
	if err != nil {
		return nil, util.Wrap("decode_blob_data", util.KindIO,
			"failed to read blob data", err, false, map[string]interface{}{
				"expected_length": dataLen,
			})
	}

	return data[:originLen], nil
}
