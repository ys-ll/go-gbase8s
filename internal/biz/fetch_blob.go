// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type FetchBlob struct {
	Conn util.Transport
}

// blob + eof
func (f *FetchBlob) Handle(stmtID uint16, blobHeader []byte) ([]byte, error) {
	resp, err := NewPipeline(f.Conn).Execute(
		cs.NewIdMsg(stmtID),
		cs.NewFetchBlobMsg(blobHeader),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("fetch_blob_handle", util.KindProtocol, "failed to execute pipeline", err)
	}

	var blobResp *protocol.BlobResponse
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.BlobResponse:
			blobResp = r
		default:
			continue
		}
	}
	if blobResp == nil {
		return nil, util.New("fetch_blob_handle", util.KindTypeMismatch, "no blob response")
	}

	return blobResp.Data, nil
}
