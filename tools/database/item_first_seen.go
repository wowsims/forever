package database

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"log"
	"os"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
)

// One line of item_first_seen.json: an item by its id, or an enchant by its effect and spell. Enchants that differ only
// in their item share a line, so a build that moves an enchant to another item keeps its stamp.
type ItemFirstSeen struct {
	ID        int32 `json:"id,omitempty"`
	Effect    int32 `json:"effect,omitempty"`
	Spell     int32 `json:"spell,omitempty"`
	FirstSeen int64 `json:"firstSeen"` // Unix seconds of the gen_db run that first saw the item or enchant.
}

// What item_first_seen.json stamps: the items and enchants db.json ships.
type FirstSeenSubjects struct {
	Items    map[int32]*proto.UIItem
	Enchants map[EnchantDBKey]*proto.UIEnchant
}

func itemKey(id int32) ItemFirstSeen { return ItemFirstSeen{ID: id} }

func enchantKey(key EnchantDBKey) ItemFirstSeen {
	return ItemFirstSeen{Effect: key.EffectID, Spell: key.SpellID}
}

func (entry ItemFirstSeen) key() ItemFirstSeen {
	entry.FirstSeen = 0
	return entry
}

// The items first by id, then the enchants by effect and spell.
func compareItemFirstSeen(a, b ItemFirstSeen) int {
	return cmp.Or(cmp.Compare(a.Effect, b.Effect), cmp.Compare(a.Spell, b.Spell), cmp.Compare(a.ID, b.ID))
}

// Stamps the items and enchants the file does not hold yet with now and writes the file back.
func UpdateItemFirstSeen(path string, subjects FirstSeenSubjects, now int64) {
	writeItemFirstSeen(path, StampItemFirstSeen(readItemFirstSeen(path), subjects, now))
}

// The items and enchants whose stamp is later than the first import's, which every entry of that import shares, or
// that have no stamp yet. A game build or hotfix that adds an item or enchant stamps it, and so does a list or filter
// change that first lets an older one into db.json. With no file, the run that writes it is the first import, so none
// is added.
func AddedSinceFirstImport(path string, subjects FirstSeenSubjects) (items map[int32]bool, enchants map[EnchantDBKey]bool) {
	entries := readItemFirstSeen(path)
	if len(entries) == 0 {
		return nil, nil
	}
	stamps := make(map[ItemFirstSeen]int64, len(entries))
	firstImport := entries[0].FirstSeen
	for _, entry := range entries {
		stamps[entry.key()] = entry.FirstSeen
		firstImport = min(firstImport, entry.FirstSeen)
	}
	added := func(key ItemFirstSeen) bool {
		stamp, ok := stamps[key]
		return !ok || stamp > firstImport
	}
	items, enchants = map[int32]bool{}, map[EnchantDBKey]bool{}
	for id := range subjects.Items {
		if added(itemKey(id)) {
			items[id] = true
		}
	}
	for key := range subjects.Enchants {
		if added(enchantKey(key)) {
			enchants[key] = true
		}
	}
	return items, enchants
}

// A missing file reads as no entries.
func readItemFirstSeen(path string) []ItemFirstSeen {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		log.Fatalf("[ERROR] Failed to read %s: %s", path, err.Error())
	}
	var entries []ItemFirstSeen
	if err := json.Unmarshal(data, &entries); err != nil {
		log.Fatalf("[ERROR] Failed to parse %s: %s", path, err.Error())
	}
	return entries
}

// Every known entry stays, those of items and enchants no longer in the database too, so one that returns keeps its
// first sighting and the file only ever gains lines.
func StampItemFirstSeen(known []ItemFirstSeen, subjects FirstSeenSubjects, now int64) []ItemFirstSeen {
	entries := slices.Clone(known)
	seen := make(map[ItemFirstSeen]bool, len(known))
	for _, entry := range known {
		seen[entry.key()] = true
	}
	stamp := func(key ItemFirstSeen) {
		if !seen[key] {
			seen[key] = true
			key.FirstSeen = now
			entries = append(entries, key)
		}
	}
	for id := range subjects.Items {
		stamp(itemKey(id))
	}
	for key := range subjects.Enchants {
		stamp(enchantKey(key))
	}
	slices.SortFunc(entries, compareItemFirstSeen)
	return entries
}

// One entry per line, like db.json, so the file diffs by line.
func writeItemFirstSeen(path string, entries []ItemFirstSeen) {
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, entry := range entries {
		line, err := json.Marshal(entry)
		if err != nil {
			log.Fatalf("[ERROR] Failed to marshal %s: %s", path, err.Error())
		}
		buf.Write(line)
		if i < len(entries)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, buf.Bytes()) {
		log.Printf("No changes detected, skipping write of %s", path)
		return
	}
	if err := os.WriteFile(path, buf.Bytes(), 0666); err != nil {
		log.Fatalf("[ERROR] Failed to write %s: %s", path, err.Error())
	}
}
