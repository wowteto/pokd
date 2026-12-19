package anchor

// Minimal protobuf wire helpers, a generic field parser, secp256k1 address
// derivation and bech32 encoding — mirroring sdk/typescript (tx.js/per.js/
// wallet.js), which is proven live against the chain. Hand-rolled on purpose:
// the anchor adapter stays free of Cosmos SDK dependencies.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/ripemd160" // #nosec G507 -- required for standard Cosmos RIPEMD160(SHA256(pubkey)) address derivation
)

func uvarint(v uint64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(buf[:], v)
	return append([]byte{}, buf[:n]...)
}

func concat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func fieldVarint(field int, value uint64) []byte {
	if field <= 0 {
		panic("anchor proto: non-positive field number")
	}
	return concat(uvarint((uint64(field)<<3)|0), uvarint(value)) // #nosec G115 -- guarded field > 0
}

func fieldBytes(field int, b []byte) []byte {
	if field <= 0 {
		panic("anchor proto: non-positive field number")
	}
	return concat(uvarint((uint64(field)<<3)|2), uvarint(uint64(len(b))), b) // #nosec G115 -- guarded field > 0 and non-negative len
}

func fieldString(field int, s string) []byte { return fieldBytes(field, []byte(s)) }

func anyBytes(typeURL string, value []byte) []byte {
	return concat(fieldString(1, typeURL), fieldBytes(2, value))
}

// --- generic proto parser (field number -> occurrences) ---

type protoField struct {
	Wire   int
	Varint uint64
	Bytes  []byte
}

func parseProtoFields(b []byte) (map[int][]protoField, error) {
	fields := map[int][]protoField{}
	i := 0
	readVarint := func() (uint64, error) {
		var result uint64
		var shift uint
		for {
			if i >= len(b) {
				return 0, fmt.Errorf("proto: truncated varint")
			}
			c := b[i]
			i++
			result |= uint64(c&0x7f) << shift
			if c&0x80 == 0 {
				break
			}
			shift += 7
			if shift > 63 {
				return 0, fmt.Errorf("proto: varint overflow")
			}
		}
		return result, nil
	}
	for i < len(b) {
		key, err := readVarint()
		if err != nil {
			return nil, err
		}
		field := int(key >> 3)
		wire := int(key & 7)
		var f protoField
		f.Wire = wire
		switch wire {
		case 0:
			v, err := readVarint()
			if err != nil {
				return nil, err
			}
			f.Varint = v
		case 2:
			l, err := readVarint()
			if err != nil {
				return nil, err
			}
			rem := len(b) - i
			if rem < 0 || l > uint64(rem) { // #nosec G115 -- rem >= 0 verified above
				return nil, fmt.Errorf("proto: truncated bytes")
			}
			n := int(l) // #nosec G115 -- l <= uint64(len(b)-i) <= MaxInt
			f.Bytes = append([]byte{}, b[i:i+n]...)
			i += n
		case 1:
			if i+8 > len(b) {
				return nil, fmt.Errorf("proto: truncated 64-bit")
			}
			f.Bytes = append([]byte{}, b[i:i+8]...)
			i += 8
		case 5:
			if i+4 > len(b) {
				return nil, fmt.Errorf("proto: truncated 32-bit")
			}
			f.Bytes = append([]byte{}, b[i:i+4]...)
			i += 4
		default:
			return nil, fmt.Errorf("proto: unsupported wire type %d", wire)
		}
		fields[field] = append(fields[field], f)
	}
	return fields, nil
}

func strField(f map[int][]protoField, n int) string {
	for _, e := range f[n] {
		if e.Wire == 2 {
			return string(e.Bytes)
		}
	}
	return ""
}

func intField(f map[int][]protoField, n int) uint64 {
	for _, e := range f[n] {
		if e.Wire == 0 {
			return e.Varint
		}
	}
	return 0
}

// --- secp256k1 key/address derivation ---

// AddressFromPrivKeyHex derives the pokd bech32 address for a 32-byte hex
// private key (sha256 -> ripemd160 -> bech32, as in sdk/typescript/wallet.js).
func AddressFromPrivKeyHex(privHex string) (string, []byte, error) {
	priv, err := parsePrivKey(privHex)
	if err != nil {
		return "", nil, err
	}
	pubCompressed := priv.PubKey().SerializeCompressed()
	h := sha256.Sum256(pubCompressed)
	r := ripemd160.New() // #nosec G406 -- required for Cosmos SDK address hash RIPEMD160(SHA256(pub))
	_, _ = r.Write(h[:])
	addrBytes := r.Sum(nil)
	addr, err := bech32Encode("pokd", addrBytes)
	return addr, pubCompressed, err
}

func parsePrivKey(privHex string) (*secp256k1.PrivateKey, error) {
	privHex = strings.TrimPrefix(strings.TrimSpace(privHex), "0x")
	bz, err := hex.DecodeString(privHex)
	if err != nil {
		return nil, fmt.Errorf("anchor: bad private key hex: %w", err)
	}
	if len(bz) != 32 {
		return nil, fmt.Errorf("anchor: private key must be 32 bytes")
	}
	nonZero := false
	for _, b := range bz {
		if b != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		return nil, fmt.Errorf("anchor: private key must not be zero")
	}
	return secp256k1.PrivKeyFromBytes(bz), nil
}

// --- bech32 (BIP-173) encoding for address bytes ---

const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

func convertBits(data []byte, fromBits, toBits uint, pad bool) ([]byte, error) {
	var out []byte
	acc := uint32(0)
	bits := uint(0)
	maxv := uint32((1 << toBits) - 1)
	for _, b := range data {
		acc = (acc << fromBits) | uint32(b)
		bits += fromBits
		for bits >= toBits {
			bits -= toBits
			out = append(out, byte((acc>>bits)&maxv)) // #nosec G115 -- maxv is <= 31 (5-bit/8-bit mask)
		}
	}
	if pad {
		if bits > 0 {
			out = append(out, byte((acc<<(toBits-bits))&maxv)) // #nosec G115 -- maxv <= 31
		}
	} else if bits >= fromBits || (acc<<(toBits-bits))&maxv != 0 {
		return nil, fmt.Errorf("convertBits: invalid padding")
	}
	return out, nil
}

func bech32Polymod(values []byte) uint32 {
	chk := uint32(1)
	gen := []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	for _, v := range values {
		top := chk >> 25
		chk = (chk&0x1ffffff)<<5 ^ uint32(v)
		for i := 0; i < 5; i++ {
			if (top>>uint(i))&1 == 1 {
				chk ^= gen[i]
			}
		}
	}
	return chk
}

func hrpExpand(hrp string) []byte {
	out := make([]byte, 0, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]>>5)
	}
	out = append(out, 0)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]&31)
	}
	return out
}

func bech32Encode(hrp string, data []byte) (string, error) {
	converted, err := convertBits(data, 8, 5, true)
	if err != nil {
		return "", err
	}
	values := append(hrpExpand(hrp), converted...)
	values = append(values, 0, 0, 0, 0, 0, 0)
	mod := bech32Polymod(values) ^ 1
	var sb strings.Builder
	sb.WriteString(hrp)
	sb.WriteByte('1')
	for _, b := range converted {
		sb.WriteByte(bech32Charset[b])
	}
	for i := 0; i < 6; i++ {
		sb.WriteByte(bech32Charset[(mod>>uint(5*(5-i)))&31])
	}
	return sb.String(), nil
}
