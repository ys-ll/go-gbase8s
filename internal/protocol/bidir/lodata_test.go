// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// =====================
// NewLodata
// =====================

func TestNewLodata(t *testing.T) {
	tests := []struct {
		name              string
		opType            int16
		lofd              int16
		data              []byte
		expectedTotalSize int32
		expectedChunkSize int16
		expectedOffset    int64
	}{
		{
			name:              "正常构造，data 非空",
			opType:            constants.LO_WRITEWITHSEEK,
			lofd:              1,
			data:              []byte{0x01, 0x02, 0x03},
			expectedTotalSize: 3,
			expectedChunkSize: constants.RwBufSize,
			expectedOffset:    0,
		},
		{
			name:              "data 为空",
			opType:            constants.LO_WRITEWITHSEEK,
			lofd:              2,
			data:              []byte{},
			expectedTotalSize: 0,
			expectedChunkSize: constants.RwBufSize,
			expectedOffset:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLodata(tt.opType, tt.lofd, tt.data)

			if l == nil {
				t.Fatal("期望返回非 nil，但得到 nil")
			}
			if l.sqType != constants.SQ_LODATA {
				t.Errorf("sqType 不匹配：期望 %v，实际 %v", constants.SQ_LODATA, l.sqType)
			}
			if l.opType != tt.opType {
				t.Errorf("opType 不匹配：期望 %d，实际 %d", tt.opType, l.opType)
			}
			if l.lofd != tt.lofd {
				t.Errorf("lofd 不匹配：期望 %d，实际 %d", tt.lofd, l.lofd)
			}
			if l.totalSize != tt.expectedTotalSize {
				t.Errorf("totalSize 不匹配：期望 %d，实际 %d", tt.expectedTotalSize, l.totalSize)
			}
			if l.chunkSize != tt.expectedChunkSize {
				t.Errorf("chunkSize 不匹配：期望 %d，实际 %d", tt.expectedChunkSize, l.chunkSize)
			}
			if l.offset != tt.expectedOffset {
				t.Errorf("offset 不匹配：期望 %d，实际 %d", tt.expectedOffset, l.offset)
			}
		})
	}
}

// =====================
// NewLodataByCn
// =====================

func TestNewLodataByCn(t *testing.T) {
	tests := []struct {
		name              string
		opType            int16
		lofd              int16
		totalSize         int32
		expectedChunkSize int16
		expectedOffset    int64
	}{
		{
			name:              "正常构造",
			opType:            constants.LO_READWITHSEEK,
			lofd:              1,
			totalSize:         1024,
			expectedChunkSize: constants.RwBufSize,
			expectedOffset:    0,
		},
		{
			name:              "totalSize 为零",
			opType:            constants.LO_READWITHSEEK,
			lofd:              0,
			totalSize:         0,
			expectedChunkSize: constants.RwBufSize,
			expectedOffset:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLodataByCn(tt.opType, tt.lofd, tt.totalSize)

			if l == nil {
				t.Fatal("期望返非 nil，反而得到 nil")
			}
			if l.sqType != constants.SQ_LODATA {
				t.Errorf("sqType 不匹配：期望 %v，实际 %v", constants.SQ_LODATA, l.sqType)
			}
			if l.totalSize != tt.totalSize {
				t.Errorf("totalSize 不匹配：期望 %d，实际 %d", tt.totalSize, l.totalSize)
			}
			if l.chunkSize != tt.expectedChunkSize {
				t.Errorf("chunkSize 不匹配：期望 %d，实际 %d", tt.expectedChunkSize, l.chunkSize)
			}
			if l.offset != tt.expectedOffset {
				t.Errorf("offset 不匹配：期望 %d，实际 %d", tt.expectedOffset, l.offset)
			}
			if l.data != nil {
				t.Errorf("data 应为 nil，实际 %v", l.data)
			}
		})
	}
}

// =====================
// EncodeMsg
// =====================

func TestLodataEncodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		opType    int16
		lofd      int16
		data      []byte
		expectErr bool
	}{
		{
			name:      "LO_READWITHSEEK 编码成功",
			opType:    constants.LO_READWITHSEEK,
			lofd:      1,
			data:      nil,
			expectErr: false,
		},
		{
			name:      "LO_WRITEWITHSEEK data 非空编码成功",
			opType:    constants.LO_WRITEWITHSEEK,
			lofd:      1,
			data:      []byte{0x01, 0x02, 0x03},
			expectErr: false,
		},
		{
			name:      "LO_WRITEWITHSEEK data 为空编码成功",
			opType:    constants.LO_WRITEWITHSEEK,
			lofd:      1,
			data:      []byte{},
			expectErr: false,
		},
		{
			name:      "LO_WRITEWITHSEEK data 超过 R_W_BUFSIZ 分批编码",
			opType:    constants.LO_WRITEWITHSEEK,
			lofd:      1,
			data:      make([]byte, constants.RwBufSize+100),
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLodata(tt.opType, tt.lofd, tt.data)

			got, err := l.EncodeMsg()

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if len(got) < 2 {
				t.Errorf("编码结果过短：长度 %d", len(got))
				return
			}
			expectedType := uint16(constants.SQ_LODATA)
			actualType := binary.BigEndian.Uint16(got[0:2])
			if actualType != expectedType {
				t.Errorf("sqType 不匹配：期望 0x%04X，实际 0x%04X", expectedType, actualType)
			}
		})
	}
}

// =====================
// PacketAttributes
// =====================

