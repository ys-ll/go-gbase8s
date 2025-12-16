// pipe_compose.go
package biz

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
	"github.com/maktub/go-gbase8s/internal/util"
)

// Message 消息接口
type Message interface {
	protocol.PacketLoggable
	EncodeMsg() ([]byte, error)
}

// ResponseHandler 响应处理器（可以返回数据）
type ResponseHandler func(util.Transport) (protocol.PacketLoggable, error)

func ComposeMessages(msgs ...Message) []Message {
	result := make([]Message, 0, len(msgs))
	for _, msg := range msgs {
		if msg != nil {
			result = append(result, msg)
		}
	}
	return result
}

func expectDone() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, util.Wrap("expect_done", util.KindIO, "failed to peek protocol type", err, false, nil)
		}
		if constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes)) != constants.SQ_DONE {
			return &protocol.NilLogField{Name: ""}, nil
		}
		resp, err := sc.NewDoneResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_done", util.KindProtocol,
				"done read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectCost() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, util.Wrap("expect_cost", util.KindIO, "failed to peek protocol type", err, false, nil)
		}
		if constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes)) != constants.SQ_COST {
			return &protocol.NilLogField{Name: ""}, nil
		}
		resp, err := sc.NewCostResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_cost", util.KindProtocol,
				"cost read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectEof() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := bidir.NewEof().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_eof", util.KindProtocol,
				"eof read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectBlob() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := sc.NewBlobResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_blob", util.KindProtocol,
				"blob read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectProtocols() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := bidir.NewProtocols().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_protocols", util.KindProtocol,
				"handshake protocol read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectIdescribe() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := sc.NewIdescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_idescribe", util.KindProtocol,
				"prepare idescribe read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectDescribe() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := sc.NewDescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_describe", util.KindProtocol,
				"prepare describe read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectTuple() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		tuples, err := sc.NewTupleResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_tuple", util.KindProtocol,
				"fetch tuple read failed", err, false, nil)
		}
		return &protocol.TupleList{Tuples: tuples}, nil
	}
}

func expectInsertDone() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, util.Wrap("expect_insertdone", util.KindIO, "failed to peek protocol type", err, false, nil)
		}
		if constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes)) != constants.SQ_INSERTDONE {
			return &protocol.NilLogField{Name: ""}, nil
		}
		resp, err := sc.NewInsertDoneResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindProtocol,
				"insert done read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectXactStat() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, util.Wrap("expect_insertdone", util.KindIO, "failed to peek protocol type", err, false, nil)
		}
		if constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes)) != constants.SQ_XACTSTAT {
			return &protocol.NilLogField{Name: ""}, nil
		}

		resp, err := sc.NewXactstatResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_xact_stat", util.KindProtocol,
				"tx xactstat read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectExit() ResponseHandler {
	return func(conn util.Transport) (protocol.PacketLoggable, error) {
		resp, err := bidir.NewExit().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_exit", util.KindProtocol,
				"exit read failed", err, false, nil)
		}
		return resp, nil
	}
}
