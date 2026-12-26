package shared

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// Barov Peasant Caller's 18307 summons servants 11637. The tests pin the spell, so a game build that changes
// it leaves them as they are.
const (
	servantSummon   int32 = 18307
	servantCreature int32 = 11637
)

var servant = GuardianCreature{
	Name:   "Test Servant",
	Health: 0.5,
	Armor:  0.25,
	Swing:  GuardianSwing{Share: 0.5, Speed: 2.0, Variance: 0.1},
}

// A caster wearing a test trinket whose use is the pinned servant summon.
func newServantSim(t *testing.T, itemID int32, creatures map[int32]GuardianCreature) (*core.Simulation, *testCaster) {
	t.Helper()
	editRow(t, servantSummon, func(row *spelldata.Spell) {
		row.Effects[0].Misc, row.Effects[0].BasePoints, row.DurationMs = servantCreature, 3, 20000
	})
	return newOnUseSim(t, func(id int32) { NewGuardianOnUse(id, servantSummon, creatures) },
		map[int32]*proto.ItemEffect{itemID: testOnUse(servantSummon, 300000, 0, 0)})
}

// A use item builds one guardian for each creature its summon brings, numbered, at the stated shares of the creature
// numbers.
func TestNewGuardianOnUseBuildsOneGuardianPerCreatureTheSummonBrings(t *testing.T) {
	_, wearer := newServantSim(t, 993101, map[int32]GuardianCreature{servantCreature: servant})

	guardians := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))
	if len(guardians) != 3 {
		t.Fatalf("the wearer owns %d guardians, want the 3 its summon brings", len(guardians))
	}
	for i, guardian := range guardians {
		if want := fmt.Sprintf("Test Servant %d", i+1); guardian.Name != want {
			t.Errorf("guardian %d is named %q, want %q", i, guardian.Name, want)
		}
		if !guardian.IsGuardian() {
			t.Errorf("%s is not a guardian", guardian.Name)
		}
		base := guardian.GetBaseStats()
		if base[stats.Health] != 0.5*core.CreatureHealthMaxLevel || base[stats.Armor] != 0.25*core.CreatureArmorMaxLevel {
			t.Errorf("%s has %.1f health and %.1f armor, want half the creature health and a quarter of its armor", guardian.Name,
				base[stats.Health], base[stats.Armor])
		}
	}
}

// The use puts every guardian up on the wearer's target, each swinging at it, until the summon's duration runs out,
// and then rests the item's cooldown.
func TestNewGuardianOnUsePutsTheGuardiansUpOnTheTargetForTheSummonsDuration(t *testing.T) {
	sim, wearer := newServantSim(t, 993102, map[int32]GuardianCreature{servantCreature: servant})
	wearer.AutoAttacks.CancelAutoSwing(sim)
	guardians := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))
	target := wearer.CurrentTarget
	use := onUseSpell(t, wearer, 993102)

	start := sim.CurrentTime
	if !use.Cast(sim, target) {
		t.Fatal("the use did not cast")
	}
	if got := use.CD.TimeToReady(sim); got != 5*time.Minute {
		t.Errorf("the use rests %v, want the item's 5 min", got)
	}
	stepPast(t, sim, start+20*time.Second-time.Millisecond)
	for _, guardian := range guardians {
		if !guardian.IsEnabled() || guardian.CurrentTarget != target {
			t.Fatalf("%s is not up on the target 1 ms before the summon's 20 s run out", guardian.Name)
		}
		// 20 s of a 2.0 s swing, the first as it arrives.
		if swings := guardian.AutoAttacks.MHAuto().SpellMetrics[target.UnitIndex].Casts; swings < 9 || swings > 11 {
			t.Errorf("%s swung %d times in 20 s, want one every 2.0 s", guardian.Name, swings)
		}
	}
	stepPast(t, sim, start+20*time.Second)
	for _, guardian := range guardians {
		if guardian.IsEnabled() {
			t.Errorf("%s is still up as the summon's 20 s run out", guardian.Name)
		}
	}
}

