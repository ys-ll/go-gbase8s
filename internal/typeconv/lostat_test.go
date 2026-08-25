// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"bytes"
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewLoStat(t *testing.T) {

	ls := NewLoStat()

	if ls == nil {
		t.Fatal("NewLoStat returned nil")
	}

	if ls.lsMagic != 0 {

		t.Fatalf(
			"unexpected lsMagic: got=%d want=0",
			ls.lsMagic,
		)
	}

	if ls.lsSize.Sign != -1 {

		t.Fatalf(
			"unexpected lsSize sign: got=%d want=-1",
			ls.lsSize.Sign,
		)
	}

	if ls.lsUid != 0 {
		t.Fatalf(
			"unexpected uid: got=%d",
			ls.lsUid,
		)
	}

	if ls.lsRefcnt != 0 {

		t.Fatalf(
			"unexpected refcnt: got=%d",
			ls.lsRefcnt,
		)
	}
}

func TestLoStat_ToBytes(t *testing.T) {

	ls := NewLoStat()

	data, err :=
		ls.ToBytes()

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if len(data) != constants.SIZLOSTAT {

		t.Fatalf(
			"unexpected size: got=%d want=%d",
			len(data),
			constants.SIZLOSTAT,
		)
	}

	// lsMagic
	magic :=
		binary.BigEndian.Uint32(
			data[0:4],
		)

	if magic != 0 {

		t.Fatalf(
			"unexpected magic: got=%x want=0",
			magic,
		)
	}

	// lsSize
	// offset:
	// magic 4
	// gbsInt8:
	// low 4
	// high 4
	// sign 2
	// padding 2
	signOffset := 4 + 8

	sign :=
		binary.LittleEndian.Uint16(
			data[signOffset : signOffset+2],
		)

	if sign != 0xffff {

		t.Fatalf(
			"unexpected lsSize sign: got=%x want=ffff",
			sign,
		)
	}
}

func TestLoStat_ToBytes_CustomValue(t *testing.T) {

	ls := NewLoStat()

	ls.lsMagic = 0x12345678
	ls.lsUid = 100
	ls.lsAtime = 200
	ls.lsMtime = 300
	ls.lsMtimeusec = 400
	ls.lsCtime = 500
	ls.lsRefcnt = 600

	data, err :=
		ls.ToBytes()

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got :=
		binary.BigEndian.Uint32(
			data[0:4],
		); got != 0x12345678 {

		t.Fatalf(
			"magic mismatch: got=%x",
			got,
		)
	}

	// 跳过:
	// magic 4
	// gbsInt8 12
	offset := 16

	values := []int32{
		100,
		200,
		300,
		400,
		500,
		600,
	}

	for i, want := range values {

		got :=
			int32(
				binary.BigEndian.Uint32(
					data[offset+i*4:],
				),
			)

		if got != want {

			t.Fatalf(
				"field %d mismatch: got=%d want=%d",
				i,
				got,
				want,
			)
		}
	}
}

func TestTypeID_writeTo(t *testing.T) {

	id := typeID{
		tiType:  10,
		tiSpare: 20,
		tixid:   30,
	}

	buf :=
		make([]byte, 8)

	offset :=
		id.writeTo(
			buf,
			0,
		)

	if offset != 8 {

		t.Fatalf(
			"unexpected offset: got=%d want=8",
			offset,
		)
	}

	expected :=
		make([]byte, 8)

	binary.BigEndian.PutUint16(
		expected[0:2],
		10,
	)

	binary.BigEndian.PutUint16(
		expected[2:4],
		20,
	)

	binary.BigEndian.PutUint32(
		expected[4:8],
		30,
	)

	if !bytes.Equal(buf, expected) {

		t.Fatalf(
			"bytes mismatch:\n got=%x\nwant=%x",
			buf,
			expected,
		)
	}
}
