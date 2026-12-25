package database

// Re-renders the buff files from the game files rows committed in
// assets/db_inputs/spell_store_inputs.json and asserts the committed ones agree, plus the resolver
// invariants the rendered code cannot show. No game files database: the buffs render from the same
// capture the store does, so this runs in CI.

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/tools/database/buffmanifest"
)

func resolveCommittedBuffs(t *testing.T) []ResolvedBuff {
	t.Helper()
	inRepositoryRoot(t)

	rows, err := resolveBuffManifest(committedInputs(t))
	if err != nil {
		t.Fatalf("resolving the manifest: %v", err)
	}
	return rows
}

func TestBuffFilesRegenerateFromTheCommittedInputs(t *testing.T) {
	inRepositoryRoot(t)

	files, err := renderBuffOutputs(committedInputs(t))
	if err != nil {
		t.Fatalf("rendering the buff files: %v", err)
	}
	for name, rendered := range files {
		assertRendersCommitted(t, name, rendered)
	}
}

func TestResolvedBuffInvariants(t *testing.T) {
	rows := resolveCommittedBuffs(t)
	if len(rows) != len(buffmanifest.All()) {
		t.Fatalf("resolved %d rows for a manifest of %d", len(rows), len(buffmanifest.All()))
	}

	for _, row := range rows {
		if row.Kind == buffmanifest.KindFlag {
			if row.SpellID != 0 {
				t.Errorf("%s: %s resolved to spell %d", row.Field, row.Kind, row.SpellID)
			}
			continue
		}
		if row.Proto == buffmanifest.ProtoTristate && row.TalentRanks == 0 && row.ImpAction == nil {
			t.Errorf("%s: declared ProtoTristate but neither a talent nor an ImpAction prices it", row.Field)
		}
		if slices.Contains(talentPricedRows, row.Field) {
			if want := talentNodeRanks(t, row.Talent); want == 0 || row.TalentRanks != want {
				t.Errorf("%s: the talent takes %d points, want its node's %d", row.Field, row.TalentRanks, want)
			}
		}
		if want, pinned := pinnedCategories[row.Field]; pinned && row.Category != want {
			t.Errorf("%s: the aura competes under %q, want %q", row.Field, row.Category, want)
		}
		if row.ElixirCategory != "" && row.ElixirCategory != core.ElixirStatCategory {
			t.Errorf("%s: overwrites %q, want the elixirs' stat category %q", row.Field, row.ElixirCategory, core.ElixirStatCategory)
		}
		if amounts, pinned := pinnedAmounts[row.Field]; pinned {
			want := amounts(row.Spell)
			got := map[string]float64{}
			for _, applied := range row.Applied {
				got[applied.Kind] = applied.Value
			}
			if !maps.Equal(got, want) {
				t.Errorf("%s: grants %v, want %v", row.Field, got, want)
			}
		}
	}
}

// A rank select's state stands in for the row, so the generator refuses a state that attaches other
// amounts: a stamina row under an attack power field here.
func TestRankStateMustAttachWhatTheRowAttaches(t *testing.T) {
	inRepositoryRoot(t)
	in := committedInputs(t)
	for _, row := range buffmanifest.All() {
		if row.Field != "greater_blessing_of_might" {
			continue
		}
		row.Ranks = []buffmanifest.BuffRank{{SpellID: 10938}, {SpellID: row.SpellID}}
		if _, err := resolveBuff(in.tables(), in.TraitNodes, row); err == nil {
			t.Error("the row resolved with a state that attaches another stat")
		}
		return
	}
	t.Fatal("no greater_blessing_of_might row")
}

