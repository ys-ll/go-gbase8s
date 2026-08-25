// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

func newTestConn() (*conn, net.Conn) {

	server, client :=
		net.Pipe()

	c :=
		&conn{
			netConn: client,
			reader:  bufio.NewReader(client),
		}

	return c, server
}

func TestConn_WriteMessage(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	done :=
		make(chan []byte)

	go func() {

		buf :=
			make([]byte, 5)

		_, _ =
			io.ReadFull(
				peer,
				buf,
			)

		done <- buf
	}()

	err :=
		c.WriteMessage(
			[]byte("hello"),
		)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	got :=
		<-done

	if string(got) != "hello" {

		t.Fatalf(
			"got=%s want=hello",
			got,
		)
	}
}

func TestConn_WriteMessage_WithTimeout(t *testing.T) {

	c, peer := newTestConn()

	defer c.Close()
	defer peer.Close()

	c.writeTimeout = time.Second

	done := make(chan []byte)

	go func() {

		buf := make([]byte, 5)

		_, _ = io.ReadFull(
			peer,
			buf,
		)

		done <- buf

	}()

	err := c.WriteMessage(
		[]byte("hello"),
	)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	got := <-done

	if string(got) != "hello" {

		t.Fatalf(
			"got=%s want=hello",
			got,
		)
	}
}

func TestConn_ReadN(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	go func() {

		_, _ =
			peer.Write(
				[]byte("hello"),
			)

	}()

	got, err :=
		c.ReadN(5)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if string(got) != "hello" {

		t.Fatalf(
			"got=%s want=hello",
			got,
		)
	}
}

func TestConn_ReadN_FromUnread(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	err :=
		c.Unread(
			[]byte("hello"),
		)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	got, err :=
		c.ReadN(5)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if string(got) != "hello" {

		t.Fatalf(
			"got=%s want=hello",
			got,
		)
	}
}

func TestConn_ReadN_PartialUnread(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	c.Unread(
		[]byte("he"),
	)

	go func() {

		_, _ =
			peer.Write(
				[]byte("llo"),
			)

	}()

	got, err :=
		c.ReadN(5)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if string(got) != "hello" {

		t.Fatalf(
			"got=%s want=hello",
			got,
		)
	}
}

func TestConn_ReadN_Zero(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	got, err :=
		c.ReadN(0)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if len(got) != 0 {

		t.Fatalf(
			"expected empty result",
		)
	}
}

func TestConn_Close(t *testing.T) {

	c, peer :=
		newTestConn()

	defer peer.Close()

	err :=
		c.Close()

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if c.netConn != nil {

		t.Fatal(
			"netConn should be nil after close",
		)
	}

	err =
		c.Close()

	if err != nil {

		t.Fatalf(
			"second close error: %v",
			err,
		)
	}
}

func TestConn_Unread(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	err :=
		c.Unread(
			[]byte("abc"),
		)

	if err != nil {
		t.Fatalf(
			"unexpected error: %v", err,
		)
	}

	if !bytes.Equal(
		c.unread,
		[]byte("abc"),
	) {

		t.Fatalf(
			"unexpected unread buffer: %v",
			c.unread,
		)
	}
}

func TestConn_Unread_Order(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	c.Unread(
		[]byte("world"),
	)

	c.Unread(
		[]byte("hello "),
	)

	got :=
		string(c.unread)

	want :=
		"hello world"

	if got != want {

		t.Fatalf(
			"got=%q want=%q",
			got,
			want,
		)
	}
}

func TestConn_Unread_Empty(t *testing.T) {

	c, peer :=
		newTestConn()

	defer c.Close()
	defer peer.Close()

	err :=
		c.Unread(nil)

	if err != nil {

		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if len(c.unread) != 0 {

		t.Fatalf(
			"unread should be empty",
		)
	}
}

func TestDial_ContextCancel(t *testing.T) {

	ctx, cancel :=
		context.WithCancel(
			context.Background(),
		)

	cancel()

	_, err :=
		Dial(
			ctx,
			"tcp",
			"127.0.0.1:65530",
			Options{},
		)

	if err == nil {

		t.Fatal(
			"expected dial error",
		)
	}
}
