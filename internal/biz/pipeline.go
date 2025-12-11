package biz

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
	"github.com/maktub/go-gbase8s/internal/util"
)

const DefaultBufferSize = 1024

type Pipeline struct {
	conn util.Transport
	buf  []byte
}

func NewPipeline(conn util.Transport) *Pipeline {
	return &Pipeline{
		conn: conn,
		buf:  make([]byte, 0, DefaultBufferSize),
	}
}

// Send 添加要发送的消息
func (p *Pipeline) Send(msgs ...Message) error {
	for i, msg := range msgs {
		if midmsg, err := msg.EncodeMsg(); err != nil {
			return util.Wrap("pipeline_send", util.KindProtocol,
				"failed to send encode message", err, false, nil)
		} else {
			p.buf = append(p.buf, midmsg...)
			protocol.NewProtocolLogger().TraceSend(msg, i == 0)
		}
	}
	return nil
}

// Flush 发送所有缓冲的消息
func (p *Pipeline) Flush() error {
	if len(p.buf) == 0 {
		return nil
	}
	err := p.conn.WriteMessage(p.buf)
	if err != nil {
		return util.Wrap("pipeline_flush", util.KindIO,
			"failed to write message", err, false, map[string]interface{}{
				"message_length": len(p.buf),
			})
	}
	p.buf = p.buf[:0] // 清空缓冲
	return err
}

// Expect 接收并处理响应（核心方法）
func (p *Pipeline) Expect(handlers ...ResponseHandler) ([]interface{}, error) {
	if err := p.checkError(); err != nil {
		return nil, util.Wrap("pipeline_expect", util.KindProtocol,
			"error checking failed", err, false, nil)
	}

	results := make([]interface{}, 0, len(handlers))
	for i, handler := range handlers {
		result, err := handler(p.conn)
		if err != nil {
			return nil, util.Wrap("pipeline_expect", util.KindProtocol,
				"handler failed", err, false, map[string]interface{}{
					"handler_index": i,
				})
		}
		results = append(results, result)
		protocol.NewProtocolLogger().TraceReceive(result, i == 0)
	}
	return results, nil
}

// checkError 检查是否收到错误响应（关键方法）
func (p *Pipeline) checkError() error {
	sqTypeBytes, err := p.conn.PeekN(2)
	if err != nil {
		return util.Wrap("pipeline_check_error", util.KindIO,
			"failed to peek protocol type", err, false, nil)
	}
	sqType := constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes))
	if sqType == constants.SQ_ERR {
		errorResp, err := sc.NewErrorResp().DecodeMsg(p.conn)
		if err != nil {
			return util.Wrap("pipeline_check_error", util.KindProtocol,
				"failed to decode error response", err, false, nil)
		}
		_, err = bidir.NewEof().DecodeMsg(p.conn)
		if err != nil {
			return util.Wrap("pipeline_check_error", util.KindProtocol,
				"failed to decode eof response", err, false, nil)
		}
		return util.Newf("pipeline_check_error", util.KindProtocol,
			"server returned error: %s", errorResp)
	}
	return nil
}

// Execute 便捷方法：发送 + 接收
func (p *Pipeline) Execute(msgs []Message, handlers []ResponseHandler) ([]interface{}, error) {
	if err := p.Send(msgs...); err != nil {
		return nil, util.Wrap("pipeline_execute", util.KindProtocol,
			"failed to send messages", err, false, nil)
	}
	if err := p.Flush(); err != nil {
		return nil, util.Wrap("pipeline_execute", util.KindIO,
			"failed to flush messages", err, false, nil)
	}

	results, err := p.Expect(handlers...)
	if err != nil {
		return nil, util.Wrap("pipeline_execute", util.KindProtocol,
			"failed to expect responses", err, false, nil)
	}
	return results, nil
}

func (p *Pipeline) ExecuteSimple(msgs []Message, handlers []ResponseHandler) error {
	_, err := p.Execute(msgs, handlers)
	return err
}
