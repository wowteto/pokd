package anchor

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	signingtypes "github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"

	"github.com/pokd/pokd/services/reality/domain"
)

// Fake CometBFT RPC: captures broadcast txs and replays account/right queries
// so the full CosmosAnchor flow runs offline. The captured tx is then decoded
// with the SDK decoder and verified exactly as the chain's ante handler does.
func TestCosmosAnchorSignatureVerifies(t *testing.T) {
	var captured [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "status":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"node_info":{"network":"pokd-test-1"},"sync_info":{"latest_block_height":"5","latest_block_hash":"ABC","catching_up":false}}}`))
		case "abci_query":
			var p struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(req.Params, &p)
			var value []byte
			if strings.Contains(p.Path, "Query/Account") {
				base := concat(
					fieldString(1, "pokd1w508d6qejxtdg4y5r3zarvary0c5xw7knhe6u5"),
					// account_number=0 and sequence=0: proto3 omits both.
				)
				anyBz := anyBytes("/cosmos.auth.v1beta1.BaseAccount", base)
				value = fieldBytes(1, anyBz)
			} else if len(captured) == 0 {
				// Right query before any broadcast: no record yet.
				value = nil
			} else {
				// Right query after broadcast: one record present.
				value = fieldBytes(1, []byte{0x0a, 0x02, 0x01, 0x02})
			}
			b64 := base64.StdEncoding.EncodeToString(value)
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"response":{"code":0,"value":"` + b64 + `","height":"5"}}}`))
		case "broadcast_tx_commit":
			var p struct {
				Tx string `json:"tx"`
			}
			_ = json.Unmarshal(req.Params, &p)
			raw, _ := base64.StdEncoding.DecodeString(p.Tx)
			captured = append(captured, raw)
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"hash":"DEADBEEF","height":"6","check_tx":{"code":0},"deliver_tx":{"code":0}}}`))
		default:
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"method not found"}}`))
		}
	}))
	defer srv.Close()

	a := &CosmosAnchor{
		RPCURL: srv.URL, IssuerDID: "did:pokd:reality-anchor", Jurisdiction: "CH",
		PrivKeyHex: "0000000000000000000000000000000000000000000000000000000000000001",
	}
	intent := domain.AnchorIntent{
		SubjectID: "obj_test1", HolderDID: "did:pokd:holder1",
		ContentHash: "sha256:abc123", DataReference: "https://storage.example/v.mp4",
		MediaType: "video/mp4", Category: "C",
	}
	ref, err := a.AnchorObject(context.Background(), intent)
	if err != nil {
		t.Fatalf("AnchorObject: %v", err)
	}
	if ref.TxHash != "DEADBEEF" || ref.Height != 6 || ref.ChainID != "pokd-test-1" || !strings.HasPrefix(ref.RightsID, "per:right:") {
		t.Fatalf("unexpected ref: %+v", ref)
	}
	if len(captured) == 0 {
		t.Fatalf("no tx captured")
	}
	// Decode the LAST captured tx (the MsgIssueRight) and verify its signature
	// the way the chain ante handler does.
	txBytes := captured[len(captured)-1]
	tx, err := a.txConfig.TxDecoder()(txBytes)
	if err != nil {
		t.Fatalf("decode tx: %v", err)
	}
	signerData := authsigning.SignerData{
		Address: a.address, ChainID: "pokd-test-1", AccountNumber: 0, Sequence: 0,
	}
	signBytes, err := authsigning.GetSignBytesAdapter(
		context.Background(), a.txConfig.SignModeHandler(),
		signingtypes.SignMode_SIGN_MODE_DIRECT, signerData, tx)
	if err != nil {
		t.Fatalf("GetSignBytesAdapter: %v", err)
	}
	sigs, err := tx.(authsigning.SigVerifiableTx).GetSignaturesV2()
	if err != nil {
		t.Fatalf("GetSignaturesV2: %v", err)
	}
	if len(sigs) != 1 {
		t.Fatalf("signatures: %d", len(sigs))
	}
	single, ok := sigs[0].Data.(*signingtypes.SingleSignatureData)
	if !ok {
		t.Fatalf("signature data type %T", sigs[0].Data)
	}
	if !a.priv.PubKey().VerifySignature(signBytes, single.Signature) {
		t.Fatalf("SDK-reconstructed sign bytes do NOT verify the broadcast signature (signBytes=%x)", signBytes)
	}
	t.Logf("captured tx %d bytes; signature=%x...; rights=%s", len(txBytes), single.Signature[:8], ref.RightsID)
	_ = hex.EncodeToString
}
