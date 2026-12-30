package core_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/assets/database"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/priest"
	"google.golang.org/protobuf/encoding/protojson"
)

// Each rank of the raid's shout is worth what its own spell states, and three pieces of Battlegear of Wrath
// add the set's bonus to what the copy applies and bids.
func TestRaidBattleShoutAppliesItsState(t *testing.T) {
	off := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(off, &proto.RaidBuffs{BattleShout: 0}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	if tagged := off.GetAurasWithTag(buffs.BattleShoutCategory); len(tagged) != 0 {
		t.Errorf("the off state registered %d Battle Shout auras, want none", len(tagged))
	}

	for _, row := range []struct {
		name    string
		state   int32
		spellID int32
		label   string
		withSet bool
	}{
		{"the trainer's rank", 1, battleShoutTrainerRank, "Battle Shout Rank 6 (External)", false},
		{"the book's rank", 2, battleShoutBookRank, "Battle Shout Rank 7 (External)", false},
		{"the book's rank with the set", 3, battleShoutBookRank, "Battle Shout Rank 7 (External)", true},
	} {
		t.Run(row.name, func(t *testing.T) {
			char := core.NewGeneratedBuffTestCharacter()

			core.ApplyBuffEffects(char, &proto.RaidBuffs{BattleShout: row.state}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
			char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

			shout := rowAmount(t, row.spellID, dbcenums.A_MOD_ATTACK_POWER)
			if row.withSet {
				shout += battleShoutSetBonus(t)
			}
			if got := char.GetStats()[stats.AttackPower]; got != shout {
				t.Errorf("the raid's Battle Shout applied %v attack power, want %v", got, shout)
			}

			aura := char.GetAura(row.label)
			if aura == nil {
				t.Fatalf("no aura is labelled %q; the unit has %v", row.label, auraLabels(char))
			}
			if want := (core.ActionID{SpellID: row.spellID, Tag: -1}); aura.ActionID != want {
				t.Errorf("the external copy is %v, want %v", aura.ActionID, want)
			}
			if want := rowDuration(t, row.spellID); aura.Duration != want {
				t.Errorf("the external copy lasts %v, want %v", aura.Duration, want)
			}

			category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.BattleShoutCategory)
			if !category.SingleAura {
				t.Error("the Battle Shout category is not single-aura, so a second copy could sit next to it")
			}
			if len(category.Effects()) != 1 {
				t.Errorf("the category holds %d effects, want one", len(category.Effects()))
			} else if category.Effects()[0].Priority != shout {
				t.Errorf("the only effect in the category bids %v, want %v", category.Effects()[0].Priority, shout)
			}

			// The chain the driver installs finds the player's own shout by this tag.
			if tagged := char.GetAurasWithTag(buffs.BattleShoutCategory); len(tagged) != 1 || tagged[0] != aura {
				t.Errorf("%d auras carry the Battle Shout tag, want only the external copy", len(tagged))
			}
		})
	}
}

const (
	battleShoutTrainerRank = 11551
	battleShoutBookRank    = 25289
)

func battleShout(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, battleShoutTrainerRank, dbcenums.A_MOD_ATTACK_POWER)
}

// The trainer rank's copy of the player's own shout, which a warrior that shouts registers.
func playerBattleShout(char *core.Character) *core.Aura {
	return buffs.NewSpellDataBattleShoutRankAura(&char.Unit, true, spelldata.MustFind(battleShoutTrainerRank))
}

// The attack power three pieces of Battlegear of Wrath add to the shout.
func battleShoutSetBonus(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, 23563, dbcenums.A_ADD_FLAT_MODIFIER)
}

// A warrior's own Battle Shout and the external one are worth the same attack power and are equally
// long, so the tie goes to whichever the build phase activates last. ExclusiveEffect.Activate only
// turns a newcomer away when the incumbent's remaining duration is longer than the newcomer's, so the
// player's copy takes the category and the external one is deactivated.
func TestPlayerBattleShoutTakesTheCategoryOnATie(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{BattleShout: 1}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})

	player := playerBattleShout(char)
	if want := (core.ActionID{SpellID: battleShoutTrainerRank, Tag: 0}); player.ActionID != want {
		t.Errorf("the player's copy is %v, want %v", player.ActionID, want)
	}
	if player.Label != "Battle Shout Rank 6 (Player)" {
		t.Errorf("the player's copy is labelled %q, want %q", player.Label, "Battle Shout Rank 6 (Player)")
	}
	// What a warrior whose UseBattleShout is set does with its own aura.
	player.BuildPhase = core.CharacterBuildPhaseBuffs

	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	external := char.GetAura("Battle Shout Rank 6 (External)")
	if !player.IsActive() {
		t.Error("the player's own shout did not activate next to the external one")
	}
	if external.IsActive() {
		t.Error("the external copy stayed active, so both copies of the shout are on the character")
	}
	if got, want := char.GetStats()[stats.AttackPower], battleShout(t); got != want {
		t.Errorf("both copies together applied %v attack power, want %v", got, want)
	}
	if tagged := char.GetAurasWithTag(buffs.BattleShoutCategory); len(tagged) != 2 {
		t.Errorf("%d auras carry the Battle Shout tag, want both copies", len(tagged))
	}
}

// Two copies of the shout that are not worth the same: the stronger one takes the category whichever
// side it is on, and the character sheet reads it once.
func TestTheStrongerBattleShoutTakesTheCategory(t *testing.T) {
	for _, row := range []struct {
		name          string
		raid          *proto.RaidBuffs
		externalLabel string
		playerBonus   float64
		wantPlayerUp  bool
		wantShout     int32
	}{
		{"the player wears the set", &proto.RaidBuffs{BattleShout: 1}, "Battle Shout Rank 6 (External)", buffs.BattleShoutT2Bonus, true, battleShoutTrainerRank},
		{"the external warrior does", &proto.RaidBuffs{BattleShout: 3}, "Battle Shout Rank 7 (External)", 0, false, battleShoutBookRank},
	} {
		t.Run(row.name, func(t *testing.T) {
			char := core.NewGeneratedBuffTestCharacter()

			core.ApplyBuffEffects(char, row.raid, &proto.PartyBuffs{}, &proto.IndividualBuffs{})

			player := playerBattleShout(char)
			if row.playerBonus != 0 {
				buffs.AddGeneratedFlatBonus(player, stats.AttackPower, buffs.BattleShoutValue(0), row.playerBonus)
			}
			player.BuildPhase = core.CharacterBuildPhaseBuffs

			char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

			external := char.GetAura(row.externalLabel)
			if player.IsActive() != row.wantPlayerUp {
				t.Errorf("the player's copy is active: %v, want %v", player.IsActive(), row.wantPlayerUp)
			}
			if external.IsActive() == row.wantPlayerUp {
				t.Errorf("the external copy is active: %v, want %v", external.IsActive(), !row.wantPlayerUp)
			}
			stronger := rowAmount(t, row.wantShout, dbcenums.A_MOD_ATTACK_POWER) + battleShoutSetBonus(t)
			if got, want := char.GetStats()[stats.AttackPower], stronger; got != want {
				t.Errorf("both copies together applied %v attack power, want the stronger one's %v", got, want)
			}
		})
	}
}

// Two flat stat rows: Power Word: Fortitude's stamina bids in StatBuff's stamina category and Blood Pact
// in BloodPact, so the two sources of stamina add up.
func TestGeneratedFlatStatBuffsAddUp(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{PowerWordFortitude: true}, &proto.PartyBuffs{BloodPact: true}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	fortitudeStamina, pactStamina := rowAmount(t, 10938, dbcenums.A_MOD_STAT), rowAmount(t, 11767, dbcenums.A_MOD_STAT)
	if got := char.GetStats()[stats.Stamina]; got != fortitudeStamina+pactStamina {
		t.Errorf("Power Word: Fortitude and Blood Pact applied %v stamina, want the game files' %v + %v", got, fortitudeStamina, pactStamina)
	}

	fortitude := char.GetAura("Power Word: Fortitude (External)")
	if fortitude == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Power Word: Fortitude (External)", auraLabels(char))
	}
	if want := (core.ActionID{SpellID: 10938, Tag: -1}); fortitude.ActionID != want {
		t.Errorf("the external copy is %v, want %v", fortitude.ActionID, want)
	}
}

// A percentage row: every stat the game files' A_MOD_TOTAL_STAT_PERCENTAGE names
// goes through a multiplying dependency rather than a flat amount, floored to a whole number.
func TestGeneratedGreaterBlessingOfKingsMultipliesEveryStat(t *testing.T) {
	multiplier := core.MultiplierFromPercent(rowAmount(t, 25898, dbcenums.A_MOD_TOTAL_STAT_PERCENTAGE))
	if multiplier <= 1 {
		t.Fatalf("the blessing is worth %v, want a multiplier above 1", multiplier)
	}
	char := core.NewGeneratedBuffTestCharacter()
	char.SetStats(stats.Stats{
		stats.Strength: 100, stats.Agility: 100, stats.Stamina: 100,
		stats.Intellect: 100, stats.Spirit: 100, stats.Armor: 100,
	})

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.IndividualBuffs{GreaterBlessingOfKings: true})
	measureGeneratedBuffStats(char)

	want := math.Floor(100 * multiplier)
	for _, stat := range []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit} {
		if got := char.GetStats()[stat]; got != want {
			t.Errorf("%s is %v, want 100 multiplied by the game files' %v, %v", stat.StatName(), got, multiplier, want)
		}
	}
	if got := char.GetStats()[stats.Armor]; got != 100 {
		t.Errorf("armor is %v, want the blessing to have left it alone", got)
	}
}

// A character with only these raid buffs, and its stats with them up.
func measureRaidBuffs(raid *proto.RaidBuffs) (*core.Character, stats.Stats) {
	char := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(char, raid, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)
	return char, char.GetStats()
}

// Mark of the Wild and Shadow Protection compete for shadow resistance, so the stronger one
// holds it alone, while Mark of the Wild keeps everything else it grants.
func TestGeneratedResistancesCompeteAcrossBuffs(t *testing.T) {
	_, markOnly := measureRaidBuffs(&proto.RaidBuffs{MarkOfTheWild: true})
	_, protectionOnly := measureRaidBuffs(&proto.RaidBuffs{ShadowProtection: true})
	char, both := measureRaidBuffs(&proto.RaidBuffs{MarkOfTheWild: true, ShadowProtection: true})

	for _, stat := range []stats.Stat{stats.ShadowResistance, stats.FrostResistance, stats.ArmorNoMods, stats.Stamina} {
		if markOnly[stat] <= 0 {
			t.Fatalf("Mark of the Wild alone applied %v %s, want some", markOnly[stat], stat.StatName())
		}
	}
	if protectionOnly[stats.ShadowResistance] <= 0 {
		t.Fatalf("Shadow Protection alone applied %v shadow resistance, want some", protectionOnly[stats.ShadowResistance])
	}
	if got, sum := both[stats.ShadowResistance], markOnly[stats.ShadowResistance]+protectionOnly[stats.ShadowResistance]; got >= sum {
		t.Errorf("shadow resistance is %v, want less than both added up, %v", got, sum)
	}
	if got, want := both[stats.ShadowResistance], max(markOnly[stats.ShadowResistance], protectionOnly[stats.ShadowResistance]); got != want {
		t.Errorf("shadow resistance is %v, want only the stronger of the two, %v", got, want)
	}
	for _, stat := range []stats.Stat{stats.FrostResistance, stats.ArmorNoMods, stats.Stamina} {
		if got, want := both[stat], markOnly[stat]; got != want {
			t.Errorf("%s is %v, want Mark of the Wild's %v", stat.StatName(), got, want)
		}
	}
	for _, label := range []string{"Mark of the Wild (External)", "Shadow Protection (External)"} {
		if aura := char.GetAura(label); aura == nil || !aura.IsActive() {
			t.Errorf("%s is not active, want both buffs up with only the shadow resistance held", label)
		}
	}

	school := char.ExclusiveEffectManager.GetExclusiveEffectCategory(
		core.ResistanceCategoryShadow + stats.ShadowResistance.StatName() + "Add")
	if len(school.Effects()) != 2 {
		t.Errorf("the shadow school holds %d effects, want both buffs", len(school.Effects()))
	}
}

