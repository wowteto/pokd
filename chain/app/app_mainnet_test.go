package app_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	"cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txsigning "github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"

	"github.com/pokd/pokd/chain/app"
	agenttypes "github.com/pokd/pokd/chain/x/agent/types"
	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"
	economicstypes "github.com/pokd/pokd/chain/x/economics/types"
	governancetypes "github.com/pokd/pokd/chain/x/governance/types"
	identitytypes "github.com/pokd/pokd/chain/x/identity/types"
	nodecapitaltypes "github.com/pokd/pokd/chain/x/nodecapital/types"
	rightstypes "github.com/pokd/pokd/chain/x/rights/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
	sponsorshiptypes "github.com/pokd/pokd/chain/x/sponsorship/types"
	verificationtypes "github.com/pokd/pokd/chain/x/verification/types"
)

func buildSignedTx(t *testing.T, a *app.POKDApp, priv *secp256k1.PrivKey, chainID string, accNum, seq uint64, fees sdk.Coins, msgs ...sdk.Msg) []byte {
	t.Helper()
	txCfg := a.TxConfig()
	builder := txCfg.NewTxBuilder()
	if err := builder.SetMsgs(msgs...); err != nil {
		t.Fatalf("SetMsgs: %v", err)
	}
	builder.SetGasLimit(300000)
	builder.SetFeeAmount(fees)

	pub := priv.PubKey()
	sigV2 := txsigning.SignatureV2{
		PubKey: pub,
		Data: &txsigning.SingleSignatureData{
			SignMode:  txsigning.SignMode_SIGN_MODE_DIRECT,
			Signature: nil,
		},
		Sequence: seq,
	}
	if err := builder.SetSignatures(sigV2); err != nil {
		t.Fatalf("SetSignatures empty: %v", err)
	}

	signerData := authsigning.SignerData{
		ChainID:       chainID,
		AccountNumber: accNum,
		Sequence:      seq,
		PubKey:        pub,
		Address:       sdk.AccAddress(pub.Address()).String(),
	}
	sigBytes, err := tx.SignWithPrivKey(
		t.Context(),
		txsigning.SignMode_SIGN_MODE_DIRECT,
		signerData,
		builder,
		priv,
		txCfg,
		seq,
	)
	if err != nil {
		t.Fatalf("SignWithPrivKey: %v", err)
	}
	if err := builder.SetSignatures(sigBytes); err != nil {
		t.Fatalf("SetSignatures signed: %v", err)
	}
	bz, err := txCfg.TxEncoder()(builder.GetTx())
	if err != nil {
		t.Fatalf("TxEncoder: %v", err)
	}
	return bz
}

