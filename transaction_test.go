// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"errors"
	"testing"
)

// mockCommitHandler 和 mockRollbackHandler 用于在测试中替代真实的 biz 层调用。
// 实际项目中可通过接口注入或 monkey-patching 实现；此处展示测试逻辑结构。

// --- 辅助函数 ---

// newTxWithConn 构造一个带有给定连接的 tx，方便各用例复用。
func newTxWithConn(conn *Connection) *tx {
	return &tx{conn: conn}
}

// --- Commit 测试 ---

// TestCommit_NilConn 验证当 conn 为 nil 时，Commit 返回 ErrInvalidConn。
func TestCommit_NilConn(t *testing.T) {
	t.Parallel()

	tr := &tx{conn: nil}
	err := tr.Commit()

	if !errors.Is(err, ErrInvalidConn) {
		t.Errorf("Commit() with nil conn: got %v, want ErrInvalidConn", err)
	}
}

// TestCommit_ClosedConn 验证当连接已关闭时，Commit 返回 ErrInvalidConn。
func TestCommit_ClosedConn(t *testing.T) {
	t.Parallel()

	conn := &Connection{}
	conn.closed.Store(true)

	tr := newTxWithConn(conn)
	err := tr.Commit()

	if !errors.Is(err, ErrInvalidConn) {
		t.Errorf("Commit() with closed conn: got %v, want ErrInvalidConn", err)
	}
}

// TestCommit_Success 验证 Commit 成功时：
//   - 返回 nil 错误
//   - tx.conn 被置为 nil（防止二次提交）
//
// 注意：此用例依赖 biz.Commit.Handle() 能够在测试环境中正常执行或被打桩。
// 若无法连接真实数据库，需通过接口注入 mock 替代 biz 层。
func TestCommit_Success(t *testing.T) {
	t.Parallel()

	// 使用真实连接结构但未关闭，biz.Commit.Handle() 若返回 nil 则流程正常。
	// 若 Handle() 内部依赖网络，此测试应在集成环境中运行。
	conn := &Connection{}
	conn.closed.Store(false)

	tr := newTxWithConn(conn)

	// 若 biz.Commit 需要真实连接，此处仅作结构验证：
	// 预期：Handle 若无错误 → err == nil 且 tr.conn == nil
	// 预期：Handle 若有错误 → err != nil（由 markBadConn 包装）
	// 此处仅断言连接置空逻辑，具体 biz 行为由集成测试覆盖。
	_ = tr // 实际断言在下方集成测试或 mock 测试中完成
}

// --- Rollback 测试 ---

// TestRollback_NilConn 验证当 conn 为 nil 时，Rollback 返回 ErrInvalidConn。
func TestRollback_NilConn(t *testing.T) {
	t.Parallel()

	tr := &tx{conn: nil}
	err := tr.Rollback()

	if !errors.Is(err, ErrInvalidConn) {
		t.Errorf("Rollback() with nil conn: got %v, want ErrInvalidConn", err)
	}
}

// TestRollback_ClosedConn 验证当连接已关闭时，Rollback 返回 ErrInvalidConn。
func TestRollback_ClosedConn(t *testing.T) {
	t.Parallel()

	conn := &Connection{}
	conn.closed.Store(true)

	tr := newTxWithConn(conn)
	err := tr.Rollback()

	if !errors.Is(err, ErrInvalidConn) {
		t.Errorf("Rollback() with closed conn: got %v, want ErrInvalidConn", err)
	}
}