// The use's buff lasts the summon's 20 s and is up exactly while the guardians are.
func TestNewGuardianOnUseHoldsABuffForAsLongAsTheGuardiansAreUp(t *testing.T) {
	sim, wearer := newServantSim(t, 993110, map[int32]GuardianCreature{servantCreature: servant})
	wearer.AutoAttacks.CancelAutoSwing(sim)
	guardians := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))
	use := onUseSpell(t, wearer, 993110)
	buff := use.RelatedSelfBuff
	if buff == nil {
		t.Fatal("the use has no related self buff")
	}
	if buff.Duration != 20*time.Second || buff.ActionID != (core.ActionID{SpellID: servantSummon}) {
		t.Errorf("the use's buff is %s for %v, want the summon's 18307 for its 20 s", buff.ActionID, buff.Duration)
	}

	start := sim.CurrentTime
	use.Cast(sim, wearer.CurrentTarget)
	stepPast(t, sim, start+20*time.Second-time.Millisecond)
	if !buff.IsActive() || !guardians[0].IsEnabled() {
		t.Errorf("1 ms before the summon's 20 s run out, the buff is up %v and the guardian %v, want both up",
			buff.IsActive(), guardians[0].IsEnabled())
	}
	stepPast(t, sim, start+20*time.Second)
	if buff.IsActive() || guardians[0].IsEnabled() {
		t.Errorf("as the summon's 20 s run out, the buff is up %v and the guardian %v, want both gone",
			buff.IsActive(), guardians[0].IsEnabled())
	}
}

// Barov Peasant Caller's two summons, 18307 and 18308, share their name, and a wearer of both holds a buff for each.
func TestNewGuardianOnUseKeepsTheBuffsOfSummonsThatShareANameApart(t *testing.T) {
	const otherSummon, otherCreature int32 = 18308, 11636
	for summon, creature := range map[int32]int32{servantSummon: servantCreature, otherSummon: otherCreature} {
		editRow(t, summon, func(row *spelldata.Spell) {
			row.Name, row.Effects[0].Misc, row.Effects[0].BasePoints, row.DurationMs = "Death by Peasant", creature, 3, 20000
		})
	}
	creatures := map[int32]GuardianCreature{servantCreature: servant, otherCreature: servant}
	sim, wearer := newOnUseSim(t, func(id int32) {
		NewGuardianOnUse(id, map[int32]int32{993111: servantSummon, 993112: otherSummon}[id], creatures)
	}, map[int32]*proto.ItemEffect{993111: testOnUse(servantSummon, 300000, 0, 0), 993112: testOnUse(otherSummon, 300000, 0, 0)})
	wearer.AutoAttacks.CancelAutoSwing(sim)

	first, second := onUseSpell(t, wearer, 993111).RelatedSelfBuff, onUseSpell(t, wearer, 993112)
	second.Cast(sim, wearer.CurrentTarget)
	if first == nil || second.RelatedSelfBuff == nil || first == second.RelatedSelfBuff {
		t.Fatal("the two uses do not each have a buff of their own")
	}
	if first.IsActive() || !second.RelatedSelfBuff.IsActive() {
		t.Errorf("after the 18308 use, its buff is up %v and 18307's %v, want only its own up",
			second.RelatedSelfBuff.IsActive(), first.IsActive())
	}
}

// A use item whose creature has no measurement registers neither the use nor a guardian, and keeps only its stats.
func TestNewGuardianOnUseRegistersNothingForAnUnmeasuredCreature(t *testing.T) {
	_, wearer := newServantSim(t, 993103, map[int32]GuardianCreature{})

	if spell := wearer.GetSpell(core.ActionID{ItemID: 993103}); spell != nil {
		t.Error("an unmeasured creature's item registered its use")
	}
	if guardians := Guardians(&wearer.Character, spelldata.MustFind(servantSummon)); len(guardians) != 0 {
		t.Errorf("an unmeasured creature's item built %d guardians, want none", len(guardians))
	}
}

