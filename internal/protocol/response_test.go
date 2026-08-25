// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package protocol

import (
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestProtocolsResponsePacketAttributes(t *testing.T) {

	resp := &ProtocolsResponse{
		SqType: constants.SQ_PROTOCOLS,
		Len:    3,
		Data:   []byte{1, 2, 3},
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_PROTOCOLS.String() {
		t.Fatalf("case:pa unexpected name: %s", name)
	}

	if len(attrs) != 2 {
		t.Fatalf("case:pa expected 2 attrs, got %d", len(attrs))
	}
}

func TestGetroutineResponsePacketAttributes(t *testing.T) {

	resp := &GetroutineResponse{
		SqType:    constants.SQ_GETROUTINE,
		HandlerID: 123,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_GETROUTINE.String() {
		t.Fatalf("case:pab unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("case:pab expected 1 attr")
	}

	if attrs[0].Value != uint32(123) {
		t.Fatalf("case:pab unexpected handler")
	}
}

func TestFproutineResponsePacketAttributes(t *testing.T) {

	resp := &FproutineResponse{
		SqType: constants.SQ_FPROUTINE,
		Valuser: []PrintValue{
			{
				SqType:    constants.SQLINT,
				Indicator: 1,
				Precision: 2,
				Value:     123,
			},
		},
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_FPROUTINE.String() {
		t.Fatalf("case:rpb unexpected name")
	}

	if len(attrs) != 1 {
		t.Fatalf("case:rpb expected attrs")
	}
}

func TestLodataResponsePacketAttributes(t *testing.T) {

	resp := &LodataResponse{
		SqType:    constants.SQ_LODATA,
		OpType:    1,
		TotalSize: 100,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_LODATA.String() {
		t.Fatalf("case:pb unexpected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("case:pb expected 2 attrs")
	}
}

func TestCostResponsePacketAttributes(t *testing.T) {

	resp := &CostResponse{
		SqType: constants.SQ_COST,
		Rows:   10,
		RowIO:  20,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_COST.String() {
		t.Fatalf("case:cpb unexpected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("case:cpb expected 2 attrs")
	}
}

func TestBlobResponsePacketAttributes(t *testing.T) {

	resp := &BlobResponse{
		SqType: constants.SQ_BLOB,
		Data:   make([]byte, 2048),
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_BLOB.String() {
		t.Fatalf("case:xpb unexpected name")
	}

	if len(attrs) != 1 {
		t.Fatalf("case:xpb expected 1 attr")
	}

	str, ok := attrs[0].Value.(string)
	if !ok {
		t.Fatalf("case:xpb expected string")
	}

	if !strings.Contains(str, "2048 bytes") {
		t.Fatalf("case:xpb unexpected value: %s", str)
	}
}

func TestXactstatResponsePacketAttributes(t *testing.T) {

	resp := &XactstatResponse{
		SqType:   constants.SQ_XACTSTAT,
		Event:    1,
		NewLevel: 2,
		OldLevel: 3,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_XACTSTAT.String() {
		t.Fatalf("case:xpb unexpected name")
	}

	if len(attrs) != 3 {
		t.Fatalf("case:xpb expected 3 attrs")
	}
}

func TestDoneResponsePacketAttributes(t *testing.T) {

	resp := &DoneResponse{
		SqType:      constants.SQ_DONE,
		WarningCode: 1,
		Rows:        2,
		RowID:       3,
		SerialID:    4,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_DONE.String() {
		t.Fatalf("case:dpb unexpected name")
	}

	if len(attrs) != 4 {
		t.Fatalf("case:dpb expected 4 attrs")
	}
}

func TestInsertDoneResponsePacketAttributes(t *testing.T) {

	resp := &InsertDoneResponse{
		SqType:      constants.SQ_INSERTDONE,
		SerialID:    100,
		RefSerialID: 200,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_INSERTDONE.String() {
		t.Fatalf("case:ipb unexpected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("case:ipb expected 2 attrs")
	}
}

func TestErrorResponseError(t *testing.T) {

	resp := &ErrorResponse{
		ErrCode:  -201,
		ISAMCode: -100,
		ErrMsg:   "syntax error",
	}

	msg := resp.Error()

	if !strings.Contains(msg, "syntax error") {
		t.Fatalf("case:epb unexpected error string")
	}

	if !strings.Contains(msg, "-201") {
		t.Fatalf("case:epb unexpected error code")
	}
}

func TestErrorResponsePacketAttributes(t *testing.T) {

	resp := &ErrorResponse{
		SqType:   constants.SQ_ERR,
		ErrCode:  -1,
		ISAMCode: -2,
		Offset:   3,
		ErrLen:   4,
		ErrMsg:   "abc",
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_ERR.String() {
		t.Fatalf("case:erpb unexpected name")
	}

	if len(attrs) != 5 {
		t.Fatalf("case:erpb expected 5 attrs")
	}
}

func TestDescResponsePacketAttributes(t *testing.T) {

	resp := &DescResponse{
		SqType:    constants.SQ_DESCRIBE,
		StmtType:  1,
		StmtID:    2,
		ECost:     3,
		TupleSize: 4,
		TableSize: 5,
		Output:    1,
		Fields: []DescFieldInfo{
			{
				Idx:    1,
				Offset: 2,
				Type:   constants.SQLINT,
				Len:    4,
				Name:   "id",
			},
		},
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_DESCRIBE.String() {
		t.Fatalf("case:drpb unexpected name")
	}

	if len(attrs) == 0 {
		t.Fatalf("case:drpb expected attrs")
	}
}

func TestDescResponsePacketAttributesWithExtInfo(t *testing.T) {

	resp := &DescResponse{
		SqType: constants.SQ_DESCRIBE,
		Fields: []DescFieldInfo{
			{
				Name: "obj",
				ExtInfo: DescExtInfo{
					ExtID:         1,
					OwnerName:     "owner",
					ExtTypeName:   "type",
					PassByRefFlag: 1,
					Alignment:     2,
					SourceType:    3,
				},
			},
		},
	}

	_, attrs := resp.PacketAttributes()

	if len(attrs) == 0 {
		t.Fatalf("case:00 expected attrs")
	}
}

func TestTupleResponsePacketAttributes(t *testing.T) {

	resp := &TupleResponse{
		SqType:   constants.SQ_TUPLE,
		WarnCode: 1,
		TupleLen: 10,
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_TUPLE.String() {
		t.Fatalf("case:ttpb unexpected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("case:ttpb expected 2 attrs")
	}
}

func TestTupleListPacketAttributes(t *testing.T) {

	list := &TupleList{
		Tuples: []*TupleResponse{
			{
				SqType:   constants.SQ_TUPLE,
				WarnCode: 1,
				TupleLen: 2,
			},
		},
	}

	name, attrs := list.PacketAttributes()

	if name != constants.SQ_TUPLE.String() {
		t.Fatalf("case:tllpb unexpected name")
	}

	if len(attrs) == 0 {
		t.Fatalf("case:tllpb expected attrs")
	}
}

func TestIdescResponsePacketAttributes(t *testing.T) {

	resp := &IdescResponse{
		SqType:   constants.SQ_IDESCRIBE,
		FieldCnt: 1,
		Fields: []IdescField{
			{
				SqlType: constants.SQLINT,
				Length:  4,
			},
		},
	}

	name, attrs := resp.PacketAttributes()

	if name != constants.SQ_IDESCRIBE.String() {
		t.Fatalf("case:idlpb unexpected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("case:idlpb expected attrs")
	}
}

func TestIdescResponsePacketAttributesWithExtInfo(t *testing.T) {

	resp := &IdescResponse{
		SqType: constants.SQ_IDESCRIBE,
		Fields: []IdescField{
			{
				SqlType: constants.SQLUDTFIXED,
				Length:  100,
				ExtInfo: DescExtInfo{
					ExtID:         1,
					OwnerName:     "owner",
					ExtTypeName:   "type",
					PassByRefFlag: 1,
					Alignment:     2,
					SourceType:    3,
				},
			},
		},
	}

	_, attrs := resp.PacketAttributes()

	if len(attrs) == 0 {
		t.Fatalf("case:iprpb expected attrs")
	}
}

func TestNilLogFieldPacketAttributes(t *testing.T) {

	resp := &NilLogField{
		Name: "TEST",
	}

	name, attrs := resp.PacketAttributes()

	if name != "TEST" {
		t.Fatalf("case:nfpb unexpected name")
	}

	if len(attrs) != 0 {
		t.Fatalf("case:nfpb expected empty attrs")
	}
}
