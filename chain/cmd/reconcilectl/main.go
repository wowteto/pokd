// reconcilectl performs deterministic cross-module state and accounting
// reconciliation over exported POKD genesis snapshots (x/authority, x/rights,
// x/settlement, x/economics, x/nodecapital, x/sponsorship, x/governance).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"

	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"
	economicstypes "github.com/pokd/pokd/chain/x/economics/types"
	governancetypes "github.com/pokd/pokd/chain/x/governance/types"
	nodecapitaltypes "github.com/pokd/pokd/chain/x/nodecapital/types"
	rightstypes "github.com/pokd/pokd/chain/x/rights/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
	sponsorshiptypes "github.com/pokd/pokd/chain/x/sponsorship/types"
)

type Report struct {
	GenesisPath string         `json:"genesis_path"`
	ChainID     string         `json:"chain_id"`
	Summary     map[string]int `json:"summary"`
	Findings    []Finding      `json:"findings"`
	Passed      bool           `json:"passed"`
}

type Finding struct {
	Severity string `json:"severity"`
	Module   string `json:"module"`
	RecordID string `json:"record_id"`
	Message  string `json:"message"`
}

type rawGenesisDoc struct {
	ChainID  string                     `json:"chain_id"`
	AppState map[string]json.RawMessage `json:"app_state"`
}

func makeCodec() codec.Codec {
	reg := codectypes.NewInterfaceRegistry()
	authoritytypes.RegisterInterfaces(reg)
	rightstypes.RegisterInterfaces(reg)
	settlementtypes.RegisterInterfaces(reg)
	economicstypes.RegisterInterfaces(reg)
	governancetypes.RegisterInterfaces(reg)
	nodecapitaltypes.RegisterInterfaces(reg)
	sponsorshiptypes.RegisterInterfaces(reg)
	return codec.NewProtoCodec(reg)
}