func TestLodataPacketAttributes(t *testing.T) {
	tests := []struct {
		name          string
		opType        int16
		lofd          int16
		data          []byte
		expectedLabel string
		expectedKeys  []string
	}{
		{
			name:          "返回正确 label 和全部属性",
			opType:        constants.LO_READWITHSEEK,
			lofd:          1,
			data:          []byte{},
			expectedLabel: constants.SQ_LODATA.String(),
			expectedKeys:  []string{"OpType", "Lofd", "TotalSize", "ChunkSize", "Offset", "Whence"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLodata(tt.opType, tt.lofd, tt.data)

			label, attrs := l.PacketAttributes()

			if label != tt.expectedLabel {
				t.Errorf("label 不匹配：期望 %q，实际 %q", tt.expectedLabel, label)
			}
			if len(attrs) != len(tt.expectedKeys) {
				t.Errorf("attrs 长度不匹配：期望 %d，实际 %d", len(tt.expectedKeys), len(attrs))
				return
			}
			for i, key := range tt.expectedKeys {
				if attrs[i].Key != key {
					t.Errorf("attrs[%d].Key 不匹配：期望 %q，实际 %q", i, key, attrs[i].Key)
				}
			}
		})
	}
}

// =====================
// NewLodataResp
// =====================

func TestNewLodataResp(t *testing.T) {
	tests := []struct {
		name      string
		expectNil bool
	}{
		{
			name:      "正常构造，返回非 nil",
			expectNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLodataResp()

			if tt.expectNil && l != nil {
				t.Errorf("期望返回的是 nil，得到了非 nil")
			}
			if !tt.expectNil && l == nil {
				t.Errorf("期望返回非 nil，但是得到 nil")
			}
		})
	}
}

// =====================
// LodataResponse DecodeMsg
// =====================

func buildLodataReadBuf(opType uint16, totalSize, partSize int32, data []byte) []byte {
	var buf []byte

	// opType 2字节
	ob := make([]byte, 2)
	binary.BigEndian.PutUint16(ob, opType)
	buf = append(buf, ob...)

	// totalSize 4字节
	tsb := make([]byte, 4)
	binary.BigEndian.PutUint32(tsb, uint32(totalSize))
	buf = append(buf, tsb...)

	// partSize 4字节
	psb := make([]byte, 4)
	binary.BigEndian.PutUint32(psb, uint32(partSize))
	buf = append(buf, psb...)

	// data（补齐偶数）
	padded := make([]byte, partSize)
	copy(padded, data)
	if partSize%2 != 0 {
		padded = append(padded, 0x00)
	}
	buf = append(buf, padded...)

	return buf
}

func buildLodataWriteBuf(opType uint16, totalSize int32) []byte {
	var buf []byte

	ob := make([]byte, 2)
	binary.BigEndian.PutUint16(ob, opType)
	buf = append(buf, ob...)

	tsb := make([]byte, 4)
	binary.BigEndian.PutUint32(tsb, uint32(totalSize))
	buf = append(buf, tsb...)

	return buf
}

func TestLodataRespDecodeMsg(t *testing.T) {
	tests := []struct {
		name            string
		readBuf         []byte
		expectedOpType  uint16
		expectedTotal   int32
		expectedDataLen int
		expectErr       bool
	}{
		{
			name:            "LO_READ 正常解码",
			readBuf:         buildLodataReadBuf(constants.LO_READ, 3, 3, []byte{0x01, 0x02, 0x03}),
			expectedOpType:  constants.LO_READ,
			expectedTotal:   3,
			expectedDataLen: 3,
			expectErr:       false,
		},
		{
			name:            "LO_READWITHSEEK 正常解码",
			readBuf:         buildLodataReadBuf(constants.LO_READWITHSEEK, 3, 3, []byte{0x0A, 0x0B, 0x0C}),
			expectedOpType:  constants.LO_READWITHSEEK,
			expectedTotal:   3,
			expectedDataLen: 3,
			expectErr:       false,
		},
		{
			name:            "LO_WRITE 正常解码",
			readBuf:         buildLodataWriteBuf(constants.LO_WRITE, 10),
			expectedOpType:  constants.LO_WRITE,
			expectedTotal:   10,
			expectedDataLen: 0,
			expectErr:       false,
		},
		{
			name:            "LO_WRITEWITHSEEK 正常解码",
			readBuf:         buildLodataWriteBuf(constants.LO_WRITEWITHSEEK, 20),
			expectedOpType:  constants.LO_WRITEWITHSEEK,
			expectedTotal:   20,
			expectedDataLen: 0,
			expectErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransportWithData{readBuf: tt.readBuf}
			l := NewLodataResp()

			res, err := l.DecodeMsg(conn)

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if res.SqType != constants.SQ_LODATA {
				t.Errorf("SqType 不匹配：期望 %v，实际 %v", constants.SQ_LODATA, res.SqType)
			}
			if res.OpType != tt.expectedOpType {
				t.Errorf("OpType 不匹配：期望 %d，实际 %d", tt.expectedOpType, res.OpType)
			}
			if res.TotalSize != tt.expectedTotal {
				t.Errorf("TotalSize 不匹配：期望 %d，实际 %d", tt.expectedTotal, res.TotalSize)
			}
			if len(res.Data) != tt.expectedDataLen {
				t.Errorf("Data 长度不匹配：期望 %d，实际 %d", tt.expectedDataLen, len(res.Data))
			}
		})
	}
}