// A guardian whose summon puts it beside its owner comes up as far from the target as the owner stands and walks
// in to melee range at its run speed, swinging only once it is there.
func TestNewGuardianOnUsePutsTheGuardiansUpBesideTheOwnerAndWalksThemIn(t *testing.T) {
	sim, wearer := newServantSim(t, 993104, map[int32]GuardianCreature{servantCreature: servant})
	wearer.AutoAttacks.CancelAutoSwing(sim)
	wearer.StandAt(sim, 30)
	guardian := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))[0]
	target := wearer.CurrentTarget

	start := sim.CurrentTime
	onUseSpell(t, wearer, 993104).Cast(sim, target)
	if guardian.DistanceTo(guardian.CurrentTarget) != 30 {
		t.Fatalf("%s comes up %.1f yd from the target, want the owner's 30", guardian.Name, guardian.DistanceTo(guardian.CurrentTarget))
	}
	if speed := guardian.GetMovementSpeed(); speed != 7 {
		t.Errorf("%s walks at %.2f yd/s, want 7", guardian.Name, speed)
	}
	arrival := start + core.DurationFromSeconds((30-core.MaxMeleeRange)/guardian.GetMovementSpeed())
	stepPast(t, sim, arrival-100*time.Millisecond)
	if swings := guardian.AutoAttacks.MHAuto().SpellMetrics[target.UnitIndex].Casts; swings != 0 {
		t.Errorf("%s swung %d times before it reached melee range", guardian.Name, swings)
	}
	stepPast(t, sim, arrival+time.Second)
	if guardian.DistanceTo(guardian.CurrentTarget) > core.MaxMeleeRange {
		t.Errorf("%s stands %.1f yd from the target a second after it should have arrived", guardian.Name, guardian.DistanceTo(guardian.CurrentTarget))
	}
	if swings := guardian.AutoAttacks.MHAuto().SpellMetrics[target.UnitIndex].Casts; swings == 0 {
		t.Errorf("%s has not swung a second after it reached melee range", guardian.Name)
	}
}

// A guardian whose summon puts it at the target comes up in melee range however far its owner stands.
func TestNewGuardianOnUsePutsAGuardianSummonedAtTheTargetInMeleeRange(t *testing.T) {
	editRow(t, servantSummon, func(row *spelldata.Spell) {
		row.Effects[0].Target[0] = dbcenums.TARGET_DEST_TARGET_RANDOM
	})
	sim, wearer := newServantSim(t, 993105, map[int32]GuardianCreature{servantCreature: servant})
	wearer.AutoAttacks.CancelAutoSwing(sim)
	wearer.StandAt(sim, 30)
	guardian := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))[0]

	onUseSpell(t, wearer, 993105).Cast(sim, wearer.CurrentTarget)
	if guardian.DistanceTo(guardian.CurrentTarget) > core.MaxMeleeRange {
		t.Errorf("%s comes up %.1f yd from the target, want melee range", guardian.Name, guardian.DistanceTo(guardian.CurrentTarget))
	}
}

// A creature with a level of its own takes the creature numbers for that level, whatever its owner's.
func TestGuardianCreatureWithALevelTakesThatLevelsCreatureNumbers(t *testing.T) {
	leveled := servant
	leveled.Level = 57
	_, wearer := newServantSim(t, 993106, map[int32]GuardianCreature{servantCreature: leveled})
	guardian := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))[0]
	level57 := core.CreatureStatsByLevel[57]

	base := guardian.GetBaseStats()
	if base[stats.Health] != 0.5*level57.Health || base[stats.Armor] != 0.25*level57.Armor {
		t.Errorf("%s has %.1f health and %.1f armor, want half the level 57 creature health and a quarter of its armor",
			guardian.Name, base[stats.Health], base[stats.Armor])
	}
	if want := 0.5 * level57.AutoAttackDps * 2.0 * 1.1; math.Abs(guardian.AutoAttacks.MH().BaseDamageMax-want) > 1e-9 {
		t.Errorf("%s swings up to %.2f, want half of 2 s of the level 57 creature dps plus 10%%, %.2f",
			guardian.Name, guardian.AutoAttacks.MH().BaseDamageMax, want)
	}
}

