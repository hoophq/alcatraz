package recognizers

import (
	"encoding/hex"
	"testing"

	"github.com/hoophq/alcatraz/entities"
)

// Published Nano (XNO) accounts: the genesis account and the burn address.
const (
	nanoGenesis = "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"
	nanoBurn    = "nano_1111111111111111111111111111111111111111111111111111hifc8npp"
)

func TestBlake2bShortRFC7693(t *testing.T) {
	// RFC 7693, Appendix A: BLAKE2b-512("abc").
	const want = "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d1" +
		"7d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923"
	if got := hex.EncodeToString(blake2bShort([]byte("abc"), 64)); got != want {
		t.Fatalf("BLAKE2b-512(abc) = %s", got)
	}
}

func TestNanoValid(t *testing.T) {
	checkValidator(t, "nano", nanoValid,
		[]string{nanoGenesis, nanoBurn, "xrb_" + nanoGenesis[5:]},
		[]string{
			nanoGenesis[:len(nanoGenesis)-1] + "4",                              // checksum changed
			"nano_4" + nanoGenesis[6:],                                          // padding bits set
			"nano_" + nanoGenesis[6:],                                           // one character short
			"nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr0", // 0 is not in the alphabet
		})
	// Every single-character change inside the key or checksum is caught.
	for i := 6; i < len(nanoGenesis); i++ {
		bad := []byte(nanoGenesis)
		if bad[i] == '1' {
			bad[i] = '3'
		} else {
			bad[i] = '1'
		}
		if nanoValid(string(bad)) {
			t.Fatalf("single-character change at position %d survived", i)
		}
	}
}

func TestCryptoNano(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"genesis", "send XNO to " + nanoGenesis + " today", nanoGenesis},
		{"burn", nanoBurn, nanoBurn},
		{"legacy prefix", "xrb_" + nanoGenesis[5:], "xrb_" + nanoGenesis[5:]},
		{"JSON", `{"account":"` + nanoGenesis + `"}`, nanoGenesis},
		{"bad checksum", nanoGenesis[:len(nanoGenesis)-1] + "4", ""},
		{"inside a token", "x" + nanoGenesis, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Crypto().Analyze(tc.text, nil)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected finding %q", tc.text[got[0].Start:got[0].End])
				}
				return
			}
			if len(got) != 1 || got[0].EntityType != entities.Crypto || tc.text[got[0].Start:got[0].End] != tc.want {
				t.Fatalf("got %+v", got)
			}
		})
	}
	// The checksum filter leaves the existing Bitcoin and Ethereum patterns
	// alone, scores included: without a context word they stay at 0.5.
	for _, addr := range []string{"1BoatSLRHtKNngkdXEeobR76b53LETtpyT", "0x52908400098527886E0F7030069857D2E4169EE7"} {
		got := Crypto().Analyze("paid to "+addr, nil)
		if len(got) != 1 {
			t.Fatalf("%s: got %d findings", addr, len(got))
		}
		if got[0].Score != 0.5 {
			t.Fatalf("%s: score %v, want the pattern's 0.5", addr, got[0].Score)
		}
	}
	// A valid Nano address is not promoted either: same 0.5 as the others.
	if got := Crypto().Analyze("paid to "+nanoGenesis, nil); len(got) != 1 || got[0].Score != 0.5 {
		t.Fatalf("nano: got %+v", got)
	}
}
