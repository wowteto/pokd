package types

import (
	"fmt"
	"strings"
)

// PaymentAddrKeyPrefix reverse-indexes (rail, normalized_address) -> did.
var PaymentAddrKeyPrefix = []byte{0x03}

// PaymentAddrKey builds the reverse index key for a normalized (rail, address).
func PaymentAddrKey(rail, normalizedAddr string) []byte {
	key := append(append([]byte{}, PaymentAddrKeyPrefix...), []byte(rail)...)
	key = append(key, 0x00)
	return append(key, []byte(normalizedAddr)...)
}

// IsEVMAddress returns true iff addr is a 42-char 0x-prefixed hex address.
func IsEVMAddress(addr string) bool {
	if len(addr) != 42 || (!strings.HasPrefix(addr, "0x") && !strings.HasPrefix(addr, "0X")) {
		return false
	}
	for _, c := range addr[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// NormalizePaymentAddress validates and canonicalizes a (rail, address) pair.
func NormalizePaymentAddress(rail, address string) (string, string, error) {
	r := strings.ToLower(strings.TrimSpace(rail))
	if len(r) < 2 || len(r) > 24 {
		return "", "", fmt.Errorf("identity: rail must be 2-24 chars")
	}
	for _, c := range r {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return "", "", fmt.Errorf("identity: invalid rail %q", rail)
		}
	}
	a := strings.TrimSpace(address)
	if a == "" || len(a) > 128 || strings.ContainsRune(a, '\x00') {
		return "", "", fmt.Errorf("identity: payment address must be 1-128 non-null chars")
	}
	if r == "evm" {
		if !IsEVMAddress(a) {
			return "", "", fmt.Errorf("identity: evm address must be 0x followed by 40 hex chars")
		}
		a = "0x" + strings.ToLower(a[2:])
	}
	return r, a, nil
}
