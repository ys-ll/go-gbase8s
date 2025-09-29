package asf

import (
	"bytes"
	"encoding/binary"
	"os"

	"github.com/maktub/go-gbase8s/internal"
)

type PF struct {
	Name    string
	Pwd     string
	SrvName string
	DBName  string
	Params  map[string]string
}

func (p *PF) EncodeReq() ([]byte, error) {
	var buf bytes.Buffer
	setAssoc(&buf)
	setAscBinary(&buf)
	setAscBparms(&buf, p.Name, p.Pwd)
	setAscInitReq(&buf, p.SrvName, p.DBName)
	setAscEnv(&buf, p.Params)
	err := setAscProc(&buf)
	if err != nil {
		return nil, err
	}
	binary.Write(&buf, binary.BigEndian, SQ_ASCEOT)
	return buf.Bytes(), nil
}

func setAssoc(buf *bytes.Buffer) {
	internal.WriteShort(buf, SQ_ASSOC)
}

func setAscBinary(buf *bytes.Buffer) {
	internal.WriteShort(buf, SQ_ASCBINARY)
	internal.WriteInt(buf, PF_RESTORE)
	internal.WriteStrCStyle(buf, FLTTYPE)
}

func setAscBparms(buf *bytes.Buffer, name, pwd string) {
	internal.WriteShort(buf, SQ_ASCBPARMS)
	internal.WriteFixedBlk(buf, applType, FixedBlk12)
	internal.WriteStrCStyle(buf, applVersion)
	internal.WriteStrCStyle(buf, applSerial)
	internal.WriteStrCStyle(buf, applName)

	internal.WriteInt(buf, 316)
	internal.WriteInt(buf, 0)
	internal.WriteInt(buf, 0)

	internal.WriteShort(buf, 1)
	internal.WriteStrCStyle(buf, name)
	internal.WriteStrCStyle(buf, pwd)

	internal.WriteFixedBlk(buf, sqlprot, FixedBlk8)
	internal.WriteInt(buf, sqlprotLev)
	internal.WriteFixedBlk(buf, netprot, FixedBlk8)
	internal.WriteInt(buf, netprotLev)
}

func setAscInitReq(buf *bytes.Buffer, srvname, dbname string) {
	internal.WriteShort(buf, SQ_ASCINITREQ)
	internal.WriteShort(buf, stmtType)
	internal.WriteInt(buf, stmtOptions)
	internal.WriteStrCStyle(buf, srvname)
	internal.WriteStrCStyle(buf, dbname)
	internal.WriteStrCStyle(buf, zeroStrVal)
	internal.WriteStrCStyle(buf, zeroStrVal)
	internal.WriteStrCStyle(buf, zeroStrVal)
	internal.WriteStrCStyle(buf, zeroStrVal)
}

func setAscEnv(buf *bytes.Buffer, data map[string]string) {
	internal.WriteShort(buf, SQ_ASCENV)
	internal.WriteShort(buf, uint16(len(data)))
	for k, v := range data {
		internal.WriteStrCStyle(buf, k)
		internal.WriteStrCStyle(buf, v)
	}
}

func setAscProc(buf *bytes.Buffer) error {
	internal.WriteShort(buf, SQ_ASCPINFO)
	internal.WriteInt(buf, zeroVal)
	internal.WriteInt(buf, uint32(os.Getpid()))
	internal.WriteInt(buf, zeroVal)
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	internal.WriteStrCStyle(buf, hostname)
	tty := os.Getenv("TTY")
	internal.WriteStrCStyle(buf, tty)
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	internal.WriteStrCStyle(buf, cwd)

	internal.WriteShort(buf, SQ_ASCUMASK)
	internal.WriteShort(buf, 4)
	internal.WriteInt(buf, 0)

	program := os.Args[0]
	internal.WriteShort(buf, SQ_ASCMISC_60)
	internal.WriteShort(buf, uint16(10+len(program)+1))
	internal.WriteInt(buf, uint32(os.Getuid()))
	internal.WriteInt(buf, uint32(os.Getuid()))
	internal.WriteStrCStyle(buf, program)
	return nil
}
