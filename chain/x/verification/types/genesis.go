package types

import "fmt"

// Validate checks the verification genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seenDid := map[string]bool{}
	seenKey := map[string]bool{}
	for i, v := range gs.Verifiers {
		if v == nil || len(v.Did) < 8 || v.Did[:4] != "did:" {
			return fmt.Errorf("verification: verifiers[%d]: invalid did", i)
		}
		if len(v.Ed25519Pubkey) != 32 {
			return fmt.Errorf("verification: verifiers[%d]: pubkey must be 32 bytes", i)
		}
		if seenDid[v.Did] || seenKey[string(v.Ed25519Pubkey)] {
			return fmt.Errorf("verification: verifiers[%d]: duplicate did or key", i)
		}
		seenDid[v.Did] = true
		seenKey[string(v.Ed25519Pubkey)] = true
		if v.Status != StatusActive && v.Status != StatusSuspended {
			return fmt.Errorf("verification: verifiers[%d]: invalid status", i)
		}
	}
	tasks := map[string]*TaskRecord{}
	for i, task := range gs.Tasks {
		if task == nil || task.TaskId == "" {
			return fmt.Errorf("verification: tasks[%d]: invalid", i)
		}
		if _, ok := tasks[task.TaskId]; ok {
			return fmt.Errorf("verification: tasks[%d]: duplicate id", i)
		}
		if task.RequiredAttestations == 0 || int64(len(task.AssignedVerifiers)) < int64(task.RequiredAttestations) {
			return fmt.Errorf("verification: tasks[%d]: quorum exceeds assignments", i)
		}
		tasks[task.TaskId] = task
	}
	for i, att := range gs.Attestations {
		if att == nil || tasks[att.TaskId] == nil {
			return fmt.Errorf("verification: attestations[%d]: unknown task", i)
		}
		if !ValidResult(att.Result) || len(att.Signature) != 64 {
			return fmt.Errorf("verification: attestations[%d]: invalid", i)
		}
	}
	for i, p := range gs.Pomv {
		if p == nil || tasks[p.TaskId] == nil {
			return fmt.Errorf("verification: pomv[%d]: unknown task", i)
		}
	}
	seenDispute := map[string]bool{}
	for i, d := range gs.Disputes {
		if d == nil || d.DisputeId == "" || tasks[d.TaskId] == nil {
			return fmt.Errorf("verification: disputes[%d]: invalid", i)
		}
		if seenDispute[d.DisputeId] {
			return fmt.Errorf("verification: disputes[%d]: duplicate id", i)
		}
		seenDispute[d.DisputeId] = true
	}
	seenNonce := map[string]bool{}
	for i, vn := range gs.VerifierNonces {
		if vn == nil || len(vn.VerifierPubkey) != 32 {
			return fmt.Errorf("verification: verifier_nonces[%d]: invalid pubkey", i)
		}
		if seenNonce[string(vn.VerifierPubkey)] {
			return fmt.Errorf("verification: verifier_nonces[%d]: duplicate pubkey", i)
		}
		seenNonce[string(vn.VerifierPubkey)] = true
	}
	seenHeight := map[int64]bool{}
	for i, bh := range gs.RecentBlockHashes {
		if bh == nil || bh.Height < 0 || len(bh.BlockHash) != 32 {
			return fmt.Errorf("verification: recent_block_hashes[%d]: invalid record", i)
		}
		if seenHeight[bh.Height] {
			return fmt.Errorf("verification: recent_block_hashes[%d]: duplicate height", i)
		}
		seenHeight[bh.Height] = true
	}
	return nil
}
