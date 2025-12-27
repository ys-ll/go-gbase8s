package bidir

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

const R_W_BUFSIZ = 32000 // 最大读/写缓冲区大小

type lodata struct {
	sqType    constants.ProtocolType
	opType    int16
	lofd      int16
	totalSize int32
	chunkSize int16
	offset    int64 // gbint8
	whence    int16
	data      []byte
}

func NewLodata(optype, lofd int16, data []byte) *lodata {
	return &lodata{
		sqType:    constants.SQ_LODATA,
		opType:    optype,
		lofd:      lofd,
		totalSize: int32(len(data)),
		chunkSize: R_W_BUFSIZ,
		offset:    0,
		data:      data,
	}
}

func (l *lodata) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(l.sqType)); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WriteShort(&buf, l.opType); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WriteShort(&buf, l.lofd); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WriteInt(&buf, l.totalSize); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WriteShort(&buf, l.chunkSize); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}

	if l.opType == constants.LO_WRITEWITHSEEK {
		if err := util.WriteInt64AsGbInt8(&buf, l.offset); err != nil {
			return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
		}
		if err := util.WriteShort(&buf, l.whence); err != nil {
			return nil, util.Wrap("encode_getroutine_sendFparam", util.KindIO, "failed to write sendFparam", err)
		}
	}

	// 分批发送数据
	data := l.data
	for len(data) > 0 {
		batchSize := len(data)
		if batchSize > R_W_BUFSIZ {
			batchSize = R_W_BUFSIZ
		}
		currentBatch := data[:batchSize]
		if err := util.WriteShort(&buf, int16(len(currentBatch))); err != nil {
			return nil, util.Wrap("encode_lodata", util.KindIO, "failed to write batch size", err)
		}
		if _, err := util.WriteBytes(&buf, currentBatch); err != nil {
			return nil, util.Wrap("encode_lodata", util.KindIO, "failed to write batch data", err)
		}
		if len(data) <= batchSize && len(currentBatch)%2 != 0 {
			buf.WriteByte(0x00) // 补齐一个空格字符
		}
		data = data[batchSize:]
	}

	return buf.Bytes(), nil
}
func (l *lodata) PacketAttributes() (string, []protocol.PacketAttribute) {
	return l.sqType.String(), []protocol.PacketAttribute{
		{Key: "OpType", Value: l.opType},
		{Key: "Lofd", Value: l.lofd},
		{Key: "TotalSize", Value: l.totalSize},
		{Key: "ChunkSize", Value: l.chunkSize},
		{Key: "Offset", Value: l.offset},
		{Key: "Whence", Value: l.whence},
	}
}

// S->C (10)				Time: 2025-12-23 03:40:05.55055
// 	SQ_LODATA
// 		 Optype : 3
// 		 Total Size: 1000
// 	SQ_EOT

type lodataResponse struct {
}

func NewLodataResp() *lodataResponse {
	return &lodataResponse{}
}

func (l *lodataResponse) DecodeMsg(conn util.Transport) (*protocol.LodataResponse, error) {
	opTypeByte, err := conn.ReadN(2)
	if err != nil {
		return nil, util.Wrap("decode_getroutine_response", util.KindIO, "failed to read handle", err)
	}
	opType := binary.BigEndian.Uint16(opTypeByte)

	var totalSize int32 = 0
	if opType == constants.LO_WRITE || opType == constants.LO_WRITEWITHSEEK {
		opTypeByte, _ := conn.ReadN(4)
		totalSize = int32(binary.BigEndian.Uint32(opTypeByte))

		fmt.Println(uint32(totalSize), totalSize)

		if totalSize < 0 {
			conn.ReadN(4) // amout write
		}
	}

	resp := &protocol.LodataResponse{
		SqType:    constants.SQ_GETROUTINE,
		OpType:    opType,
		TotalSize: totalSize,
	}
	return resp, nil
}
