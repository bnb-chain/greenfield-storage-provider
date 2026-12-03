package gater

import (
	"crypto/ecdsa"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	commonhttp "github.com/bnb-chain/greenfield-common/go/http"
	"github.com/bnb-chain/greenfield-storage-provider/base/gfspclient"
	"github.com/bnb-chain/greenfield-storage-provider/core/consensus"
	storagetypes "github.com/bnb-chain/greenfield/x/storage/types"
)

func signBucketReportRequest(t *testing.T, req *http.Request, key *ecdsa.PrivateKey, expires time.Time) {
	t.Helper()
	req.Header.Set(commonhttp.HTTPHeaderExpiryTimestamp, expires.UTC().Format(ExpiryDateFormat))
	sig, err := crypto.Sign(commonhttp.GetMsgToSignInGNFD1Auth(req), key)
	require.NoError(t, err)
	req.Header.Set(GnfdAuthorizationHeader, commonhttp.Gnfd1Ecdsa+",Signature="+hex.EncodeToString(sig))
}

func checkBucketReportDenials(t *testing.T, router func(*testing.T, *GateModular) *mux.Router, query string) {
	t.Helper()
	ownerKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	owner := crypto.PubkeyToAddress(ownerKey.PublicKey).Hex()
	otherKey, err := crypto.GenerateKey()
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		status int
	}{
		{"anonymous", http.StatusBadRequest},
		{"expired owner signature", http.StatusBadRequest},
		{"invalid signature", http.StatusBadRequest},
		{"other signer on public bucket", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := setup(t)
			ctrl := gomock.NewController(t)
			cons := consensus.NewMockConsensus(ctrl)
			g.baseApp.SetConsensus(cons)
			// No report backend calls are permitted in any denial case.
			g.baseApp.SetGfSpClient(gfspclient.NewMockGfSpClientAPI(ctrl))
			req := httptest.NewRequest(http.MethodGet, "/"+mockBucketName+"?"+query, nil)
			switch tc.name {
			case "expired owner signature":
				signBucketReportRequest(t, req, ownerKey, time.Now().Add(-time.Minute))
			case "invalid signature":
				req.Header.Set(commonhttp.HTTPHeaderExpiryTimestamp, time.Now().Add(time.Minute).UTC().Format(ExpiryDateFormat))
				req.Header.Set(GnfdAuthorizationHeader, commonhttp.Gnfd1Ecdsa+",Signature=00")
			case "other signer on public bucket":
				// Even an explicitly supplied owner address must not override the verified signer.
				req.Header.Set(GnfdUserAddressHeader, owner)
				signBucketReportRequest(t, req, otherKey, time.Now().Add(time.Minute))
				cons.EXPECT().QueryBucketInfo(gomock.Any(), mockBucketName).Return(&storagetypes.BucketInfo{
					Owner: owner, BucketName: mockBucketName, Visibility: storagetypes.VISIBILITY_TYPE_PUBLIC_READ,
				}, nil)
			}
			w := httptest.NewRecorder()
			router(t, g).ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code, w.Body.String())
		})
	}
}
