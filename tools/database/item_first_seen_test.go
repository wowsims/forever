package database

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func enchantsWithEffects(effects ...int32) map[EnchantDBKey]*proto.UIEnchant {
	enchants := make(map[EnchantDBKey]*proto.UIEnchant, len(effects))
	for _, effect := range effects {
		enchant := &proto.UIEnchant{EffectId: effect}
		enchants[EnchantToDBKey(enchant)] = enchant
	}
	return enchants
}

func itemsWithIds(ids ...int32) map[int32]*proto.UIItem {
	items := make(map[int32]*proto.UIItem, len(ids))
	for _, id := range ids {
		items[id] = &proto.UIItem{Id: id}
	}
	return items
}

func TestStampItemFirstSeenKeepsKnownStampsAndStampsNewItems(t *testing.T) {
	const earlier, now = int64(100), int64(200)
	known := []ItemFirstSeen{{ID: 3, FirstSeen: earlier}, {ID: 1, FirstSeen: earlier}}
	got := StampItemFirstSeen(known, FirstSeenSubjects{Items: itemsWithIds(1, 2, 3)}, now)
	want := []ItemFirstSeen{{ID: 1, FirstSeen: earlier}, {ID: 2, FirstSeen: now}, {ID: 3, FirstSeen: earlier}}
	if !slices.Equal(got, want) {
		t.Errorf("stamped entries = %v, want the known stamps kept, the new item stamped now, sorted by id: %v", got, want)
	}
}

func TestStampItemFirstSeenKeepsTheLineOfAnItemThatLeftTheDatabase(t *testing.T) {
	const earlier, now = int64(100), int64(200)
	known := []ItemFirstSeen{{ID: 1, FirstSeen: earlier}, {ID: 2, FirstSeen: earlier}}
	got := StampItemFirstSeen(known, FirstSeenSubjects{Items: itemsWithIds(1)}, now)
	if !slices.Equal(got, known) {
		t.Errorf("stamped entries = %v, want every known entry kept: %v", got, known)
	}
}

func TestStampItemFirstSeenListsTheEnchantsAfterTheItems(t *testing.T) {
	const earlier, now = int64(100), int64(200)
	known := []ItemFirstSeen{{ID: 5, FirstSeen: earlier}, {Effect: 9, FirstSeen: earlier}}
	got := StampItemFirstSeen(known, FirstSeenSubjects{Items: itemsWithIds(5, 2), Enchants: enchantsWithEffects(9, 3)}, now)
	want := []ItemFirstSeen{{ID: 2, FirstSeen: now}, {ID: 5, FirstSeen: earlier}, {Effect: 3, FirstSeen: now}, {Effect: 9, FirstSeen: earlier}}
	if !slices.Equal(got, want) {
		t.Errorf("stamped entries = %v, want the items by id, then the enchants by effect id: %v", got, want)
	}
}

func TestAddedSinceFirstImportAreTheLaterStampsAndTheUnstamped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "item_first_seen.json")
	writeItemFirstSeen(path, []ItemFirstSeen{{ID: 1, FirstSeen: 100}, {ID: 2, FirstSeen: 200}, {Effect: 1, FirstSeen: 100}, {Effect: 2, FirstSeen: 200}})
	items, effects := AddedSinceFirstImport(path, FirstSeenSubjects{Items: itemsWithIds(1, 2, 4), Enchants: enchantsWithEffects(1, 2, 4)})
	if want := map[int32]bool{2: true, 4: true}; !maps.Equal(items, want) || !maps.Equal(effects, want) {
		t.Errorf("added items = %v and enchant effects = %v, want %v for both: 2 has a later stamp and 4 none yet", items, effects, want)
	}
	items, effects = AddedSinceFirstImport(filepath.Join(t.TempDir(), "missing.json"), FirstSeenSubjects{Items: itemsWithIds(1), Enchants: enchantsWithEffects(1)})
	if len(items) != 0 || len(effects) != 0 {
		t.Errorf("added with no file = %v and %v, want none: the run that writes the file is the first import", items, effects)
	}
}

func TestItemFirstSeenRoundTripsByteIdentical(t *testing.T) {
	path := filepath.Join(t.TempDir(), "item_first_seen.json")
	entries := []ItemFirstSeen{{ID: 1, FirstSeen: 100}, {ID: 2, FirstSeen: 200}}
	writeItemFirstSeen(path, entries)
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "[\n{\"id\":1,\"firstSeen\":100},\n{\"id\":2,\"firstSeen\":200}\n]\n"
	if string(written) != want {
		t.Errorf("written file = %q, want one entry per line: %q", written, want)
	}
	if got := readItemFirstSeen(path); !slices.Equal(got, entries) {
		t.Errorf("read back %v, want %v", got, entries)
	}
}

func TestItemFirstSeenReadsAMissingFileAsEmpty(t *testing.T) {
	if got := readItemFirstSeen(filepath.Join(t.TempDir(), "missing.json")); len(got) != 0 {
		t.Errorf("a missing file read as %v, want no entries", got)
	}
}

func TestCommittedItemFirstSeenCoversEveryItemInCanonicalForm(t *testing.T) {
	const path = "../../assets/database/item_first_seen.json"
	dbJson, err := os.ReadFile("../../assets/database/db.json")
	if err != nil {
		t.Fatal(err)
	}
	committed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	entries := readItemFirstSeen(path)
	db := ReadDatabaseFromJson(string(dbJson))
	if !slices.Equal(StampItemFirstSeen(entries, FirstSeenSubjects{}, 0), entries) {
		t.Errorf("item_first_seen.json is not sorted, the items by id and then the enchants by effect id")
	}
	if stamped := StampItemFirstSeen(entries, FirstSeenSubjects{Items: db.Items, Enchants: db.Enchants}, 0); len(stamped) != len(entries) {
		t.Errorf("%d items or enchants in db.json have no entry in item_first_seen.json; run gen_db -gen=db", len(stamped)-len(entries))
	}

	rewritten := filepath.Join(t.TempDir(), "item_first_seen.json")
	writeItemFirstSeen(rewritten, entries)
	if got, _ := os.ReadFile(rewritten); !bytes.Equal(got, committed) {
		t.Errorf("item_first_seen.json is not in the form gen_db writes, one entry per line")
	}
}
