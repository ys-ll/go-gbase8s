// pf_encode.go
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
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set assoc", err, false, nil)
	}
	if err := setAscBinary(&buf); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set asc binary", err, false, nil)
	}
	if err := setAscBparms(&buf, p.Name, p.Pwd); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set asc bparms", err, false, nil)
	}
	if err := setAscInitReq(&buf, p.SrvName, p.DBName); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set asc init req", err, false, nil)
	}
	if err := setAscEnv(&buf, p.Params); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set asc env", err, false, nil)
	}
	if err := setAscProc(&buf); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to set process info", err, false, nil)
	}
	if err := util.WriteUShort(&buf, SQ_ASCEOT); err != nil {
		return nil, util.Wrap("pf_encode_req", util.KindIO,
			"failed to write end marker", err, false, nil)
	}
	return buf.Bytes(), nil
}

func setAssoc(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASSOC); err != nil {
		return util.Wrap("set_assoc", util.KindIO,
			"failed to write assoc", err, false, nil)
	}
	return nil
}

func setAscBinary(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASCBINARY); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO,
			"failed to write asc binary", err, false, nil)
	}
	if err := util.WriteUInt(buf, PF_RESTORE); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO,
			"failed to write restore value", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, FLTTYPE); err != nil {
		return util.Wrap("set_asc_binary", util.KindIO,
			"failed to write flt type", err, false, nil)
	}
	return nil
}

func setAscBparms(buf *bytes.Buffer, name, pwd string) error {
	if err := util.WriteUShort(buf, SQ_ASCBPARMS); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write asc bparms", err, false, nil)
	}
	if err := util.WriteFixedStr(buf, applType, FixedBlk12); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write appl type", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, applVersion); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write appl version", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, applSerial); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write appl serial", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, applName); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write appl name", err, false, nil)
	}

	if err := util.WriteUInt(buf, 316); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write value 316", err, false, nil)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write zero value", err, false, nil)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write second zero value", err, false, nil)
	}

	if err := util.WriteUShort(buf, 1); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write user type", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, name); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write username", err, false, map[string]interface{}{
				"name_length": len(name),
			})
	}
	if err := util.WriteCLenStyleStr(buf, pwd); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write password", err, false, map[string]interface{}{
				"pwd_length": len(pwd),
			})
	}

	if err := util.WriteFixedStr(buf, sqlprot, FixedBlk8); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write sql prot", err, false, nil)
	}
	if err := util.WriteUInt(buf, sqlprotLev); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write sql prot level", err, false, nil)
	}
	if err := util.WriteFixedStr(buf, netprot, FixedBlk8); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write net prot", err, false, nil)
	}
	if err := util.WriteUInt(buf, netprotLev); err != nil {
		return util.Wrap("set_asc_bparms", util.KindIO,
			"failed to write net prot level", err, false, nil)
	}
	return nil
}

func setAscInitReq(buf *bytes.Buffer, srvname, dbname string) error {
	if err := util.WriteUShort(buf, SQ_ASCINITREQ); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write asc init req", err, false, nil)
	}
	if err := util.WriteUShort(buf, stmtType); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write stmt type", err, false, nil)
	}
	if err := util.WriteUInt(buf, stmtOptions); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write stmt options", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, srvname); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write server name", err, false, map[string]interface{}{
				"srvname_length": len(srvname),
			})
	}
	if err := util.WriteCLenStyleStr(buf, dbname); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write database name", err, false, map[string]interface{}{
				"dbname_length": len(dbname),
			})
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write zero string value 1", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write zero string value 2", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write zero string value 3", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, zeroStrVal); err != nil {
		return util.Wrap("set_asc_init_req", util.KindIO,
			"failed to write zero string value 4", err, false, nil)
	}
	return nil
}

func setAscEnv(buf *bytes.Buffer, data map[string]string) error {
	if err := util.WriteUShort(buf, SQ_ASCENV); err != nil {
		return util.Wrap("set_asc_env", util.KindIO,
			"failed to write asc env", err, false, nil)
	}
	if err := util.WriteUShort(buf, uint16(len(data))); err != nil {
		return util.Wrap("set_asc_env", util.KindIO,
			"failed to write env count", err, false, map[string]interface{}{
				"env_count": len(data),
			})
	}
	for k, v := range data {
		if err := util.WriteCLenStyleStr(buf, k); err != nil {
			return util.Wrap("set_asc_env", util.KindIO,
				"failed to write env key", err, false, map[string]interface{}{
					"key": k,
				})
		}
		if err := util.WriteCLenStyleStr(buf, v); err != nil {
			return util.Wrap("set_asc_env", util.KindIO,
				"failed to write env value", err, false, map[string]interface{}{
					"key":   k,
					"value": v,
				})
		}
	}
	return nil
}

func setAscProc(buf *bytes.Buffer) error {
	if err := util.WriteUShort(buf, SQ_ASCPINFO); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write asc pinfo", err, false, nil)
	}
	if err := util.WriteUInt(buf, zeroVal); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write zero value 1", err, false, nil)
	}
	if err := util.WriteUInt(buf, uint32(os.Getpid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write process id", err, false, nil)
	}
	if err := util.WriteUInt(buf, zeroVal); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write zero value 2", err, false, nil)
	}
	hostname, err := os.Hostname()
	if err != nil {
		return util.Wrap("set_asc_proc", util.KindInternal,
			"failed to get hostname", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, hostname); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write hostname", err, false, map[string]interface{}{
				"hostname": hostname,
			})
	}
	tty := os.Getenv("TTY")
	if err := util.WriteCLenStyleStr(buf, tty); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write tty", err, false, map[string]interface{}{
				"tty": tty,
			})
	}
	cwd, err := os.Getwd()
	if err != nil {
		return util.Wrap("set_asc_proc", util.KindInternal,
			"failed to get current working directory", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, cwd); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write current working directory", err, false, map[string]interface{}{
				"cwd": cwd,
			})
	}

	if err := util.WriteUShort(buf, SQ_ASCUMASK); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write asc umask", err, false, nil)
	}
	if err := util.WriteUShort(buf, 4); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write umask length", err, false, nil)
	}
	if err := util.WriteUInt(buf, 0); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write umask value", err, false, nil)
	}

	program := os.Args[0]
	if err := util.WriteUShort(buf, SQ_ASCMISC_60); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write asc misc60", err, false, nil)
	}
	if err := util.WriteUShort(buf, uint16(10+len(program)+1)); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write program length", err, false, map[string]interface{}{
				"program": program,
			})
	}
	if err := util.WriteUInt(buf, uint32(os.Getuid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write user id", err, false, nil)
	}
	if err := util.WriteUInt(buf, uint32(os.Getuid())); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write second user id", err, false, nil)
	}
	if err := util.WriteCLenStyleStr(buf, program); err != nil {
		return util.Wrap("set_asc_proc", util.KindIO,
			"failed to write program", err, false, map[string]interface{}{
				"program": program,
			})
	}
	return nil
}
