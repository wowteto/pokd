// movclient is a reference mobile-verifier client speaking the same HTTP
// protocol as the Android app (mobile/android) to the PC gateway
// (cmd/mobilegw). It exists so the full loop can be exercised without a
// device: register (Ed25519 PoP) -> fetch task -> fetch block+validators ->
// verify commit signatures locally -> sign attestation -> submit -> poll PoMV.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttypes "github.com/cometbft/cometbft/types"

	verttypes "github.com/pokd/pokd/chain/x/verification/types"
)

const gatewayBase = "http://127.0.0.1:8080"

// flexInt64 unmarshals from either a JSON number or a quoted decimal string
// (CometBFT RPC tmjson emits int64/uint64 fields as strings).
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if len(s) >= 2 && s[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		s = str
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = flexInt64(v)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "movclient:", err)
		os.Exit(1)
	}
}

func run() error {
	// Identity: deterministic dev key (device would use AndroidKeyStore).
	seed := sha256.Sum256([]byte("pokd-movclient-dev-seed"))
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	did := "did:pokd:movclient-" + hex.EncodeToString(pub)[:16]
	fmt.Println("did:", did)
	fmt.Println("pubkey:", hex.EncodeToString(pub))

	// 1. Gateway info.
	var info map[string]any
	if err := getJSON(gatewayBase+"/info", &info); err != nil {
		return err
	}
	owner := info["owner_address"].(string)
	chainID := info["chain_id"].(string)
	fmt.Println("gateway owner:", owner)

	// 2. Register with proof of possession.
	pop := ed25519.Sign(priv, verttypes.RegistrationBytes(did, pub, owner))
	resp, err := postJSON(gatewayBase+"/register", map[string]any{
		"did": did, "pubkey_hex": hex.EncodeToString(pub), "pop_signature_hex": hex.EncodeToString(pop),
	})
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}
	fmt.Println("registered:", resp["registered"])

	// 3. Poll for assigned task.
	var task map[string]any
	for attempt := 0; attempt < 15; attempt++ {
		err = getJSON(fmt.Sprintf("%s/tasks/next?pubkey_hex=%s", gatewayBase, hex.EncodeToString(pub)), &task)
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if task == nil {
		return fmt.Errorf("no task assigned")
	}
	taskID := task["task_id"].(string)
	inputHash, _ := hex.DecodeString(task["input_hash_hex"].(string))
	deadline := int64(task["deadline_height"].(float64))
	fmt.Println("task:", taskID)

	// 4. Fetch status/block/validators through the gateway.
	var status struct {
		Result struct {
			SyncInfo struct {
				LatestBlockHeight string `json:"latest_block_height"`
			} `json:"sync_info"`
		} `json:"result"`
	}
	if err := getJSON(gatewayBase+"/status", &status); err != nil {
		return err
	}
	var height int64
	if _, err := fmt.Sscanf(status.Result.SyncInfo.LatestBlockHeight, "%d", &height); err != nil {
		return fmt.Errorf("parse latest height %q: %w", status.Result.SyncInfo.LatestBlockHeight, err)
	}
	fmt.Println("latest height:", height)

	// CometBFT RPC JSON (tmjson) encodes int64/uint64 as strings and names
	// the part-set header "parts"; decode via RPC-shaped structs and convert
	// to cmtproto for VoteSignBytes (plain encoding/json into cmtproto.Block
	// fails on string-encoded uint64 fields such as header.version.block).
	var blockResp struct {
		Result struct {
			Block struct {
				LastCommit struct {
					Height  flexInt64 `json:"height"`
					Round   flexInt64 `json:"round"`
					BlockID struct {
						Hash  string `json:"hash"`
						Parts struct {
							Total flexInt64 `json:"total"`
							Hash  string    `json:"hash"`
						} `json:"parts"`
					} `json:"block_id"`
					Signatures []struct {
						BlockIDFlag      flexInt64 `json:"block_id_flag"`
						ValidatorAddress string    `json:"validator_address"`
						Timestamp        string    `json:"timestamp"`
						Signature        string    `json:"signature"`
					} `json:"signatures"`
				} `json:"last_commit"`
			} `json:"block"`
		} `json:"result"`
	}
	if err := getJSON(fmt.Sprintf("%s/block?height=%d", gatewayBase, height), &blockResp); err != nil {
		return err
	}
	rpcCommit := blockResp.Result.Block.LastCommit
	commitHash, err := hex.DecodeString(rpcCommit.BlockID.Hash)
	if err != nil {
		return fmt.Errorf("decode commit block hash: %w", err)
	}
	pshHash, err := hex.DecodeString(rpcCommit.BlockID.Parts.Hash)
	if err != nil {
		return fmt.Errorf("decode part-set hash: %w", err)
	}
	if rpcCommit.BlockID.Parts.Total < 0 || rpcCommit.BlockID.Parts.Total > math.MaxUint32 {
		return fmt.Errorf("part-set total out of uint32 range: %d", rpcCommit.BlockID.Parts.Total)
	}
	commitBlockID := cmtproto.BlockID{
		Hash: commitHash,
		PartSetHeader: cmtproto.PartSetHeader{
			Total: uint32(rpcCommit.BlockID.Parts.Total), // #nosec G115 -- range-checked above
			Hash:  pshHash,
		},
	}
	var valsResp struct {
		Result struct {
			Validators []struct {
				Address string `json:"address"`
				PubKey  struct {
					Value string `json:"value"`
				} `json:"pub_key"`
				VotingPower string `json:"voting_power"`
			} `json:"validators"`
		} `json:"result"`
	}
	if err := getJSON(fmt.Sprintf("%s/validators?height=%d", gatewayBase, height-1), &valsResp); err != nil {
		return err
	}

	// 5. Verify the previous block's commit signatures locally.
	byAddr := map[string]ed25519.PublicKey{}
	powerByAddr := map[string]int64{}
	var totalPower int64
	for _, v := range valsResp.Result.Validators {
		raw, err := base64.StdEncoding.DecodeString(v.PubKey.Value)
		if err != nil {
			return err
		}
		byAddr[v.Address] = raw
		var p int64
		if _, err := fmt.Sscanf(v.VotingPower, "%d", &p); err != nil {
			return fmt.Errorf("parse voting power %q: %w", v.VotingPower, err)
		}
		powerByAddr[v.Address] = p
		totalPower += p
	}
	var verifiedPower int64
	checked := 0
	for idx, sig := range rpcCommit.Signatures {
		if int64(sig.BlockIDFlag) != int64(cmtproto.BlockIDFlagCommit) {
			continue
		}
		addr := strings.ToUpper(sig.ValidatorAddress)
		pubKey, ok := byAddr[addr]
		if !ok {
			continue
		}
		valAddrBytes, err := hex.DecodeString(sig.ValidatorAddress)
		if err != nil {
			return fmt.Errorf("decode validator address: %w", err)
		}
		sigBytes, err := base64.StdEncoding.DecodeString(sig.Signature)
		if err != nil {
			return fmt.Errorf("decode signature: %w", err)
		}
		ts, err := time.Parse(time.RFC3339Nano, sig.Timestamp)
		if err != nil {
			return fmt.Errorf("parse signature timestamp %q: %w", sig.Timestamp, err)
		}
		if rpcCommit.Round < 0 || rpcCommit.Round > math.MaxInt32 {
			return fmt.Errorf("commit round out of int32 range: %d", rpcCommit.Round)
		}
		if idx > math.MaxInt32 {
			return fmt.Errorf("validator index out of int32 range: %d", idx)
		}
		// Reconstruct the vote exactly as CometBFT signed it.
		vote := &cmtproto.Vote{
			Type:             cmtproto.PrecommitType,
			Height:           int64(rpcCommit.Height),
			Round:            int32(rpcCommit.Round), // #nosec G115 -- range-checked above
			BlockID:          commitBlockID,
			Timestamp:        ts,
			ValidatorAddress: valAddrBytes,
			ValidatorIndex:   int32(idx), // #nosec G115 -- range-checked above
			Signature:        sigBytes,
		}
		signBytes := cmttypes.VoteSignBytes(chainID, vote)
		checked++
		if ed25519.Verify(pubKey, signBytes, sigBytes) {
			verifiedPower += powerByAddr[addr]
		}
	}
	valid := totalPower > 0 && verifiedPower*3 >= totalPower*2
	result := "invalid"
	if valid {
		result = "valid"
	}
	fmt.Printf("commit verification: valid=%v power=%d/%d votes=%d\n", valid, verifiedPower, totalPower, checked)

	// 6. Sign attestation and submit through the gateway relayer.
	attHeight := height
	if attHeight > deadline {
		attHeight = deadline
	}
	resultHash := commitHash
	signed := verttypes.AttestationBytes(chainID, taskID, inputHash, pub, result, resultHash, attHeight, 1)
	signature := ed25519.Sign(priv, signed)
	_, err = postJSON(gatewayBase+"/attestations", map[string]any{
		"task_id":             taskID,
		"verifier_pubkey_hex": hex.EncodeToString(pub),
		"result":              result,
		"result_hash_hex":     hex.EncodeToString(resultHash),
		"height":              attHeight,
		"nonce":               1,
		"signature_hex":       hex.EncodeToString(signature),
	})
	if err != nil {
		return fmt.Errorf("submit attestation: %w", err)
	}
	fmt.Println("attestation submitted")

	// 7. Poll PoMV records.
	for attempt := 0; attempt < 10; attempt++ {
		var pomv map[string]any
		if err := getJSON(fmt.Sprintf("%s/pomv?task_id=%s", gatewayBase, taskID), &pomv); err == nil {
			if records, ok := pomv["records"].([]any); ok && len(records) > 0 {
				fmt.Printf("POMV_RECORDS=%d\n", len(records))
				fmt.Println("CLOSED_LOOP_PASS")
				return nil
			}
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("PoMV not recorded (attestation may be pending disputes)")
}

// gatewayToken returns the optional shared API token for token-protected
// gateways (POKD_GATEWAY_TOKEN). Empty keeps the loopback-devnet default.
func gatewayToken() string { return os.Getenv("POKD_GATEWAY_TOKEN") }

func getJSON(url string, out any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil) // #nosec G107 -- url built only from the hardcoded localhost gatewayBase const
	if err != nil {
		return err
	}
	if tok := gatewayToken(); tok != "" {
		req.Header.Set("X-POKD-Token", tok)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %d: %s", url, resp.StatusCode, string(body))
	}
	return json.Unmarshal(body, out)
}

func postJSON(url string, payload any) (map[string]any, error) {
	bz, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(bz)) // #nosec G107 -- url built only from the hardcoded localhost gatewayBase const
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if tok := gatewayToken(); tok != "" {
		req.Header.Set("X-POKD-Token", tok)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(body, &out)
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("POST %s: %d: %s", url, resp.StatusCode, string(body))
	}
	return out, nil
}
