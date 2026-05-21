// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

import (
	"encoding/binary"
	"testing"
)

func TestSLEncodeReq(t *testing.T) {
	tests := []struct {
		name string
		len  uint16
	}{
		{
			name: "zero len",
			len:  0,
		},
		{
			name: "normal len",
			len:  100,
		},
		{
			name: "max uint16 safe",
			len:  65500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &SL{}

			msg := s.EncodeReq(tt.len)

			if len(msg) != SlDataLen {
				t.Fatalf("expected msg len %d, got %d", SlDataLen, len(msg))
			}

			totalLen := binary.BigEndian.Uint16(msg[0:2])
			if totalLen != tt.len+SlDataLen {
				t.Fatalf(
					"expected total len %d, got %d",
					tt.len+SlDataLen,
					totalLen,
				)
			}

			if msg[2] != SLTYPE_CONREQ {
				t.Fatalf(
					"expected SLTYPE_CONREQ %d, got %d",
					SLTYPE_CONREQ,
					msg[2],
				)
			}

			if msg[3] != SL_RESTORE {
				t.Fatalf(
					"expected SL_RESTORE %d, got %d",
					SL_RESTORE,
					msg[3],
				)
			}

			zero := binary.BigEndian.Uint16(msg[4:6])
			if zero != zeroVal {
				t.Fatalf(
					"expected zeroVal %d, got %d",
					zeroVal,
					zero,
				)
			}
		})
	}
}
