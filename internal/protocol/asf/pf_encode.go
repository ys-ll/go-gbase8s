package asf

import (
	"bytes"
	"fmt"
	"os"

	"github.com/maktub/go-gbase8s/internal/util"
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
	if err := util.WriteUShort(&buf, SQ_ASCEOT); err != nil {
		return nil, fmt.Errorf("pf encode: failed to write end marker: %w", err)
	}
	return buf.Bytes(), nil
}

func setAssoc(buf *bytes.Buffer) {
	util.WriteUShort(buf, SQ_ASSOC)
}

func setAscBinary(buf *bytes.Buffer) {
	util.WriteUShort(buf, SQ_ASCBINARY)
	util.WriteUInt(buf, PF_RESTORE)
	util.WriteCLenStyleStr(buf, FLTTYPE)
}

func setAscBparms(buf *bytes.Buffer, name, pwd string) {
	util.WriteUShort(buf, SQ_ASCBPARMS)
	util.WriteFixedStr(buf, applType, FixedBlk12)
	util.WriteCLenStyleStr(buf, applVersion)
	util.WriteCLenStyleStr(buf, applSerial)
	util.WriteCLenStyleStr(buf, applName)

	util.WriteUInt(buf, 316)
	util.WriteUInt(buf, 0)
	util.WriteUInt(buf, 0)

	util.WriteUShort(buf, 1)
	util.WriteCLenStyleStr(buf, name)
	util.WriteCLenStyleStr(buf, pwd)

	util.WriteFixedStr(buf, sqlprot, FixedBlk8)
	util.WriteUInt(buf, sqlprotLev)
	util.WriteFixedStr(buf, netprot, FixedBlk8)
	util.WriteUInt(buf, netprotLev)
}

func setAscInitReq(buf *bytes.Buffer, srvname, dbname string) {
	util.WriteUShort(buf, SQ_ASCINITREQ)
	util.WriteUShort(buf, stmtType)
	util.WriteUInt(buf, stmtOptions)
	util.WriteCLenStyleStr(buf, srvname)
	util.WriteCLenStyleStr(buf, dbname)
	util.WriteCLenStyleStr(buf, zeroStrVal)
	util.WriteCLenStyleStr(buf, zeroStrVal)
	util.WriteCLenStyleStr(buf, zeroStrVal)
	util.WriteCLenStyleStr(buf, zeroStrVal)
}

func setAscEnv(buf *bytes.Buffer, data map[string]string) {
	util.WriteUShort(buf, SQ_ASCENV)
	util.WriteUShort(buf, uint16(len(data)))
	for k, v := range data {
		util.WriteCLenStyleStr(buf, k)
		util.WriteCLenStyleStr(buf, v)
	}
}

func setAscProc(buf *bytes.Buffer) error {
	util.WriteUShort(buf, SQ_ASCPINFO)
	util.WriteUInt(buf, zeroVal)
	util.WriteUInt(buf, uint32(os.Getpid()))
	util.WriteUInt(buf, zeroVal)
	hostname, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("failed to get hostname: %w", err)
	}
	util.WriteCLenStyleStr(buf, hostname)
	tty := os.Getenv("TTY")
	util.WriteCLenStyleStr(buf, tty)
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current working directory: %w", err)
	}
	util.WriteCLenStyleStr(buf, cwd)

	util.WriteUShort(buf, SQ_ASCUMASK)
	util.WriteUShort(buf, 4)
	util.WriteUInt(buf, 0)

	program := os.Args[0]
	util.WriteUShort(buf, SQ_ASCMISC_60)
	util.WriteUShort(buf, uint16(10+len(program)+1))
	util.WriteUInt(buf, uint32(os.Getuid()))
	util.WriteUInt(buf, uint32(os.Getuid()))
	util.WriteCLenStyleStr(buf, program)
	return nil
}
