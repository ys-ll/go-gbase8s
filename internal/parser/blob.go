// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"encoding/binary"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const (
	BLOB_SIZE = 64
)

// 定义结构体
type tBlob struct {
	TbFlags     int16 // stint - 2 bytes
	TbFd        int16 // stint - 2 bytes
	TbSockid    int16 // stint - 2 bytes
	TbPadding   int16 // stint - 2 bytes
	TbColoff    int32 // stlong - 4 bytes
	TbTblspace  int32 // stlong - 4 bytes
	TbStart     int32 // stlong - 4 bytes
	TbEnd       int32 // stlong - 4 bytes
	TbSize      int32 // stlong - 4 bytes
	TbAddr      int32 // stlong - 4 bytes
	TbFamily    int32 // stlong - 4 bytes
	TbVolume    int32 // stlong - 4 bytes
	TbMedium    int16 // stint - 2 bytes
	TbBstamp    int16 // stint - 2 bytes
	TbReserved1 int32 // stlong - 4 bytes
	TbReserved2 int32 // stlong - 4 bytes
	TbReserved3 int32 // stlong - 4 bytes
	TbReserved4 int32 // stlong - 4 bytes
	TbReserved5 int32 // stlong - 4 bytes
	// 总计: 8 + 40 + 4 + 20 = 72 bytes (需要调整到64)
}

// Serialize 顺序序列化
func (t *tBlob) Serialize() []byte {
	buf := make([]byte, BLOB_SIZE)

	// stint(tblobp->tb_fd, buf);  // offset 0
	binary.BigEndian.PutUint16(buf[0:], uint16(t.TbFd))

	// stint(tblobp->tb_padding, buf + 2);  // offset 2
	binary.BigEndian.PutUint16(buf[2:], uint16(t.TbPadding))

	// stlong(tblobp->tb_coloff, buf + 4);  // offset 4
	binary.BigEndian.PutUint32(buf[4:], uint32(t.TbColoff))

	// stlong(tblobp->tb_tblspace, buf + 8);  // offset 8
	binary.BigEndian.PutUint32(buf[8:], uint32(t.TbTblspace))

	// stlong(tblobp->tb_start, buf + 12);  // offset 12
	binary.BigEndian.PutUint32(buf[12:], uint32(t.TbStart))

	// stlong(tblobp->tb_end, buf + 16);  // offset 16
	binary.BigEndian.PutUint32(buf[16:], uint32(t.TbEnd))

	// stlong(tblobp->tb_size, buf + 20);  // offset 20
	binary.BigEndian.PutUint32(buf[20:], uint32(t.TbSize))

	// stlong(tblobp->tb_addr, buf + 24);  // offset 24
	binary.BigEndian.PutUint32(buf[24:], uint32(t.TbAddr))

	// stlong(tblobp->tb_family, buf + 28);  // offset 28
	binary.BigEndian.PutUint32(buf[28:], uint32(t.TbFamily))

	// stlong(tblobp->tb_volume, buf + 32);  // offset 32
	binary.BigEndian.PutUint32(buf[32:], uint32(t.TbVolume))

	// stint(tblobp->tb_medium, buf + 36);  // offset 36
	binary.BigEndian.PutUint16(buf[36:], uint16(t.TbMedium))

	// stint(tblobp->tb_bstamp, buf + 38);  // offset 38
	binary.BigEndian.PutUint16(buf[38:], uint16(t.TbBstamp))

	// stint(tblobp->tb_sockid, buf + 40);  // offset 40
	binary.BigEndian.PutUint16(buf[40:], uint16(t.TbSockid))

	// stint(tblobp->tb_flags, buf + 42);  // offset 42
	binary.BigEndian.PutUint16(buf[42:], uint16(t.TbFlags))

	// stlong(tblobp->tb_reserved1, buf + 44);  // offset 44
	binary.BigEndian.PutUint32(buf[44:], uint32(t.TbReserved1))

	// stlong(tblobp->tb_reserved2, buf + 48);  // offset 48
	binary.BigEndian.PutUint32(buf[48:], uint32(t.TbReserved2))

	// stlong(tblobp->tb_reserved3, buf + 52);  // offset 52
	binary.BigEndian.PutUint32(buf[52:], uint32(t.TbReserved3))

	// stlong(tblobp->tb_reserved4, buf + 56);  // offset 56
	binary.BigEndian.PutUint32(buf[56:], uint32(t.TbReserved4))

	// stlong(tblobp->tb_reserved5, buf + 60);  // offset 60
	binary.BigEndian.PutUint32(buf[60:], uint32(t.TbReserved5))

	// 总计: 64 bytes ✓
	return buf
}

// ReadBlob 从字节数组中读取BLOB结构
func readBlob(data []byte) (*tBlob, error) {
	if len(data) < BLOB_SIZE {
		return nil, util.Newf("read_blob", util.KindProtocol, "data too short: need %d bytes, got %d", BLOB_SIZE, len(data))
	}

	blob := &tBlob{}
	offset := 0

	// 读取 int16 字段
	blob.TbFd = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	blob.TbPadding = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	// 读取 int32 字段
	blob.TbColoff = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbTblspace = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbStart = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbEnd = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbSize = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbAddr = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbFamily = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbVolume = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbMedium = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	blob.TbBstamp = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	blob.TbSockid = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	blob.TbFlags = int16(binary.BigEndian.Uint16(data[offset:]))
	offset += 2

	blob.TbReserved1 = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbReserved2 = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbReserved3 = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbReserved4 = int32(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	blob.TbReserved5 = int32(binary.BigEndian.Uint32(data[offset:]))

	return blob, nil
}

// IsNull 检查BLOB是否为NULL
func (t *tBlob) IsNull() bool {
	return (t.TbFlags & constants.BLOB_NULL) != 0
}
