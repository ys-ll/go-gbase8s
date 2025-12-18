// tuple.go
package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type tupleResponse struct {
	sqType constants.ProtocolType
}

func NewTupleResp() *tupleResponse {
	return &tupleResponse{
		sqType: constants.SQ_TUPLE,
	}
}

func (t *tupleResponse) DecodeMsg(conn util.Transport) (*protocol.TupleResponse, error) {
	// 读取 header
	headerBuf, err := readFully(conn, 6)
	if err != nil {
		return nil, util.Wrap("decode_tuple", util.KindIO,
			"failed to read tuple header", err, false, nil)
	}

	resp := &protocol.TupleResponse{
		SqType:   constants.SQ_TUPLE,
		WarnCode: binary.BigEndian.Uint16(headerBuf[0:2]),
		TupleLen: binary.BigEndian.Uint32(headerBuf[2:6]),
	}

	// 检查长度是否合理，防止内存爆炸
	const maxTupleLen = 100 * 1024 * 1024 // 100MB 上限
	if resp.TupleLen > maxTupleLen {
		return nil, util.Newf("decode_tuple", util.KindInternal,
			"tuple length %d exceeds max %d", resp.TupleLen, maxTupleLen)
	}

	paddedLen := resp.TupleLen
	if resp.TupleLen%2 != 0 {
		paddedLen++
	}

	// 关键：确保完整读取
	fieldsData, err := readFully(conn, int(paddedLen))
	if err != nil {
		return nil, util.Wrap("decode_tuple", util.KindIO,
			"failed to read fields data", err, false, map[string]interface{}{
				"expected_length": paddedLen,
			})
	}
	resp.FieldsData = fieldsData[:resp.TupleLen]
	return resp, nil
}

// 辅助函数：保证读满 n 字节
func readFully(conn util.Transport, n int) ([]byte, error) {
	if n == 0 {
		return []byte{}, nil
	}

	buf := make([]byte, n)
	read := 0
	for read < n {
		// 假设你的 Transport 有底层 Reader
		chunk, err := conn.ReadN(n - read)
		if err != nil {
			return nil, util.Wrap("read_fully", util.KindIO,
				"failed to read data chunk", err, false, map[string]interface{}{
					"read_bytes":     read,
					"expected_bytes": n,
				})
		}
		if len(chunk) == 0 {
			return nil, util.Newf("read_fully", util.KindIO,
				"unexpected EOF: read %d/%d bytes", read, n)
		}
		copy(buf[read:], chunk)
		read += len(chunk)
	}
	return buf, nil
}
