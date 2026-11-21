// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewCreateLoSpec(t *testing.T) {

	spec := NewCreateLoSpec()

	if spec == nil {
		t.Fatal("NewCreateLoSpec returned nil")
	}

	if spec.csMagic != 0xedfedada {
		t.Fatalf(
			"unexpected magic: got=%x want=%x",
			spec.csMagic,
			uint32(0xedfedada),
		)
	}

	if spec.csUD.csOpenFlags != 0x00000100 {

		t.Fatalf(
			"unexpected csOpenFlags: got=%x want=%x",
			spec.csUD.csOpenFlags,
			0x00000100,
		)
	}

	if spec.csUD.estimatedNbytes.Sign != -1 {

		t.Fatalf(
			"unexpected estimatedNbytes sign: got=%d want=-1",
			spec.csUD.estimatedNbytes.Sign,
		)
	}

	if spec.csUD.sizeLimit.Sign != -1 {

		t.Fatalf(
			"unexpected sizeLimit sign: got=%d want=-1",
			spec.csUD.sizeLimit.Sign,
		)
	}

	if spec.csUD.extentSizeKbytes != -1 {

		t.Fatalf(
			"unexpected extent size: got=%d want=-1",
			spec.csUD.extentSizeKbytes,
		)
	}

	if spec.csCol.creatTabid != -1 {

		t.Fatalf(
			"unexpected creatTabid: got=%d want=-1",
			spec.csCol.creatTabid,
		)
	}

	if spec.csCol.creatColid != -1 {

		t.Fatalf(
			"unexpected creatColid: got=%d want=-1",
			spec.csCol.creatColid,
		)
	}
}

func TestLoCreateSpec_ToBytes(t *testing.T) {

	spec := NewCreateLoSpec()

	data, err := spec.ToBytes()

	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if len(data) != constants.SIZLOCREATE {

		t.Fatalf(
			"unexpected size: got=%d want=%d",
			len(data),
			constants.SIZLOCREATE,
		)
	}

	magic :=
		binary.BigEndian.Uint32(
			data[0:4],
		)

	if magic != 0xedfedada {

		t.Fatalf(
			"unexpected magic bytes: got=%x want=%x",
			magic,
			uint32(0xedfedada),
		)
	}
}

func TestLoCreateSpec_writeTo(t *testing.T) {

	spec := NewCreateLoSpec()

	buf :=
		make([]byte, constants.SIZLOCREATE)

	offset :=
		spec.writeTo(
			buf,
			0,
		)

	if offset != constants.SIZLOCREATE {

		t.Fatalf(
			"unexpected offset: got=%d want=%d",
			offset,
			constants.SIZLOCREATE,
		)
	}

	// magic
	if got :=
		binary.BigEndian.Uint32(
			buf[0:4],
		); got != 0xedfedada {

		t.Fatalf(
			"unexpected magic: got=%x want=%x",
			got,
			uint32(0xedfedada),
		)
	}

	// csCreateFlags
	if got :=
		binary.BigEndian.Uint32(
			buf[4:8],
		); got != 0 {

		t.Fatalf(
			"unexpected csCreateFlags: got=%x want=0",
			got,
		)
	}

	// csOpenFlags
	if got :=
		binary.BigEndian.Uint32(
			buf[8:12],
		); got != 0x100 {

		t.Fatalf(
			"unexpected csOpenFlags: got=%x want=0x100",
			got,
		)
	}

	// estimatedNbytes
	// writeTo:
	// low(4)+high(4)+sign(2)+padding(2)
	estimatedOffset := 12

	sign :=
		binary.LittleEndian.Uint16(
			buf[estimatedOffset+8 : estimatedOffset+10],
		)

	if sign != 0xffff {

		t.Fatalf(
			"unexpected estimated sign: got=%x want=ffff",
			sign,
		)
	}
}

func TestLoCreateSpec_writeTo_CustomValue(t *testing.T) {

	spec := NewCreateLoSpec()

	spec.csMagic = 0x12345678

	spec.csUD.csCreateFlags = 10
	spec.csUD.csOpenFlags = 20
	spec.csUD.extentSizeKbytes = 30

	spec.csCol.creatTabid = 100
	spec.csCol.creatColid = 200
	spec.csCol.creatFlags = 300

	buf :=
		make([]byte, constants.SIZLOCREATE)

	offset :=
		spec.writeTo(
			buf,
			0,
		)

	if offset != constants.SIZLOCREATE {

		t.Fatalf(
			"unexpected offset: got=%d",
			offset,
		)
	}

	if got :=
		binary.BigEndian.Uint32(
			buf[0:4],
		); got != 0x12345678 {

		t.Fatalf(
			"magic mismatch: got=%x",
			got,
		)
	}

	if got :=
		binary.BigEndian.Uint32(
			buf[4:8],
		); got != 10 {

		t.Fatalf(
			"create flags mismatch: got=%d",
			got,
		)
	}

	if got :=
		binary.BigEndian.Uint32(
			buf[8:12],
		); got != 20 {

		t.Fatalf(
			"open flags mismatch: got=%d",
			got,
		)
	}
}