// Shadow Resistance Aura adds to the stronger of Shadow Protection and Mark of the Wild (EV-0350).
func TestGeneratedShadowResistanceAuraAddsToTheOtherBuffs(t *testing.T) {
	shadowResistance := func(raid *proto.RaidBuffs) float64 {
		_, measured := measureRaidBuffs(raid)
		return measured[stats.ShadowResistance]
	}
	aura := shadowResistance(&proto.RaidBuffs{ShadowResistanceAura: true})
	protection := shadowResistance(&proto.RaidBuffs{ShadowProtection: true})
	mark := shadowResistance(&proto.RaidBuffs{MarkOfTheWild: true})
	if aura <= 0 || protection <= 0 || mark <= 0 {
		t.Fatalf("alone the aura gives %v, Shadow Protection %v and Mark of the Wild %v, want some from each", aura, protection, mark)
	}

	for _, tc := range []struct {
		name string
		raid *proto.RaidBuffs
		want float64
	}{
		{"Shadow Protection", &proto.RaidBuffs{ShadowResistanceAura: true, ShadowProtection: true}, aura + protection},
		{"Mark of the Wild", &proto.RaidBuffs{ShadowResistanceAura: true, MarkOfTheWild: true}, aura + mark},
		{"both", &proto.RaidBuffs{ShadowResistanceAura: true, ShadowProtection: true, MarkOfTheWild: true}, aura + max(protection, mark)},
	} {
		if got := shadowResistance(tc.raid); got != tc.want {
			t.Errorf("the aura beside %s gives %v shadow resistance, want %v", tc.name, got, tc.want)
		}
	}
}

// The raid's Shadow Resistance Aura and the paladin's own, at the top rank and a lower one, count once.
func TestGeneratedShadowResistanceAuraCopiesCountOnce(t *testing.T) {
	for _, rank := range []buffs.PaladinAuraRank{{SpellID: 19876, Rank: 1}, {SpellID: 19896, Rank: 3}} {
		char := core.NewGeneratedBuffTestCharacter()
		core.ApplyBuffEffects(char, &proto.RaidBuffs{ShadowResistanceAura: true}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
		own := buffs.NewSpellDataShadowResistanceAuraRank(char, rank)
		own.BuildPhase = core.CharacterBuildPhaseBuffs
		char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)
		if got, want := char.GetStats()[stats.ShadowResistance], buffs.ShadowResistanceAuraValue(0); got != want {
			t.Errorf("the raid's aura beside the paladin's rank %d gives %v shadow resistance, want the stronger one's %v", rank.Rank, got, want)
		}
	}
}

// A paladin aura holds its own slot and joins the shared one that stops a paladin from having two of
// them up. Only the player's own copy joins it.
func TestGeneratedPaladinAuraJoinsTheSharedCategoryOnThePlayerCopyOnly(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{}, &proto.PartyBuffs{DevotionAura: true}, &proto.IndividualBuffs{})

	shared := char.ExclusiveEffectManager.GetExclusiveEffectCategory("PaladinAura")
	if len(shared.Effects()) != 0 {
		t.Errorf("the external copy joined the shared category with %d effects, want none", len(shared.Effects()))
	}

	player := buffs.NewSpellDataDevotionAura(&char.Unit, true, 0)
	if len(shared.Effects()) != 1 {
		t.Errorf("the player's copy put %d effects in the shared category, want one", len(shared.Effects()))
	}
	player.BuildPhase = core.CharacterBuildPhaseBuffs

	measureGeneratedBuffStats(char)

	own := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.DevotionAuraCategory)
	if !own.SingleAura {
		t.Error("the aura's own category is not single-aura, so a second copy could sit next to it")
	}

	// Both copies bid the same armor and both are permanent, so the paladin's own cast takes the slot
	// by activating after the external one.
	external := char.GetAura("Devotion Aura (External)")
	if !player.IsActive() {
		t.Error("the paladin's own aura did not activate next to the external one")
	}
	if external.IsActive() {
		t.Error("the external copy stayed active, so both copies of the aura are on the character")
	}
	if got, want := char.GetStats()[stats.ArmorNoMods], armorAmount(t, 10293); got != want {
		t.Errorf("both copies together applied %v armor, want the game files' %v", got, want)
	}
}

// A totem the game files only tie to its cast by name, improved by the talent the
// live tree still prices.
func TestGeneratedManaSpringTotemTakesTheTalentedValue(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{},
		&proto.PartyBuffs{ManaSpringTotem: proto.TristateEffect_TristateEffectImproved},
		&proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	tick := rowEffect(t, 10494, dbcenums.A_PERIODIC_ENERGIZE)
	untalented := rowAmount(t, 10494, dbcenums.A_PERIODIC_ENERGIZE) * 5000 / float64(tick.PeriodMs)
	if got := buffs.ManaSpringTotemValue(0); got != untalented {
		t.Errorf("the untalented totem is worth %v MP5, want the game files' %v per %v as %v", got, tick.Average(), tick.Period(), untalented)
	}
	for points := int32(1); points <= 5; points++ {
		if got, below := buffs.ManaSpringTotemValue(points), buffs.ManaSpringTotemValue(points-1); got < below {
			t.Errorf("the totem with %d/5 of its talent is worth %v MP5, want at least the %v of one point less", points, got, below)
		}
	}
	improved := buffs.ManaSpringTotemValue(5)
	if improved <= untalented {
		t.Errorf("the totem with 5/5 of its talent is worth %v MP5, want more than the untalented %v", improved, untalented)
	}
	if got := char.GetStats()[stats.MP5]; got != improved {
		t.Errorf("the improved totem applied %v MP5, want the talented %v", got, improved)
	}

	aura := char.GetAura("Mana Spring Totem (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Mana Spring Totem (External)", auraLabels(char))
	}
	if want := (core.ActionID{SpellID: 10494, Tag: -1}); aura.ActionID != want {
		t.Errorf("the totem's aura is %v, want the aura family member %v", aura.ActionID, want)
	}

	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(
		buffs.ManaSpringTotemCategory + stats.MP5.StatName() + "Add")
	if len(category.Effects()) != 1 || category.Effects()[0].Priority != improved {
		t.Errorf("the totem's category holds %d effects, first bid %v; want one bidding %v",
			len(category.Effects()), category.Effects()[0].Priority, improved)
	}
}

// Leader of the Pack and Moonkin Aura are each worth their game files' amount on physical and spell
// crit. Neither touches RangedCritPercent, which the sim adds on top of the physical one, so a ranged
// attack gains the amount once.
func TestGeneratedCritAurasApplyToAllCrit(t *testing.T) {
	both := max(leaderOfThePack(t), moonkinAura(t))
	for _, row := range []struct {
		name string
		raid *proto.RaidBuffs
		crit float64
	}{
		{"Leader of the Pack", &proto.RaidBuffs{LeaderOfThePack: true}, leaderOfThePack(t)},
		{"Moonkin Aura", &proto.RaidBuffs{MoonkinAura: true}, moonkinAura(t)},
		{"both", &proto.RaidBuffs{LeaderOfThePack: true, MoonkinAura: true}, both},
	} {
		t.Run(row.name, func(t *testing.T) {
			char := core.NewGeneratedBuffTestCharacter()

			core.ApplyBuffEffects(char, row.raid, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
			char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

			if got := char.GetStats()[stats.PhysicalCritPercent]; got != row.crit {
				t.Errorf("%s applied %v physical crit, want the game files' %v", row.name, got, row.crit)
			}
			if got := char.GetStats()[stats.SpellCritPercent]; got != row.crit {
				t.Errorf("%s applied %v spell crit, want the game files' %v", row.name, got, row.crit)
			}
			if got := char.GetStats()[stats.RangedCritPercent]; got != 0 {
				t.Errorf("%s applied %v on top of the physical crit a ranged attack already reads", row.name, got)
			}
		})
	}
}

func leaderOfThePack(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, 24932, dbcenums.A_MOD_CRIT_PCT)
}

func moonkinAura(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, 24907, dbcenums.A_MOD_CRIT_PCT)
}

// Both auras join one single-aura category, so a raid with both ticked has one
// of them active.
func TestGeneratedCritAurasShareOneCategory(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{LeaderOfThePack: true, MoonkinAura: true},
		&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	effects := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.LeaderOfThePackCategory)
	if !effects.SingleAura {
		t.Error("the crit category is not single-aura, so both auras could count")
	}
	if got := len(effects.Effects()); got != 2 {
		t.Errorf("the crit category holds %d effects, want both auras", got)
	}
	if active := effects.GetActiveEffect(); active == nil {
		t.Error("nothing holds the crit category, want one of the raid's auras")
	}
}

// The row whose only amount is a pseudo-stat the game files state as a reduction.
func TestGeneratedPartyConcentrationAuraReducesPushback(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{},
		&proto.PartyBuffs{ConcentrationAura: true}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	reduction := -rowAmount(t, 19746, dbcenums.A_REDUCE_PUSHBACK) / 100
	if reduction >= 0 {
		t.Fatalf("Concentration Aura is worth %v pushback chance, want a reduction", reduction)
	}
	if got, want := char.PseudoStats.PushbackChance, 1+reduction; got != want {
		t.Errorf("Concentration Aura left the pushback chance at %v, want 1 reduced by the game files' %v, %v", got, -reduction, want)
	}
}

// The rank of Trueshot Aura the resolver takes states one
// A_MOD_RANGED_ATTACK_POWER effect: melee attack power is untouched.
func TestGeneratedTrueshotAuraGivesTheTopRanksRangedAttackPower(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{TrueshotAura: true}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	if got, want := char.GetStats()[stats.RangedAttackPower], rowAmount(t, 20906, dbcenums.A_MOD_RANGED_ATTACK_POWER); got != want {
		t.Errorf("Trueshot Aura applied %v ranged attack power, want the game files' %v", got, want)
	}
	if got := char.GetStats()[stats.AttackPower]; got != 0 {
		t.Errorf("Trueshot Aura applied %v melee attack power, want none", got)
	}

	aura := char.GetAura("Trueshot Aura (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Trueshot Aura (External)", auraLabels(char))
	}
	if want := (core.ActionID{SpellID: 20906, Tag: -1}); aura.ActionID != want {
		t.Errorf("the external copy is %v, want %v", aura.ActionID, want)
	}
	if aura.Duration != core.NeverExpires {
		t.Errorf("the party's Trueshot Aura lasts %v, want it permanent", aura.Duration)
	}
}

// The build phase enables a multiplying dependency without recomputing the
// unit's stats. The applyAllEffects function measures them afterwards, and so does this one.
func measureGeneratedBuffStats(char *core.Character) {
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)
	char.SetStats(char.SortAndApplyStatDependencies(char.GetStats()).FloorGameStats())
}

