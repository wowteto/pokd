// movctl prints language-neutral test vectors for the mobile verification
// signing formats. Output is committed to mobile/protocol/testdata.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"

	"github.com/pokd/pokd/chain/x/verification/types"
)

type attestationVector struct {
	Name           string `json:"name"`
	ChainID        string `json:"chain_id"`
	TaskID         string `json:"task_id"`
	InputHashHex   string `json:"input_hash_hex"`
	VerifierPubkey string `json:"verifier_pubkey_hex"`
	Result         string `json:"result"`
	ResultHashHex  string `json:"result_hash_hex"`
	Height         int64  `json:"height"`
	Nonce          uint64 `json:"nonce"`
	SignedBytesHex string `json:"signed_bytes_hex"`
}

type registrationVector struct {
	Name           string `json:"name"`
	DID            string `json:"did"`
	PubkeyHex      string `json:"pubkey_hex"`
	OwnerAddress   string `json:"owner_address"`
	SignedBytesHex string `json:"signed_bytes_hex"`
}

func main() {
	input := bytes.Repeat([]byte{0xAB}, 32)
	verifier := bytes.Repeat([]byte{0xCD}, 32)
	taskID := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	vectors := []attestationVector{
		{
			Name:           "valid-result",
			ChainID:        "pokd-localnet-1",
			TaskID:         taskID,
			InputHashHex:   hex.EncodeToString(input),
			VerifierPubkey: hex.EncodeToString(verifier),
			Result:         types.ResultValid,
			ResultHashHex:  hex.EncodeToString(bytes.Repeat([]byte{0x11}, 32)),
			Height:         42,
			Nonce:          7,
		},
		{
			Name:           "unavailable-empty-result-hash",
			ChainID:        "pokd-localnet-1",
			TaskID:         taskID,
			InputHashHex:   hex.EncodeToString(input),
			VerifierPubkey: hex.EncodeToString(verifier),
			Result:         types.ResultUnavailable,
			ResultHashHex:  "",
			Height:         1,
			Nonce:          0,
		},
	}
	for i := range vectors {
		v := &vectors[i]
		v.SignedBytesHex = hex.EncodeToString(types.AttestationBytes(
			v.ChainID, v.TaskID, mustHex(v.InputHashHex), mustHex(v.VerifierPubkey),
			v.Result, mustHex(v.ResultHashHex), v.Height, v.Nonce,
		))
	}

	registration := registrationVector{
		Name:         "registration",
		DID:          "did:pokd:verifier1",
		PubkeyHex:    hex.EncodeToString(verifier),
		OwnerAddress: "pokd1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqv7j0u2",
	}
	registration.SignedBytesHex = hex.EncodeToString(types.RegistrationBytes(
		registration.DID, mustHex(registration.PubkeyHex), registration.OwnerAddress,
	))

	out := map[string]any{
		"description":  "Language-neutral signing vectors. Every client MUST reproduce signed_bytes_hex exactly.",
		"attestation":  vectors,
		"registration": registration,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		panic(err)
	}
}

func mustHex(s string) []byte {
	if s == "" {
		return nil
	}
	bz, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return bz
}
