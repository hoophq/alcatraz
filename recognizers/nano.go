package recognizers

import (
	"encoding/binary"
	"math/bits"
	"strings"
)

// nanoAlphabet is the base32 alphabet of Nano (XNO) account addresses: the
// digits and lowercase letters without 0, 2, l and v.
const nanoAlphabet = "13456789abcdefghijkmnopqrstuwxyz"

// cryptoValid is the Crypto recognizer's validator. Bitcoin and Ethereum
// matches pass through unchanged; a Nano address must carry a correct
// checksum.
func cryptoValid(s string) bool {
	if strings.HasPrefix(s, "nano_") || strings.HasPrefix(s, "xrb_") {
		return nanoValid(s)
	}
	return true
}

// nanoValid checks a Nano (XNO) account address: a nano_ or legacy xrb_
// prefix, then 60 base32 characters that hold 4 zero bits, the 32-byte
// public key and a 5-byte checksum. The checksum is the Blake2b digest of
// the key with a 5-byte output, in reverse byte order
// (https://docs.nano.org/integration-guides/the-basics/).
func nanoValid(s string) bool {
	_, body, ok := strings.Cut(s, "_")
	if !ok || len(body) != 60 {
		return false
	}
	var key [32]byte
	var sum [5]byte
	pos := 0 // bit position in the 300-bit value
	for i := 0; i < len(body); i++ {
		v := strings.IndexByte(nanoAlphabet, body[i])
		if v < 0 {
			return false
		}
		for b := 4; b >= 0; b-- {
			if v>>b&1 != 0 {
				switch {
				case pos < 4:
					return false // the padding bits must be zero
				case pos < 260:
					key[(pos-4)/8] |= 0x80 >> ((pos - 4) % 8)
				default:
					sum[(pos-260)/8] |= 0x80 >> ((pos - 260) % 8)
				}
			}
			pos++
		}
	}
	h := blake2bShort(key[:], 5)
	for i := range 5 {
		if h[i] != sum[4-i] {
			return false
		}
	}
	return true
}

var blake2bIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

var blake2bSigma = [10][16]byte{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
}

// blake2bShort is unkeyed Blake2b (RFC 7693) with an n-byte digest, for a
// message of at most one 128-byte block. It keeps the module free of
// dependencies; a short Blake2b digest is its own hash, not a prefix of
// the 64-byte one.
func blake2bShort(msg []byte, n int) []byte {
	var block [128]byte
	copy(block[:], msg)
	var m [16]uint64
	for i := range m {
		m[i] = binary.LittleEndian.Uint64(block[i*8:])
	}
	h := blake2bIV
	h[0] ^= 0x01010000 ^ uint64(n)
	var v [16]uint64
	copy(v[:8], h[:])
	copy(v[8:], blake2bIV[:])
	v[12] ^= uint64(len(msg))
	v[14] = ^v[14] // last block
	g := func(a, b, c, d int, x, y uint64) {
		v[a] += v[b] + x
		v[d] = bits.RotateLeft64(v[d]^v[a], -32)
		v[c] += v[d]
		v[b] = bits.RotateLeft64(v[b]^v[c], -24)
		v[a] += v[b] + y
		v[d] = bits.RotateLeft64(v[d]^v[a], -16)
		v[c] += v[d]
		v[b] = bits.RotateLeft64(v[b]^v[c], -63)
	}
	for r := range 12 {
		s := &blake2bSigma[r%10]
		g(0, 4, 8, 12, m[s[0]], m[s[1]])
		g(1, 5, 9, 13, m[s[2]], m[s[3]])
		g(2, 6, 10, 14, m[s[4]], m[s[5]])
		g(3, 7, 11, 15, m[s[6]], m[s[7]])
		g(0, 5, 10, 15, m[s[8]], m[s[9]])
		g(1, 6, 11, 12, m[s[10]], m[s[11]])
		g(2, 7, 8, 13, m[s[12]], m[s[13]])
		g(3, 4, 9, 14, m[s[14]], m[s[15]])
	}
	var out [64]byte
	for i := range 8 {
		binary.LittleEndian.PutUint64(out[i*8:], h[i]^v[i]^v[i+8])
	}
	return out[:n]
}
