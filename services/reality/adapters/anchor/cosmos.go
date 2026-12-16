package anchor

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	clienttx "github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdksecp "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/std"
	sdk "github.com/cosmos/cosmos-sdk/types"
	signingtypes "github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	txtsigning "github.com/cosmos/cosmos-sdk/x/tx/signing"
	"github.com/cosmos/gogoproto/proto"

	identitytypes "github.com/pokd/pokd/chain/x/identity/types"
	rightstypes "github.com/pokd/pokd/chain/x/rights/types"
	percanonical "github.com/pokd/pokd/per/canonical"
	perhash "github.com/pokd/pokd/per/hash"

	"github.com/pokd/pokd/services/reality/domain"
)

// CosmosAnchor anchors reality objects to the real POKD chain by issuing PER
// rights (x/rights MsgIssueRight). Transaction construction and SIGN_MODE_DIRECT
// signing use the Cosmos SDK's own client/tx stack (TxConfig from the app's
// interface registry + clienttx.SignWithPrivKey), i.e. exactly the bytes the
// chain's ante handler reconstructs — no hand-rolled sign-doc formats.
//
// Prerequisites (enforced by the chain): the issuer DID must be registered
// (x/identity) with this account as controller and active for "core".
// EnsureIssuer best-effort registers it when the anchor account is the
// identity authority (devnets); otherwise registration is out-of-band.
//
// Fees: zero-fee transactions (gas limit only), valid where min-gas-prices
// is 0 (this repo's devnet/testnet configs).
type CosmosAnchor struct {
	RPCURL       string
	IssuerDID    string
	Jurisdiction string // ISO alpha-2, default CH
	PrivKeyHex   string
	// DebugTxFile, when set, receives hex-encoded broadcast tx bytes
	// (diagnostics; contains a signed tx — treat as sensitive, dev only).
	DebugTxFile string

	mu        sync.Mutex
	priv      *sdksecp.PrivKey
	txConfig  client.TxConfig
	address   string
	http      *http.Client
	innerOnce sync.Once
	innerErr  error
}

var bech32Once sync.Once

func ensureBech32() {
	bech32Once.Do(func() {
		cfg := sdk.GetConfig()
		// Mirror chain/app/config.go exactly.
		cfg.SetBech32PrefixForAccount("pokd", "pokdpub")
		cfg.SetBech32PrefixForValidator("pokdvaloper", "pokdvaloperpub")
		cfg.SetBech32PrefixForConsensusNode("pokdvalcons", "pokdvalconspub")
		func() {
			defer func() { _ = recover() }() // already sealed by app init in some embeddings
			cfg.Seal()
		}()
	})
}

func buildTxConfig() (client.TxConfig, error) {
	ensureBech32()
	registry, err := codectypes.NewInterfaceRegistryWithOptions(codectypes.InterfaceRegistryOptions{
		ProtoFiles: proto.HybridResolver,
		SigningOptions: txtsigning.Options{
			AddressCodec:          address.Bech32Codec{Bech32Prefix: "pokd"},
			ValidatorAddressCodec: address.Bech32Codec{Bech32Prefix: "pokdvaloper"},
		},
	})
	if err != nil {
		return nil, err
	}
	std.RegisterInterfaces(registry)
	rightstypes.RegisterInterfaces(registry)
	identitytypes.RegisterInterfaces(registry)
	appCodec := codec.NewProtoCodec(registry)
	return authtx.NewTxConfig(appCodec, authtx.DefaultSignModes), nil
}

func (a *CosmosAnchor) init() error {
	a.innerOnce.Do(func() {
		priv, err := parsePrivKeySDK(a.PrivKeyHex)
		if err != nil {
			a.innerErr = err
			return
		}
		tc, err := buildTxConfig()
		if err != nil {
			a.innerErr = err
			return
		}
		a.priv = priv
		a.txConfig = tc
		// Address bytes are identical either way; the bech32 string form
		// depends on global SDK config sealing state (which other packages
		// may have sealed first), so the hand-rolled derivation — proven
		// against the TS wallet vector — is authoritative here.
		addr, _, merr := AddressFromPrivKeyHex(a.PrivKeyHex)
		if merr != nil {
			a.innerErr = merr
			return
		}
		if sdkAddr := priv.PubKey().Address().String(); sdkAddr != addr {
			// Non-fatal: same 20 address bytes, different string rendering
			// under a differently-sealed global config.
			_ = sdkAddr
		}
		a.address = addr
	})
	return a.innerErr
}

func parsePrivKeySDK(privHex string) (*sdksecp.PrivKey, error) {
	privHex = strings.TrimPrefix(strings.TrimSpace(privHex), "0x")
	bz, err := hex.DecodeString(privHex)
	if err != nil {
		return nil, fmt.Errorf("anchor: bad private key hex: %w", err)
	}
	if len(bz) != 32 {
		return nil, fmt.Errorf("anchor: private key must be 32 bytes")
	}
	return &sdksecp.PrivKey{Key: bz}, nil
}