// Grace of Air stands for the fight. Totem stacking in EV-0102.
func TestGeneratedGraceOfAirStacksWithWindfuryTotem(t *testing.T) {
	standing := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(standing,
		&proto.RaidBuffs{GraceOfAirTotem: 1}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	standing.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	if got, want := standing.GetStats()[stats.Agility], graceOfAirTotemAgility(t); got != want {
		t.Errorf("the totem applied %v agility, want the game files' %v", got, want)
	}
	aura := standing.GetAura("Grace of Air Totem Rank 2 (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Grace of Air Totem Rank 2 (External)", auraLabels(standing))
	}
	if aura.Duration != core.NeverExpires {
		t.Errorf("the totem's aura lasts %v, want it to stand for the fight", aura.Duration)
	}

	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{GraceOfAirTotem: 1},
		&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	permanent := sim.Raid.Parties[0].Players[0].GetCharacter().GetAura("Grace of Air Totem Rank 2 (External)")
	if !permanent.IsActive() {
		t.Error("the totem is down at the pull, want it up for the fight")
	}

	underWindfury := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(underWindfury, &proto.RaidBuffs{GraceOfAirTotem: 1, WindfuryTotem: true},
		&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	underWindfury.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	if got, want := underWindfury.GetStats()[stats.Agility], graceOfAirTotemAgility(t); got != want {
		t.Errorf("under Windfury Totem the totem applied %v agility, want the game files' %v", got, want)
	}
	if underWindfury.GetAura("Grace of Air Totem Rank 2 (External)") == nil {
		t.Errorf("under Windfury Totem no aura is labelled %q; the unit has %v", "Grace of Air Totem Rank 2 (External)", auraLabels(underWindfury))
	}
}

func graceOfAirTotemAgility(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, 10626, dbcenums.A_MOD_STAT)
}

// Each staff in the party is worth its own copy of the aura's amounts.
func TestGeneratedAtieshStavesCountTheStaves(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{},
		&proto.PartyBuffs{AtieshDruid: 1, AtieshMage: 3, AtieshPriest: 2, AtieshWarlock: 1},
		&proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	for stat, want := range map[stats.Stat]float64{
		stats.MP5:              1 * rowAmount(t, 28145, dbcenums.A_MOD_POWER_REGEN),
		stats.SpellCritPercent: 3 * rowAmount(t, 28142, dbcenums.A_MOD_SPELL_CRIT_CHANCE),
		stats.HealingPower:     2*rowAmount(t, 28144, dbcenums.A_MOD_HEALING_DONE) + 1*rowAmount(t, 28143, dbcenums.A_MOD_HEALING_DONE),
		stats.SpellDamage:      1 * rowAmount(t, 28143, dbcenums.A_MOD_DAMAGE_DONE),
	} {
		if got := char.GetStats()[stat]; got != want {
			t.Errorf("the party's staves applied %v %s, want %v", got, stat.StatName(), want)
		}
	}

	if char.GetAura("Atiesh - Mage (External)") == nil {
		t.Fatalf("the unit has %v, want an aura for the mage's staff", auraLabels(char))
	}
}

// The party's Darkspear is up for a share of the fight only, so the stats the character sheet and
// the EP are measured with carry none of its crit.
func TestGeneratedPartyDarkspearStaysOffTheCharacterSheet(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char, &proto.RaidBuffs{}, &proto.PartyBuffs{Darkspear: true}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	aura := char.GetAura("Darkspear (External)")
	if aura == nil {
		t.Fatalf("the unit has %v, want the party's Darkspear", auraLabels(char))
	}
	if aura.BuildPhase != core.CharacterBuildPhaseNone {
		t.Errorf("the party's Darkspear is in build phase %v, want none", aura.BuildPhase)
	}
	for _, stat := range []stats.Stat{stats.PhysicalCritPercent, stats.SpellCritPercent} {
		if got := char.GetStats()[stat]; got != 0 {
			t.Errorf("the party's Darkspear applied %v %s to the measured stats, want 0", got, stat.StatName())
		}
	}
}

const darkspearItemID = 12802

// A raid of one in a party with the Darkspear party buff, its database the one the request carries.
func darkspearRaid(db *proto.SimDatabase) *proto.Raid {
	return &proto.Raid{
		Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name:      "Caster",
				Class:     proto.Class_ClassShaman,
				Buffs:     &proto.IndividualBuffs{},
				Spec:      &proto.Player_ElementalShaman{},
				Equipment: &proto.EquipmentSpec{},
				Database:  db,
			}},
			Buffs: &proto.PartyBuffs{Darkspear: true},
		}},
		Buffs: &proto.RaidBuffs{},
	}
}

// An item as a browser request carries it: the UI database's item, cut down to the fields the sim
// reads.
func requestItem(t *testing.T, itemID int32) *proto.SimItem {
	t.Helper()
	for _, item := range database.Load().Items {
		if item.Id != itemID {
			continue
		}
		data, err := protojson.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		simItem := &proto.SimItem{}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, simItem); err != nil {
			t.Fatal(err)
		}
		return simItem
	}
	t.Fatalf("the database has no item %d", itemID)
	return nil
}

// Without the full item database the sim knows only the items the request carries. The party's
// Darkspear then stops on a message that names the item the request is missing.
func TestPartyDarkspearNamesTheItemTheRequestMustCarry(t *testing.T) {
	restore := core.KeepOnlyItems(nil)
	defer restore()

	message := func() (message string) {
		defer func() { message = fmt.Sprint(recover()) }()
		core.ComputeStats(&proto.ComputeStatsRequest{Raid: darkspearRaid(nil), SkipRotation: true})
		return
	}()
	if !strings.Contains(message, fmt.Sprintf("item %d", darkspearItemID)) {
		t.Errorf("the party's Darkspear without its item stopped on %q, want a message naming item %d", message, darkspearItemID)
	}
}

// A request that carries the Darkspear item computes stats with the party's Darkspear on.
func TestPartyDarkspearReadsTheItemTheRequestCarries(t *testing.T) {
	item := requestItem(t, darkspearItemID)
	restore := core.KeepOnlyItems(nil)
	defer restore()

	raid := darkspearRaid(&proto.SimDatabase{Items: []*proto.SimItem{item}})
	result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid, SkipRotation: true})
	if result.ErrorResult != "" {
		t.Fatalf("ComputeStats: %s", result.ErrorResult)
	}
	darkspear := buffs.NewSpellDataDarkspearAura(&core.NewGeneratedBuffTestCharacter().Unit, false, 0).ActionID.ToProto()
	for _, aura := range result.RaidStats.Parties[0].Players[0].Metadata.Auras {
		if aura.Id.GetSpellId() == darkspear.GetSpellId() {
			return
		}
	}
	t.Errorf("the character carries no aura of spell %d, want the party's Darkspear", darkspear.GetSpellId())
}

// The totem aura bids the attack power the Windfury hit adds for the category.
func TestGeneratedWindfuryTotemBidsTheAttackPowerItsStrikeAdds(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{WindfuryTotem: true}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	if char.GetAura("Windfury Totem") == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Windfury Totem", auraLabels(char))
	}
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.WindfuryTotemCategory)
	if len(category.Effects()) != 1 {
		t.Fatalf("the category holds %d effects, want the totem's one", len(category.Effects()))
	}
	if got, want := category.Effects()[0].Priority, windfuryTotemAttackPower(t); got != want {
		t.Errorf("the totem bids %v, want the raid aura's %v attack power", got, want)
	}

	trigger := char.GetAura("Windfury Totem Trigger")
	if trigger == nil {
		t.Fatal("the driver registered no proc trigger for the totem")
	}
	if want := spelldata.MustFind(10612).ICD(); trigger.Icd == nil || trigger.Icd.Duration != want {
		t.Errorf("the trigger's cooldown is %v, want the raid aura's %v", trigger.Icd, want)
	}
	strike := char.GetSpell(core.ActionID{SpellID: 10610})
	if strike == nil {
		t.Fatal("the totem registered no Windfury hit")
	}
	if strike.ProcMask != core.ProcMaskMeleeMHSpecial {
		t.Errorf("the Windfury hit's proc mask is %v, want a main-hand special's", strike.ProcMask)
	}
	if char.GetAura("Windfury Totem (External)") != nil {
		t.Error("the totem registered an attack power aura, want the attack power on the Windfury hit alone")
	}
}

// The attack power the Windfury hit adds, the raid aura's dummy effect.
func windfuryTotemAttackPower(t *testing.T) float64 {
	t.Helper()
	return rowAmount(t, 10612, dbcenums.A_DUMMY)
}

// The pet owner's sim under Windfury Totem with every auto attack stopped, the
// owner's totem trigger up and the Windfury hit it casts.
func windfuryTotemSim(t *testing.T) (*core.Simulation, *petOwner, *core.Unit, *core.Aura, *core.Spell) {
	t.Helper()
	sim, owner := setupPetOwnerSim(&proto.RaidBuffs{WindfuryTotem: true}, &proto.PartyBuffs{})
	for _, unit := range slices.Concat(sim.Raid.AllUnits, sim.Encounter.AllTargetUnits) {
		unit.AutoAttacks.CancelAutoSwing(sim)
	}
	trigger := owner.GetAura("Windfury Totem Trigger")
	strike := owner.GetSpell(core.ActionID{SpellID: 10610})
	if trigger == nil || strike == nil || !trigger.IsActive() {
		t.Fatalf("the trigger is %v and the Windfury hit %v, want both registered and the trigger up", trigger, strike)
	}
	return sim, owner, sim.Encounter.AllTargetUnits[0], trigger, strike
}

// Windfury Totem's proc is the raid aura's. Each proc casts the Windfury hit, and the cooldown lets
// hits in one instant fire it once.
func TestGeneratedWindfuryTotemProcsOffMainHandHits(t *testing.T) {
	for _, row := range []struct {
		name    string
		spell   *core.Spell
		outcome core.HitOutcome
		damage  float64
		procs   bool
	}{
		{"a main-hand auto", &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, DefenseType: core.DefenseTypeMelee}, core.OutcomeHit, 100, true},
		{"a main-hand special", &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee}, core.OutcomeHit, 100, true},
		{"a main-hand special landing no damage", &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee}, core.OutcomeHit, 0, true},
		{"a main-hand special with no defense type", &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial}, core.OutcomeHit, 100, false},
		{"a missed main-hand auto", &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, DefenseType: core.DefenseTypeMelee}, core.OutcomeMiss, 0, false},
		{"an off-hand auto", &core.Spell{ProcMask: core.ProcMaskMeleeOHAuto, DefenseType: core.DefenseTypeMelee}, core.OutcomeHit, 100, false},
		{"an off-hand special a rotation casts", &core.Spell{ProcMask: core.ProcMaskMeleeOHSpecial, DefenseType: core.DefenseTypeMelee, Flags: core.SpellFlagAPL}, core.OutcomeHit, 100, true},
		{"another spell's off-hand strike", &core.Spell{ProcMask: core.ProcMaskMeleeOHSpecial, DefenseType: core.DefenseTypeMelee, Flags: core.SpellFlagPassiveSpell}, core.OutcomeHit, 100, false},
		{"a ranged auto", &core.Spell{ProcMask: core.ProcMaskRangedAuto}, core.OutcomeHit, 100, false},
		{"a ranged special", &core.Spell{ProcMask: core.ProcMaskRangedSpecial}, core.OutcomeHit, 100, false},
		{"a spell", &core.Spell{ProcMask: core.ProcMaskSpellDamage}, core.OutcomeHit, 100, false},
		{"a main-hand proc's hit", &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee, Flags: core.SpellFlagProc}, core.OutcomeHit, 100, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			sim, _, target, trigger, strike := windfuryTotemSim(t)
			for range 200 {
				trigger.OnCastResult(trigger, sim, row.spell, &core.SpellResult{Target: target, Outcome: row.outcome, Damage: row.damage})
			}
			stepTo(t, sim, sim.CurrentTime+1)
			want := int32(0)
			if row.procs {
				want = 1
			}
			if got := strike.SpellMetrics[target.UnitIndex].Casts; got != want {
				t.Errorf("200 hits of %s in one instant cast %d Windfury hits, want %d", row.name, got, want)
			}
		})
	}
}

