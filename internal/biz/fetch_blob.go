// fetch.go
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

func (f *FetchBlob) Handle(stmtID uint16, blobHeader []byte) ([]byte, error) {
	resp, err := NewPipeline(f.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewFetchBlobMsg(blobHeader),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectBlob(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, util.Wrap("fetch_blob_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}

	if len(resp) == 0 {
		return nil, util.New("fetch_blob_handle", util.KindProtocol,
			"empty response array")
	}
	blobResp, ok := resp[0].(*protocol.BlobResponse)
	if !ok {
		return nil, util.New("fetch_blob_handle", util.KindTypeMismatch,
			"unexpected response type, expected []*protocol.blobResp")
	}
	return blobResp.Data, nil
}