func reconcileBytes(path string, bz []byte) (*Report, error) {
	var doc rawGenesisDoc
	if err := json.Unmarshal(bz, &doc); err != nil {
		return nil, fmt.Errorf("parse genesis json: %w", err)
	}
	cdc := makeCodec()
	rep := &Report{
		GenesisPath: path,
		ChainID:     doc.ChainID,
		Summary:     map[string]int{},
		Findings:    []Finding{},
	}
	addFinding := func(sev, mod, id, msg string) {
		rep.Findings = append(rep.Findings, Finding{
			Severity: sev, Module: mod, RecordID: id, Message: msg,
		})
	}

	// 1. x/authority
	var authGS authoritytypes.GenesisState
	if raw, ok := doc.AppState[authoritytypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &authGS); err != nil {
			return nil, fmt.Errorf("unmarshal authority: %w", err)
		}
		rep.Summary["authority_validators"] = len(authGS.Validators)
		var totalPower int64
		for _, v := range authGS.Validators {
			if v.Power <= 0 {
				addFinding("error", "authority", v.OperatorId, fmt.Sprintf("non-positive validator power %d", v.Power))
				continue
			}
			totalPower += v.Power
		}
		if authGS.Params != nil && authGS.Params.MaxPowerBps > 0 && totalPower > 0 {
			for _, v := range authGS.Validators {
				if v.Power*10000 > totalPower*int64(authGS.Params.MaxPowerBps) {
					addFinding("error", "authority", v.OperatorId, fmt.Sprintf("power %d exceeds max_power_bps %d of total %d", v.Power, authGS.Params.MaxPowerBps, totalPower))
				}
			}
		}
	}

	// 2. x/settlement
	var settGS settlementtypes.GenesisState
	settlements := map[string]*settlementtypes.SettlementRecord{}
	settlementByRight := map[string]*settlementtypes.SettlementRecord{}
	if raw, ok := doc.AppState[settlementtypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &settGS); err != nil {
			return nil, fmt.Errorf("unmarshal settlement: %w", err)
		}
		rep.Summary["settlements"] = len(settGS.Settlements)
		for _, s := range settGS.Settlements {
			settlements[s.SettlementId] = s
			if s.RightsId != "" {
				settlementByRight[s.RightsId] = s
			}
			if s.Amount <= 0 {
				addFinding("error", "settlement", s.SettlementId, fmt.Sprintf("non-positive settlement amount %d", s.Amount))
			}
			if s.Status == settlementtypes.SettlementSettled && (len(s.ConfirmationHash) != 32 || s.ProviderRef == "") {
				addFinding("error", "settlement", s.SettlementId, "settled record missing provider_ref or 32-byte confirmation_hash")
			}
		}
	}

	// 3. x/economics <-> x/settlement
	var econGS economicstypes.GenesisState
	if raw, ok := doc.AppState[economicstypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &econGS); err != nil {
			return nil, fmt.Errorf("unmarshal economics: %w", err)
		}
		rep.Summary["rewards"] = len(econGS.Rewards)
		for _, b := range econGS.Budgets {
			if b.SpentAmount > b.TotalAmount {
				addFinding("error", "economics", b.BudgetId, fmt.Sprintf("budget spent %d exceeds total %d", b.SpentAmount, b.TotalAmount))
			}
		}
		for _, rw := range econGS.Rewards {
			if rw.SettlementId == "" {
				if rw.State == economicstypes.RewardSettled {
					addFinding("error", "economics", rw.RewardId, "reward marked settled with empty settlement_id")
				}
				continue
			}
			st, ok := settlements[rw.SettlementId]
			if !ok {
				addFinding("error", "economics", rw.RewardId, fmt.Sprintf("dangling settlement_id %q", rw.SettlementId))
				continue
			}
			if rw.State == economicstypes.RewardSettled && st.Status != settlementtypes.SettlementSettled {
				addFinding("error", "economics", rw.RewardId, fmt.Sprintf("reward is settled while linked settlement %s is %s", st.SettlementId, st.Status))
			}
			if st.Amount != rw.Amount || !strings.EqualFold(st.Currency, rw.Currency) {
				addFinding("error", "economics", rw.RewardId, fmt.Sprintf("reward (%d %s) mismatches linked settlement %s (%d %s)", rw.Amount, rw.Currency, st.SettlementId, st.Amount, st.Currency))
			}
		}
	}

	// 4. x/nodecapital <-> x/settlement
	var ncGS nodecapitaltypes.GenesisState
	if raw, ok := doc.AppState[nodecapitaltypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &ncGS); err != nil {
			return nil, fmt.Errorf("unmarshal nodecapital: %w", err)
		}
		rep.Summary["revenues"] = len(ncGS.Revenues)
		for _, rv := range ncGS.Revenues {
			if rv.GrossAmount < 0 || rv.OperatingCost < 0 || rv.Reserve < 0 || rv.TaxAmount < 0 || rv.OperatorShare < 0 || rv.BackerShare < 0 {
				addFinding("error", "nodecapital", rv.RevenueId, "negative component in revenue record")
			}
			if rv.DistributableProfit > 0 && rv.OperatorShare+rv.BackerShare > rv.DistributableProfit {
				addFinding("error", "nodecapital", rv.RevenueId, fmt.Sprintf("operator(%d)+backer(%d) exceeds distributable profit %d", rv.OperatorShare, rv.BackerShare, rv.DistributableProfit))
			}
			if rv.SettlementId == "" {
				if rv.State == nodecapitaltypes.RevenueSettled {
					addFinding("error", "nodecapital", rv.RevenueId, "revenue marked settled with empty settlement_id")
				}
				continue
			}
			st, ok := settlements[rv.SettlementId]
			if !ok {
				addFinding("error", "nodecapital", rv.RevenueId, fmt.Sprintf("dangling settlement_id %q", rv.SettlementId))
				continue
			}
			if rv.State == nodecapitaltypes.RevenueSettled && st.Status != settlementtypes.SettlementSettled {
				addFinding("error", "nodecapital", rv.RevenueId, fmt.Sprintf("revenue settled while linked settlement %s is %s", st.SettlementId, st.Status))
			}
		}
	}

	// 5. x/rights <-> x/settlement
	var rGS rightstypes.GenesisState
	if raw, ok := doc.AppState[rightstypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &rGS); err != nil {
			return nil, fmt.Errorf("unmarshal rights: %w", err)
		}
		rep.Summary["rights"] = len(rGS.Rights)
		for _, r := range rGS.Rights {
			if strings.EqualFold(r.State, "settled") {
				st, ok := settlementByRight[r.RightsId]
				if !ok || st.Status != settlementtypes.SettlementSettled {
					addFinding("error", "rights", r.RightsId, "right in settled state lacks a settled x/settlement record")
				}
			}
		}
	}

	// 6. x/sponsorship conservation
	var spGS sponsorshiptypes.GenesisState
	if raw, ok := doc.AppState[sponsorshiptypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &spGS); err != nil {
			return nil, fmt.Errorf("unmarshal sponsorship: %w", err)
		}
		rep.Summary["sponsors"] = len(spGS.Sponsors)
		expectedReserved := map[string]int64{}
		for _, sp := range spGS.Sponsors {
			if sp.SpentTotalUpokd < 0 || sp.SpentTotalUpokd > sp.BudgetUpokd {
				addFinding("error", "sponsorship", sp.SponsorId, fmt.Sprintf("spent %d out of budget bounds [0..%d]", sp.SpentTotalUpokd, sp.BudgetUpokd))
			}
			if sp.Status == sponsorshiptypes.StatusActive {
				rem := sp.BudgetUpokd - sp.SpentTotalUpokd
				if rem > 0 {
					expectedReserved[sp.AccountAddress] += rem
				}
			}
		}
		if len(spGS.ReservedBudgets) > 0 {
			actualReserved := map[string]int64{}
			for _, rb := range spGS.ReservedBudgets {
				actualReserved[rb.AccountAddress] = rb.ReservedUpokd
			}
			for addr, exp := range expectedReserved {
				if actualReserved[addr] != exp {
					addFinding("error", "sponsorship", addr, fmt.Sprintf("account reserved mismatch: recorded=%d expected=%d", actualReserved[addr], exp))
				}
			}
			for addr, act := range actualReserved {
				if act != expectedReserved[addr] {
					addFinding("error", "sponsorship", addr, fmt.Sprintf("account reserved mismatch: recorded=%d expected=%d", act, expectedReserved[addr]))
				}
			}
		}
	}

	// 7. x/governance
	var govGS governancetypes.GenesisState
	if raw, ok := doc.AppState[governancetypes.ModuleName]; ok {
		if err := cdc.UnmarshalJSON(raw, &govGS); err != nil {
			return nil, fmt.Errorf("unmarshal governance: %w", err)
		}
		rep.Summary["governance_proposals"] = len(govGS.Proposals)
		propMap := map[string]*governancetypes.ProposalRecord{}
		for _, p := range govGS.Proposals {
			propMap[p.ProposalId] = p
		}
		for _, snap := range govGS.EmergencySnapshots {
			p, ok := propMap[snap.ProposalId]
			if !ok {
				addFinding("error", "governance", snap.ProposalId, "dangling emergency snapshot without proposal")
				continue
			}
			if p.Status != governancetypes.ProposalExecuted {
				addFinding("error", "governance", snap.ProposalId, fmt.Sprintf("dangling emergency snapshot on non-executed proposal (%s)", p.Status))
			}
		}
	}

	rep.Passed = len(rep.Findings) == 0
	return rep, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reconcilectl check -genesis <path> [-out <report.json>]")
		os.Exit(2)
	}
	sub := os.Args[1]
	if sub != "check" {
		fmt.Fprintf(os.Stderr, "unknown subcommand %q (expected check)\n", sub)
		os.Exit(2)
	}
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	genesisPath := fs.String("genesis", "", "path to genesis.json or pokdd export JSON")
	outPath := fs.String("out", "", "optional path to write JSON report")
	_ = fs.Parse(os.Args[2:])
	if *genesisPath == "" {
		fmt.Fprintln(os.Stderr, "-genesis is required")
		os.Exit(2)
	}
	bz, err := os.ReadFile(*genesisPath) // #nosec G304 -- CLI flag path provided by operator
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", *genesisPath, err)
		os.Exit(1)
	}
	rep, err := reconcileBytes(*genesisPath, bz)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reconcile failed: %v\n", err)
		os.Exit(1)
	}
	outJSON, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal report: %v\n", err)
		os.Exit(1)
	}
	if *outPath != "" {
		if err := os.WriteFile(*outPath, outJSON, 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write report: %v\n", err)
			os.Exit(1)
		}
	}
	fmt.Println(string(outJSON))
	if !rep.Passed {
		os.Exit(1)
	}
}