// A proc casts one Windfury hit once the hit that fired it has been dealt, in the same instant. The
// Windfury hit would roll the totem itself, but it lands inside the cooldown its proc has just
// started, so a proc never brings a second Windfury hit.
func TestGeneratedWindfuryTotemProcCastsOneStrike(t *testing.T) {
	sim, owner, target, trigger, strike := windfuryTotemSim(t)
	weapon := *owner.AutoAttacks.MH()
	weapon.BaseDamageMax = weapon.BaseDamageMin
	owner.AutoAttacks.SetMH(weapon)
	mhAuto := owner.AutoAttacks.MHAuto()
	casts := func() int32 { return strike.SpellMetrics[target.UnitIndex].Casts }

	procs := 0
	for i := 0; i < 2000 && procs < 100; i++ {
		trigger.Icd.Reset()
		before := casts()
		mhAuto.Cast(sim, target)
		if trigger.Icd.IsReady(sim) {
			continue
		}
		procs++
		if casts() != before {
			t.Fatal("the Windfury hit was cast before the auto that procced it was dealt")
		}
		stepTo(t, sim, sim.CurrentTime+1)
		if got := casts() - before; got != 1 {
			t.Fatalf("a proc cast %d Windfury hits in its auto's instant, want 1", got)
		}
	}
	if procs == 0 {
		t.Fatal("2000 main-hand autos never procced the totem")
	}
	if got := strike.SpellMetrics[target.UnitIndex].Glances; got != 0 {
		t.Errorf("%d of the Windfury hits glanced, want none", got)
	}

	// The weapon deals the same damage every swing and both hits face the same
	// armor, so a Windfury hit's plain hit is an auto's plain hit scaled by the
	// weapon damage the extra attack power adds.
	plainHit := func(spell *core.Spell) float64 {
		m := spell.SpellMetrics[target.UnitIndex]
		if m.Hits == m.Blocks {
			t.Fatalf("%v landed no plain hit", spell.ActionID)
		}
		return (m.TotalDamage - m.TotalCritDamage - m.TotalBlockedCritDamage - m.TotalGlanceDamage - m.TotalBlockDamage) /
			float64(m.Hits-m.Blocks)
	}
	attackPower := strike.MeleeAttackPower(target)
	want := weapon.CalculateAverageWeaponDamage(attackPower+windfuryTotemAttackPower(t)) / weapon.CalculateAverageWeaponDamage(attackPower)
	if got := plainHit(strike) / plainHit(mhAuto); math.Abs(got-want) > 1e-9 {
		t.Errorf("a Windfury hit deals %v times an auto's damage, want %v from the raid aura's attack power", got, want)
	}

	trigger.Icd.Reset()
	for i := 0; i < 200 && trigger.Icd.IsReady(sim); i++ {
		trigger.OnCastResult(trigger, sim, strike, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100})
	}
	if trigger.Icd.IsReady(sim) {
		t.Error("200 Windfury hits offered off the cooldown never procced the totem, so the single Windfury hits above prove nothing about it")
	}
}

// A landed Windfury hit grants a rage user the rage a landed main-hand auto does,
// the crit bonus included, and a missed one grants none.
func TestGeneratedWindfuryTotemStrikeGrantsSwingRage(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name:      "Warrior",
			Class:     proto.Class_ClassWarrior,
			Buffs:     &proto.IndividualBuffs{},
			Spec:      &proto.Player_DpsWarrior{},
			Equipment: &proto.EquipmentSpec{},
			Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, &proto.Debuffs{}),
		Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	warrior := sim.Raid.Parties[0].Players[0].(*core.FakeRageWarrior)
	warrior.AutoAttacks.CancelAutoSwing(sim)
	target := sim.Encounter.AllTargetUnits[0]
	strike := warrior.GetSpell(core.ActionID{SpellID: 10610})
	if strike == nil {
		t.Fatal("the totem registered no Windfury hit")
	}

	rage := func(spell *core.Spell, outcome core.HitOutcome) float64 {
		before := warrior.CurrentRage()
		warrior.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: target, Outcome: outcome, Damage: 100})
		return warrior.CurrentRage() - before
	}
	for _, outcome := range []core.HitOutcome{core.OutcomeHit, core.OutcomeCrit} {
		swing := rage(warrior.AutoAttacks.MHAuto(), outcome)
		if swing == 0 {
			t.Fatalf("a main-hand auto's %v granted no rage", outcome)
		}
		if got := rage(strike, outcome); !core.WithinToleranceFloat64(got, swing, 1e-9) {
			t.Errorf("a Windfury hit's %v granted %v rage, want the main-hand auto's %v", outcome, got, swing)
		}
	}
	if got := rage(strike, core.OutcomeMiss); got != 0 {
		t.Errorf("a missed Windfury hit granted %v rage, want none", got)
	}
}

// The fire damage a main-hand hit adds is proportional to the weapon's speed.
func TestGeneratedFlametongueTotemDamageFollowsWeaponSpeed(t *testing.T) {
	slow, fast := buffs.FlametongueTotemDamage(2.6), buffs.FlametongueTotemDamage(1.3)
	if fast <= 0 || !core.WithinToleranceFloat64(2*fast, slow, 1e-9) {
		t.Errorf("a 2.6 speed weapon procs %v and a 1.3 speed one %v, want twice as much and above 0", slow, fast)
	}
}

// A main-hand auto attack that lands strikes the target for the game files' fire damage scaled by the
// weapon's speed, on the spell hit and crit tables.
func TestGeneratedFlametongueTotemStrikesOnMainHandHits(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{FlametongueTotem: true}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()
	target := sim.Encounter.AllTargetUnits[0]

	trigger := char.GetAura("Flametongue Totem Trigger")
	if trigger == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Flametongue Totem Trigger", auraLabels(char))
	}
	if !trigger.IsActive() {
		t.Fatal("the totem's trigger is not up at the pull")
	}
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.FlametongueTotemCategory)
	if len(category.Effects()) != 1 {
		t.Errorf("the category holds %d effects, want the totem's one", len(category.Effects()))
	}

	strike := char.GetSpell(core.ActionID{SpellID: 16387, Tag: 1})
	if strike == nil {
		t.Fatal("the totem registered no spell for its proc")
	}
	if strike.SpellSchool != core.SpellSchoolFire || strike.DefenseType != core.DefenseTypeMagic {
		t.Errorf("the proc is %v on %v, want fire on the spell tables", strike.SpellSchool, strike.DefenseType)
	}
	if !strike.Flags.Matches(core.SpellFlagProc) {
		t.Error("the proc's hits are not flagged as a proc, which 16368 does not opt out of")
	}

	metrics := &strike.SpellMetrics[target.UnitIndex]
	offer := func(procMask core.ProcMask, outcome core.HitOutcome) (casts int32, damage float64, crit bool) {
		casts, damage, crits := metrics.Casts, metrics.TotalDamage, metrics.Crits
		trigger.OnSpellHitDealt(trigger, sim, &core.Spell{ProcMask: procMask},
			&core.SpellResult{Target: target, Outcome: outcome, Damage: 100})
		return metrics.Casts - casts, metrics.TotalDamage - damage, metrics.Crits > crits
	}

	for _, row := range []struct {
		name     string
		speed    float64
		procMask core.ProcMask
	}{
		{"a 2.6 speed main-hand auto", 2.6, core.ProcMaskMeleeMHAuto},
		{"a 1.3 speed main-hand auto", 1.3, core.ProcMaskMeleeMHAuto},
	} {
		char.AutoAttacks.SetMH(core.Weapon{SwingSpeed: row.speed})
		want := buffs.FlametongueTotemDamage(row.speed)
		landedDamage := false
		for range 20 {
			casts, damage, crit := offer(row.procMask, core.OutcomeHit)
			if casts != 1 {
				t.Fatalf("%s cast the proc %d times, want once", row.name, casts)
			}
			if damage == 0 {
				continue
			}
			landedDamage = true
			if expected := core.TernaryFloat64(crit, want*1.5, want); math.Abs(damage-expected) > 1e-9 {
				t.Errorf("%s struck for %v (crit %v), want %v", row.name, damage, crit, expected)
			}
		}
		if !landedDamage {
			t.Errorf("20 of %s dealt no damage", row.name)
		}
	}

	for _, row := range []struct {
		name     string
		procMask core.ProcMask
		outcome  core.HitOutcome
	}{
		{"a main-hand special", core.ProcMaskMeleeMHSpecial, core.OutcomeHit},
		{"an off-hand auto", core.ProcMaskMeleeOHAuto, core.OutcomeHit},
		{"a ranged auto", core.ProcMaskRangedAuto, core.OutcomeHit},
		{"a missed main-hand auto", core.ProcMaskMeleeMHAuto, core.OutcomeMiss},
	} {
		if casts, _, _ := offer(row.procMask, row.outcome); casts != 0 {
			t.Errorf("%s cast the proc %d times, want none", row.name, casts)
		}
	}
}

// The totem is a party aura, so it stands for the fight and a weapon swapped
// into the main hand keeps it.
func TestGeneratedFlametongueTotemStaysThroughAMainHandSwap(t *testing.T) {
	const arcaniteReaper, whirlwindAxe = 12784, 6975
	withMainHand := func(id int32) []*proto.ItemSpec {
		items := core.EmptyItemSpecs()
		items[proto.ItemSlot_ItemSlotMainHand].Id = id
		return items
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name:           "Caster",
				Class:          proto.Class_ClassShaman,
				Buffs:          &proto.IndividualBuffs{},
				Spec:           &proto.Player_ElementalShaman{},
				Equipment:      &proto.EquipmentSpec{Items: withMainHand(arcaniteReaper)},
				EnableItemSwap: true,
				ItemSwap:       &proto.ItemSwap{Items: withMainHand(whirlwindAxe)},
			}},
		}}, Buffs: &proto.RaidBuffs{FlametongueTotem: true}},
		Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	totem := char.GetAura("Flametongue Totem (External)")
	trigger := char.GetAura("Flametongue Totem Trigger")
	if totem == nil || trigger == nil {
		t.Fatalf("totem %v, trigger %v; want both registered", totem, trigger)
	}
	if totem.Duration != core.NeverExpires {
		t.Errorf("the totem lasts %v, want it to stand for the fight", totem.Duration)
	}
	if !totem.IsActive() || !trigger.IsActive() {
		t.Fatalf("at the pull the totem is active %v and its trigger %v, want both up",
			totem.IsActive(), trigger.IsActive())
	}

	char.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	if !totem.IsActive() || !trigger.IsActive() {
		t.Errorf("after the swap the totem is active %v and its trigger %v, want both still up",
			totem.IsActive(), trigger.IsActive())
	}
}

// The two totems do not stack: under both, Windfury Totem holds and Flametongue
// Totem registers nothing.
func TestGeneratedWindfuryTotemHoldsOverFlametongueTotem(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{WindfuryTotem: true, FlametongueTotem: true},
		&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	if char.GetAura("Flametongue Totem Trigger") != nil || char.GetSpell(core.ActionID{SpellID: 16387, Tag: 1}) != nil {
		t.Error("Flametongue Totem registered its proc next to Windfury Totem")
	}
	windfury := char.GetAura("Windfury Totem")
	for _, effect := range char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.FlametongueTotemCategory).Effects() {
		if effect.Aura != windfury {
			t.Errorf("%q bids in Flametongue Totem's category next to Windfury Totem", effect.Aura.Label)
		}
	}

	trigger := char.GetAura("Windfury Totem Trigger")
	if trigger == nil || !trigger.IsActive() {
		t.Fatalf("Windfury Totem's trigger is %v, want it registered and up", trigger)
	}
	target := sim.Encounter.AllTargetUnits[0]
	for i := 0; i < 200 && trigger.Icd.IsReady(sim); i++ {
		trigger.OnCastResult(trigger, sim, &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, DefenseType: core.DefenseTypeMelee},
			&core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100})
	}
	if trigger.Icd.IsReady(sim) {
		t.Error("200 landed main-hand autos never procced Windfury Totem")
	}
}

// What each test shaman stands in Initialize, set by the test before it builds the sim.
var totemSetup func(c *core.Character)

type totemShaman struct {
	core.Character
}

