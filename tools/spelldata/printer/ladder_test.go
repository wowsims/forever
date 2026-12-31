package printer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRankedSpellIDs(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sim", "mage")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(fields string) {
		t.Helper()
		data := "package mage\nvar spells = T{" + fields + "}"
		if err := os.WriteFile(filepath.Join(dir, "spell_data_auto_gen.go"), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RankedSpellIDs(root); err == nil {
		t.Fatal("expected an error for a missing class file")
	}
	write(`AmplifyMagic: spelldata.Ranked(1008, 8455, 10169, 10170),
		Accelerant: spelldata.Talent(11069, 5),`)
	got, err := RankedSpellIDs(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []int32{1008, 8455, 10169, 10170}
	if len(got) != 1 || !slices.Equal(got["mage/AmplifyMagic"], want) {
		t.Fatalf("got %v, want only mage/AmplifyMagic with ranks %v", got, want)
	}
	for _, fields := range []string{
		"AmplifyMagic:",
		"AmplifyMagic: spelldata.Ranked(unknown)",
		"AmplifyMagic: spelldata.Ranked(1008), AmplifyMagic: spelldata.Ranked(8455)",
	} {
		write(fields)
		if _, err := RankedSpellIDs(root); err == nil {
			t.Errorf("accepted invalid fields %q", fields)
		}
	}
}
