// pipe_compose.go
package biz

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
	"github.com/maktub/go-gbase8s/internal/util"
)

// Message 消息接口
type Message interface {
	EncodeMsg() ([]byte, error)
}

// ResponseHandler 响应处理器（可以返回数据）
type ResponseHandler func(util.Transport) (interface{}, error)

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
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewDoneResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_done", util.KindProtocol,
				"done read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectCost() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewCostResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_cost", util.KindProtocol,
				"cost read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectEof() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		err := bidir.NewEof().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_eof", util.KindProtocol,
				"eof read failed", err, false, nil)
		}
		return nil, nil
	}
}

func expectBlob() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewBlobResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_blob", util.KindProtocol,
				"blob read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectProtocols() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := bidir.NewProtocols().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_protocols", util.KindProtocol,
				"handshake protocol read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectIdescribe() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewIdescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_idescribe", util.KindProtocol,
				"prepare idescribe read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectDescribe() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewDescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_describe", util.KindProtocol,
				"prepare describe read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectTuple() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewTupleResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_tuple", util.KindProtocol,
				"fetch tuple read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectOptIndoneAndDoneCostEof() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		result := make(map[string]interface{})
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindIO,
				"failed to peek protocol type", err, false, nil)
		}
		sqType := constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes))
		if sqType == constants.SQ_INSERTDONE {
			insertDoneResp, err := sc.NewInsertDoneResp().DecodeMsg(conn)
			if err != nil {
				return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindProtocol,
					"insert done read failed", err, false, nil)
			}
			result["insertdone"] = insertDoneResp
		}
		if sqType != constants.SQ_EOT {
			doneResp, err := sc.NewDoneResp().DecodeMsg(conn)
			if err != nil {
				return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindProtocol,
					"done read failed", err, false, nil)
			}
			result["done"] = doneResp

			costResp, err := sc.NewCostResp().DecodeMsg(conn)
			if err != nil {
				return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindProtocol,
					"cost read failed", err, false, nil)
			}
			result["cost"] = costResp
		}

		err = bidir.NewEof().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_opt_indone_and_done_cost_eof", util.KindProtocol,
				"eof read failed", err, false, nil)
		}
		return result, nil
	}
}

func expectXactStat() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewXactstatResp().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_xact_stat", util.KindProtocol,
				"tx xactstat read failed", err, false, nil)
		}
		return resp, nil
	}
}

func expectExit() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		err := bidir.NewExit().DecodeMsg(conn)
		if err != nil {
			return nil, util.Wrap("expect_exit", util.KindProtocol,
				"exit read failed", err, false, nil)
		}
		return nil, nil
	}
}
