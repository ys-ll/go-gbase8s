package biz

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
	"github.com/maktub/go-gbase8s/internal/util"
)

// Message 消息接口
type Message interface {
	EncodeMsg() []byte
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
			return nil, fmt.Errorf("done read failed: %w", err)
		}
		return resp, err
	}
}

func expectCost() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewCostResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("cost read failed: %w", err)
		}
		return resp, err
	}
}

func expectEof() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		err := bidir.NewEof().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("eof read failed: %w", err)
		}
		return nil, err
	}
}

func expectProtocols() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := bidir.NewProtocols().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("handshake protocol read failed: %w", err)
		}
		return resp, err
	}
}

func expectIdescribe() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewIdescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("prepare idescribe read failed: %w", err)
		}
		return resp, err
	}
}

func expectDescribe() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewDescribeResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("prepare describe read failed: %w", err)
		}
		return resp, err
	}
}

func expectTuple() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewTupleResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("fetch tuple read failed: %w", err)
		}
		return resp, err
	}
}

func expectOptIndoneAndDoneCostEof() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		result := make(map[string]interface{})
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, err
		}
		sqType := constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes))
		if sqType == constants.SQ_INSERTDONE {
			insertDoneResp, err := sc.NewInsertDoneResp().DecodeMsg(conn)
			if err != nil {
				return nil, fmt.Errorf("insert done read failed: %w", err)
			}
			result["insertdone"] = insertDoneResp
		}
		if sqType != constants.SQ_EOT {
			doneResp, err := sc.NewDoneResp().DecodeMsg(conn)
			if err != nil {
				return nil, fmt.Errorf("done read failed: %w", err)
			}
			result["done"] = doneResp

			costResp, err := sc.NewCostResp().DecodeMsg(conn)
			if err != nil {
				return nil, fmt.Errorf("cost read failed: %w", err)
			}
			result["cost"] = costResp
		}

		err = bidir.NewEof().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("eof read failed: %w", err)
		}
		return result, nil
	}
}

func expectXactStat() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		resp, err := sc.NewXactstatResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("tx xactstat read failed: %w", err)
		}
		return resp, err
	}
}

func expectExit() ResponseHandler {
	return func(conn util.Transport) (interface{}, error) {
		err := bidir.NewExit().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("exit read failed: %w", err)
		}
		return nil, err
	}
}
