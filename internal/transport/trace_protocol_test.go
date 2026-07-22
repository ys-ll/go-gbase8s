// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 常量定义：消除字面量重复
const (
	testTraceFileName  = "trace.log"
	testEnvSQLIDebug   = "SQLIDEBUG"
	testPacketNameTest = "TEST_CMD"
	testPacketNameRecv = "RECV"
	testPacketNameSend = "SEND"
	testDebugPrefix    = "2:%s"
)

type mockPacket struct {
	name  string
	attrs []PacketAttribute
}

func (m *mockPacket) PacketAttributes() (string, []PacketAttribute) {
	return m.name, m.attrs
}

// resetTrace 重置追踪状态，测试通用清理函数
func resetTrace() {
	if traceFile != nil {
		_ = traceFile.Close()
	}
	traceEnabled = false
	traceFile = nil
}

// createTestTraceFile 在临时目录创建测试用追踪文件
func createTestTraceFile(t *testing.T, dir string) (*os.File, string) {
	t.Helper()
	path := filepath.Join(dir, testTraceFileName)
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create trace file failed: %v", err)
	}
	return file, path
}

func TestNewProtocolLogger(t *testing.T) {
	logger := NewProtocolTrace()
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
	if logger.indent != "    " {
		t.Fatalf("expected indent tab, got %q", logger.indent)
	}
}

func TestInitGbaseGoTrace(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	t.Setenv(testEnvSQLIDebug, fmt.Sprintf(testDebugPrefix, dir))

	initProtocolTrace()
	if !traceEnabled {
		t.Fatal("2: expected trace enabled")
	}
	if traceFile == nil {
		t.Fatal("expected trace file")
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 trace file, got %d", len(files))
	}
}

func TestInitGbaseGoTraceInvalidEnv(t *testing.T) {
	defer resetTrace()
	t.Setenv(testEnvSQLIDebug, "1:test")

	initProtocolTrace()
	if traceEnabled {
		t.Fatal("1:test expected trace disabled")
	}
}

func TestInitGbaseGoTraceNoColon(t *testing.T) {
	defer resetTrace()
	t.Setenv(testEnvSQLIDebug, "2")

	initProtocolTrace()
	if traceEnabled {
		t.Fatal("2 expected trace disabled")
	}
}

func TestInitGbaseGoTraceEmptyDirPath(t *testing.T) {
	defer resetTrace()
	t.Setenv(testEnvSQLIDebug, "2:")

	initProtocolTrace()
	if traceEnabled {
		t.Fatal("2: expected trace disabled")
	}
}

func TestInitGbaseGoTraceMkdirFailed(t *testing.T) {
	defer resetTrace()
	// 超长路径，跨平台必然创建失败
	longDir := strings.Repeat("d", 800)
	t.Setenv(testEnvSQLIDebug, fmt.Sprintf(testDebugPrefix, longDir))

	initProtocolTrace()
	if traceEnabled {
		t.Fatal("expected trace disabled for mkdir failure")
	}
}

func TestInitGbaseGoTraceCreateFileFailed(t *testing.T) {
	defer resetTrace()
	// 使用已存在文件作为目录，跨平台必然创建文件失败
	tmpDir := t.TempDir()
	existFile := filepath.Join(tmpDir, "exist_file")
	_ = os.WriteFile(existFile, []byte("data"), 0644)

	t.Setenv(testEnvSQLIDebug, fmt.Sprintf(testDebugPrefix, existFile))
	initProtocolTrace()

	if traceEnabled {
		t.Fatal("expected trace disabled for create file failure")
	}
}

func TestTrace(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, path := createTestTraceFile(t, dir)
	defer file.Close()

	traceFile = file
	trace("hello %s", "world")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file failed: %v", err)
	}
	if string(data) != "hello world" {
		t.Fatalf("unexpected trace content: %s", string(data))
	}
}

func TestProtocolLoggerTracePacket(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, _ := createTestTraceFile(t, dir)
	defer file.Close()

	traceEnabled = true
	traceFile = file
	logger := NewProtocolTrace()

	packet := &mockPacket{
		name: testPacketNameTest,
		attrs: []PacketAttribute{
			{Key: "Field1", Value: 123},
			{Key: "Field2", Value: "abc"},
		},
	}

	logger.tracePacket(packet, "C -> S", true)
}

func TestProtocolLoggerTraceReceive(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, _ := createTestTraceFile(t, dir)
	defer file.Close()

	traceEnabled = true
	traceFile = file
	logger := NewProtocolTrace()

	packet := &mockPacket{name: testPacketNameRecv}
	logger.TraceReceive(packet, true)
}

func TestProtocolLoggerTraceSend(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, _ := createTestTraceFile(t, dir)
	defer file.Close()

	traceEnabled = true
	traceFile = file
	logger := NewProtocolTrace()

	packet := &mockPacket{name: testPacketNameSend}
	logger.TraceSend(packet, true)
}

func TestLogAttributesNested(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, _ := createTestTraceFile(t, dir)
	defer file.Close()

	traceEnabled = true
	traceFile = file
	logger := NewProtocolTrace()

	logger.logAttributes([]PacketAttribute{
		{
			Key: "Parent",
			Value: []PacketAttribute{
				{Key: "Child", Value: "value"},
			},
		},
	})
}
