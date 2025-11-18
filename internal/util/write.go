package util

import (
	"bytes"
	"encoding/binary"
)

const nullByte byte = 0x00

func WriteUShort(buf *bytes.Buffer, v uint16) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteUInt(buf *bytes.Buffer, v uint32) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteULong(buf *bytes.Buffer, v uint64) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteShort(buf *bytes.Buffer, v int16) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteInt(buf *bytes.Buffer, v int32) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteLong(buf *bytes.Buffer, v int64) error {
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
	if err := WriteUShort(buf, uint16(len(data))); err != nil {
		return err
	}
	_, err := buf.Write(data)
	return err
}

func WritePadLenBlkStr(buf *bytes.Buffer, s string) error {
	return writePadLenAndBlkStr(buf, s, false)
}

func WritePad4LenBlkStr(buf *bytes.Buffer, s string) error {
	return writePadLenAndBlkStr(buf, s, true)
}

func writePadLenAndBlkStr(buf *bytes.Buffer, s string, isBig bool) error {
	data := []byte(s)
	originLen := len(data)
	if isBig {
		if err := WriteUInt(buf, uint32(originLen)); err != nil {
			return err
		}
	} else {
		if err := WriteUShort(buf, uint16(originLen)); err != nil {
			return err
		}
	}
	if originLen%2 == 1 {
		data = append(data, nullByte)
	}
	_, err := buf.Write(data)
	return err
}
