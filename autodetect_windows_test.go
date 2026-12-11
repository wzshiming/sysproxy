package sysproxy

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestWithAutoDetect(t *testing.T) {
	// The settings of a connection with a proxy and a PAC URL, as reg
	// prints them: version 0x46, counter 5, flags direct|proxy|PAC.
	const blobHex = "46000000" + "05000000" + "07000000" +
		"0E000000" + "3132372E302E302E313A38303830" + // 127.0.0.1:8080
		"07000000" + "3C6C6F63616C3E" + // <local>
		"00000000" +
		"0000000000000000000000000000000000000000000000000000000000000000"
	blob, err := hex.DecodeString(blobHex)
	if err != nil {
		t.Fatal(err)
	}

	on := withAutoDetect(blob, true)
	if flags, ok := connectionFlags(on); !ok || flags != 0x0F {
		t.Fatalf("flags after on = %#x, %v", flags, ok)
	}
	if on[4] != 6 {
		t.Errorf("counter after on = %d, want 6", on[4])
	}
	// Only the counter and the flags change.
	if !bytes.Equal(on[:4], blob[:4]) || !bytes.Equal(on[12:], blob[12:]) {
		t.Errorf("withAutoDetect changed more than the flags:\n%x\n%x", blob, on)
	}
	// The blob given is left as it was.
	if hex.EncodeToString(blob) != hex.EncodeToString(mustDecode(t, blobHex)) {
		t.Errorf("withAutoDetect changed its argument")
	}

	off := withAutoDetect(on, false)
	if flags, _ := connectionFlags(off); flags != 0x07 {
		t.Fatalf("flags after off = %#x", flags)
	}
	if off[4] != 7 {
		t.Errorf("counter after off = %d, want 7", off[4])
	}
}

func TestWithAutoDetectNoBlob(t *testing.T) {
	for _, blob := range [][]byte{nil, {0x46, 0, 0}} {
		if _, ok := connectionFlags(blob); ok {
			t.Errorf("connectionFlags(%x) has flags", blob)
		}
		got := withAutoDetect(blob, true)
		flags, ok := connectionFlags(got)
		if !ok || flags != flagDirect|flagAutoDetect {
			t.Errorf("withAutoDetect(%x) has flags %#x, %v", blob, flags, ok)
		}
		if got[0] != 0x46 || len(got) != 56 {
			t.Errorf("withAutoDetect(%x) = %x", blob, got)
		}
	}
}

func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