func init() {
	core.RegisterAgentFactory(
		proto.Player_EnhancementShaman{},
		proto.Spec_SpecEnhancementShaman,
		func(character *core.Character, _ *proto.Player, _ *proto.Raid) core.Agent {
			return &totemShaman{Character: *character}
		},
	)
}

func (c *totemShaman) GetCharacter() *core.Character       { return &c.Character }
func (c *totemShaman) ApplyTalents()                       {}
func (c *totemShaman) Reset(_ *core.Simulation)            {}
func (c *totemShaman) OnGCDReady(_ *core.Simulation)       {}
func (c *totemShaman) OnEncounterStart(_ *core.Simulation) {}
func (c *totemShaman) Initialize()                         { totemSetup(&c.Character) }

// A shaman's own weapon totem, the way the shaman stands one: an aura that bids
// for the totem's category and turns its proc on while it holds it.
func standWeaponTotem(c *core.Character, label string, category string, priority float64, procTrigger *core.Aura) *core.Aura {
	totem := c.RegisterAura(core.Aura{Label: label, Duration: time.Minute * 2})
	totem.NewExclusiveEffect(category, false, core.ExclusiveEffect{
		Priority: priority,
		OnGain: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Activate(sim)
		},
		OnExpire: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Deactivate(sim)
		},
	})
	return totem
}

func standWindfuryTotem(c *core.Character) *core.Aura {
	totem := standWeaponTotem(c, "Windfury Totem (Self)", buffs.WindfuryTotemCategory,
		buffs.WindfuryTotemPriority(), buffs.NewWindfuryTotemProcTrigger(c))
	buffs.HoldOverWindfuryTotemRivals(totem)
	return totem
}

// One shaman under the raid buffs, standing what setup gives it.
func newTotemSim(t *testing.T, raid *proto.RaidBuffs, setup func(c *core.Character)) (*core.Simulation, *core.Character) {
	t.Helper()
	totemSetup = setup
	t.Cleanup(func() { totemSetup = nil })

	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name:      "Shaman",
				Class:     proto.Class_ClassShaman,
				Buffs:     &proto.IndividualBuffs{},
				Spec:      &proto.Player_EnhancementShaman{},
				Equipment: &proto.EquipmentSpec{},
			}},
		}}, Buffs: raid},
		Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

var graceOfAirAgility = core.ExclusiveStatCategory(buffs.GraceOfAirTotemCategory, stats.Agility.StatName(), false)

// A Windfury Totem of the shaman's own casting stands only part of the fight:
// while it stands, the party's Flametongue Totem does nothing, and the party's
// Grace of Air keeps its agility throughout.
func TestGeneratedOwnWindfuryTotemHoldsOverThePartysFlametongueTotem(t *testing.T) {
	var windfury *core.Aura
	sim, char := newTotemSim(t, &proto.RaidBuffs{GraceOfAirTotem: 1, FlametongueTotem: true}, func(c *core.Character) {
		windfury = standWindfuryTotem(c)
	})
	graceOfAir := char.GetAura("Grace of Air Totem Rank 2 (External)")
	flametongue := char.GetAura("Flametongue Totem Trigger")
	agility := char.ExclusiveEffectManager.GetExclusiveEffectCategory(graceOfAirAgility)

	before := char.GetStats()[stats.Agility]
	if agility.GetActiveAura() != graceOfAir || !flametongue.IsActive() {
		t.Fatalf("before the totem the agility is held by %v and Flametongue Totem's trigger is up %v, want Grace of Air and up",
			agility.GetActiveAura(), flametongue.IsActive())
	}

	windfury.Activate(sim)
	if agility.GetActiveAura() != graceOfAir || char.GetStats()[stats.Agility] != before {
		t.Errorf("under the shaman's Windfury Totem the agility is held by %v at %v, want Grace of Air at %v",
			agility.GetActiveAura(), char.GetStats()[stats.Agility], before)
	}
	if flametongue.IsActive() {
		t.Error("under the shaman's Windfury Totem, Flametongue Totem's trigger is up")
	}

	windfury.Deactivate(sim)
	if agility.GetActiveAura() != graceOfAir || char.GetStats()[stats.Agility] != before {
		t.Errorf("after the totem the agility is held by %v at %v, want Grace of Air back at %v",
			agility.GetActiveAura(), char.GetStats()[stats.Agility], before)
	}
	if !flametongue.IsActive() {
		t.Error("after the totem, Flametongue Totem's trigger is still down")
	}
}

// The party's Windfury Totem holds over the shaman's own Flametongue Totem,
// which stands and does nothing, and stacks with the shaman's own Grace of Air.
func TestGeneratedPartyWindfuryTotemHoldsOverOwnFlametongueTotem(t *testing.T) {
	var graceOfAir, flametongue *core.Aura
	sim, char := newTotemSim(t, &proto.RaidBuffs{WindfuryTotem: true}, func(c *core.Character) {
		graceOfAir = buffs.NewSpellDataGraceOfAirTotemRankAura(&c.Unit, spelldata.MustFind(10626))
		flametongue = standWeaponTotem(c, "Flametongue Totem (Self)", buffs.FlametongueTotemCategory,
			buffs.FlametongueTotemPriority(), buffs.NewFlametongueTotemProcTrigger(c))
	})
	before := char.GetStats()[stats.Agility]

	graceOfAir.Activate(sim)
	flametongue.Activate(sim)
	if !graceOfAir.IsActive() || !flametongue.IsActive() {
		t.Fatalf("Grace of Air is up %v and Flametongue Totem %v, want both standing", graceOfAir.IsActive(), flametongue.IsActive())
	}
	if got, want := char.GetStats()[stats.Agility]-before, graceOfAirTotemAgility(t); got != want {
		t.Errorf("the shaman's Grace of Air added %v agility under the party's Windfury Totem, want the game files' %v", got, want)
	}
	if char.GetAura("Flametongue Totem Trigger").IsActive() {
		t.Error("the shaman's Flametongue Totem turned its trigger on under the party's Windfury Totem")
	}
}

// A generated damage shield deals the game files' damage back to whoever lands a
// melee hit, and nothing to a spell or to a hit the block takes whole.
func TestGeneratedThornsStrikesBackAtAMeleeHit(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.IndividualBuffs{Thorns: true})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()
	attacker := sim.Encounter.AllTargetUnits[0]

	aura := char.GetAura("Thorns (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Thorns (External)", auraLabels(char))
	}
	if !aura.IsActive() {
		t.Fatal("the individual Thorns is not up at the start of the fight")
	}

	shield := char.GetSpell(core.ActionID{SpellID: 9910, Tag: 1})
	if shield == nil {
		t.Fatal("the shield registered no spell to deal its damage with")
	}

	// The shield's own swings would land on the character too, so they are
	// cancelled and every hit the test asks about is delivered by hand.
	attacker.AutoAttacks.CancelAutoSwing(sim)

	landed := &core.SpellResult{Target: &char.Unit, Outcome: core.OutcomeHit}
	aura.OnSpellHitTaken(aura, sim, attacker.AutoAttacks.MHAuto(), landed)
	sim.Step()
	if got := shield.SpellMetrics[attacker.UnitIndex].Casts; got != 1 {
		t.Errorf("a melee hit taken cast the shield %d times, want once", got)
	}
	if got, want := shield.SpellMetrics[attacker.UnitIndex].TotalDamage, rowAmount(t, 9910, dbcenums.A_DAMAGE_SHIELD); got != want {
		t.Errorf("the shield dealt %v damage, want the game files' %v", got, want)
	}

	caster := sim.Raid.Parties[0].Players[0].(*core.FakeAgent)
	aura.OnSpellHitTaken(aura, sim, caster.Spell, landed)
	sim.Step()
	if got := shield.SpellMetrics[attacker.UnitIndex].Casts; got != 1 {
		t.Errorf("a shadow spell taken cast the shield %d times, want the shield to ignore it", got)
	}

	full := &core.SpellResult{Target: &char.Unit, Outcome: core.OutcomeBlock | core.OutcomeHit}
	aura.OnSpellHitTaken(aura, sim, attacker.AutoAttacks.MHAuto(), full)
	sim.Step()
	if got := shield.SpellMetrics[attacker.UnitIndex].Casts; got != 1 {
		t.Errorf("a full block cast the shield %d more times, want none", got-1)
	}

	partial := &core.SpellResult{Target: &char.Unit, Outcome: core.OutcomeBlock | core.OutcomeHit, PostOutcomeDamage: 10}
	aura.OnSpellHitTaken(aura, sim, attacker.AutoAttacks.MHAuto(), partial)
	sim.Step()
	if got := shield.SpellMetrics[attacker.UnitIndex].Casts; got != 2 {
		t.Errorf("a partial block cast the shield %d more times, want once", got-1)
	}
}

// Retribution Aura is the paladin's slot: the external copy keeps its own
// category and stays out of the shared one only the paladin's own cast joins.
func TestGeneratedRetributionAuraHoldsThePaladinSlot(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{}, &proto.PartyBuffs{RetributionAura: true}, &proto.IndividualBuffs{})

	external := char.GetAura("Retribution Aura (External)")
	if external == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Retribution Aura (External)", auraLabels(char))
	}
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.RetributionAuraCategory)
	if bid := rowAmount(t, 10301, dbcenums.A_DAMAGE_SHIELD); !category.SingleAura || len(category.Effects()) != 1 || category.Effects()[0].Priority != bid {
		t.Errorf("the category is single-aura %v with %d effects, first bid %v; want one bidding %v",
			category.SingleAura, len(category.Effects()), category.Effects()[0].Priority, bid)
	}
	if shared := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.PaladinAuraCategory); len(shared.Effects()) != 0 {
		t.Errorf("the external copy put %d effects in the paladin's shared category, want none",
			len(shared.Effects()))
	}

	player := buffs.NewSpellDataRetributionAura(&char.Unit, true, 0)
	if shared := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.PaladinAuraCategory); len(shared.Effects()) != 1 {
		t.Errorf("the paladin's own copy put %d effects in the shared category, want one", len(shared.Effects()))
	}
	if player == external {
		t.Error("the paladin's own copy and the external one are the same aura")
	}
}

// The party's copy cannot see the providing paladin, so the spell power the party states is folded
// into the damage it bids and deals.
func TestRetributionAuraCarriesThePartysSpellPower(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{}, &proto.PartyBuffs{RetributionAura: true, RetributionAuraSpellPower: 450}, &proto.IndividualBuffs{})

	if char.GetAura("Retribution Aura (External)") == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Retribution Aura (External)", auraLabels(char))
	}

	want := rowAmount(t, 10301, dbcenums.A_DAMAGE_SHIELD) + buffs.DamageShieldSpellPowerCoefficient*450
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.RetributionAuraCategory)
	if len(category.Effects()) != 1 || category.Effects()[0].Priority != want {
		t.Errorf("the category has %d effects, first bid %v; want one bidding %v",
			len(category.Effects()), category.Effects()[0].Priority, want)
	}
}

// The individual copy cannot see the providing druid, so the spell power the buffs state is folded
// into the damage it bids.
func TestThornsCarriesTheBuffsSpellPower(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	core.ApplyBuffEffects(char,
		&proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.IndividualBuffs{Thorns: true, ThornsSpellPower: 450})

	if char.GetAura("Thorns (External)") == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Thorns (External)", auraLabels(char))
	}

	want := rowAmount(t, 9910, dbcenums.A_DAMAGE_SHIELD) + buffs.DamageShieldSpellPowerCoefficient*450
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.ThornsCategory)
	if len(category.Effects()) != 1 || category.Effects()[0].Priority != want {
		t.Errorf("the category has %d effects, first bid %v; want one bidding %v",
			len(category.Effects()), category.Effects()[0].Priority, want)
	}
}