// A creature with glancing blows of its own glances 2% of its landed swings for each point of defense the level 60
// target has over its skill, and a glancing blow takes the damage range of the nearest level listed below the target's.
func TestGuardianGlanceSetsTheChanceFromSkillAndTheDamageFromTheTargetsLevel(t *testing.T) {
	glancing := servant
	glancing.Swing.Glance = &GuardianGlance{Skill: 280, Damage: map[int32][2]float64{58: {0.5, 0.6}, 61: {0.1, 0.2}}}
	_, wearer := newServantSim(t, 993107, map[int32]GuardianCreature{servantCreature: glancing})
	guardian := Guardians(&wearer.Character, spelldata.MustFind(servantSummon))[0]

	hand := guardian.AttackTables[wearer.CurrentTarget.UnitIndex].MH
	if math.Abs(hand.BaseGlanceChance-0.4) > 1e-9 {
		t.Errorf("%s glances %.2f against level 60, want 2%% for each of the 20 defense over its 280 skill, 0.40",
			guardian.Name, hand.BaseGlanceChance)
	}
	if hand.GlanceMultiplierMin != 0.5 || hand.GlanceMultiplierMax != 0.6 {
		t.Errorf("%s's glancing blows deal %.2f to %.2f of a hit against level 60, want level 58's 0.5 to 0.6",
			guardian.Name, hand.GlanceMultiplierMin, hand.GlanceMultiplierMax)
	}
}

// Gnomish Battle Chicken's summon of creature 8836, and the chicken's Battle Squawk, which targets the master, and
// Chicken Fury.
const (
	chickenSummon   int32 = 13166
	chickenCreature int32 = 8836
	chickenSquawk   int32 = 23060
	chickenFury     int32 = 13168
)

// A caster wearing a test trinket whose use is the pinned chicken summon, 800 base points on SummonProperties 6866
// for 90 s, with a test creature that casts Battle Squawk once as it comes up and Chicken Fury every 15 to 20 s
// from then.
func newChickenSim(t *testing.T, itemID int32) (*core.Simulation, *testCaster, *Guardian) {
	t.Helper()
	return newChickenSimCasting(t, itemID, []GuardianCast{
		{FirstLabel: "Test Squawk", Config: GuardianBuff(chickenSquawk)},
		{WaitMin: 15 * time.Second, WaitMax: 20 * time.Second, FirstLabel: "Test Fury", WaitLabel: "Test Fury Wait",
			Config: GuardianBuff(chickenFury)},
	})
}

func newChickenSimCasting(t *testing.T, itemID int32, casts []GuardianCast) (*core.Simulation, *testCaster, *Guardian) {
	t.Helper()
	editRow(t, chickenSummon, func(row *spelldata.Spell) {
		row.Effects[0].Misc, row.Effects[0].Misc2, row.Effects[0].BasePoints = chickenCreature, 6866, 800
		row.DurationMs = 90000
	})
	chicken := GuardianCreature{
		Name:  "Test Chicken",
		Armor: 1,
		Swing: GuardianSwing{Damage: 1, Speed: 2.0},
		Casts: casts,
	}
	sim, wearer := newOnUseSim(t, func(id int32) {
		NewGuardianOnUse(id, chickenSummon, map[int32]GuardianCreature{chickenCreature: chicken})
	}, map[int32]*proto.ItemEffect{itemID: testOnUse(chickenSummon, 1800000, 0, 0)})
	wearer.AutoAttacks.CancelAutoSwing(sim)
	guardians := Guardians(&wearer.Character, spelldata.MustFind(chickenSummon))
	if len(guardians) != 1 {
		t.Fatalf("the wearer owns %d chickens, want the 1 a summon on SummonProperties 6866 brings", len(guardians))
	}
	return sim, wearer, guardians[0]
}

// A summon on SummonProperties 6866 puts up one creature with its 800 base points as health, which swings for its
// flat damage at every level.
func TestGuardianOnHealthSummonPropertiesIsOneGuardianWithTheBasePointsAsHealth(t *testing.T) {
	_, _, chicken := newChickenSim(t, 993108)

	if health := chicken.GetBaseStats()[stats.Health]; health != 800 {
		t.Errorf("the chicken has %v health, want the summon's 800 base points", health)
	}
	if mh := chicken.AutoAttacks.MH(); mh.BaseDamageMin != 1 || mh.BaseDamageMax != 1 {
		t.Errorf("the chicken swings for %v to %v, want its flat 1", mh.BaseDamageMin, mh.BaseDamageMax)
	}
}