// Every raid and individual row names the group it reaches, so each is checked two ways: that the
// game files agree with the scope, and that they state a group at all. A party or debuff row the
// game files state nothing for is exempt, because its scope is then the sim's grouping rather than
// a game fact: the buff Windfury's proc lands on its wielder. A raid input that reads the
// single-target spell is checked on its group spell.
func TestScopeMatchesTheGameFilesTargeting(t *testing.T) {
	for _, row := range resolveCommittedBuffs(t) {
		if row.SpellID == 0 {
			continue
		}
		complaint := scopeComplaint(row)
		if reason, exempt := scopeExemptions[row.Field]; exempt {
			if complaint == "" {
				t.Errorf("%s: spell %d now states %s, so the exemption %q is stale",
					row.Field, row.ScopeSpell.ID, row.Scope, reason)
			}
			continue
		}
		if complaint != "" {
			t.Errorf("%s: %s", row.Field, complaint)
		}
	}
}

// The rows whose spell the game files target somewhere else than the scope reaches,
// each with the reason the scope is still what the sim wants.
var scopeExemptions = map[string]string{
	"camp_lodestone":        campStructure,
	"camp_sharpening_wheel": campStructure,
	"camp_first_aid_kit":    campStructure,
	"camp_incense_candle":   campStructure,
	"camp_faction_banner":   campStructure,
	"camp_enchanted_lute":   campStructure,
	"camp_fish_bowl":        campStructure,
	"camp_mana_well":        campStructure,
	"camp_chair":            campStructure,
}

const campStructure = "the structure's cast lands the buff on every player around it, whatever group the buff's own effect names"

// What the game files say against the scope the manifest files the row under, and
// "" when the two agree or the row is one the game files may state nothing for.
func scopeComplaint(row ResolvedBuff) string {
	scope, stated := clientScope(row)
	switch {
	case stated && scope == row.Scope:
		return ""
	case stated:
		return fmt.Sprintf("the manifest says %s, spell %d states %s", row.Scope, row.ScopeSpell.ID, scope)
	case row.Scope == buffmanifest.ScopeRaid || row.Scope == buffmanifest.ScopeIndividual:
		return fmt.Sprintf("the manifest says %s, spell %d states no group it reaches", row.Scope, row.ScopeSpell.ID)
	}
	return ""
}

// A raid input that reads the single-target spell stands for the group spell, so both must attach the
// same amounts: a game files change to one side of a pair fails here.
func TestGroupInputsAttachWhatTheirGroupSpellAttaches(t *testing.T) {
	amounts := func(applied []spelldata.Applied) map[string]float64 {
		out := map[string]float64{}
		for _, a := range applied {
			out[a.Kind] = a.Value
		}
		return out
	}
	found := 0
	for _, row := range resolveCommittedBuffs(t) {
		if _, group := groupInputSpells[row.Field]; !group {
			continue
		}
		found++
		got := amounts(spelldata.DryRun(row.ScopeSpell, row.parseOptions()...).Applied)
		if want := amounts(row.Applied); len(want) == 0 || !maps.Equal(got, want) {
			t.Errorf("%s: spell %d attaches %v, the row's spell %d attaches %v", row.Field, row.ScopeSpell.ID, got, row.SpellID, want)
		}
	}
	if found != len(groupInputSpells) {
		t.Errorf("found %d of the %d group inputs among the manifest's rows", found, len(groupInputSpells))
	}
}

// The amount the settings dim a scroll or an elixir by is the one the sim's raid input applies, at the
// talent points 0 the apply block passes.
func TestOverwritingBuffAmountsAreWhatTheRaidInputApplies(t *testing.T) {
	wants := map[string]func(int32) float64{
		"arcane_intellect":     buffs.ArcaneIntellectValue,
		"prayer_of_spirit":     buffs.PrayerOfSpiritValue,
		"power_word_fortitude": buffs.PowerWordFortitudeValue,
	}
	found := 0
	for _, row := range resolveCommittedBuffs(t) {
		if !overwritesConsumables(row) {
			continue
		}
		value, listed := wants[row.Field]
		if !listed {
			t.Errorf("%s overwrites consumables, but the test lists no Value function for it", row.Field)
			continue
		}
		found++
		entry, err := overwritingBuffEntry(row, &tsBuffInput{Const: row.Go})
		if err != nil {
			t.Errorf("%s: %v", row.Field, err)
			continue
		}
		applied := strconv.FormatFloat(value(0), 'f', -1, 64)
		if len(entry.Stats) == 0 || slices.ContainsFunc(entry.Stats, func(a tsStatAmount) bool { return a.Amount != applied }) {
			t.Errorf("%s: the settings read %v, the raid input applies %s", row.Field, entry.Stats, applied)
		}
	}
	if found != len(wants) {
		t.Errorf("found %d of the %d listed rows that overwrite consumables", found, len(wants))
	}
}