// The druid's own copy reads the caster's Nature spell power when it deals the hit, so it ignores
// the stated spell power and bids the spell's damage alone.
func TestThornsPlayerCopyScalesWithTheCastersSpellPower(t *testing.T) {
	char := core.NewGeneratedBuffTestCharacter()

	buffs.NewSpellDataThornsAuraWithSpellPower(&char.Unit, true, 450)

	shield := char.GetSpell(core.ActionID{SpellID: 9910, Tag: 2})
	if shield == nil {
		t.Fatal("the druid's own Thorns registered no spell to deal its damage with")
	}
	if shield.BonusCoefficient != buffs.DamageShieldSpellPowerCoefficient {
		t.Errorf("the shield scales with %v of spell power, want %v", shield.BonusCoefficient, buffs.DamageShieldSpellPowerCoefficient)
	}
	if !shield.Flags.Matches(core.SpellFlagIgnoreTargetSchoolBonus) {
		t.Error("the shield takes the target's flat school bonus, want none")
	}
	category := char.ExclusiveEffectManager.GetExclusiveEffectCategory(buffs.ThornsCategory)
	if want := rowAmount(t, 9910, dbcenums.A_DAMAGE_SHIELD); len(category.Effects()) != 1 || category.Effects()[0].Priority != want {
		t.Errorf("the category has %d effects; want one bidding %v", len(category.Effects()), want)
	}
}

// A damage shield takes none of its owner's spell power against the attacker's creature type, while
// the owner's other spell power and the damage multiplier against that type still reach the hit.
func TestDamageShieldTakesNoSpellPowerVersusTheAttacker(t *testing.T) {
	sim, char := newTotemSim(t, &proto.RaidBuffs{}, func(c *core.Character) {
		c.AddStat(stats.SpellDamage, 100)
		buffs.NewSpellDataThornsAuraWithSpellPower(&c.Unit, true, 0)
	})
	shield := char.GetSpell(core.ActionID{SpellID: 9910, Tag: 2})
	if shield == nil {
		t.Fatal("the druid's own Thorns registered no spell to deal its damage with")
	}
	attacker := sim.Encounter.AllTargetUnits[0]
	damage := rowAmount(t, 9910, dbcenums.A_DAMAGE_SHIELD)
	hit := func() float64 {
		result := shield.CalcDamage(sim, attacker, damage, shield.OutcomeAlwaysHit)
		defer shield.DisposeResult(result)
		return result.Damage
	}

	without := hit()
	if want := damage + buffs.DamageShieldSpellPowerCoefficient*100; without != want {
		t.Errorf("under 100 spell power the shield deals %v, want %v", without, want)
	}
	char.AddMobTypeBonusStats(core.ActionID{SpellID: 1}, stats.Stats{stats.SpellDamage: 100}, attacker.MobType)
	if with := hit(); with != without {
		t.Errorf("under 100 spell power against the attacker's type the shield deals %v, want the %v it deals without", with, without)
	}
	char.MultiplyDamageVersus(core.ActionID{SpellID: 1}, 2, attacker.MobType)
	if got, want := hit(), 2*without; got != want {
		t.Errorf("under a double damage multiplier against the attacker's type the shield deals %v, want %v", got, want)
	}
}

// A whole environment, because an external cooldown registers a spell, a timer
// per source and a major cooldown, none of which a bare Character has.
func setupFakeSimWithBuffs(raid *proto.RaidBuffs, party *proto.PartyBuffs, individual *proto.IndividualBuffs) *core.Simulation {
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{
			Parties: []*proto.Party{
				{
					Players: []*proto.Player{
						{
							Name:      "Caster",
							Class:     proto.Class_ClassShaman,
							Buffs:     individual,
							Spec:      &proto.Player_ElementalShaman{},
							Equipment: &proto.EquipmentSpec{},
						},
					},
					Buffs: party,
				},
			},
			Buffs: raid,
		},
		Encounter: &proto.Encounter{
			Targets: []*proto.Target{{
				Name: "target", Level: 60, MobType: proto.MobType_MobTypeDemon,
				SwingSpeed: 2, MinBaseDamage: 100,
			}},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()

	return sim
}

// Mana Spring's and Blessing of Wisdom's ticks go to their own rows and leave the regen row as it is.
func TestEnergizeBuffsReportTheirOwnManaRows(t *testing.T) {
	const seconds = 180
	regenRows := func(party *proto.PartyBuffs, individual *proto.IndividualBuffs) map[string]float64 {
		t.Helper()
		result := core.RunRaidSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 100},
			Raid: &proto.Raid{
				Parties: []*proto.Party{{
					Players: []*proto.Player{{
						Name:      "Priest",
						Class:     proto.Class_ClassPriest,
						Race:      proto.Race_RaceTroll,
						Buffs:     individual,
						Equipment: &proto.EquipmentSpec{},
						Spec: &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{
							Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}},
					}},
					Buffs: party,
				}},
			},
			Encounter: &proto.Encounter{
				Targets:  []*proto.Target{{Name: "target", Level: 60}},
				Duration: seconds,
			},
		})
		if result.Error != nil {
			t.Fatalf("the sim fails: %v", result.Error.Message)
		}
		rows := map[string]float64{}
		for _, resource := range result.RaidMetrics.Parties[0].Players[0].Resources {
			if resource.Type == proto.ResourceType_ResourceTypeMana {
				rows[core.ProtoToActionID(resource.Id).String()] += resource.Gain
			}
		}
		return rows
	}

	unbuffed := regenRows(&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	buffed := regenRows(&proto.PartyBuffs{ManaSpringTotem: proto.TristateEffect_TristateEffectRegular},
		&proto.IndividualBuffs{GreaterBlessingOfWisdom: 1})

	regen := core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 2}.String()
	if unbuffed[regen] == 0 {
		t.Fatal("the priest regenerates no mana")
	}
	if got, want := buffed[regen], unbuffed[regen]; math.Abs(got-want) > 1e-6 {
		t.Errorf("the regen row reports %v mana with the buffs, want the %v it reports without them", got, want)
	}
	for _, c := range []struct {
		name    string
		spellID int32
	}{
		{"Mana Spring", 10494},
		{"Greater Blessing of Wisdom", 25894},
	} {
		tick := rowEffect(t, c.spellID, dbcenums.A_PERIODIC_ENERGIZE)
		want := tick.Average() * seconds / tick.Period().Seconds()
		if want == 0 {
			t.Fatalf("%s restores no mana", c.name)
		}
		row := core.ActionID{SpellID: c.spellID, Tag: 99997}.String()
		if got := buffed[row]; math.Abs(got-want) > 1e-6 {
			t.Errorf("the %s row reports %v mana over %d s, want %v", c.name, got, seconds, want)
		}
	}
}

// Two druids innervating one character take turns: the second waits for the
// first one's aura to fall off, and a third cast waits for the cooldown the
// game files state.
func TestGeneratedInnervatesTakeTurnsBetweenTheirSources(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.IndividualBuffs{Innervates: 2})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	aura := char.GetAura("Innervates (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Innervates (External)", auraLabels(char))
	}
	if want := rowDuration(t, 29166); aura.Duration != want {
		t.Errorf("the innervate lasts %v, want the game files' %v", aura.Duration, want)
	}

	spell := char.GetSpell(core.ActionID{SpellID: 29166, Tag: -1})
	if spell == nil {
		t.Fatal("no spell stands for the external innervates")
	}

	// What the sim asks before it uses one of the sources.
	ready := func() bool {
		return spell.CD.Timer.IsReady(sim) && spell.ExtraCastCondition(sim, &char.Unit)
	}

	if !ready() {
		t.Fatal("the first of two innervates cannot be cast at the start of the fight")
	}
	spell.SkipCastAndApplyEffects(sim, &char.Unit)
	if !aura.IsActive() {
		t.Fatal("casting the first innervate left the character without the aura")
	}
	if ready() {
		t.Error("a second innervate lands while the first one is still up")
	}

	sim.CurrentTime = aura.Duration + time.Second
	aura.Deactivate(sim)
	if !ready() {
		t.Fatal("the second druid cannot innervate once the first aura has fallen off")
	}
	spell.SkipCastAndApplyEffects(sim, &char.Unit)

	sim.CurrentTime += aura.Duration + time.Second
	aura.Deactivate(sim)
	if ready() {
		t.Error("a third innervate lands before either druid's cooldown is up")
	}

	sim.CurrentTime = buffs.InnervatesCooldown() + time.Minute
	if !ready() {
		t.Error("the first druid cannot innervate again once its cooldown is up")
	}
}

// Power Infusion raises damage and healing done while it is up, and nothing once it has expired.
func TestGeneratedPowerInfusionRaisesDamageAndHealingDone(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.IndividualBuffs{PowerInfusions: 1})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	aura := char.GetAura("Power Infusions (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Power Infusions (External)", auraLabels(char))
	}
	if want := rowDuration(t, 10060); aura.Duration != want {
		t.Errorf("the infusion lasts %v, want the game files' %v", aura.Duration, want)
	}

	damageDone := core.MultiplierFromPercent(rowAmount(t, 10060, dbcenums.A_MOD_DAMAGE_PERCENT_DONE))
	healingDone := core.MultiplierFromPercent(rowAmount(t, 10060, dbcenums.A_MOD_HEALING_DONE_PERCENT))
	healing := char.PseudoStats.HealingDealtMultiplier
	physical := stats.SchoolIndexPhysical
	before := char.PseudoStats.SchoolDamageDealtMultiplier[physical]

	aura.Activate(sim)
	// Spell 10060 states mask 126, which is every school but physical.
	for _, school := range magicSchools {
		if got := char.PseudoStats.SchoolDamageDealtMultiplier[school]; got != damageDone {
			t.Errorf("school %d deals %v times the damage, want the game files' %v", school, got, damageDone)
		}
	}
	if got := char.PseudoStats.SchoolDamageDealtMultiplier[physical]; got != before {
		t.Errorf("physical damage dealt is %v, want the mask to have left it at %v", got, before)
	}
	if got := char.PseudoStats.HealingDealtMultiplier; got != healing*healingDone {
		t.Errorf("the infusion multiplies healing dealt by %v, want the game files' %v", got/healing, healingDone)
	}

	aura.Deactivate(sim)
	for _, school := range magicSchools {
		if got := char.PseudoStats.SchoolDamageDealtMultiplier[school]; got != 1 {
			t.Errorf("school %d still deals %v times the damage once the infusion expired", school, got)
		}
	}
	if char.PseudoStats.HealingDealtMultiplier != healing {
		t.Error("the infusion left part of itself behind when it expired")
	}
}

// Mana Tide's aura states mana per tick, which reaches the sim as the mana per
// 5 seconds it is worth. The totem cast states how long it stands.
func TestGeneratedManaTideTotemRestoresItsMana(t *testing.T) {
	sim := setupFakeSimWithBuffs(&proto.RaidBuffs{}, &proto.PartyBuffs{ManaTideTotems: 1}, &proto.IndividualBuffs{})
	char := sim.Raid.Parties[0].Players[0].GetCharacter()

	aura := char.GetAura("Mana Tide Totem (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Mana Tide Totem (External)", auraLabels(char))
	}
	if want := rowDuration(t, 1325256); aura.Duration != want {
		t.Errorf("the totem stands for %v, want the cast's %v", aura.Duration, want)
	}
	tick := rowEffect(t, 1325257, dbcenums.A_PERIODIC_ENERGIZE)
	mp5 := rowAmount(t, 1325257, dbcenums.A_PERIODIC_ENERGIZE) * 5000 / float64(tick.PeriodMs)

	before := char.GetStats()[stats.MP5]
	aura.Activate(sim)
	if got := char.GetStats()[stats.MP5] - before; got != mp5 {
		t.Errorf("the totem applied %v MP5, want the %v per %v the game files state as %v",
			got, tick.Average(), tick.Period(), mp5)
	}
}

