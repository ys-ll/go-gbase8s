package asf

import (
	"bytes"
	"fmt"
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
	if err := setAscProc(&buf); err != nil {
		return nil, fmt.Errorf("pf encode: failed to set process info: %w", err)
	}
	if err := internal.WriteUShort(&buf, SQ_ASCEOT); err != nil {
		return nil, fmt.Errorf("pf encode: failed to write end marker: %w", err)
	}
	return buf.Bytes(), nil
}

func setAssoc(buf *bytes.Buffer) {
	internal.WriteUShort(buf, SQ_ASSOC)
}

func setAscBinary(buf *bytes.Buffer) {
	internal.WriteUShort(buf, SQ_ASCBINARY)
	internal.WriteUInt(buf, PF_RESTORE)
	internal.WriteCLenStyleStr(buf, FLTTYPE)
}

func setAscBparms(buf *bytes.Buffer, name, pwd string) {
	internal.WriteUShort(buf, SQ_ASCBPARMS)
	internal.WriteFixedStr(buf, applType, FixedBlk12)
	internal.WriteCLenStyleStr(buf, applVersion)
	internal.WriteCLenStyleStr(buf, applSerial)
	internal.WriteCLenStyleStr(buf, applName)

	internal.WriteUInt(buf, 316)
	internal.WriteUInt(buf, 0)
	internal.WriteUInt(buf, 0)

	internal.WriteUShort(buf, 1)
	internal.WriteCLenStyleStr(buf, name)
	internal.WriteCLenStyleStr(buf, pwd)

	internal.WriteFixedStr(buf, sqlprot, FixedBlk8)
	internal.WriteUInt(buf, sqlprotLev)
	internal.WriteFixedStr(buf, netprot, FixedBlk8)
	internal.WriteUInt(buf, netprotLev)
}

func setAscInitReq(buf *bytes.Buffer, srvname, dbname string) {
	internal.WriteUShort(buf, SQ_ASCINITREQ)
	internal.WriteUShort(buf, stmtType)
	internal.WriteUInt(buf, stmtOptions)
	internal.WriteCLenStyleStr(buf, srvname)
	internal.WriteCLenStyleStr(buf, dbname)
	internal.WriteCLenStyleStr(buf, zeroStrVal)
	internal.WriteCLenStyleStr(buf, zeroStrVal)
	internal.WriteCLenStyleStr(buf, zeroStrVal)
	internal.WriteCLenStyleStr(buf, zeroStrVal)
}

func setAscEnv(buf *bytes.Buffer, data map[string]string) {
	internal.WriteUShort(buf, SQ_ASCENV)
	internal.WriteUShort(buf, uint16(len(data)))
	for k, v := range data {
		internal.WriteCLenStyleStr(buf, k)
		internal.WriteCLenStyleStr(buf, v)
	}
}

func setAscProc(buf *bytes.Buffer) error {
	internal.WriteUShort(buf, SQ_ASCPINFO)
	internal.WriteUInt(buf, zeroVal)
	internal.WriteUInt(buf, uint32(os.Getpid()))
	internal.WriteUInt(buf, zeroVal)
	hostname, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("failed to get hostname: %w", err)
	}
	internal.WriteCLenStyleStr(buf, hostname)
	tty := os.Getenv("TTY")
	internal.WriteCLenStyleStr(buf, tty)
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current working directory: %w", err)
	}
	internal.WriteCLenStyleStr(buf, cwd)

	internal.WriteUShort(buf, SQ_ASCUMASK)
	internal.WriteUShort(buf, 4)
	internal.WriteUInt(buf, 0)

	program := os.Args[0]
	internal.WriteUShort(buf, SQ_ASCMISC_60)
	internal.WriteUShort(buf, uint16(10+len(program)+1))
	internal.WriteUInt(buf, uint32(os.Getuid()))
	internal.WriteUInt(buf, uint32(os.Getuid()))
	internal.WriteCLenStyleStr(buf, program)
	return nil
}