// Battle Squawk 23060 lands once on the chicken and its owner, who keeps it for its whole duration. Chicken Fury 13168
// lands again and again on the chicken alone, with its attack speed and flat physical damage.
func TestGuardianBuffLandsOnTheGuardianAndOnTheMasterItsSpellTargets(t *testing.T) {
	squawk, fury := spelldata.MustFind(chickenSquawk), spelldata.MustFind(chickenFury)
	squawkSpeed := percentMultiplier(t, squawk.FirstAura(dbcenums.A_MOD_MELEE_HASTE_3))
	furySpeed := percentMultiplier(t, fury.FirstAura(dbcenums.A_MOD_MELEE_HASTE_3))
	furyDamage := fury.FirstAura(dbcenums.A_MOD_DAMAGE_DONE).BaseValue()
	needAmount(t, "13168's damage done", furyDamage)
	sim, wearer, chicken := newChickenSim(t, 993109)
	target := wearer.CurrentTarget
	ownerSpeed := wearer.PseudoStats.MeleeSpeedMultiplier

	start := sim.CurrentTime
	onUseSpell(t, wearer, 993109).Cast(sim, target)
	stepPast(t, sim, start+time.Second)
	if got, want := chicken.PseudoStats.MeleeSpeedMultiplier, squawkSpeed*furySpeed; math.Abs(got-want) > 1e-9 {
		t.Errorf("the chicken attacks %.4f times as fast under both spells, want %.4f", got, want)
	}
	if got := chicken.GetStat(stats.PhysicalDamage); got != furyDamage {
		t.Errorf("the chicken adds %v physical damage under Chicken Fury, want %v", got, furyDamage)
	}
	if got, want := wearer.PseudoStats.MeleeSpeedMultiplier, ownerSpeed*squawkSpeed; math.Abs(got-want) > 1e-9 {
		t.Errorf("the owner attacks %.4f times as fast under Battle Squawk, want %.4f", got, want)
	}
	if wearer.GetAuraByID(core.ActionID{SpellID: chickenFury}) != nil {
		t.Error("the owner has a Chicken Fury aura, which targets the chicken alone")
	}

	stepPast(t, sim, start+90*time.Second+time.Millisecond)
	if chicken.IsEnabled() {
		t.Fatal("the chicken is still up after the summon's 90 s")
	}
	if casts := chicken.GetSpell(core.ActionID{SpellID: chickenSquawk}).SpellMetrics[target.UnitIndex].Casts; casts != 1 {
		t.Errorf("the chicken cast Battle Squawk %d times in one summon, want once", casts)
	}
	if casts := chicken.GetSpell(core.ActionID{SpellID: chickenFury}).SpellMetrics[target.UnitIndex].Casts; casts < 2 {
		t.Errorf("the chicken cast Chicken Fury %d times in one summon, want it again every 15 to 20 s", casts)
	}
	aura := wearer.GetAuraByID(core.ActionID{SpellID: chickenSquawk})
	if aura == nil || !aura.IsActive() || aura.ExpiresAt()-aura.StartedAt() != squawk.Duration() {
		t.Errorf("the owner does not keep Battle Squawk for the spell's %v after the chicken is gone", squawk.Duration())
	}
}

// A cast's first comes between FirstMin and FirstMax after the summon, never sooner, here Chicken Fury 13168's.
func TestGuardianCastHoldsItsFirstCastBackUntilFirstMin(t *testing.T) {
	sim, wearer, chicken := newChickenSimCasting(t, 993113, []GuardianCast{{
		FirstMin:   10 * time.Second,
		FirstMax:   10*time.Second + 100*time.Millisecond,
		FirstLabel: "Test Fury",
		Config:     GuardianBuff(chickenFury),
	}})
	target := wearer.CurrentTarget
	casts := func() int32 {
		return chicken.GetSpell(core.ActionID{SpellID: chickenFury}).SpellMetrics[target.UnitIndex].Casts
	}

	start := sim.CurrentTime
	onUseSpell(t, wearer, 993113).Cast(sim, target)
	stepPast(t, sim, start+10*time.Second-time.Millisecond)
	if got := casts(); got != 0 {
		t.Errorf("the chicken cast Chicken Fury %d times before FirstMin, want none", got)
	}
	stepPast(t, sim, start+11*time.Second)
	if got := casts(); got != 1 {
		t.Errorf("the chicken cast Chicken Fury %d times by FirstMax, want once", got)
	}
}