// A buff that is not simply up is not part of the stats the character sheet is
// measured with: the cooldowns and Flametongue Totem.
func TestGeneratedDrivenBuffsAreNotBuildPhaseAuras(t *testing.T) {
	for _, tc := range []struct {
		raid       *proto.RaidBuffs
		party      *proto.PartyBuffs
		individual *proto.IndividualBuffs
		labels     []string
	}{
		{
			raid:       &proto.RaidBuffs{FlametongueTotem: true},
			party:      &proto.PartyBuffs{ManaTideTotems: 1},
			individual: &proto.IndividualBuffs{Innervates: 1, PowerInfusions: 1},
			labels: []string{
				"Innervates (External)", "Power Infusions (External)", "Mana Tide Totem (External)",
				"Flametongue Totem (External)",
			},
		},
	} {
		sim := setupFakeSimWithBuffs(tc.raid, tc.party, tc.individual)
		char := sim.Raid.Parties[0].Players[0].GetCharacter()

		for _, label := range tc.labels {
			aura := char.GetAura(label)
			if aura == nil {
				t.Fatalf("no aura is labelled %q; the unit has %v", label, auraLabels(char))
			}
			if aura.BuildPhase != core.CharacterBuildPhaseNone {
				t.Errorf("%s is measured in build phase %v, want none of them", label, aura.BuildPhase)
			}
		}
	}
}

// Stoneskin takes a flat amount off every physical hit, and Guardian Totems raises it.
func TestGeneratedStoneskinTotemTakesTheTalentedValue(t *testing.T) {
	untalented := rowAmount(t, 10405, dbcenums.A_MOD_DAMAGE_TAKEN)
	if got := buffs.StoneskinTotemValue(0); got != untalented {
		t.Errorf("untalented Stoneskin is worth %v, want the game files' %v", got, untalented)
	}
	talented := buffs.StoneskinTotemValue(2)
	if untalented >= 0 || talented >= untalented {
		t.Errorf("Stoneskin is worth %v untalented and %v with 2/2 Guardian Totems, want a reduction the talent makes larger",
			untalented, talented)
	}

	char := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(char, &proto.RaidBuffs{},
		&proto.PartyBuffs{StoneskinTotem: proto.TristateEffect_TristateEffectImproved}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)

	aura := char.GetAura("Stoneskin Totem (External)")
	if aura == nil {
		t.Fatalf("no aura is labelled %q; the unit has %v", "Stoneskin Totem (External)", auraLabels(char))
	}
	if got := char.PseudoStats.BonusPhysicalDamageTaken; got != talented {
		t.Errorf("the talented totem applied %v physical damage taken, want %v", got, talented)
	}
}

// Furious Howl does not stack with Battle Shout: the two share one category, and the stronger shout
// is the one that applies. The howl's amount gains per level past its BaseLevel, floored.
func TestGeneratedFuriousHowlDoesNotStackWithBattleShout(t *testing.T) {
	howl := levelScaledFloor(rowEffect(t, 24597, dbcenums.A_MOD_ATTACK_POWER))
	if howl == 0 {
		t.Fatal("Furious Howl states no attack power")
	}
	if got := buffs.FuriousHowlValue(0); got != howl {
		t.Fatalf("Furious Howl is worth %v attack power, want the game files' amount at the character's level, floored to %v",
			got, howl)
	}

	howlOnly := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(howlOnly, &proto.RaidBuffs{FuriousHowl: true}, &proto.PartyBuffs{}, &proto.IndividualBuffs{})
	howlOnly.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)
	if got := howlOnly.GetStats()[stats.AttackPower]; got != howl {
		t.Errorf("Furious Howl alone applied %v attack power, want %v", got, howl)
	}

	char := core.NewGeneratedBuffTestCharacter()
	core.ApplyBuffEffects(char, &proto.RaidBuffs{BattleShout: 1, FuriousHowl: true},
		&proto.PartyBuffs{}, &proto.IndividualBuffs{})
	char.ApplyBuildPhaseAuras(core.CharacterBuildPhaseBuffs)
	if got, want := char.GetStats()[stats.AttackPower], max(battleShout(t), howl); got != want {
		t.Errorf("attack power is %v under both shouts, want the stronger one's %v alone", got, want)
	}
}

// The stats a character with 100 of each primary stat ends up with under the buffs each set ticks.
func campBuffStats(sets ...func(raid *proto.RaidBuffs, individual *proto.IndividualBuffs)) stats.Stats {
	raid, individual := &proto.RaidBuffs{}, &proto.IndividualBuffs{}
	for _, set := range sets {
		set(raid, individual)
	}
	char := core.NewGeneratedBuffTestCharacter()
	char.SetStats(stats.Stats{
		stats.Strength: 100, stats.Agility: 100, stats.Stamina: 100, stats.Intellect: 100, stats.Spirit: 100,
	})
	core.ApplyBuffEffects(char, raid, &proto.PartyBuffs{}, individual)
	measureGeneratedBuffStats(char)
	return char.GetStats()
}

// Each camp buff and the raid buff granting the same stats count once: the stronger of the two.
func TestCampBuffsDoNotStackWithTheRaidBuffOfTheirStats(t *testing.T) {
	primary := []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit}
	for _, tc := range []struct {
		name       string
		camp, raid func(raid *proto.RaidBuffs, individual *proto.IndividualBuffs)
		stats      []stats.Stat
	}{
		{
			name:  "Lodestone and Greater Blessing of Might",
			camp:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampLodestone = true },
			raid:  func(_ *proto.RaidBuffs, i *proto.IndividualBuffs) { i.GreaterBlessingOfMight = 1 },
			stats: []stats.Stat{stats.AttackPower},
		},
		{
			name:  "First Aid Kit and Power Word: Fortitude",
			camp:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampFirstAidKit = true },
			raid:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.PowerWordFortitude = true },
			stats: []stats.Stat{stats.Stamina},
		},
		{
			name:  "Enchanted Lute and Mark of the Wild",
			camp:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampEnchantedLute = true },
			raid:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.MarkOfTheWild = true },
			stats: append([]stats.Stat{stats.ArmorNoMods, stats.FireResistance}, primary...),
		},
		{
			name:  "Fish Bowl and Greater Blessing of Kings",
			camp:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampFishBowl = true },
			raid:  func(_ *proto.RaidBuffs, i *proto.IndividualBuffs) { i.GreaterBlessingOfKings = true },
			stats: primary,
		},
		{
			name:  "Mana Well and Greater Blessing of Wisdom",
			camp:  func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampManaWell = true },
			raid:  func(_ *proto.RaidBuffs, i *proto.IndividualBuffs) { i.GreaterBlessingOfWisdom = 1 },
			stats: []stats.Stat{stats.MP5},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			none, camp, raid, both := campBuffStats(), campBuffStats(tc.camp), campBuffStats(tc.raid), campBuffStats(tc.camp, tc.raid)
			for _, stat := range tc.stats {
				if camp[stat] == none[stat] || raid[stat] == none[stat] {
					t.Fatalf("%s is %v with no buff, %v under the camp buff and %v under the raid buff, want both to raise it",
						stat.StatName(), none[stat], camp[stat], raid[stat])
				}
				if got, want := both[stat], max(camp[stat], raid[stat]); got != want {
					t.Errorf("%s is %v under both, want the stronger buff's %v alone (camp %v, raid %v)",
						stat.StatName(), got, want, camp[stat], raid[stat])
				}
			}
		})
	}
}

// A camp buff stacks with an unpaired raid buff and with another camp buff granting the same stat.
func TestCampBuffsStackWithUnpairedBuffs(t *testing.T) {
	firstAidKit := func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampFirstAidKit = true }
	none := campBuffStats()[stats.Stamina]
	kit := campBuffStats(firstAidKit)[stats.Stamina] - none
	if kit <= 0 {
		t.Fatalf("First Aid Kit applied %v stamina, want some", kit)
	}

	for _, tc := range []struct {
		name  string
		other func(raid *proto.RaidBuffs, individual *proto.IndividualBuffs)
	}{
		{"Mark of the Wild", func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.MarkOfTheWild = true }},
		{"Enchanted Lute", func(r *proto.RaidBuffs, _ *proto.IndividualBuffs) { r.CampEnchantedLute = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := campBuffStats(tc.other)[stats.Stamina] - none
			if other <= 0 {
				t.Fatalf("%s applied %v stamina, want some", tc.name, other)
			}
			if got, want := campBuffStats(firstAidKit, tc.other)[stats.Stamina]-none, kit+other; got != want {
				t.Errorf("First Aid Kit and %s applied %v stamina, want both added up, %v", tc.name, got, want)
			}
		})
	}
}

// An owner with one true pet and one guardian, both meleeing and summoned at the pull, and a dynamic
// pet that stays away until a test enables it.
type petOwner struct {
	core.Character
	pet      *testPet
	guardian *testPet
	dynamic  *testPet
}

type testPet struct {
	core.Pet
}

// What the owner registers in Initialize, set by the test before it builds the sim.
var ownerSetup func(owner *petOwner)

func init() {
	core.RegisterAgentFactory(
		proto.Player_Hunter{},
		proto.Spec_SpecHunter,
		func(character *core.Character, _ *proto.Player, _ *proto.Raid) core.Agent {
			owner := &petOwner{Character: *character}
			owner.pet = newTestPet(owner, "True Pet", false)
			owner.guardian = newTestPet(owner, "Guardian", true)
			owner.dynamic = &testPet{Pet: core.NewPet(core.PetConfig{
				Name:  "Dynamic Pet",
				Owner: &owner.Character,
				StatInheritance: func(ownerStats stats.Stats) stats.Stats {
					return stats.Stats{stats.AttackPower: max(ownerStats[stats.Strength], ownerStats[stats.Agility])}
				},
				VersusInheritance: func(versus stats.Stats) stats.Stats {
					return stats.Stats{stats.AttackPower: versus[stats.AttackPower] / 2}
				},
				IsDynamic: true,
			})}
			owner.AddPet(owner.dynamic)
			owner.EnableAutoAttacks(owner, core.AutoAttackOptions{
				MainHand:       core.Weapon{BaseDamageMin: 10, BaseDamageMax: 20, SwingSpeed: 2, NormalizedSwingSpeed: 2},
				AutoSwingMelee: true,
			})
			return owner
		},
	)
}

func newTestPet(owner *petOwner, name string, guardian bool) *testPet {
	pet := &testPet{Pet: core.NewPet(core.PetConfig{
		Name:            name,
		Owner:           &owner.Character,
		StatInheritance: func(stats.Stats) stats.Stats { return stats.Stats{} },
		EnabledOnStart:  true,
		IsGuardian:      guardian,
	})}
	pet.EnableAutoAttacks(pet, core.AutoAttackOptions{
		MainHand:       core.Weapon{BaseDamageMin: 10, BaseDamageMax: 20, SwingSpeed: 2, NormalizedSwingSpeed: 2},
		AutoSwingMelee: true,
	})
	owner.AddPet(pet)
	return pet
}

func (c *petOwner) GetCharacter() *core.Character       { return &c.Character }
func (c *petOwner) ApplyTalents()                       {}
func (c *petOwner) Reset(_ *core.Simulation)            {}
func (c *petOwner) OnGCDReady(_ *core.Simulation)       {}
func (c *petOwner) OnEncounterStart(_ *core.Simulation) {}
func (c *petOwner) Initialize() {
	if ownerSetup != nil {
		ownerSetup(c)
	}
}

func (p *testPet) GetPet() *core.Pet                   { return &p.Pet }
func (p *testPet) Reset(_ *core.Simulation)            {}
func (p *testPet) OnEncounterStart(_ *core.Simulation) {}

func (p *testPet) ExecuteCustomRotation(_ *core.Simulation) {}

