package asf

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
)

func (p *PF) getStrVal(conn internal.Transport) (str string, err error) {
	strBytes, err := conn.ReadN(2)
	if err != nil {
		return "", fmt.Errorf("getStrVal: failed to read string length: %w", err)
	}
	strLen := binary.BigEndian.Uint16(strBytes)
	data, err := conn.ReadN(strLen)
	if err != nil {
		return "", fmt.Errorf("getStrVal: failed to read string data: %w", err)
	}
	str = string(data)
	return
}

func (p *PF) DecodeResp(conn internal.Transport) (*PfResponse, error) {
	respMsg := new(PfResponse)

	assoc, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read assoc: %w", err)
	}
	ascBinary, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascBinary: %w", err)
	}

	protLevel, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read protLevel: %w", err)
	}
	fltType, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read fltType: %w", err)
	}
	ascBparms, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascBparms: %w", err)
	}
	respMsg.Assoc = binary.BigEndian.Uint16(assoc)
	respMsg.AscBinary = binary.BigEndian.Uint16(ascBinary)
	respMsg.ProtLevel = binary.BigEndian.Uint32(protLevel)
	respMsg.FltType = fltType

	respMsg.AscBparms = binary.BigEndian.Uint16(ascBparms)
	applType, err := conn.ReadN(FixedBlk12)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read applType: %w", err)
	}

	applVersion, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read applVersion: %w", err)
	}
	applSerial, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read applSerial: %w", err)
	}
	applName, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read applName: %w", err)
	}
	respMsg.ApplID = applID{
		Type:    string(applType),
		Version: applVersion,
		Serial:  applSerial,
		Name:    applName,
	}

	cap1, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read cap1: %w", err)
	}
	cap2, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read cap2: %w", err)
	}
	cap3, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read cap3: %w", err)
	}
	respMsg.Cap1 = binary.BigEndian.Uint32(cap1)
	respMsg.Cap2 = binary.BigEndian.Uint32(cap2)
	respMsg.Cap3 = binary.BigEndian.Uint32(cap3)

	uType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read uType: %w", err)
	}
	uName, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read uName: %w", err)
	}
	uPwd, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read uPwd: %w", err)
	}
	sqlProt, err := conn.ReadN(FixedBlk8)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read sqlProt: %w", err)
	}
	levsqlProt, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read levsqlProt: %w", err)
	}
	netProt, err := conn.ReadN(FixedBlk8)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read netProt: %w", err)
	}
	levnetProt, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read levnetProt: %w", err)
	}
	respMsg.UserType = binary.BigEndian.Uint16(uType)
	respMsg.UserID = binary.BigEndian.Uint16(uName)
	respMsg.UserPwd = binary.BigEndian.Uint16(uPwd)
	respMsg.Sqlprot = string(sqlProt)
	respMsg.LevsqlProt = binary.BigEndian.Uint32(levsqlProt)
	respMsg.NetProt = string(netProt)
	respMsg.LevnetProt = binary.BigEndian.Uint32(levnetProt)

	ascInitResp, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascInitResp: %w", err)
	}
	exception, err := conn.ReadN(FixedBlk6)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read exception: %w", err)
	}
	isqlcode, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read isqlcode: %w", err)
	}
	dmfErr, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read dmfErr: %w", err)
	}
	warnings, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read warnings: %w", err)
	}
	numErrors, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read numErrors: %w", err)
	}
	numErr := binary.BigEndian.Uint16(numErrors)
	if numErr != 0 {
		return nil, fmt.Errorf("decodeAsfResponse: numErrors is not zero: %d", numErr)
	}
	respMsg.AscInitResp = binary.BigEndian.Uint16(ascInitResp)
	respMsg.AscRespData = initResp{
		Exception: string(exception),
		Isqlcode:  binary.BigEndian.Uint16(isqlcode),
		DmfErr:    binary.BigEndian.Uint16(dmfErr),
		Warnings:  binary.BigEndian.Uint16(warnings),
		NumErrors: numErr,
	}

	ascPinfo, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascPinfo: %w", err)
	}
	xassocID, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read xassocID: %w", err)
	}
	pid, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read pid: %w", err)
	}

	tid, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read tid: %w", err)
	}

	nodename, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read nodename: %w", err)
	}
	ctty, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ctty: %w", err)
	}

	cwd, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read cwd: %w", err)
	}
	respMsg.AscPinfo = binary.BigEndian.Uint16(ascPinfo)
	respMsg.AscPinfoData = pinfoResp{
		XassocID: binary.BigEndian.Uint32(xassocID),
		Pid:      binary.BigEndian.Uint32(pid),
		Tid:      binary.BigEndian.Uint32(tid),
		Nodename: string(nodename),
		Ctty:     string(ctty),
		Cwd:      string(cwd),
	}

	ascUmask, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascUmask: %w", err)
	}
	umaskLen, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read umaskLen: %w", err)
	}
	umask, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read umask: %w", err)
	}
	respMsg.AscUmask = binary.BigEndian.Uint16(ascUmask)
	respMsg.UmaskLen = binary.BigEndian.Uint16(umaskLen)
	respMsg.Umask = binary.BigEndian.Uint32(umask)

	ascMisc60, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascMisc60: %w", err)
	}
	proLen, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read proLen: %w", err)
	}
	uid, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read uid: %w", err)
	}
	gid, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read gid: %w", err)
	}
	program, err := p.getStrVal(conn)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read program: %w", err)
	}
	ascEof, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("decodeAsfResponse: failed to read ascEof: %w", err)
	}
	respMsg.AscMisc60 = binary.BigEndian.Uint16(ascMisc60)
	respMsg.ProLen = binary.BigEndian.Uint16(proLen)
	respMsg.Uid = binary.BigEndian.Uint32(uid)
	respMsg.Gid = binary.BigEndian.Uint32(gid)
	respMsg.Program = string(program)
	respMsg.AscEof = binary.BigEndian.Uint16(ascEof)
	return respMsg, nil
}
