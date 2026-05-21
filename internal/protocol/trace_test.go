// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package protocol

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
	logger := NewProtocolLogger()
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
	if logger.indent != "\t" {
		t.Fatalf("expected indent tab, got %q", logger.indent)
	}
}

/*
襪 變
人有三寶，曰"精"曰"氣"曰"神"。老來之精惟恐竭，精竭則死；老來之氣惟恐洩，氣洩則死；老來之神惟恐離，神離則死。精何以不竭？必也遠色乎；氣何以不洩？必也寡言乎；神何以不離？必也無欲乎。神不可以強留，心息相依則神自留矣；氣不可以輕洩，忘言守中則氣不洩矣；精不可以漏失，還精補腦則精不漏矣。
慎言語可以補肺，節飲食可以補脾，絕思慮可以補心，去嗔怒可補肝，斷淫慾可以補腎。百日補之不見其有餘，一旦損之遂覺其不足。
白鬢老人曰："心息相依，忘言守中，還精補腦，則三寶固矣。" 慎言語，節飲食，絕思慮，去嗔怒，斷淫慾，則五臟足矣。三寶既固，五臟又足，有不延年益壽乎之理？


性命
學道入門，先須理會性命二字。性有性源，心地是也；命有命蒂，真息是也。命蒂要固，性源要清。

或問："性源如何清？"曰："內外兩忘則清矣。""命蒂如何固？"曰："神氣相守則固矣。"性即神也，命即精與氣也。《太極圖》曰："無極之真，二五之精，妙合而凝，而人始生焉。"所謂性，即無極之真也；所謂命，即二五之精也。無易子曰："性具於心，心空一分則性見一分，心空十分則性見十分，性見則性盡矣。是止念即所以盡性也。性盡一分則神氣凝一分，性盡十分則神氣凝十分。為學別無工夫，不過從容至之而已。"大抵工夫全在止念，心息相依，此法最為直捷。何也？氣乃神之母，神乃氣之子，心息相依，如子母相見，神氣融渾，打成一片，緊緊密密，久久而成大定。此之謂歸根複命根深蒂固，長生久視之道也。邱祖師曰："息有一毫之未定，命非己有。"我則曰："心有一絲之未忘，息不能定。"夫人有天地之性，有氣質之性。天地之性，太極之全體也，才到陰陽五行處，便是氣質之性，即此太極之體，墮在氣質之中，非別有一性也。張子曰："善反之，則天地之性存焉。"

或問："善反有道乎？"曰："有"。"願聞焉"。曰："儒曰洗心退藏於密；佛曰觀自在；老曰複歸於樸，是善反之始也。儒曰知止而後有定，定而後能靜；佛曰照見五蘊皆空；老曰複歸於嬰兒，是善反之中也。儒曰無意、無必、無固、無我；佛曰無眼、耳、鼻、舌、身、意；老曰複歸於無極，是善反之至也。人性本善，有不善者，氣質之性也。知是氣質而不為其所使，便是變化氣質之方。八十五歲大老漢，每日靜坐無事幹。道義明瞭沒底說，經書見了懶待看。識得一性是主宰，照破萬緣皆空幻。散淡逍遙自在活，再不與人閒扯淡。"

白鬢老人曰："無極之真，理也，性也；二五之精，氣也，命也。從古多少大儒，發明一理二氣之奧。可見天下無無理之氣，亦無無氣之理。其在人也，無無命之性，亦無無性之命。奈釋道二教弟子各執一端，紛紛聚訟。究之總因太極之理並未深明，是以性命之源裂成兩片，遂至釋門崇性學，道家重命功，分門別戶，如道冠僧帽之不同，殊令大徹大悟者噴飯。籲！胡不取此篇而玩索之？*/

func TestInitGbaseGoTrace(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	t.Setenv(testEnvSQLIDebug, fmt.Sprintf(testDebugPrefix, dir))

	InitGbaseGoTrace()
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

	InitGbaseGoTrace()
	if traceEnabled {
		t.Fatal("1:test expected trace disabled")
	}
}

func TestInitGbaseGoTraceNoColon(t *testing.T) {
	defer resetTrace()
	t.Setenv(testEnvSQLIDebug, "2")

	InitGbaseGoTrace()
	if traceEnabled {
		t.Fatal("2 expected trace disabled")
	}
}

func TestInitGbaseGoTraceEmptyDirPath(t *testing.T) {
	defer resetTrace()
	t.Setenv(testEnvSQLIDebug, "2:")

	InitGbaseGoTrace()
	if traceEnabled {
		t.Fatal("2: expected trace disabled")
	}
}

func TestInitGbaseGoTraceMkdirFailed(t *testing.T) {
	defer resetTrace()
	// 超长路径，跨平台必然创建失败
	longDir := strings.Repeat("d", 800)
	t.Setenv(testEnvSQLIDebug, fmt.Sprintf(testDebugPrefix, longDir))

	InitGbaseGoTrace()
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
	InitGbaseGoTrace()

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
	logger := NewProtocolLogger()

	packet := &mockPacket{
		name: testPacketNameTest,
		attrs: []PacketAttribute{
			{Key: "Field1", Value: 123},
			{Key: "Field2", Value: "abc"},
		},
	}

	logger.TracePacket(packet, "C -> S", true)
}

func TestProtocolLoggerTraceReceive(t *testing.T) {
	defer resetTrace()
	dir := t.TempDir()
	file, _ := createTestTraceFile(t, dir)
	defer file.Close()

	traceEnabled = true
	traceFile = file
	logger := NewProtocolLogger()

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
	logger := NewProtocolLogger()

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
	logger := NewProtocolLogger()

	logger.logAttributes([]PacketAttribute{
		{
			Key: "Parent",
			Value: []PacketAttribute{
				{Key: "Child", Value: "value"},
			},
		},
	})
}