func setupPetOwnerSim(raid *proto.RaidBuffs, party *proto.PartyBuffs) (*core.Simulation, *petOwner) {
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{
			Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Owner",
					Class:     proto.Class_ClassHunter,
					Spec:      &proto.Player_Hunter{},
					Equipment: &proto.EquipmentSpec{},
				}},
				Buffs: party,
			}},
			Buffs: raid,
		},
		Encounter: &proto.Encounter{
			Targets:  []*proto.Target{{Name: "target", Level: 60}},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*petOwner)
}

// A true pet stands under its owner's totems with the owner's exclusivity, except those whose aura
// only a player can carry. A guardian stands under none of them.
func TestTruePetsStandUnderTheOwnersTotems(t *testing.T) {
	const trainerEarth, trainerAir = "Strength of Earth Totem Rank 4 (External)", "Grace of Air Totem Rank 2 (External)"
	const bookEarth, bookAir = "Strength of Earth Totem Rank 5 (External)", "Grace of Air Totem Rank 3 (External)"
	for _, tc := range []struct {
		name       string
		raid       *proto.RaidBuffs
		earth, air string
	}{
		{"grace of air", &proto.RaidBuffs{StrengthOfEarthTotem: 1, GraceOfAirTotem: 1}, trainerEarth, trainerAir},
		{"book ranks", &proto.RaidBuffs{StrengthOfEarthTotem: 2, GraceOfAirTotem: 2}, bookEarth, bookAir},
		{"windfury", &proto.RaidBuffs{StrengthOfEarthTotem: 1, GraceOfAirTotem: 1, WindfuryTotem: true}, trainerEarth, trainerAir},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, owner := setupPetOwnerSim(tc.raid, &proto.PartyBuffs{ManaSpringTotem: proto.TristateEffect_TristateEffectRegular})
			pet := owner.pet

			for _, label := range []string{tc.earth, tc.air} {
				if aura := owner.GetAura(label); aura == nil || !aura.IsActive() {
					t.Fatalf("the owner's %q is %v; the owner has %v", label, aura, auraLabels(&owner.Character))
				}
			}
			if aura := pet.GetAura("Mana Spring Totem (External)"); aura == nil || !aura.IsActive() {
				t.Fatalf("the pet's Mana Spring Totem is %v; the pet has %v", aura, auraLabels(&pet.Character))
			}
			if got, want := pet.GetStats()[stats.MP5], buffs.ManaSpringTotemValue(0); got != want {
				t.Errorf("the pet has %v MP5, want the totem's %v", got, want)
			}
			for _, label := range []string{tc.earth, tc.air} {
				if pet.GetAura(label) != nil {
					t.Errorf("the pet carries %q", label)
				}
			}
			if got := pet.GetStats(); got[stats.Strength] != 0 || got[stats.Agility] != 0 {
				t.Errorf("the pet has %v strength and %v agility, want none", got[stats.Strength], got[stats.Agility])
			}
			if trigger := pet.GetAura("Windfury Totem Trigger"); trigger != nil && trigger.IsActive() {
				t.Error("the pet's Windfury Totem proc is up, want it down")
			}

			for _, label := range []string{"Mana Spring Totem (External)", "Windfury Totem"} {
				if owner.guardian.GetAura(label) != nil {
					t.Errorf("the guardian carries %q", label)
				}
			}
			if got := owner.guardian.GetStats()[stats.MP5]; got != 0 {
				t.Errorf("the guardian has %v MP5, want none", got)
			}
		})
	}
}

// A pet dismissed and summoned again stands under the totem again.
func TestTruePetsStandUnderTheOwnersTotemsAfterASummon(t *testing.T) {
	sim, owner := setupPetOwnerSim(&proto.RaidBuffs{}, &proto.PartyBuffs{ManaSpringTotem: proto.TristateEffect_TristateEffectRegular})
	pet := owner.pet
	totem := pet.GetAura("Mana Spring Totem (External)")
	if totem == nil {
		t.Fatalf("the pet has %v, want Mana Spring Totem", auraLabels(&pet.Character))
	}

	pet.Disable(sim)
	if totem.IsActive() || pet.GetStats()[stats.MP5] != 0 {
		t.Errorf("the dismissed pet stands under the totem %v with %v MP5, want neither",
			totem.IsActive(), pet.GetStats()[stats.MP5])
	}
	pet.Enable(sim, pet)
	if !totem.IsActive() {
		t.Fatal("the summoned pet does not stand under the totem")
	}
	if got, want := pet.GetStats()[stats.MP5], buffs.ManaSpringTotemValue(0); got != want {
		t.Errorf("the summoned pet has %v MP5, want the totem's %v", got, want)
	}
}

// Mana Tide is up on a true pet for as long as it is up on the owner.
func TestTruePetsStandUnderTheOwnersManaTide(t *testing.T) {
	sim, owner := setupPetOwnerSim(&proto.RaidBuffs{}, &proto.PartyBuffs{ManaTideTotems: 1})
	totem := owner.GetAura("Mana Tide Totem (External)")
	petTotem := owner.pet.GetAura("Mana Tide Totem (External)")
	if totem == nil || petTotem == nil {
		t.Fatalf("the owner's Mana Tide is %v and the pet's %v, want both", totem, petTotem)
	}
	if petTotem.IsActive() {
		t.Error("the pet stands under Mana Tide before the owner does")
	}

	totem.Activate(sim)
	if !petTotem.IsActive() {
		t.Error("the owner's Mana Tide left the pet without it")
	}
	if owner.guardian.GetAura("Mana Tide Totem (External)") != nil {
		t.Error("the guardian carries Mana Tide")
	}
	totem.Deactivate(sim)
	if petTotem.IsActive() {
		t.Error("the pet keeps Mana Tide after the owner's has gone")
	}
}

// The party's Dark Inspiration is the buff's amount at the talent's rank the field states, up for the
// fight. Rank 0 puts nothing on the character.
func TestGeneratedDarkInspirationTakesTheTalentsRank(t *testing.T) {
	for rank := int32(0); rank <= 5; rank++ {
		char := core.NewGeneratedBuffTestCharacter()
		char.SetStats(stats.Stats{stats.Spirit: 1000})
		core.ApplyBuffEffects(char, &proto.RaidBuffs{}, &proto.PartyBuffs{DarkInspiration: rank}, &proto.IndividualBuffs{})
		measureGeneratedBuffStats(char)

		aura := char.GetAura("Dark Inspiration (External)")
		if rank == 0 {
			if aura != nil {
				t.Errorf("rank 0 registered %q", aura.Label)
			}
			continue
		}
		if aura == nil {
			t.Fatalf("rank %d registered no party copy: %v", rank, auraLabels(char))
		}
		if aura.Duration != core.NeverExpires {
			t.Errorf("rank %d lasts %v, want the whole fight", rank, aura.Duration)
		}
		want := math.Floor(1000 * buffs.DarkInspirationValue(rank))
		if got := char.GetStats()[stats.Spirit]; got != want {
			t.Errorf("rank %d raised 1000 Spirit to %v, want %v", rank, got, want)
		}
	}
}

func init() {
	priest.RegisterPriest()
}

// A shadow priest with priestRank points in Dark Inspiration and the pet owner in one party, under the
// party's Dark Inspiration at partyRank.
func darkInspirationParty(t *testing.T, partyRank int32, priestRank int32) (*core.Simulation, *core.Character, *petOwner) {
	t.Helper()
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{
			Parties: []*proto.Party{{
				Players: []*proto.Player{
					{
						Name:          "Priest",
						Class:         proto.Class_ClassPriest,
						Race:          proto.Race_RaceTroll,
						Equipment:     &proto.EquipmentSpec{},
						TalentsString: fmt.Sprintf("--000000000%d", priestRank),
						Spec: &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{
							Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}},
					},
					{
						Name:      "Owner",
						Class:     proto.Class_ClassHunter,
						Race:      proto.Race_RaceDwarf,
						Spec:      &proto.Player_Hunter{},
						Equipment: &proto.EquipmentSpec{},
					},
				},
				Buffs: &proto.PartyBuffs{DarkInspiration: partyRank},
			}},
		},
		Encounter: &proto.Encounter{
			Targets:  []*proto.Target{{Name: "target", Level: 60}},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()
	players := sim.Raid.Parties[0].Players
	return sim, players[0].GetCharacter(), players[1].(*petOwner)
}

// The party's copy and a priest's own bid in one category per stat, so a member has the stronger
// amount alone. The party's copy stays up throughout.
func TestGeneratedDarkInspirationAndAPriestsCopyDoNotStack(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		partyRank, priestRank int32
	}{
		{"stronger priest", 3, 5},
		{"equal bids", 5, 5},
		{"weaker priest", 5, 3},
	} {
		sim, priestChar, member := darkInspirationParty(t, tc.partyRank, tc.priestRank)
		party := member.GetAura("Dark Inspiration (External)")
		own := member.GetAura("Dark Inspiration-" + priestChar.Label)
		if party == nil || own == nil {
			t.Fatalf("%s: the member carries %v, want the party's copy and the priest's", tc.name, auraLabels(&member.Character))
		}
		if !party.IsActive() || own.IsActive() {
			t.Fatalf("%s: at the pull the party's copy is up %v and the priest's %v, want only the party's", tc.name, party.IsActive(), own.IsActive())
		}
		if len(party.ExclusiveEffects) != 1 {
			t.Fatalf("%s: the party's copy bids in %d categories, want Spirit's alone", tc.name, len(party.ExclusiveEffects))
		}
		spirit := party.ExclusiveEffects[0].Category

		party.Deactivate(sim)
		base := member.GetStat(stats.Spirit)
		if base <= 0 {
			t.Fatalf("the member has %v Spirit, which no multiplier moves", base)
		}
		party.Activate(sim)
		spiritAt := func(rank int32) float64 { return math.Floor(base * buffs.DarkInspirationValue(rank)) }
		check := func(when string, want float64, holder *core.Aura) {
			t.Helper()
			if got := member.GetStat(stats.Spirit); got != want {
				t.Errorf("%s %s: Spirit is %v, want %v", tc.name, when, got, want)
			}
			if !party.IsActive() {
				t.Errorf("%s %s: the party's copy is down", tc.name, when)
			}
			if got := spirit.GetActiveAura(); got != holder {
				label := "nothing"
				if got != nil {
					label = got.Label
				}
				t.Errorf("%s %s: %s holds the Spirit, want %q", tc.name, when, label, holder.Label)
			}
		}
		check("alone", spiritAt(tc.partyRank), party)

		own.Activate(sim)
		check("under the priest's copy", spiritAt(max(tc.priestRank, tc.partyRank)), core.Ternary(tc.priestRank > tc.partyRank, own, party))

		stepTo(t, sim, sim.CurrentTime+own.Duration+time.Millisecond)
		if own.IsActive() {
			t.Errorf("%s: the priest's copy outlasted its %v", tc.name, own.Duration)
		}
		check("after the priest's copy ends", spiritAt(tc.partyRank), party)
	}
}

// The party's Dark Inspiration and a priest's own reach the party's players, never their pets.
func TestGeneratedDarkInspirationLeavesThePetsOut(t *testing.T) {
	_, _, member := darkInspirationParty(t, 5, 5)
	carries := func(unit *core.Unit) []string {
		var labels []string
		for _, aura := range unit.GetAuras() {
			if aura.ActionID.SpellID == 1326168 {
				labels = append(labels, aura.Label)
			}
		}
		return labels
	}
	if got := carries(&member.Unit); len(got) != 2 {
		t.Fatalf("the member carries %v, want the party's copy and the priest's", got)
	}
	for _, pet := range []*testPet{member.pet, member.guardian, member.dynamic} {
		if got := carries(&pet.Unit); len(got) > 0 {
			t.Errorf("%s carries %v", pet.Label, got)
		}
	}
}

func auraLabels(char *core.Character) []string {
	labels := make([]string, 0, len(char.GetAuras()))
	for _, aura := range char.GetAuras() {
		labels = append(labels, aura.Label)
	}
	return labels
}
