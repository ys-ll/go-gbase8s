// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

import (
	"bytes"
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
	if err := setAssoc(&buf); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set assoc", err)
	}
	if err := setAscBinary(&buf); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set asc binary", err)
	}
	if err := setAscBparms(&buf, p.Name, p.Pwd); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set asc bparms", err)
	}
	if err := setAscInitReq(&buf, p.SrvName, p.DBName); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set asc init req", err)
	}
	if err := setAscEnv(&buf, p.Params); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set asc env", err)
	}
	if err := setAscProc(&buf); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to set process info", err)
	}
	if err := util.WriteUShort(&buf, SQ_ASCEOT); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO, "failed to write end marker", err)
	}
	return buf.Bytes(), nil
}

func setAssoc(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASSOC); err != nil {
		return util.Wrap("set_assoc", util.KindIO, "failed to write assoc", err)
	}
	return nil
}

func setAscBinary(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASCBINARY); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO, "failed to write asc binary", err)
	}
	if err := util.WriteUInt(buf, PF_RESTORE); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO, "failed to write restore value", err)
	}
	if err := util.WriteCLenStyleStr(buf, FLTTYPE); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO, "failed to write flt type", err)
	}
	return nil
}

func setAscBparms(buf *bytes.Buffer, name, pwd string) error {
	if err := util.WriteUShort(buf, SQ_ASCBPARMS); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write asc bparms", err)
	}
	if err := util.WriteFixedStr(buf, applType, FixedBlk12); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write appl type", err)
	}
	if err := util.WriteCLenStyleStr(buf, applVersion); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write appl version", err)
	}
	if err := util.WriteCLenStyleStr(buf, applSerial); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write appl serial", err)
	}
	if err := util.WriteCLenStyleStr(buf, applName); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write appl name", err)
	}

	if err := util.WriteUInt(buf, 316); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write value 316", err)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write zero value", err)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write second zero value", err)
	}

	if err := util.WriteUShort(buf, 1); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write user type", err)
	}
	if err := util.WriteCLenStyleStr(buf, name); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write username", err)
	}
	if err := util.WriteCLenStyleStr(buf, pwd); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write password", err)
	}

	if err := util.WriteFixedStr(buf, sqlprot, FixedBlk8); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write sql prot", err)
	}
	if err := util.WriteUInt(buf, sqlprotLev); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write sql prot level", err)
	}
	if err := util.WriteFixedStr(buf, netprot, FixedBlk8); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write net prot", err)
	}
	if err := util.WriteUInt(buf, netprotLev); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO, "failed to write net prot level", err)
	}
	return nil
}

func setAscInitReq(buf *bytes.Buffer, srvname, dbname string) error {
	if err := util.WriteUShort(buf, SQ_ASCINITREQ); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write asc init req", err)
	}
	if err := util.WriteUShort(buf, stmtType); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write stmt type", err)
	}
	if err := util.WriteUInt(buf, stmtOptions); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write stmt options", err)
	}
	if err := util.WriteCLenStyleStr(buf, srvname); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write server name", err)
	}
	if err := util.WriteCLenStyleStr(buf, dbname); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write database name", err)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write zero string value 1", err)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write zero string value 2", err)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write zero string value 3", err)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO, "failed to write zero string value 4", err)
	}
	return nil
}

func setAscEnv(buf *bytes.Buffer, data map[string]string) error {
	if err := util.WriteUShort(buf, SQ_ASCENV); err != nil {
		return util.Wrap("set_asc_env", util.KindIO, "failed to write asc env", err)
	}
	if err := util.WriteUShort(buf, uint16(len(data))); err != nil {
		return util.Wrap("set_asc_env", util.KindIO, "failed to write env count", err)
	}
	for k, v := range data {
		if err := util.WriteCLenStyleStr(buf, k); err != nil {
			return util.Wrap("set_asc_env", util.KindIO, "failed to write env key", err)
		}
		if err := util.WriteCLenStyleStr(buf, v); err != nil {
			return util.Wrap("set_asc_env", util.KindIO, "failed to write env value", err)
		}
	}
	return nil
}

func setAscProc(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASCPINFO); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write asc pinfo", err)
	}
	if err := util.WriteUInt(buf, zeroVal); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write zero value 1", err)
	}
	if err := util.WriteUInt(buf, uint32(os.Getpid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write process id", err)
	}
	if err := util.WriteUInt(buf, zeroVal); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write zero value 2", err)
	}
	hostname, err := os.Hostname()
	if err != nil {
		return util.Wrap("set_asc_proc", util.KindInternal, "failed to get hostname", err)
	}
	if err := util.WriteCLenStyleStr(buf, hostname); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write hostname", err)
	}
	tty := os.Getenv("TTY")
	if err := util.WriteCLenStyleStr(buf, tty); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write tty", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return util.Wrap("set_asc_proc", util.KindInternal, "failed to get current working directory", err)
	}
	if err := util.WriteCLenStyleStr(buf, cwd); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write current working directory", err)
	}

	if err := util.WriteUShort(buf, SQ_ASCUMASK); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write asc umask", err)
	}
	if err := util.WriteUShort(buf, 4); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write umask length", err)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write umask value", err)
	}

	program := os.Args[0]
	if err := util.WriteUShort(buf, SQ_ASCMISC_60); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write asc misc60", err)
	}
	if err := util.WriteUShort(buf, uint16(10+len(program)+1)); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write program length", err)
	}
	if err := util.WriteUInt(buf, uint32(os.Getuid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write user id", err)
	}
	if err := util.WriteUInt(buf, uint32(os.Getuid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write second user id", err)
	}
	if err := util.WriteCLenStyleStr(buf, program); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO, "failed to write program", err)
	}
	return nil
}