// SignerAddress returns the anchor account address (genesis/config help).
func (a *CosmosAnchor) SignerAddress() (string, error) {
	if err := a.init(); err != nil {
		return "", err
	}
	return a.address, nil
}

func (a *CosmosAnchor) client() *http.Client {
	if a.http != nil {
		return a.http
	}
	return &http.Client{Timeout: 20 * time.Second}
}

type rpcEnvelope struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a *CosmosAnchor) rpc(ctx context.Context, method string, params any) (json.RawMessage, error) {
	reqBz, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.RPCURL, "/")+"/", bytes.NewReader(reqBz))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	if err != nil {
		return nil, err
	}
	var env rpcEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("anchor rpc %s: %w", method, err)
	}
	if env.Error != nil {
		return nil, fmt.Errorf("anchor rpc %s error %d: %s", method, env.Error.Code, env.Error.Message)
	}
	return env.Result, nil
}

func (a *CosmosAnchor) chainID(ctx context.Context) (string, error) {
	res, err := a.rpc(ctx, "status", nil)
	if err != nil {
		return "", err
	}
	var st struct {
		NodeInfo struct {
			Network string `json:"network"`
		} `json:"node_info"`
	}
	if err := json.Unmarshal(res, &st); err != nil {
		return "", err
	}
	return st.NodeInfo.Network, nil
}

// queryAccountNumberSequence mirrors sdk/typescript/per.js queryAccount.
// A missing account (fresh key) returns 0/0 — the ante handler creates it.
func (a *CosmosAnchor) queryAccountNumberSequence(ctx context.Context, address string) (uint64, uint64) {
	data := fieldString(1, address)
	res, err := a.rpc(ctx, "abci_query", map[string]any{
		"path": "/cosmos.auth.v1beta1.Query/Account", "data": hex.EncodeToString(data),
	})
	if err != nil {
		return 0, 0
	}
	var out struct {
		Response struct {
			Code  uint32 `json:"code"`
			Value string `json:"value"`
		} `json:"response"`
	}
	if err := json.Unmarshal(res, &out); err != nil || out.Response.Code != 0 || out.Response.Value == "" {
		return 0, 0
	}
	raw, err := base64.StdEncoding.DecodeString(out.Response.Value)
	if err != nil {
		return 0, 0
	}
	respFields, err := parseProtoFields(raw)
	if err != nil {
		return 0, 0
	}
	anys := respFields[1]
	if len(anys) == 0 {
		return 0, 0
	}
	anyFields, err := parseProtoFields(anys[0].Bytes)
	if err != nil {
		return 0, 0
	}
	values := anyFields[2]
	if len(values) == 0 {
		return 0, 0
	}
	base, err := parseProtoFields(values[0].Bytes)
	if err != nil {
		return 0, 0
	}
	return intField(base, 3), intField(base, 4)
}

