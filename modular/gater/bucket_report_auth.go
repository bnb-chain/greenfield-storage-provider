package gater

import (
	"net/http"

	"github.com/ethereum/go-ethereum/common"

	"github.com/bnb-chain/greenfield-storage-provider/pkg/log"
	"github.com/bnb-chain/greenfield-storage-provider/util"
	storagetypes "github.com/bnb-chain/greenfield/x/storage/types"
)

// authorizeBucketReport restricts per-bucket usage reports to the on-chain bucket owner,
// regardless of the visibility of the bucket or permission to download its objects.
func (g *GateModular) authorizeBucketReport(r *http.Request) (*storagetypes.BucketInfo, error) {
	reqCtx, err := NewRequestContext(r, g)
	defer reqCtx.Cancel()
	if err != nil {
		return nil, err
	}
	account := reqCtx.Account()
	if !common.IsHexAddress(account) {
		return nil, ErrNoPermission
	}

	ctx := r.Context()
	bucketInfo, err := g.baseApp.Consensus().QueryBucketInfo(ctx, reqCtx.bucketName)
	if err != nil {
		log.CtxErrorw(ctx, "failed to get bucket info from consensus", "bucket_name", reqCtx.bucketName, "error", err)
		return nil, ErrConsensusWithDetail("failed to get bucket info from consensus, bucket_name: " + reqCtx.bucketName + ", error: " + err.Error())
	}
	owner := bucketInfo.GetOwner()
	if !common.IsHexAddress(owner) || common.HexToAddress(owner) != common.HexToAddress(account) {
		return nil, ErrNoPermission
	}

	spID, err := g.getSPID()
	if err != nil {
		return nil, err
	}
	bucketSPID, err := util.GetBucketPrimarySPID(ctx, g.baseApp.Consensus(), bucketInfo)
	if err != nil {
		return nil, err
	}
	if bucketSPID != spID {
		log.CtxErrorw(ctx, "sp operator address mismatch", "actual_sp_id", spID, "expected_sp_id", bucketSPID)
		return nil, ErrMismatchSp
	}
	return bucketInfo, nil
}
