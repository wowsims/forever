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

// One line of item_first_seen.json: an item by its id, or an enchant by its effect id, which the enchants sharing an
// effect share.
type ItemFirstSeen struct {
	ID        int32 `json:"id,omitempty"`
	Effect    int32 `json:"effect,omitempty"`
	FirstSeen int64 `json:"firstSeen"` // Unix seconds of the gen_db run that first saw the item or enchant.
}

// What item_first_seen.json stamps: the items and enchants db.json ships.
type FirstSeenSubjects struct {
	Items    map[int32]*proto.UIItem
	Enchants map[EnchantDBKey]*proto.UIEnchant
}

func (s FirstSeenSubjects) entries() []ItemFirstSeen {
	var entries []ItemFirstSeen
	for id := range s.Items {
		entries = append(entries, ItemFirstSeen{ID: id})
	}
	for key := range s.Enchants {
		entries = append(entries, ItemFirstSeen{Effect: key.EffectID})
	}
	return entries
}

func (entry ItemFirstSeen) subject() ItemFirstSeen {
	return ItemFirstSeen{ID: entry.ID, Effect: entry.Effect}
}

// Stamps the items and enchants the file does not hold yet with now and writes the file back.
func UpdateItemFirstSeen(path string, subjects FirstSeenSubjects, now int64) {
	writeItemFirstSeen(path, StampItemFirstSeen(readItemFirstSeen(path), subjects, now))
}

// The items, and the enchant effects, whose stamp is later than the first import's, which every entry of that import
// shares, or that have no stamp yet. A game build or hotfix that adds an item or enchant stamps it, and so does a list
// or filter change that first lets an older one into db.json. With no file, the run that writes it is the first import,
// so none is added.
func AddedSinceFirstImport(path string, subjects FirstSeenSubjects) (items, effects map[int32]bool) {
	entries := readItemFirstSeen(path)
	if len(entries) == 0 {
		return nil, nil
	}
	stamps := make(map[ItemFirstSeen]int64, len(entries))
	firstImport := entries[0].FirstSeen
	for _, entry := range entries {
		stamps[entry.subject()] = entry.FirstSeen
		firstImport = min(firstImport, entry.FirstSeen)
	}
	items, effects = map[int32]bool{}, map[int32]bool{}
	for _, subject := range subjects.entries() {
		if stamp, ok := stamps[subject]; !ok || stamp > firstImport {
			if subject.ID != 0 {
				items[subject.ID] = true
			} else {
				effects[subject.Effect] = true
			}
		}
	}
	return items, effects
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
// first sighting and the file only ever gains lines. The items come first by id, then the enchants by effect id.
func StampItemFirstSeen(known []ItemFirstSeen, subjects FirstSeenSubjects, now int64) []ItemFirstSeen {
	entries := slices.Clone(known)
	seen := make(map[ItemFirstSeen]bool, len(known))
	for _, entry := range known {
		seen[entry.subject()] = true
	}
	for _, subject := range subjects.entries() {
		if !seen[subject] {
			seen[subject] = true
			subject.FirstSeen = now
			entries = append(entries, subject)
		}
	}
	slices.SortFunc(entries, func(a, b ItemFirstSeen) int {
		return cmp.Or(cmp.Compare(a.Effect, b.Effect), cmp.Compare(a.ID, b.ID))
	})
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