func TestExportAppStateAndValidatorsIncludesLiveSet(t *testing.T) {
	const chainID = "pokd-test-1"
	home := t.TempDir()
	a := app.NewPOKDApp(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		true,
		simtestutil.NewAppOptionsWithFlagHome(home),
		baseapp.SetChainID(chainID),
		baseapp.SetMinGasPrices("0.0025upokd"),
	)

	authPriv := secp256k1.GenPrivKey()
	authorityAddr := sdk.AccAddress(authPriv.PubKey().Address()).String()

	var ops []*authoritytypes.ValidatorRecord
	var pks [][]byte
	for i := 0; i < 5; i++ {
		pk := cmted25519.GenPrivKey().PubKey().Bytes()
		pks = append(pks, pk)
		ops = append(ops, &authoritytypes.ValidatorRecord{
			OperatorId:      string(rune('a'+i)) + ".op",
			ConsensusPubkey: pk,
			Power:           10,
			Moniker:         "val-" + string(rune('a'+i)),
		})
	}

	genState := a.DefaultGenesis()

	acc := authtypes.NewBaseAccountWithAddress(sdk.AccAddress(authPriv.PubKey().Address()))
	accAny, err := authtypes.DefaultGenesisState().Marshal()
	_ = accAny
	packedAcc, err := a.AppCodec().MarshalInterface(acc)
	_ = packedAcc
	authState := authtypes.DefaultGenesisState()
	authGenAccs, err := authtypes.PackAccounts([]authtypes.GenesisAccount{acc})
	if err != nil {
		t.Fatalf("PackAccounts: %v", err)
	}
	authState.Accounts = authGenAccs
	genState[authtypes.ModuleName] = a.AppCodec().MustMarshalJSON(authState)

	bankState := banktypes.DefaultGenesisState()
	bankState.Balances = []banktypes.Balance{{
		Address: authorityAddr,
		Coins:   sdk.NewCoins(sdk.NewCoin("upokd", math.NewInt(1_000_000))),
	}}
	bankState.Supply = sdk.NewCoins(sdk.NewCoin("upokd", math.NewInt(1_000_000)))
	genState[banktypes.ModuleName] = a.AppCodec().MustMarshalJSON(bankState)

	genState[authoritytypes.ModuleName] = a.AppCodec().MustMarshalJSON(&authoritytypes.GenesisState{
		Validators: ops[:4],
		Params:     &authoritytypes.Params{MaxPowerBps: 3000, Authority: authorityAddr},
	})
	genState[identitytypes.ModuleName] = a.AppCodec().MustMarshalJSON(&identitytypes.GenesisState{
		Params: &identitytypes.Params{Authority: authorityAddr},
	})
	genState[rightstypes.ModuleName] = a.AppCodec().MustMarshalJSON(&rightstypes.GenesisState{
		Params: &rightstypes.Params{Authority: authorityAddr},
	})
	genState[verificationtypes.ModuleName] = a.AppCodec().MustMarshalJSON(&verificationtypes.GenesisState{
		Params: &verificationtypes.Params{Authority: authorityAddr, EpochLength: 100, MinVerifiers: 1, MaxTasksPerBlock: 10},
	})
	genState[sponsorshiptypes.ModuleName] = a.AppCodec().MustMarshalJSON(&sponsorshiptypes.GenesisState{
		Params: &sponsorshiptypes.Params{Authority: authorityAddr, EpochLength: 100},
	})
	genState[settlementtypes.ModuleName] = a.AppCodec().MustMarshalJSON(&settlementtypes.GenesisState{
		Params: &settlementtypes.Params{Authority: authorityAddr},
	})
	genState[economicstypes.ModuleName] = a.AppCodec().MustMarshalJSON(&economicstypes.GenesisState{
		Params: &economicstypes.Params{Authority: authorityAddr},
	})
	genState[agenttypes.ModuleName] = a.AppCodec().MustMarshalJSON(&agenttypes.GenesisState{
		Params: &agenttypes.Params{Authority: authorityAddr, EpochLength: 100},
	})
	genState[governancetypes.ModuleName] = a.AppCodec().MustMarshalJSON(&governancetypes.GenesisState{
		Params: &governancetypes.Params{Authority: authorityAddr, VotingPeriodBlocks: 10, TimelockBlocks: 5, EmergencyDurationBlocks: 5},
	})
	genState[nodecapitaltypes.ModuleName] = a.AppCodec().MustMarshalJSON(&nodecapitaltypes.GenesisState{
		Params: &nodecapitaltypes.Params{Authority: authorityAddr},
	})

	genBytes, err := json.Marshal(genState)
	if err != nil {
		t.Fatalf("marshal genesis: %v", err)
	}
	if _, err := a.InitChain(&abci.RequestInitChain{
		ChainId:       chainID,
		AppStateBytes: genBytes,
		Time:          time.Unix(1700000000, 0).UTC(),
	}); err != nil {
		t.Fatalf("InitChain: %v", err)
	}

	if _, err := a.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 1, Time: time.Unix(1700000005, 0).UTC()}); err != nil {
		t.Fatalf("FinalizeBlock 1: %v", err)
	}
	if _, err := a.Commit(); err != nil {
		t.Fatalf("Commit 1: %v", err)
	}

	addMsg := &authoritytypes.MsgAddValidator{
		Authority:       authorityAddr,
		OperatorId:      ops[4].OperatorId,
		ConsensusPubkey: ops[4].ConsensusPubkey,
		Power:           ops[4].Power,
		Moniker:         ops[4].Moniker,
	}

	// 1. Zero-fee tx must fail CheckTx under mainnet anti-spam min gas prices.
	zeroFeeTx := buildSignedTx(t, a, authPriv, chainID, 0, 0, nil, addMsg)
	checkResp, err := a.CheckTx(&abci.RequestCheckTx{Tx: zeroFeeTx})
	if err != nil {
		t.Fatalf("CheckTx err: %v", err)
	}
	if checkResp.Code == 0 {
		t.Fatalf("expected CheckTx to reject 0upokd fee when MinGasPrices=0.0025upokd")
	}

	// 2. Fee-paying AddValidator tx must succeed and commit a 5th validator.
	paidTx := buildSignedTx(t, a, authPriv, chainID, 0, 0, sdk.NewCoins(sdk.NewCoin("upokd", math.NewInt(1000))), addMsg)
	finResp, err := a.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: 2,
		Time:   time.Unix(1700000010, 0).UTC(),
		Txs:    [][]byte{paidTx},
	})
	if err != nil {
		t.Fatalf("FinalizeBlock 2: %v", err)
	}
	if len(finResp.TxResults) != 1 || finResp.TxResults[0].Code != 0 {
		t.Fatalf("expected AddValidator tx success, got %+v", finResp.TxResults)
	}
	if len(finResp.ValidatorUpdates) != 1 || finResp.ValidatorUpdates[0].Power != 10 {
		t.Fatalf("expected CometBFT validator update for 5th validator, got %+v", finResp.ValidatorUpdates)
	}
	if _, err := a.Commit(); err != nil {
		t.Fatalf("Commit 2: %v", err)
	}

	// 3. ExportAppStateAndValidators must export all 5 committed validators.
	exported, err := a.ExportAppStateAndValidators(false, nil, nil)
	if err != nil {
		t.Fatalf("ExportAppStateAndValidators: %v", err)
	}
	if len(exported.Validators) != 5 {
		t.Fatalf("expected 5 exported CometBFT validators after AddValidator, got %d", len(exported.Validators))
	}
	foundFifth := false
	for _, v := range exported.Validators {
		if bytes.Equal(v.PubKey.Bytes(), pks[4]) {
			foundFifth = true
			if v.Power != 10 || v.Name != "val-e" {
				t.Fatalf("unexpected exported 5th validator fields: power=%d name=%q", v.Power, v.Name)
			}
		}
	}
	if !foundFifth {
		t.Fatalf("expected runtime-added 5th validator pubkey in ExportAppStateAndValidators")
	}

	// 4. Verify x/upgrade version map and ScheduleUpgrade readiness.
	ctx := a.NewContextLegacy(true, cmtproto.Header{Height: 2})
	vm, err := a.UpgradeKeeper.GetModuleVersionMap(ctx)
	if err != nil {
		t.Fatalf("GetModuleVersionMap: %v", err)
	}
	if _, ok := vm[upgradetypes.ModuleName]; !ok {
		t.Fatalf("expected upgrade module in version map")
	}
	plan := upgradetypes.Plan{Name: app.UpgradeName, Height: 10, Info: "mainnet upgrade test"}
	if err := a.UpgradeKeeper.ScheduleUpgrade(ctx, plan); err != nil {
		t.Fatalf("ScheduleUpgrade: %v", err)
	}
	scheduled, err := a.UpgradeKeeper.GetUpgradePlan(ctx)
	if err != nil || scheduled.Name != app.UpgradeName || scheduled.Height != 10 {
		t.Fatalf("unexpected scheduled plan: %+v err=%v", scheduled, err)
	}
}