func (a *CosmosAnchor) queryRightExists(ctx context.Context, rightsID string) bool {
	data := fieldString(1, rightsID)
	res, err := a.rpc(ctx, "abci_query", map[string]any{
		"path": "/pokd.rights.v1.Query/Right", "data": hex.EncodeToString(data),
	})
	if err != nil {
		return false
	}
	var out struct {
		Response struct {
			Code  uint32 `json:"code"`
			Value string `json:"value"`
		} `json:"response"`
	}
	if err := json.Unmarshal(res, &out); err != nil || out.Response.Code != 0 || out.Response.Value == "" {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(out.Response.Value)
	if err != nil {
		return false
	}
	fields, err := parseProtoFields(raw)
	if err != nil {
		return false
	}
	return len(fields[1]) > 0
}

// buildAndSignTx builds, signs (SDK client/tx SignWithPrivKey) and returns
// encoded tx bytes for the given messages from the anchor account.
func (a *CosmosAnchor) buildAndSignTx(ctx context.Context, msgs ...sdk.Msg) ([]byte, error) {
	if err := a.init(); err != nil {
		return nil, err
	}
	acctNum, seq := a.queryAccountNumberSequence(ctx, a.address)
	chainID, err := a.chainID(ctx)
	if err != nil {
		return nil, err
	}
	builder := a.txConfig.NewTxBuilder()
	if err := builder.SetMsgs(msgs...); err != nil {
		return nil, err
	}
	builder.SetGasLimit(200000)
	// Populate SignerInfo (pubkey + mode + sequence) BEFORE signing, mirroring
	// txfactory.BuildUnsignedTx: SIGN_MODE_DIRECT sign bytes include the
	// AuthInfo signer infos, so sequence must be set pre-signature or the
	// ante handler's reconstruction will not match what we signed.
	if err := builder.SetSignatures(signingtypes.SignatureV2{
		PubKey:   a.priv.PubKey(),
		Data:     &signingtypes.SingleSignatureData{SignMode: signingtypes.SignMode_SIGN_MODE_DIRECT},
		Sequence: seq,
	}); err != nil {
		return nil, err
	}
	signerData := authsigning.SignerData{
		Address:       a.address,
		ChainID:       chainID,
		AccountNumber: acctNum,
		Sequence:      seq,
	}
	sigV2, err := clienttx.SignWithPrivKey(ctx, signingtypes.SignMode_SIGN_MODE_DIRECT, signerData, builder, a.priv, a.txConfig, seq)
	if err != nil {
		return nil, err
	}
	if err := builder.SetSignatures(sigV2); err != nil {
		return nil, err
	}
	return a.txConfig.TxEncoder()(builder.GetTx())
}

func (a *CosmosAnchor) broadcastCommit(ctx context.Context, txRaw []byte) (hash string, height int64, err error) {
	if a.DebugTxFile != "" {
		_ = os.WriteFile(a.DebugTxFile, []byte(hex.EncodeToString(txRaw)), 0o600)
	}
	res, err := a.rpc(ctx, "broadcast_tx_commit", map[string]any{
		"tx": base64.StdEncoding.EncodeToString(txRaw),
	})
	if err != nil {
		return "", 0, err
	}
	var out struct {
		Hash    string `json:"hash"`
		Height  string `json:"height"`
		CheckTx struct {
			Code uint32 `json:"code"`
			Log  string `json:"log"`
		} `json:"check_tx"`
		DeliverTx struct {
			Code uint32 `json:"code"`
			Log  string `json:"log"`
		} `json:"deliver_tx"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return "", 0, err
	}
	if out.CheckTx.Code != 0 {
		return out.Hash, 0, fmt.Errorf("anchor tx check_tx failed code=%d log=%s", out.CheckTx.Code, out.CheckTx.Log)
	}
	if out.DeliverTx.Code != 0 {
		return out.Hash, 0, fmt.Errorf("anchor tx deliver_tx failed code=%d log=%s", out.DeliverTx.Code, out.DeliverTx.Log)
	}
	h, _ := strconv.ParseInt(out.Height, 10, 64)
	return out.Hash, h, nil
}

func (a *CosmosAnchor) broadcastMsgs(ctx context.Context, msgs ...sdk.Msg) (string, int64, error) {
	txBytes, err := a.buildAndSignTx(ctx, msgs...)
	if err != nil {
		return "", 0, err
	}
	return a.broadcastCommit(ctx, txBytes)
}

// EnsureIssuer best-effort registers the anchor issuer DID (works when the
// anchor account is the identity authority, e.g. devnets). Errors are
// returned for logging; callers may ignore them (issuer may pre-exist).
func (a *CosmosAnchor) EnsureIssuer(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.init(); err != nil {
		return err
	}
	jurisdiction := a.Jurisdiction
	if jurisdiction == "" {
		jurisdiction = "CH"
	}
	msg := &identitytypes.MsgRegisterIssuer{
		Signer:              a.address,
		Did:                 a.IssuerDID,
		Name:                "POKD Reality Anchor",
		Jurisdiction:        jurisdiction,
		Profiles:            []string{"core"},
		ControllerAddresses: []string{a.address},
	}
	_, _, err := a.broadcastMsgs(ctx, msg)
	return err
}

func (a *CosmosAnchor) ensureIssuerLocked(ctx context.Context, issuerDID, jurisdiction string) error {
	msg := &identitytypes.MsgRegisterIssuer{
		Signer:              a.address,
		Did:                 issuerDID,
		Name:                "POKD Reality Anchor",
		Jurisdiction:        jurisdiction,
		Profiles:            []string{"core"},
		ControllerAddresses: []string{a.address},
	}
	_, _, err := a.broadcastMsgs(ctx, msg)
	return err
}

// AnchorObject implements ports.Anchor on the real chain.
func (a *CosmosAnchor) AnchorObject(ctx context.Context, intent domain.AnchorIntent) (*domain.AnchorRef, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.init(); err != nil {
		return nil, err
	}
	jurisdiction := a.Jurisdiction
	if jurisdiction == "" {
		jurisdiction = "CH"
	}
	issuerDID := a.IssuerDID
	if intent.IssuerDID != "" {
		issuerDID = intent.IssuerDID
	}
	def, err := BuildDefinition(intent, issuerDID, jurisdiction, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	defBytes, err := percanonical.Encode(def)
	if err != nil {
		return nil, err
	}
	_, rightsID, err := perhash.RightsID(def)
	if err != nil {
		return nil, err
	}
	// Idempotent: if already on-chain, return the existing anchor view.
	if a.queryRightExists(ctx, rightsID) {
		chainID, _ := a.chainID(ctx)
		return &domain.AnchorRef{ChainID: chainID, RightsID: rightsID}, nil
	}
	// Best-effort issuer registration (devnet authority == anchor account).
	_ = a.ensureIssuerLocked(ctx, issuerDID, jurisdiction)

	msg := &rightstypes.MsgIssueRight{Signer: a.address, Definition: defBytes}
	hash, height, err := a.broadcastMsgs(ctx, msg)
	if err != nil {
		return nil, err
	}
	chainID, _ := a.chainID(ctx)
	if !a.queryRightExists(ctx, rightsID) {
		return nil, fmt.Errorf("anchor tx %s broadcast but right %s not queryable afterwards", hash, rightsID)
	}
	return &domain.AnchorRef{ChainID: chainID, Height: height, TxHash: hash, RightsID: rightsID}, nil
}
