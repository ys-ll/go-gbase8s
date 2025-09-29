package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type DBOpen struct {
	Conn internal.Transport
}

func (d *DBOpen) Handle(dbname string) error {
	msg := cs.NewDBOpenMsg(dbname).EncodeMsg()
	msg = append(msg, bidir.NewEof().EncodeMsg()...)
	err := d.Conn.WriteMessage(msg)
	if err != nil {
		return fmt.Errorf("dbopen opendb write failed: %w", err)
	}

	_, err = doneToEof(d.Conn, "dbopen")
	return err
}
