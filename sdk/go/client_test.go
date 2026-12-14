package pokd_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	pokd "github.com/pokd/pokd/sdk/go"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "status":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"node_info":{"network":"pokd-localnet-1"},"sync_info":{"latest_block_height":"42","catching_up":false},"validator_info":{"address":"ABC"}}}`))
		case "validators":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"validators":[{"address":"V1","pub_key":{"type":"tendermint/PubKeyEd25519","value":"AAAA"},"voting_power":"1","name":"node0"}]}}`))
		default:
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
		}
	}))
}

func TestStatusAndValidators(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()

	client := pokd.NewClient(srv.URL)
	status, err := client.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.NodeInfo.Network != "pokd-localnet-1" || status.SyncInfo.LatestBlockHeight != "42" {
		t.Fatalf("unexpected status: %+v", status)
	}

	validators, err := client.Validators(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(validators) != 1 || validators[0].VotingPower != "1" {
		t.Fatalf("unexpected validators: %+v", validators)
	}
}
