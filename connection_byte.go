package gbase8s

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol/asf"
)

func (c *Connection) connectWithContext(ctx context.Context) error {
	// 参数验证
	// 创建tcp连接
	// 认证授权
	// 后续参数初始化
	//panic("not implemented") // TODO: Implement

	dctx := ctx
	if c.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		dctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
		defer cancel()
	}
	conn, err := (&net.Dialer{}).DialContext(dctx, "tcp", c.cfg.Addr)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", c.cfg.Addr, err)
	}

	// 👇debug LoggingConn
	if c.debug {
		conn = &LoggingConn{Conn: conn}
	}

	c.conn = conn
	c.reader = bufio.NewReader(conn)
	c.writer = bufio.NewWriter(conn)

	asf := biz.ASF{
		Conn: c,
		PF: asf.PF{
			Name:    c.cfg.User,
			Pwd:     c.cfg.Passwd,
			SrvName: c.cfg.GbasedbtServer,
			DBName:  c.cfg.DBName,
			Params:  c.cfg.Params,
		},
	}
	err = asf.Handle()
	if err != nil {
		return err
	}

	handshake := biz.Handshake{
		Conn: c,
	}
	err = handshake.Handle()
	if err != nil {
		c.cfg.Logger.Print("debug: protocols handshake error: ", err)
		return err
	}

	dbOpen := biz.DBOpen{
		Conn: c,
	}
	err = dbOpen.Handle(c.cfg.DBName)
	if err != nil {
		c.cfg.Logger.Print("debug: protocols handshake error: ", err)
		return err
	}

	// x := biz.Prepare{
	// 	Conn: c,
	// }
	// err = x.Handle(0, "create table a(id int)")
	// if err != nil {
	// 	c.cfg.Logger.Print("debug: xxx handshake error: ", err)
	// 	return err
	// }

	// os.Exit(0)
	// Send Client Header Packet
	// SendPfReq(c.conn)

	// // Recv Server Packet
	// packet.RecvPfResp(c.reader)

	// // packet.SendConn(c.conn)
	// packet.SendProtocol(c.conn)

	// packet.RecvProtocol(c.reader)

	// fmt.Println("-----")

	// // Reading Handshake Initialization Packet
	// authData, plugin, err := mc.readHandshakePacket()
	// if err != nil {
	// 	mc.cleanup()
	// 	return nil, err
	// }

	// // Charset: character_set_connection, character_set_client, character_set_results
	// if len(mc.cfg.charsets) > 0 {
	// 	for _, cs := range mc.cfg.charsets {
	// 		// ignore errors here - a charset may not exist
	// 		if mc.cfg.Collation != "" {
	// 			err = mc.exec("SET NAMES " + cs + " COLLATE " + mc.cfg.Collation)
	// 		} else {
	// 			err = mc.exec("SET NAMES " + cs)
	// 		}
	// 		if err == nil {
	// 			break
	// 		}
	// 	}
	// 	if err != nil {
	// 		mc.Close()
	// 		return nil, err
	// 	}
	// }

	// // Handle DSN Params
	// err = mc.handleParams()
	// if err != nil {
	// 	mc.Close()
	// 	return nil, err
	// }

	// return mc, nil

	// Data := make([]byte, 28)
	// n, err := c.reader.Read(Data)
	// fmt.Println(n, err, Data)

	// // packet.SendProtocol(c.conn)

	// Data = make([]byte, 36)
	// n, err = c.reader.Read(Data)
	// fmt.Println(n, err, Data)

	// fmt.Println(n, err, Data)

	// fmt.Println("========")
	// os.Exit(0)

	// // Send Connection request
	// err = c.sendConnectMessage()
	// fmt.Println("------>>>>>error: ", err)
	// if err != nil {
	// 	c.conn.Close()
	// 	return fmt.Errorf("failed to send connect message: %v", err)
	// }

	// // Read Connection response
	// response, err := c.readMessage()
	// if err != nil {
	// 	c.conn.Close()
	// 	return fmt.Errorf("failed to read connect response: %v", err)
	// }

	// if response.Type == SQ_ERR {
	// 	c.conn.Close()
	// 	return fmt.Errorf("Connection failed: %s", string(response.Data))
	// }

	return nil
}

// WriteMessage sends a message over the Connection.
func (c *Connection) WriteMessage(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.WriteTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteTimeout)); err != nil {
			return fmt.Errorf("set write deadline: %w", err)
		}
	}
	if _, err := c.writer.Write(msg); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}
	if err := c.writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}
	return nil
}

func (c *Connection) ReadN(n uint16) ([]byte, error) {
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("set read deadline: %w", err)
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return nil, fmt.Errorf("read %d bytes: %w", n, err)
	}
	return buf, nil
}

func (c *Connection) ReadFull(buf []byte) error {
	if len(buf) == 0 {
		return nil
	}
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return fmt.Errorf("set read deadline: %w", err)
		}
	}
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return fmt.Errorf("read into buffer: %w", err)
	}
	return nil
}

func (c *Connection) PeekN(n uint16) ([]byte, error) {
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("set read deadline: %w", err)
		}
	}
	return c.reader.Peek(2)
}
