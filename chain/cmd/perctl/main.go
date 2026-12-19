// perctl is a small developer tool for building canonical PER definitions.
// It is not a production client.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	percanonical "github.com/pokd/pokd/per/canonical"
	perhash "github.com/pokd/pokd/per/hash"
	pertypes "github.com/pokd/pokd/per/types"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "build-definition":
		buildDefinition(os.Args[2:])
	case "id":
		printID(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: perctl <build-definition|id> [flags]")
	os.Exit(2)
}

func buildDefinition(args []string) {
	fs := flag.NewFlagSet("build-definition", flag.ExitOnError)
	issuer := fs.String("issuer", "", "issuer DID")
	holder := fs.String("holder", "", "holder DID or commitment")
	holderKind := fs.String("holder-kind", "did", "did|commitment|predicate")
	category := fs.String("category", "contribution", "rights category")
	profile := fs.String("profile", "core", "core|contract|regulated")
	classification := fs.String("classification", "", "PER-N|PER-S|PER-P|PER-G|PER-M")
	transferability := fs.String("transferability", "non_transferable", "non_transferable|issuer_approved|free_with_policy")
	providerClass := fs.String("provider-class", "mock-bank", "settlement provider class")
	permissions := fs.String("permissions", "view,exercise", "comma separated permissions")
	effectiveFrom := fs.Int64("effective-from", 1600000000, "unix seconds")
	expiresAt := fs.Int64("expires-at", 0, "unix seconds, 0 = never")
	jurisdiction := fs.String("jurisdiction", "CH", "ISO 3166-1 alpha-2")
	revokers := fs.String("revokers", "issuer,holder", "comma separated revokers")
	legalDocHash := fs.String("legal-doc-hash", strings.Repeat("11", 32), "hex 32 bytes")
	approvals := fs.String("approvals", "", "threshold:did1,did2 (single rule)")

	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	docHash, err := hex.DecodeString(*legalDocHash)
	if err != nil || len(docHash) != 32 {
		fatal("legal-doc-hash must be 32-byte hex")
	}

	def := &pertypes.RightsDefinition{
		Protocol:        pertypes.ProtocolVersion,
		Issuer:          *issuer,
		Holder:          pertypes.HolderRef{Kind: pertypes.HolderKind(*holderKind), Value: *holder},
		Classification:  *classification,
		Category:        pertypes.Category(*category),
		Profile:         pertypes.Profile(*profile),
		Permissions:     permissionsList(*permissions),
		EffectiveFrom:   *effectiveFrom,
		Transferability: pertypes.TransferabilityPolicy(*transferability),
		Delegation:      pertypes.DelegationNone,
		Revocation:      pertypes.RevocationPolicy{Revokers: splitList(*revokers), Unilateral: true},
		Jurisdiction:    pertypes.Jurisdiction{Country: *jurisdiction},
		LegalDocument:   pertypes.LegalDocumentRef{Hash: docHash, MediaType: "application/pdf"},
	}
	if *expiresAt > 0 {
		def.ExpiresAt = expiresAt
	}
	if *approvals != "" {
		parts := strings.SplitN(*approvals, ":", 2)
		if len(parts) != 2 {
			fatal("approvals must be threshold:did1,did2")
		}
		threshold, err := strconv.ParseUint(parts[0], 10, 32)
		if err != nil {
			fatal("invalid approval threshold")
		}
		def.Approvals = []pertypes.ApprovalRule{{
			Threshold: uint32(threshold),
			Approvers: splitList(parts[1]),
			Scope:     "exercise",
		}}
	}
	if def.Profile == pertypes.ProfileContract || def.Profile == pertypes.ProfileRegulated {
		def.Settlement = pertypes.SettlementRequirements{ProviderClass: *providerClass, Currency: "USD", RequiresConfirmation: true}
	}

	if err := def.Validate(); err != nil {
		fatal(err.Error())
	}
	bz, err := percanonical.Encode(def)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(hex.EncodeToString(bz))
}

func printID(args []string) {
	fs := flag.NewFlagSet("id", flag.ExitOnError)
	defHex := fs.String("definition", "", "hex canonical CBOR definition")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	bz, err := hex.DecodeString(*defHex)
	if err != nil {
		fatal("definition must be hex")
	}
	def := &pertypes.RightsDefinition{}
	if err := percanonical.Decode(bz, def); err != nil {
		fatal(err.Error())
	}
	if err := def.Validate(); err != nil {
		fatal(err.Error())
	}
	_, id, err := perhash.RightsID(def)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(id)
}

func permissionsList(csv string) []pertypes.Permission {
	parts := splitList(csv)
	out := make([]pertypes.Permission, 0, len(parts))
	for _, p := range parts {
		out = append(out, pertypes.Permission(p))
	}
	return out
}

func splitList(csv string) []string {
	if csv == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "perctl:", msg)
	os.Exit(1)
}