// What the parse attaches for a row, by the kind it attaches as.
//
// Expose Armor states nothing on the effect itself: its armor is per combo
// point, and the raid config's debuff is the five-point finisher.
//
// The paladin auras state a healing-taken row of 0 beside the aura, which the
// parse leaves out.
var pinnedAmounts = map[string]func(spell *spelldata.Spell) map[string]float64{
	"leader_of_the_pack": allCrit,
	"moonkin_aura":       allCrit,
	"expose_armor":       fiveComboPointArmor,
	"devotion_aura":      flatArmor,
	"concentration_aura": lessPushback,
	"retribution_aura":   attachesNothing,
}

// The first effect applying one of the auras, on the caster or as a party or raid area aura.
func auraEffect(spell *spelldata.Spell, auras ...dbcenums.EffectAuraType) *spelldata.Effect {
	for i := range spell.Effects {
		if e := &spell.Effects[i]; slices.Contains(auras, e.Aura) && spelldata.AppliesAura(e.Type) {
			return e
		}
	}
	return spelldata.NilEffect
}

func allCrit(spell *spelldata.Spell) map[string]float64 {
	crit := auraEffect(spell, dbcenums.A_MOD_CRIT_PCT).Mean()
	return map[string]float64{"stat PhysicalCritPercent": crit, "stat SpellCritPercent": crit}
}

func fiveComboPointArmor(spell *spelldata.Spell) map[string]float64 {
	return map[string]float64{"stat ArmorNoMods": float64(auraEffect(spell, dbcenums.A_MOD_ARMOR_NO_MODS).PointsPerResource) * 5}
}

func flatArmor(spell *spelldata.Spell) map[string]float64 {
	effect := auraEffect(spell, dbcenums.A_MOD_RESISTANCE, dbcenums.A_MOD_ARMOR_NO_MODS)
	if effect.ArmorNoMods() {
		return map[string]float64{"stat ArmorNoMods": effect.Mean()}
	}
	return map[string]float64{"stat Armor": effect.Mean()}
}

func lessPushback(spell *spelldata.Spell) map[string]float64 {
	return map[string]float64{"pushback": -auraEffect(spell, dbcenums.A_REDUCE_PUSHBACK).Percent()}
}

func attachesNothing(*spelldata.Spell) map[string]float64 {
	return map[string]float64{}
}

// The rows a talent prices the improved state of: Restorative Totems on Mana Spring, Guardian
// Totems on Stoneskin Totem, Vindication's talent on its debuff, and Dark Inspiration's talent on
// its buff.
var talentPricedRows = []string{"mana_spring_totem", "stoneskin_totem", "vindication", "dark_inspiration"}

// The ranks of the class tree node the talent spell sits on, 0 when it sits on none.
func talentNodeRanks(t *testing.T, talent int32) int32 {
	t.Helper()
	for _, node := range committedInputs(t).TraitNodes {
		if node.SpellID == talent {
			return node.MaxRanks
		}
	}
	return 0
}

// What a pinned row competes under, as (stats, own aura). A resistance source
// that has no exclusivity beyond the school itself keeps no category of its own;
// a paladin aura also holds its own slot. Armor is not a school, so Devotion Aura
// has only the slot.
var pinnedCategories = map[string]string{
	"frost_resistance_totem": "",
	"aspect_of_the_wild":     "",
	"shadow_protection":      "",
	"frost_resistance_aura":  "FrostResistanceAura",
	"shadow_resistance_aura": "ShadowResistanceAura",
	"devotion_aura":          "DevotionAura",
	"furious_howl":           "BattleShout",
	"hex_of_weakness":        "Demoralizing",
	"demoralizing_screech":   "Demoralizing",
	"vindication":            "Demoralizing",
}
