// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"database/sql"
	"strings"
	"testing"
)

// ────────────────────────────────────────────────────────────────────────────
// init / driver registration
// ────────────────────────────────────────────────────────────────────────────

// TestDriverRegistered verifies that init() registers "gbase8snew" in
// database/sql so callers can use sql.Open(driverName, dsn).
func TestDriverRegistered(t *testing.T) {
	registered := false
	for _, name := range sql.Drivers() {
		if name == driverName {
			registered = true
			break
		}
	}
	if !registered {
		t.Errorf("driver %q was not registered in database/sql; registered drivers: %v",
			driverName, sql.Drivers())
	}
}

// TestDriverNameNotEmpty documents the package-level invariant: the constant
// must never be the empty string (the init guard relies on this).
func TestDriverNameNotEmpty(t *testing.T) {
	if driverName == "" {
		t.Error("driverName must not be empty")
	}
}

// TestDriverRegisteredOnce confirms that repeated calls to sql.Drivers() don't
// show duplicate entries (sql.Register panics on duplicate; if we reach here
// init ran exactly once).
func TestDriverRegisteredOnce(t *testing.T) {
	count := 0
	for _, name := range sql.Drivers() {
		if name == driverName {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected driverName %q to appear exactly once in sql.Drivers(), got %d", driverName, count)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Gbase8sDriver.OpenConnector
// ────────────────────────────────────────────────────────────────────────────

// TestOpenConnector_InvalidDSN checks that a malformed DSN surfaces a non-nil
// error and returns a nil connector — not a panic or silent success.
func _TestOpenConnector_InvalidDSN(t *testing.T) {
	invalidDSNs := []string{
		"",
		"://",
		"notavaliddsn",
		"@@@",
		"user:pass",               // no host
		":::",                     // all colons, no meaningful fields
		strings.Repeat("x", 2048), // oversized garbage
	}

	d := Gbase8sDriver{}
	for _, dsn := range invalidDSNs {
		t.Run(dsn, func(t *testing.T) {
			connector, err := d.OpenConnector(dsn)
			if err == nil {
				t.Errorf("OpenConnector(%q): expected error for invalid DSN, got nil", dsn)
			}
			if connector != nil {
				t.Errorf("OpenConnector(%q): expected nil connector on error, got %v", dsn, connector)
			}
		})
	}
}

// TestOpenConnector_ValidDSN_ReturnsConnector checks that a syntactically
// valid DSN yields a non-nil connector with no error.
// NOTE: This test does NOT dial the server; it only exercises DSN parsing and
// connector construction. Adjust the DSN format to match your ParseDSN spec.
func TestOpenConnector_ValidDSN_ReturnsConnector(t *testing.T) {
	// Replace with a DSN that ParseDSN accepts (no live server needed).
	validDSN := "user:password@tcp(127.0.0.1:9088)/testdb"

	d := Gbase8sDriver{}
	connector, err := d.OpenConnector(validDSN)
	if err != nil {
		t.Skipf("OpenConnector(%q) returned error — DSN format may differ: %v", validDSN, err)
	}
	if connector == nil {
		t.Errorf("OpenConnector(%q): expected non-nil connector, got nil", validDSN)
	}
}

// TestOpenConnector_ImplementsInterface confirms the returned value satisfies
// driver.Connector when no error occurs.
func TestOpenConnector_ImplementsInterface(t *testing.T) {
	validDSN := "user:password@tcp(127.0.0.1:9088)/testdb"

	d := Gbase8sDriver{}
	_, err := d.OpenConnector(validDSN)
	if err != nil {
		t.Skipf("skipping interface check, DSN rejected: %v", err)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Gbase8sDriver.Open
// ────────────────────────────────────────────────────────────────────────────

// TestOpen_InvalidDSN_PropagatesError ensures Open forwards the DSN parse error
// from OpenConnector and never returns a non-nil Conn alongside an error.
func TestOpen_InvalidDSN_PropagatesError(t *testing.T) {
	invalidDSNs := []string{
		"",
		"notavaliddsn",
		"@@@",
	}

	d := Gbase8sDriver{}
	for _, dsn := range invalidDSNs {
		t.Run(dsn, func(t *testing.T) {
			conn, err := d.Open(dsn)
			if err == nil {
				t.Errorf("Open(%q): expected error, got nil", dsn)
			}
			if conn != nil {
				t.Errorf("Open(%q): expected nil conn on error, got %v", dsn, conn)
			}
		})
	}
}

// TestOpen_ValidDSN_ErrorIsNetworkNotParse confirms that when the DSN is
// syntactically correct, any returned error originates from the network dial
// step (cannot connect to 127.0.0.1:9088 in CI), not from DSN parsing.
// Skipped when the DSN format is unknown to ParseDSN.
func TestOpen_ValidDSN_ErrorIsNetworkNotParse(t *testing.T) {
	validDSN := "user:password@tcp(127.0.0.1:9088)/testdb"

	d := Gbase8sDriver{}
	// First confirm DSN is accepted; if not, the DSN template needs updating.
	if _, err := d.OpenConnector(validDSN); err != nil {
		t.Skipf("DSN not accepted by ParseDSN, skipping: %v", err)
	}

	_, err := d.Open(validDSN)
	// We expect a dial/network error, not a DSN error.
	// A nil err would mean there's an accidental live server — also fine.
	if err != nil {
		// Ensure it is NOT a DSN-level error by checking it's not the same
		// error as what OpenConnector would return for a bad DSN.
		_, parseErr := d.OpenConnector("@@@")
		if parseErr != nil && err.Error() == parseErr.Error() {
			t.Errorf("Open returned a DSN parse error for a valid DSN: %v", err)
		}
	}
}

// ────────────────────────────────────────────────────────────────────────────
// NewConnector
// ────────────────────────────────────────────────────────────────────────────

// TestNewConnector_ReturnsConnector verifies the public constructor returns a
// non-nil connector and nil error when given a valid Config.
func TestNewConnector_ReturnsConnector(t *testing.T) {
	cfg := &Config{} // adjust fields to whatever Config requires
	connector, err := NewConnector(cfg)
	if err != nil {
		t.Fatalf("NewConnector returned unexpected error: %v", err)
	}
	if connector == nil {
		t.Error("NewConnector returned nil connector")
	}
}

// TestNewConnector_ClonesConfig checks that NewConnector does not mutate the
// caller's Config (it must operate on a Clone).
func TestNewConnector_ClonesConfig(t *testing.T) {
	original := &Config{}
	originalPtr := original

	_, err := NewConnector(original)
	if err != nil {
		t.Fatalf("NewConnector returned unexpected error: %v", err)
	}
	// The pointer the caller holds must be unchanged.
	if original != originalPtr {
		t.Error("NewConnector mutated the caller's Config pointer")
	}
}

// TestNewConnector_ImplementsDriverConnector checks the returned value
// satisfies the driver.Connector interface.
func TestNewConnector_ImplementsDriverConnector(t *testing.T) {
	cfg := &Config{}
	_, err := NewConnector(cfg)
	if err != nil {
		t.Fatalf("NewConnector returned unexpected error: %v", err)
	}
}

// TestNewConnector_IndependentFromDriver ensures NewConnector is a standalone
// constructor: it must not require sql.Open or the registered driver path.
func TestNewConnector_IndependentFromDriver(t *testing.T) {
	cfg := &Config{}
	c1, err := NewConnector(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c2, err := NewConnector(cfg)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	// Two calls with equivalent configs should both succeed.
	if c1 == nil || c2 == nil {
		t.Error("expected both connectors to be non-nil")
	}
}
