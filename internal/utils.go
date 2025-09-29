package internal

import (
	"bytes"
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
)

func WriteShort(buf *bytes.Buffer, v uint16) {
	binary.Write(buf, binary.BigEndian, v)
}

func WriteInt(buf *bytes.Buffer, v uint32) {
	binary.Write(buf, binary.BigEndian, v)
}

func WriteLong(buf *bytes.Buffer, v uint64) {
	binary.Write(buf, binary.BigEndian, v)
}

func WriteByte(buf *bytes.Buffer, v byte) {
	buf.WriteByte(v)
}

func WriteBytes(buf *bytes.Buffer, v []byte) {
	buf.Write(v)
}

func WriteStrPadBlk(buf *bytes.Buffer, s string) {
	data, _ := PadStrToEvenBytes(s)
	buf.Write(data)
}

func WriteStrCStyle(buf *bytes.Buffer, s string) {
	data := []byte(s)
	data = append(data, 0x00)
	WriteShort(buf, uint16(len(data)))
	buf.Write(data)
}

// WriteFixedBlk writes a string to the buffer with a fixed length.
// If the string is shorter than the fixed length, it is padded with null bytes.
// If the string is longer, it is truncated to the fixed length.
func WriteFixedBlk(buf *bytes.Buffer, s string, fixedLen int) {
	data := []byte(s)
	if len(data) >= fixedLen {
		buf.Write(data[:fixedLen])
	} else {
		buf.Write(data)
		for i := 0; i < fixedLen-len(data); i++ {
			buf.WriteByte(0)
		}
	}
}

// PadStringToEvenBytes 将字符串编码为字节，并在长度为奇数时末尾补 0x00，使其长度为偶数。
func PadStrToEvenBytes(s string) ([]byte, uint16) {
	b := []byte(s)
	originLen := uint16(len(b))
	if originLen%2 == 1 {
		b = append(b, 0x00) // 补一个零字节
	}
	return b, originLen
}

func GetSqName(data []byte) string {
	if len(data) < 2 {
		return "INCOMPLETE SQTYPE"
	}
	pt := constants.ProtocolType(uint16(data[0])<<8 | uint16(data[1]))
	return pt.String()
}

func GetSqTypeName(t uint16) string {
	pt := constants.ProtocolType(t)
	return pt.String()
}
