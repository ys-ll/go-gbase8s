package biz

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
)

const DefaultBufferSize = 1024

type Pipeline struct {
	conn internal.Transport
	buf  []byte
}

func NewPipeline(conn internal.Transport) *Pipeline {
	return &Pipeline{
		conn: conn,
		buf:  make([]byte, 0, DefaultBufferSize),
	}
}

// Send 添加要发送的消息
func (p *Pipeline) Send(msgs ...Message) *Pipeline {
	for _, msg := range msgs {
		p.buf = append(p.buf, msg.EncodeMsg()...)
	}
	return p
}

// Flush 发送所有缓冲的消息
func (p *Pipeline) Flush() error {
	if len(p.buf) == 0 {
		return nil
	}
	err := p.conn.WriteMessage(p.buf)
	p.buf = p.buf[:0] // 清空缓冲
	return err
}

// Expect 接收并处理响应（核心方法）
func (p *Pipeline) Expect(handlers ...ResponseHandler) ([]interface{}, error) {
	if err := p.checkError(); err != nil {
		return nil, fmt.Errorf("pipeline expect: %w", err)
	}

	results := make([]interface{}, 0, len(handlers))
	for i, handler := range handlers {
		result, err := handler(p.conn)
		if err != nil {
			return nil, fmt.Errorf("pipeline expect: handler %d failed: %w", i+1, err)
		}
		results = append(results, result)
	}
	return results, nil
}

// checkError 检查是否收到错误响应（关键方法）
func (p *Pipeline) checkError() error {
	sqTypeBytes, err := p.conn.PeekN(2)
	if err != nil {
		return fmt.Errorf("failed to peek protocol type: %w", err)
	}
	sqType := constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes))
	if sqType == constants.SQ_ERR {
		errorResp, err := sc.NewErrorResp().DecodeMsg(p.conn)
		if err != nil {
			return fmt.Errorf("failed to decode error response: %w", err)
		}
		err = bidir.NewEof().DecodeMsg(p.conn)
		if err != nil {
			return fmt.Errorf("failed to decode eof response: %w", err)
		}
		return fmt.Errorf("server returned error: %s", errorResp)
	}
	return nil
}

// Execute 便捷方法：发送 + 接收
func (p *Pipeline) Execute(msgs []Message, handlers []ResponseHandler) ([]interface{}, error) {
	p.Send(msgs...)
	if err := p.Flush(); err != nil {
		return nil, fmt.Errorf("pipeline execute: failed to flush messages: %w", err)
	}

	results, err := p.Expect(handlers...)
	if err != nil {
		return nil, fmt.Errorf("pipeline execute: failed to expect responses: %w", err)
	}
	return results, nil
}

func (p *Pipeline) ExecuteSimple(msgs []Message, handlers []ResponseHandler) error {
	_, err := p.Execute(msgs, handlers)
	return err
}
