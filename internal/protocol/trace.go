// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package protocol

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	traceFileName = "gbase8s_trace_%s.log"
	traceEnabled  bool
	traceFile     *os.File
	traceMu       sync.Mutex
)

type PacketLoggable interface {
	PacketAttributes() (string, []PacketAttribute)
}
type PacketAttribute struct {
	Key   string
	Value interface{}
}
type ProtocolLogger struct {
	indent string
}

func InitGbaseGoTrace() {
	env := strings.TrimSpace(os.Getenv("SQLIDEBUG"))
	if env == "" {
		return
	}

	// 只支持格式：2:/path/to/dir（level 必须为 2）
	idx := strings.Index(env, ":")
	if idx == -1 || env[:idx] != "2" {
		return
	}

	logDir := env[idx+1:]
	if logDir == "" {
		return
	}

	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create trace directory %s: %v\n", logDir, err)
		return
	}

	fullPath := filepath.Join(logDir, fmt.Sprintf(traceFileName, time.Now().Format("20060102150405")))
	f, err := os.Create(fullPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create trace file %s: %v\n", fullPath, err)
		return
	}
	traceEnabled = true
	traceFile = f
}
func trace(format string, args ...interface{}) {
	if traceFile == nil {
		return
	}
	traceMu.Lock()
	defer traceMu.Unlock()
	fmt.Fprintf(traceFile, format, args...)
}

func NewProtocolLogger() *ProtocolLogger {
	return &ProtocolLogger{
		indent: "\t",
	}
}

func (l *ProtocolLogger) TraceReceive(attributes PacketLoggable, isHeader bool) {
	l.TracePacket(attributes, "S -> C", isHeader)
}

func (l *ProtocolLogger) TraceSend(attributes PacketLoggable, isHeader bool) {
	l.TracePacket(attributes, "C -> S", isHeader)
}

func (l *ProtocolLogger) TracePacket(attributes PacketLoggable, direction string, isHeader bool) {
	if !traceEnabled {
		return
	}
	if isHeader {
		l.logHeader(direction, time.Now())
	}
	cmdName, attrs := attributes.PacketAttributes()
	if cmdName != "" {
		l.logCommandName(cmdName)
		l.logAttributes(attrs)
	}
}

func (l *ProtocolLogger) logHeader(direction string, timestamp time.Time) {
	trace("\n%s\t\t\t\t\t\tTime: %s\n", direction, timestamp.Format("2006-01-02 15:04:05.00000"))
}

func (l *ProtocolLogger) logCommandName(cmdName string) {
	trace("%s%s\n", l.indent, cmdName)
}

func (l *ProtocolLogger) logAttributes(attrs []PacketAttribute) {
	l.logAttributesWithIndent(attrs, l.indent+l.indent)
}

func (l *ProtocolLogger) logAttributesWithIndent(attrs []PacketAttribute, currentIndent string) {
	if len(attrs) == 0 {
		return
	}

	maxKeyLen := 0
	for _, a := range attrs {
		if _, isNested := a.Value.([]PacketAttribute); !isNested {
			if len(a.Key) > maxKeyLen {
				maxKeyLen = len(a.Key)
			}
		}
	}
	if maxKeyLen > 20 {
		maxKeyLen = 20
	}

	for _, a := range attrs {
		if nestedAttrs, ok := a.Value.([]PacketAttribute); ok {
			trace("%s%s\n", currentIndent, a.Key)
			// 递归时增加一个 tab
			l.logAttributesWithIndent(nestedAttrs, currentIndent+"\t")
		} else {
			trace("%s%-*s: %v\n", currentIndent, maxKeyLen, a.Key, a.Value)
		}
	}
}
