package rules

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stellarValue is the part of a LedgerHeader that CAP-88 changed.
type stellarValue struct {
	ledgerVersion uint32
	closeTime     uint64
	valueType     uint32
	closeTimeMs   uint64 // only for STELLAR_VALUE_SIGNED_MS
}

// readStellarValue decodes the start of an XDR LedgerHeader by hand:
// ledgerVersion, previousLedgerHash, then StellarValue (txSetHash,
// closeTime, upgrades<6>, ext). It needs no Stellar SDK, so the test shows
// what real ledgers carry independently of the SDKs the rules judge.
func readStellarValue(b []byte) (stellarValue, error) {
	var v stellarValue
	off := 0
	u32 := func() (uint32, error) {
		if off+4 > len(b) {
			return 0, errors.New("short header")
		}
		x := binary.BigEndian.Uint32(b[off:])
		off += 4
		return x, nil
	}
	var err error
	if v.ledgerVersion, err = u32(); err != nil {
		return v, err
	}
	off += 32 + 32 // previousLedgerHash, txSetHash
	if off+8 > len(b) {
		return v, errors.New("short header")
	}
	v.closeTime = binary.BigEndian.Uint64(b[off:])
	off += 8
	n, err := u32()
	if err != nil || n > 6 {
		return v, errors.New("bad upgrades array")
	}
	for range n {
		l, err := u32()
		if err != nil || l > 128 {
			return v, errors.New("bad upgrade entry")
		}
		off += int(l) + int((4-l%4)%4)
	}
	if v.valueType, err = u32(); err != nil {
		return v, err
	}
	if v.valueType == 3 { // STELLAR_VALUE_SIGNED_MS: closeTimeMs first
		if off+8 > len(b) {
			return v, errors.New("short header")
		}
		v.closeTimeMs = binary.BigEndian.Uint64(b[off:])
	}
	return v, nil
}

// TestRealTestnetLedgersUseMsArms checks the facts P30-XDR-001 and
// P30-TS-001 rest on against real Testnet ledgers (issue #10): the upgrade
// ledger still uses the whole-second arm, every ledger after it uses
// STELLAR_VALUE_SIGNED_MS (3), and closeTime equals closeTimeMs / 1000
// (CAP-88, evidence E18 and E27).
func TestRealTestnetLedgersUseMsArms(t *testing.T) {
	want := map[string]struct {
		version, valueType uint32
	}{
		"5540312": {29, 1},
		"5540313": {30, 1},
		"5540314": {30, 3},
		"6401940": {30, 3},
	}
	dir := "../../testdata/ledgers/testnet"
	for seq, w := range want {
		raw, err := os.ReadFile(filepath.Join(dir, "ledger-"+seq+".header.xdr.b64"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
		if err != nil {
			t.Fatalf("ledger %s: %v", seq, err)
		}
		v, err := readStellarValue(b)
		if err != nil {
			t.Fatalf("ledger %s: %v", seq, err)
		}
		if v.ledgerVersion != w.version || v.valueType != w.valueType {
			t.Errorf("ledger %s: version %d, StellarValue type %d; want %d, %d", seq, v.ledgerVersion, v.valueType, w.version, w.valueType)
		}
		if v.valueType == 3 && v.closeTime != v.closeTimeMs/1000 {
			t.Errorf("ledger %s: closeTime %d is not closeTimeMs/1000 (%d)", seq, v.closeTime, v.closeTimeMs)
		}
	}
}
