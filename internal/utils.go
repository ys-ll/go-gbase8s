package internal

import (
	"bytes"
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
)

const (
	nullByte    byte = 0x00
	incomplete       = "INCOMPLETE SQTYPE"
	invalidData      = "INVALID DATA"
)

func WriteShort(buf *bytes.Buffer, v uint16) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteInt(buf *bytes.Buffer, v uint32) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteLong(buf *bytes.Buffer, v uint64) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteByte(buf *bytes.Buffer, v byte) error {
	return buf.WriteByte(v)
}

func WriteBytes(buf *bytes.Buffer, v []byte) (int, error) {
	return buf.Write(v)
}

func WriteFixedStr(buf *bytes.Buffer, s string, fixedLen int) error {
	data := make([]byte, fixedLen)
	copy(data, s)
	_, err := buf.Write(data)
	return err
}

func WriteCLenStyleStr(buf *bytes.Buffer, s string) error {
	data := []byte(s)
	data = append(data, nullByte)
	if err := WriteShort(buf, uint16(len(data))); err != nil {
		return err
	}
	_, err := buf.Write(data)
	return err
}

func WritePadLenBlkStr(buf *bytes.Buffer, s string) error {
	data := []byte(s)
	originLen := uint16(len(data))
	if err := WriteShort(buf, originLen); err != nil {
		return err
	}
	if originLen%2 == 1 {
		data = append(data, nullByte)
	}
	_, err := buf.Write(data)
	return err
}

func GetSqName(data []byte) string {
	if data == nil {
		return invalidData
	}
	if len(data) < 2 {
		return incomplete
	}
	pt := constants.ProtocolType(uint16(data[0])<<8 | uint16(data[1]))
	return pt.String()
}

func GetSqTypeName(t uint16) string {
	pt := constants.ProtocolType(t)
	return pt.String()
}
