package dbc

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// A_MOD_ARMOR_NO_MODS armor on misc 1 is ArmorNoMods, as an equip spell's aura stat and in a buff's
// parsed stats, and none of it is Armor. A mask naming any other school gives no stat.
func TestArmorNoModsAuraWritesArmorNoMods(t *testing.T) {
	if got := ConvertEffectAuraToStatIndex(dbcenums.A_MOD_ARMOR_NO_MODS, 1); got != proto.Stat_StatArmorNoMods {
		t.Errorf("misc 1 names %v, want StatArmorNoMods", got)
	}
	for _, misc := range []int{0, 2, 1 | 4, 126} {
		if got := ConvertEffectAuraToStatIndex(dbcenums.A_MOD_ARMOR_NO_MODS, misc); got != -1 {
			t.Errorf("misc %d names %v, want no stat", misc, got)
		}
	}

	effect := SpellEffect{EffectType: dbcenums.E_APPLY_AURA, EffectAura: dbcenums.A_MOD_ARMOR_NO_MODS,
		EffectMiscValues: []int{1, 0}, EffectBasePoints: 300}
	got, ok := effect.ParseStatEffect(false, 0)
	if !ok || got[proto.Stat_StatArmorNoMods] != 300 || got[proto.Stat_StatArmor] != 0 {
		t.Errorf("misc 1 parses to %v ArmorNoMods and %v Armor (resolved %v), want 300 and none",
			got[proto.Stat_StatArmorNoMods], got[proto.Stat_StatArmor], ok)
	}

	effect.EffectMiscValues = []int{1 | 4, 0}
	if got, ok := effect.ParseStatEffect(false, 0); ok {
		t.Errorf("misc %d parses to %v, want no stats", 1|4, got)
	}
}

// A_MOD_SKILL on the Defense skill line is defense rating, and the chain walk stops at it. Any other
// skill line, Feral Combat or a weapon skill, is no stat.
func TestDefenseSkillAuraWritesDefenseRating(t *testing.T) {
	effect := SpellEffect{EffectType: dbcenums.E_APPLY_AURA, EffectAura: dbcenums.A_MOD_SKILL,
		EffectMiscValues: []int{SkillLineDefense, 0}, EffectBasePoints: 13}
	var want stats.Stats
	want[proto.Stat_StatDefenseRating] = 13 * core.DefenseRatingPerDefenseLevel
	if got, ok := effect.ParseStatEffect(false, 0); !ok || got != want {
		t.Errorf("the Defense skill parses to %v (resolved %v), want %v", got, ok, want)
	}
	if !effect.GrantsStats() {
		t.Error("the Defense skill grants no stats, so the chain walk passes it")
	}

	for _, line := range []int{SkillLineFeralCombat, 43} { // 43: Swords
		effect.EffectMiscValues = []int{line, 0}
		if got, ok := effect.ParseStatEffect(false, 0); ok {
			t.Errorf("skill line %d parses to %v, want no stats", line, got)
		}
		if effect.GrantsStats() {
			t.Errorf("skill line %d grants stats, want none", line)
		}
	}
}
