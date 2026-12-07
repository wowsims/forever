package linkbases

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The settings of ui/sim/state/sim_links.test.ts, and the short link the site's library writes for them against base
// b4f7e0ca. That file holds the link this package writes, so each side reads the other's.
const (
	settingsHex = "78031a439a0306506c6179657208061a160a0608e06218ef130a0408a398010a0608975010b763ba021d33303330353231333030322d3135303533313035313032323130353031"
	siteHash    = "~ePm09-DKq2CWcp7FzBYATAWpRRxsUmLw9c3AdcczQKudpwcIbE_exSRrbGBsYGpkCFz4ZqRraGpgCsz9psAwNAJSBoYAdaEQjw"
)

func TestEveryBaseIsNamedByItsID(t *testing.T) {
	paths, err := filepath.Glob("*.bin")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no bases: %v", err)
	}
	for _, path := range paths {
		base, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if id := ID(base); id+".bin" != path {
			t.Errorf("%s holds the bytes of base %s; a base is never edited, since links name it by these bytes", path, id)
		}
		if len(base) > MaxBaseSize {
			t.Errorf("%s is %d bytes, over the %d a link can copy from", path, len(base), MaxBaseSize)
		}
	}
}

func TestTheIndexNamesHeldBases(t *testing.T) {
	data, err := os.ReadFile("index.json")
	if err != nil {
		t.Fatal(err)
	}
	var index map[string]string
	if err := json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}
	for page, id := range index {
		if _, err := Base(id); err != nil {
			t.Errorf("%s: index.json names base %s, which has no file", page, id)
		}
	}
}

func TestAShortLinkReadsBack(t *testing.T) {
	settings, _ := hex.DecodeString(settingsHex)
	base, err := Base("b4f7e0ca")
	if err != nil {
		t.Fatal(err)
	}
	hash, err := Encode(settings, base)
	if err != nil {
		t.Fatal(err)
	}
	for name, hash := range map[string]string{"this package's": hash, "the site's": siteHash} {
		got, err := Decode(hash)
		if err != nil {
			t.Fatalf("%s link: %v", name, err)
		}
		if !bytes.Equal(got, settings) {
			t.Errorf("%s link reads as %x, want %x", name, got, settings)
		}
	}
}

func TestADamagedShortLinkIsRefused(t *testing.T) {
	for name, hash := range map[string]string{
		"cut short":       siteHash[:len(siteHash)-8],
		"an unknown base": siteHash[:5] + "AAAA" + siteHash[9:],
		"no base":         ShortMarker + "eNoDAAAAAAE",
		"not base64url":   ShortMarker + "+++",
	} {
		if got, err := Decode(hash); err == nil {
			t.Errorf("%s: read as %x, want an error", name, got)
		} else if name == "an unknown base" && !strings.Contains(err.Error(), "does not hold") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
