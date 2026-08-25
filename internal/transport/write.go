// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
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

func WriteInt64AsGbInt8(buf *bytes.Buffer, value int64) error {
	var sign int16
	var data0, data1 uint32
	if value >= 0 {
		sign = 1
		unsignedVal := uint64(value)
		data0 = uint32(unsignedVal & 0xFFFFFFFF)         // 低32位
		data1 = uint32((unsignedVal >> 32) & 0xFFFFFFFF) // 高32位
	} else {
		sign = -1
		unsignedVal := uint64(-value)
		data0 = uint32(unsignedVal & 0xFFFFFFFF)         // 低32位
		data1 = uint32((unsignedVal >> 32) & 0xFFFFFFFF) // 高32位
	}
	if err := binary.Write(buf, binary.BigEndian, sign); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, data0); err != nil { // 写低位
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, data1); err != nil { // 写高位
		return err
	}
	return nil
}

func WriteByte(buf *bytes.Buffer, v byte) error {
	return buf.WriteByte(v)
}

func WriteBytes(buf *bytes.Buffer, v []byte) (int, error) {
	return buf.Write(v)
}

func WriteFixedStr(buf *bytes.Buffer, s string, fixedLen int) error {
	if fixedLen < 0 {
		return fmt.Errorf("WriteFixedStr: negative fixedLen %d", fixedLen)
	}
	data := make([]byte, fixedLen)
	copy(data, s)
	_, err := buf.Write(data)
	return err
}

func WriteCLenStyleStr(buf *bytes.Buffer, s string) error {
	data := []byte(s)
	data = append(data, nullByte)
	if len(data) > math.MaxUint16 {
		return fmt.Errorf("WriteCLenStyleStr: encoded length %d exceeds uint16 max", len(data))
	}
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
		if originLen > math.MaxUint32 {
			return fmt.Errorf("writePadLenAndBlkStr: length %d exceeds uint32 max", originLen)
		}
		if err := WriteUInt(buf, uint32(originLen)); err != nil {
			return err
		}
	} else {
		if originLen > math.MaxUint16 {
			return fmt.Errorf("writePadLenAndBlkStr: length %d exceeds uint16 max", originLen)
		}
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
