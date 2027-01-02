//go:build with_db

package forever_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common/forever"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/core/testagent"
)

func init() {
	forever.RegisterAllItemGuardians()
}

func trinketWarrior(t *testing.T, trinketID int32) (*core.Simulation, *core.Character) {
	t.Helper()
	return trinketWarriorWielding(t, trinketID, 0, 0)
}

func trinketWarriorWielding(t *testing.T, trinketID int32, mainHand int32, neck int32) (*core.Simulation, *core.Character) {
	t.Helper()
	return trinketWarriorFacing(t, trinketID, mainHand, neck, proto.MobType_MobTypeUnknown)
}

func trinketWarriorFacing(t *testing.T, trinketID int32, mainHand int32, neck int32, mobType proto.MobType, areas ...proto.AreaType) (*core.Simulation, *core.Character) {
	t.Helper()
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{
		Players: []*proto.Player{{
			Name: "Wearer", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
				ClassOptions: &proto.WarriorOptions{DefaultStance: proto.WarriorStance_WarriorStanceBerserker}}}},
			Equipment:   setPieces(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: trinketID, proto.ItemSlot_ItemSlotMainHand: mainHand, proto.ItemSlot_ItemSlotNeck: neck}),
			Consumables: &proto.ConsumesSpec{},
			Buffs:       &proto.IndividualBuffs{},
			Rotation:    &proto.APLRotation{},
		}},
		Buffs: &proto.PartyBuffs{},
	}}}, &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60, MobType: mobType}}, Duration: 180, AreaTypes: areas})
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// Seal of the Dawn 13209, Rune of the Dawn 19812, Counterattack Lodestone 18537 and Royal Seal of
// Eldre'Thalas 18467 fold their equip spells' bonus against a mob type into their stats, and the sim adds
// each bonus once, to the attack table of a target of that mob type alone.
func TestTrinketsGrantTheirBonusAgainstTheirMobTypeAlone(t *testing.T) {
	seal, rune := spelldata.MustFind(23930), spelldata.MustFind(24198)
	lodestone, royalSeal := spelldata.MustFind(1318938), spelldata.MustFind(1318479)
	for _, c := range []struct {
		item    int32
		against proto.MobType
		want    stats.Stats
	}{
		{13209, proto.MobType_MobTypeUndead, stats.Stats{stats.AttackPower: seal.EffectN(1).Average(), stats.RangedAttackPower: seal.EffectN(2).Average()}},
		{19812, proto.MobType_MobTypeUndead, stats.Stats{stats.SpellDamage: rune.EffectN(1).Average()}},
		{18537, proto.MobType_MobTypeMechanical, stats.Stats{stats.AttackPower: lodestone.EffectN(3).Average(), stats.RangedAttackPower: lodestone.EffectN(4).Average()}},
		{18467, proto.MobType_MobTypeDemon, stats.Stats{stats.SpellDamage: royalSeal.EffectN(3).Average()}},
	} {
		_, against := trinketWarriorFacing(t, c.item, 0, 0, c.against)
		if got := bonusAgainstTarget(against); got != c.want || c.want == (stats.Stats{}) {
			t.Errorf("%d: the bonus against %v is %v, want the row's %v", c.item, c.against, got, c.want)
		}
		_, againstBeasts := trinketWarriorFacing(t, c.item, 0, 0, proto.MobType_MobTypeBeast)
		if got := bonusAgainstTarget(againstBeasts); got != (stats.Stats{}) {
			t.Errorf("%d: the bonus against Beasts is %v, want none", c.item, got)
		}
	}
}

// Draconic Infused Emblem 22268's buff 1318930 adds its spell damage a second time against Dragonkin
// while it is up, and nothing against other targets.
func TestDraconicInfusedEmblemBuffGrantsSpellDamageAgainstDragonkin(t *testing.T) {
	row := spelldata.MustFind(1318930)
	for _, c := range []struct {
		against proto.MobType
		want    stats.Stats
	}{
		{proto.MobType_MobTypeDragonkin, stats.Stats{stats.SpellDamage: row.EffectN(3).Average()}},
		{proto.MobType_MobTypeBeast, stats.Stats{}},
	} {
		sim, character := trinketWarriorFacing(t, 22268, 0, 0, c.against)
		buff := character.GetAuraByID(core.ActionID{SpellID: 1318930})
		if buff == nil {
			t.Fatal("22268 registers no 1318930")
		}
		if got := bonusAgainstTarget(character); got != (stats.Stats{}) {
			t.Errorf("against %v the bonus before the buff is %v, want none", c.against, got)
		}
		buff.Activate(sim)
		if got := bonusAgainstTarget(character); got != c.want {
			t.Errorf("against %v the bonus with the buff up is %v, want %v", c.against, got, c.want)
		}
		buff.Deactivate(sim)
		if got := bonusAgainstTarget(character); got != (stats.Stats{}) {
			t.Errorf("against %v the bonus after the buff is %v, want none", c.against, got)
		}

		// The stats sheet lists the buff's stats under the item whether or not the buff is up.
		playerStats := &proto.PlayerStats{}
		character.FillPlayerStats(playerStats)
		if sheet := playerStats.VersusEffects; len(sheet) != 1 || sheet[0].Kind != proto.VersusEffectKind_VersusEffectKindStats ||
			sheet[0].ItemId != 22268 || !slices.Equal(sheet[0].MobTypes, []proto.MobType{proto.MobType_MobTypeDragonkin}) ||
			stats.FromUnitStatsProto(sheet[0].UnitStats)[stats.SpellDamage] != row.EffectN(3).Average() {
			t.Errorf("the stats sheet lists %v, want 22268's %v spell damage against Dragonkin", sheet, row.EffectN(3).Average())
		}
	}
}

func stepTo(t *testing.T, sim *core.Simulation, until time.Duration) {
	t.Helper()
	reached := false
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: until, OnAction: func(*core.Simulation) { reached = true }}))
	for steps := 0; !reached; steps++ {
		if steps > 10000 {
			t.Fatalf("the sim did not reach %v", until)
		}
		sim.Step()
	}
}

func stepWhile(t *testing.T, sim *core.Simulation, cond func() bool) {
	t.Helper()
	for steps := 0; cond(); steps++ {
		if steps > 1000 {
			t.Fatal("the sim did not get there in 1000 steps")
		}
		sim.Step()
	}
}

// Uses the item and returns its spell, after checking the major cooldown it is filed under and the
// cooldowns its on-use effect states.
func useTrinket(t *testing.T, sim *core.Simulation, character *core.Character, itemID int32, cdType core.CooldownType,
	cooldown time.Duration, category int32, categoryCooldown time.Duration) *core.Spell {
	t.Helper()
	spell := character.GetSpell(core.ActionID{ItemID: itemID})
	if spell == nil {
		t.Fatalf("%d registers no on-use spell", itemID)
	}
	mcd := character.GetMajorCooldown(spell.ActionID)
	if mcd == nil || mcd.Type != cdType {
		t.Errorf("%d's major cooldown is %v, want type %v", itemID, mcd, cdType)
	}
	if spell.CD.Duration != cooldown {
		t.Errorf("%d's cooldown is %v, want %v", itemID, spell.CD.Duration, cooldown)
	}
	if category == 0 && spell.SharedCD.Timer != nil {
		t.Errorf("%d shares a cooldown, want none", itemID)
	}
	if category != 0 && (spell.SharedCD.Timer != character.GetOrInitSpellCategoryTimer(category) || spell.SharedCD.Duration != categoryCooldown) {
		t.Errorf("%d shares %v on another timer than category %d's, want %v on it", itemID, spell.SharedCD.Duration, category, categoryCooldown)
	}
	if !spell.Cast(sim, character.CurrentTarget) {
		t.Fatalf("%d could not be used", itemID)
	}
	return spell
}

// Uses the item, checking it against the cooldown, category and category cooldown its db entry's
// on-use effect states.
func useTrinketAsEntryStates(t *testing.T, sim *core.Simulation, character *core.Character, itemID int32, cdType core.CooldownType) *core.Spell {
	t.Helper()
	for _, effect := range core.GetItemByID(itemID).ItemEffects {
		onUse := effect.GetOnUse()
		if onUse == nil {
			continue
		}
		if onUse.CategoryId <= 0 {
			return useTrinket(t, sim, character, itemID, cdType, core.DurationFromMillis(onUse.CooldownMs), 0, 0)
		}
		categoryCooldown := onUse.CategoryCooldownMs
		if categoryCooldown <= 0 {
			categoryCooldown = effect.EffectDurationMs
		}
		return useTrinket(t, sim, character, itemID, cdType, core.DurationFromMillis(onUse.CooldownMs),
			onUse.CategoryId, core.DurationFromMillis(categoryCooldown))
	}
	t.Fatalf("%d's entry states no on-use effect", itemID)
	return nil
}

// Aegis of Preservation 19345's on-use 23780, while it runs, heals the wearer 23781's amount on each
// melee or ranged hit taken, read from the generated stat on-use.
func TestAegisOfPreservationHealsOnHitsTakenWhileItRuns(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassPriest, proto.ItemSlot_ItemSlotTrinket1, 19345)
	character.RemoveHealth(sim, character.MaxHealth()/2)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -character.GetStat(stats.SpellCritPercent)})
	enemy := sim.Encounter.ActiveTargetUnits[0]
	amount := spelldata.MustFind(23781).ProcHealEffect().Average()

	use := useTrinketAsEntryStates(t, sim, character, 19345, core.CooldownTypeSurvival)
	heal := character.GetSpell(core.ActionID{SpellID: 23781})
	if heal == nil {
		t.Fatal("19345's buff carries no heal proc")
	}

	takeHit(t, sim, character, meleeSwing(enemy))
	takeHit(t, sim, character, rangedShot(enemy))
	takeHit(t, sim, character, fireSpell(enemy))
	if got := heal.SpellMetrics[character.UnitIndex]; got.Casts != 2 || amount <= 0 || got.TotalHealing != 2*amount {
		t.Errorf("a melee, a ranged and a spell hit taken cast the heal %d times for %v, want twice for the row's %v", got.Casts, got.TotalHealing, amount)
	}

	stepTo(t, sim, use.RelatedSelfBuff.ExpiresAt()+time.Millisecond)
	takeHit(t, sim, character, meleeSwing(enemy))
	if got := heal.SpellMetrics[character.UnitIndex].Casts; got != 2 {
		t.Errorf("a melee hit taken after the buff ran out left the heal at %d casts, want 2 still", got)
	}
}

func gained(character *core.Character, before stats.Stats, stat stats.Stat) float64 {
	return character.GetStat(stat) - before[stat]
}

func statNear(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func meleeSwing(unit *core.Unit) *core.Spell {
	return &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, SpellSchool: core.SpellSchoolPhysical, Unit: unit}
}

// The damage shield spell a spell registers on the character, and the amount the spell deals per hit.
func damageShield(t *testing.T, character *core.Character, rowID int32) (*core.Spell, float64) {
	t.Helper()
	var amount float64
	for _, effect := range spelldata.ItemAuraDamageShields(spelldata.MustFind(rowID)) {
		amount += effect.Average()
	}
	shield := character.GetSpell(core.ActionID{SpellID: rowID, Tag: 2})
	if shield == nil || amount <= 0 {
		t.Fatalf("%d registers no damage shield", rowID)
	}
	return shield, amount
}

func rangedShot(unit *core.Unit) *core.Spell {
	return &core.Spell{ProcMask: core.ProcMaskRangedAuto, SpellSchool: core.SpellSchoolPhysical, Unit: unit}
}

func fireSpell(unit *core.Unit) *core.Spell {
	return &core.Spell{ProcMask: core.ProcMaskSpellDamage, SpellSchool: core.SpellSchoolFire, DefenseType: core.DefenseTypeMagic, Unit: unit}
}

func healSpell(unit *core.Unit) *core.Spell {
	return &core.Spell{ProcMask: core.ProcMaskSpellHealing, SpellSchool: core.SpellSchoolHoly, DefenseType: core.DefenseTypeMagic, Unit: unit}
}

// A landed heal on the character, and the spell batch window the listener resolves after.
func dealHeal(t *testing.T, sim *core.Simulation, character *core.Character, spell *core.Spell) {
	t.Helper()
	character.OnHealDealt(sim, spell, &core.SpellResult{Target: &character.Unit, Outcome: core.OutcomeHit, Damage: 100})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

// A landed hit taken, and the spell batch window the listener resolves after.
func takeHit(t *testing.T, sim *core.Simulation, character *core.Character, spell *core.Spell) {
	t.Helper()
	takeOutcome(t, sim, character, spell, core.OutcomeHit, 100)
}

// A hit taken with the outcome and damage, and the spell batch window the listener resolves after.
func takeOutcome(t *testing.T, sim *core.Simulation, character *core.Character, spell *core.Spell, outcome core.HitOutcome, damage float64) {
	t.Helper()
	character.OnSpellHitTaken(sim, spell, &core.SpellResult{Target: &character.Unit, Outcome: outcome, Damage: damage})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

// A melee swing the character dodges, and the spell batch window the listener resolves after.
func dodgeSwing(t *testing.T, sim *core.Simulation, character *core.Character, attacker *core.Unit) {
	t.Helper()
	character.OnSpellHitTaken(sim, meleeSwing(attacker), &core.SpellResult{Target: &character.Unit, Outcome: core.OutcomeDodge})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

// The tag body of a damage line, the text after " [Versus ", or "" when the line carries none.
func versusTag(line string) string {
	_, tag, _ := strings.Cut(line, " [Versus ")
	return tag
}

// The damage lines the sim logs while the hits run.
func damageLines(sim *core.Simulation, hits func()) []string {
	var lines []string
	sim.Log = func(message string, vals ...any) {
		if line := fmt.Sprintf(message, vals...); strings.Contains(line, "(Threat: ") {
			lines = append(lines, line)
		}
	}
	hits()
	sim.Log = nil
	return lines
}

func dealHit(t *testing.T, sim *core.Simulation, character *core.Character, spell *core.Spell) {
	t.Helper()
	character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

// The buff the item's use put up, checked to carry all of at least 2 stacks or charges for the spell's
// duration.
func countdownBuff(t *testing.T, character *core.Character, spellID int32) (*core.Aura, int32) {
	t.Helper()
	buff := character.GetAuraByID(core.ActionID{SpellID: spellID})
	if buff == nil || !buff.IsActive() {
		t.Fatalf("using the item put up no %d", spellID)
	}
	stacks := buff.MaxStacks
	if stacks < 2 || buff.GetStacks() != stacks {
		t.Fatalf("%d went up with %d of %d stacks, want all of at least 2", spellID, buff.GetStacks(), stacks)
	}
	if got, want := buff.Duration, spelldata.MustFind(spellID).Duration(); got != want {
		t.Errorf("%d lasts %v, want the row's %v", spellID, got, want)
	}
	return buff, stacks
}

// Checks each stat is what is left of its full amount with the given stacks of the buff's gone.
func expectCountdown(t *testing.T, when string, character *core.Character, before stats.Stats, full stats.Stats, stacks, lost int32) {
	t.Helper()
	for stat, amount := range full {
		if amount == 0 {
			continue
		}
		want := amount * float64(stacks-lost) / float64(stacks)
		if got := gained(character, before, stats.Stat(stat)); !statNear(got, want) {
			t.Errorf("%s the buff grants %v %s, want %v of the %v on use", when, got, stats.Stat(stat).StatName(), want, amount)
		}
	}
}

// What the buff grants on use over the stats given.
func fullAmounts(character *core.Character, before stats.Stats, of ...stats.Stat) stats.Stats {
	var full stats.Stats
	for _, stat := range of {
		full[stat] = gained(character, before, stat)
	}
	return full
}

// Chained Essence of Eranikus 10455 puts 1300240 on every enemy at its use. Each enemy takes the
// periodic's amount whatever the wearer's spell power and spell crit, one tick fewer than 12766's
// duration holds periods, and a Troll takes the spell's factor on every tick. A rogue has no base
// spell crit, so no tick crits.
func TestChainedEssenceOfEranikusTicksOnEveryEnemy(t *testing.T) {
	sim, character := itemWearerAgainst(t, proto.Class_ClassRogue, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 10455}),
		&proto.Target{Name: "target", Level: 60},
		&proto.Target{Name: "troll", Level: 60, CreatureFamily: proto.CreatureFamily_CreatureFamilyTroll})
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100, stats.SpellDamage: 500, stats.SpellCritPercent: 100})
	debuff := spelldata.MustFind(1300240)
	amount := debuff.EffectN(1).Average()
	period := debuff.EffectN(1).Period()
	trollFactor := debuff.EffectN(2).BaseValue()
	cloud := spelldata.MustFind(12766).Duration()
	ticks := int32(cloud/period) - 1
	if amount <= 0 || period <= 0 || trollFactor <= 1 || ticks <= 0 {
		t.Fatalf("1300240 deals %v every %v at %v times to Trolls over 12766's %v, want an amount, a period and a factor above 1", amount, period, trollFactor, cloud)
	}
	poison := character.GetSpell(core.ActionID{SpellID: 1300240})
	if poison == nil {
		t.Fatal("10455 registers no 1300240 spell")
	}

	useTrinketAsEntryStates(t, sim, character, 10455, core.CooldownTypeDPS)
	for _, enemy := range sim.Encounter.ActiveTargetUnits {
		if !poison.Dot(enemy).IsActive() {
			t.Errorf("%s carries no 1300240 after the use", enemy.Label)
		}
	}

	stepTo(t, sim, sim.CurrentTime+cloud+time.Millisecond)
	for _, enemy := range sim.Encounter.ActiveTargetUnits {
		metrics := poison.SpellMetrics[enemy.UnitIndex]
		want := amount * float64(ticks)
		if enemy.CreatureFamily == proto.CreatureFamily_CreatureFamilyTroll {
			want *= trollFactor
		}
		if metrics.Ticks != ticks || !statNear(metrics.TotalDamage, want) {
			t.Errorf("%s took %d ticks for %v, want %d for %v", enemy.Label, metrics.Ticks, metrics.TotalDamage, ticks, want)
		}
		if poison.Dot(enemy).IsActive() {
			t.Errorf("%s still carries 1300240 after the cloud's %v", enemy.Label, cloud)
		}
	}
}

// The cloud of 10455 stays where it was made and puts 1300240 on an add that comes into it later, from its spawn or from
// where its walk crosses the edge. The first tick comes a period after that and none at the cloud's end. A poison that ran
// on through a downtime keeps its ticks.
func TestChainedEssenceOfEranikusPoisonsEnemiesThatComeIntoTheCloud(t *testing.T) {
	cloud, period := spelldata.MustFind(12766).Duration(), spelldata.MustFind(1300240).EffectN(1).Period()
	const fight = 200 * time.Second
	const spawn, back = fight / 16, fight * 5 / 64 // Fractions of the fight that round nothing.
	use := spawn - 2*period
	// An add that walks in is at the cloud's edge after inside.
	wave := func(inside time.Duration) *proto.EncounterPlan {
		return &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
			Adds:  []*proto.Target{{Name: "add", Level: 60}},
			Spawn: &proto.PlanTime{At: 1.0 / 16}, Lifetime: 0.5, WalkInYards: core.TernaryFloat64(inside > 0, 8*inside.Seconds()+5, 0),
		}}}
	}
	for _, tc := range []struct {
		name     string
		plan     *proto.EncounterPlan
		arrival  time.Duration
		poisoned time.Duration // When the poison goes on, 0 for never.
	}{
		{"spawns in the cloud", wave(0), spawn, spawn},
		{"walks into the cloud", wave(3 * time.Second), spawn + 3*time.Second, spawn + 3*time.Second},
		{"walks in as the cloud ends", wave(use + cloud - spawn), use + cloud, 0},
		{"back from a downtime that kept its debuffs", &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{{
			TargetIndex: 2, Start: &proto.PlanTime{At: 3.0 / 64}, End: &proto.PlanTime{At: 5.0 / 64},
		}}}, back, use},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, character := itemWearerInEncounter(t, proto.Class_ClassRogue, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 10455}),
				&proto.Encounter{Targets: []*proto.Target{{Name: "boss", Level: 60}, {Name: "far", Level: 60, StandsAt: 40}, {Name: "second", Level: 60}}, Duration: fight.Seconds(), Plan: tc.plan})
			poison := character.GetSpell(core.ActionID{SpellID: 1300240})
			enemy := sim.Encounter.AllTargetUnits[len(sim.Encounter.AllTargetUnits)-1]

			stepTo(t, sim, use)
			useTrinketAsEntryStates(t, sim, character, 10455, core.CooldownTypeDPS)
			character.MoveTo(character.CurrentTarget, 20, sim)
			stepTo(t, sim, tc.arrival-time.Millisecond)
			if got, want := poison.Dot(enemy).IsActive(), tc.poisoned > 0 && tc.poisoned < tc.arrival; got != want {
				t.Errorf("before it is in the cloud the enemy carries 1300240: %t, want %t", got, want)
			}
			stepTo(t, sim, tc.arrival+time.Millisecond)
			var next time.Duration
			var ticks int32
			if tc.poisoned > 0 {
				next = tc.poisoned + ((tc.arrival-tc.poisoned)/period+1)*period
				ticks = int32((use + cloud - tc.poisoned - 1) / period)
			}
			if got := poison.Dot(enemy).NextTickAt(); (got - next).Abs() > time.Millisecond {
				t.Errorf("the enemy in the cloud at %v takes its next tick at %v, want %v", tc.arrival, got, next)
			}
			stepTo(t, sim, use+cloud+period+time.Millisecond)
			if got := poison.SpellMetrics[enemy.UnitIndex].Ticks; got != ticks {
				t.Errorf("the enemy took %d ticks, want %d", got, ticks)
			}

			sim.Cleanup()
			sim.Reset()
			stepTo(t, sim, tc.arrival+time.Millisecond)
			if poison.Dot(enemy).IsActive() {
				t.Error("the enemy carries 1300240 in an iteration without a use")
			}
		})
	}
}

// The ticks of 10455 crit at the wearer's base spell crit, whatever spell crit the wearer has on top of it,
// and a crit deals 1.5 times the tick.
func TestChainedEssenceOfEranikusTicksCritAtBaseSpellCrit(t *testing.T) {
	targets := make([]*proto.Target, 200)
	for i := range targets {
		targets[i] = &proto.Target{Name: fmt.Sprintf("target %d", i), Level: 60}
	}
	sim, character := itemWearerAgainst(t, proto.Class_ClassPaladin, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 10455}), targets...)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100, stats.SpellCritPercent: 100})
	base := character.GetBaseStats()[stats.SpellCritPercent] / 100
	if base <= 0 {
		t.Fatalf("a paladin has a base spell crit of %v, want one above 0", base)
	}
	poison := character.GetSpell(core.ActionID{SpellID: 1300240})

	useTrinketAsEntryStates(t, sim, character, 10455, core.CooldownTypeDPS)
	stepTo(t, sim, sim.CurrentTime+spelldata.MustFind(12766).Duration()+time.Millisecond)
	var ticks, crits int32
	var damage float64
	for _, enemy := range sim.Encounter.ActiveTargetUnits {
		metrics := poison.SpellMetrics[enemy.UnitIndex]
		ticks += metrics.Ticks + metrics.CritTicks
		crits += metrics.CritTicks
		damage += metrics.TotalDamage
	}
	n := float64(ticks)
	if spread := 4 * math.Sqrt(base*(1-base)/n); math.Abs(float64(crits)/n-base) > spread {
		t.Errorf("%d of %d ticks crit, want %v ± %v", crits, ticks, base, spread)
	}
	if want := spelldata.MustFind(1300240).EffectN(1).Average() * (n + 0.5*float64(crits)); !statNear(damage, want) {
		t.Errorf("1300240 dealt %v over %d ticks with %d crits, want %v", damage, ticks, crits, want)
	}
}

// The cloud of 10455 puts 1300240 on every enemy however poor the wearer's spell hit, and no tick
// misses.
func TestChainedEssenceOfEranikusAndItsTicksLandWithNoHitRoll(t *testing.T) {
	sim, character := itemWearerAgainst(t, proto.Class_ClassPriest, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 10455}),
		&proto.Target{Name: "target", Level: 63})
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -1000})
	poison := character.GetSpell(core.ActionID{SpellID: 1300240})
	cloud := spelldata.MustFind(12766).Duration()
	ticks := int32(cloud/spelldata.MustFind(1300240).EffectN(1).Period()) - 1

	useTrinketAsEntryStates(t, sim, character, 10455, core.CooldownTypeDPS)
	enemy := sim.Encounter.ActiveTargetUnits[0]
	if !poison.Dot(enemy).IsActive() {
		t.Fatal("the enemy carries no 1300240 after a use with no spell hit")
	}

	stepTo(t, sim, sim.CurrentTime+cloud+time.Millisecond)
	metrics := poison.SpellMetrics[enemy.UnitIndex]
	if landed := metrics.Ticks + metrics.CritTicks; metrics.TickMisses != 0 || landed != ticks {
		t.Errorf("1300240 landed %d ticks and missed %d, want %d landed", landed, metrics.TickMisses, ticks)
	}
}

// Lifegiving Gem 19341 raises maximum health by a share of it and heals for the same amount. When the
// raise fades, health below the lower maximum stays, health above it drops to it, and neither counts
// as damage taken.
func TestLifegivingGemRaisesMaximumHealthByAShare(t *testing.T) {
	sim, character := trinketWarrior(t, 19341)
	maxHealth := character.MaxHealth()
	character.RemoveHealth(sim, maxHealth/2)
	current := character.CurrentHealth()
	damageTaken := character.DamageTakenHealthMetrics.ActualGain

	useTrinketAsEntryStates(t, sim, character, 19341, core.CooldownTypeSurvival)
	gift := character.GetAura("Gift of Life")
	bonus := character.MaxHealth() - maxHealth
	if gift == nil || bonus <= 0 || bonus >= maxHealth {
		t.Fatalf("using the gem raised maximum health by %v of %v, want a share of it", bonus, maxHealth)
	}
	if got := character.CurrentHealth(); !statNear(got, current+bonus) {
		t.Errorf("health is %v, want %v healed by %v", got, current, bonus)
	}

	stepTo(t, sim, sim.CurrentTime+gift.Duration+time.Millisecond)
	if got := character.MaxHealth(); !statNear(got, maxHealth) {
		t.Errorf("after the buff's %v maximum health is %v, want %v back", gift.Duration, got, maxHealth)
	}
	if got := character.CurrentHealth(); !statNear(got, current+bonus) {
		t.Errorf("after the buff below the maximum health is %v, want %v kept", got, current+bonus)
	}

	character.AddStatsDynamic(sim, stats.Stats{stats.Health: maxHealth})
	larger := character.MaxHealth()
	character.GainHealth(sim, larger, character.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
	gift.Activate(sim)
	largerBonus := character.MaxHealth() - larger
	if !statNear(largerBonus/larger, bonus/maxHealth) {
		t.Errorf("on %v maximum health the gem raises it by %v, want the same share as %v of %v", larger, largerBonus, bonus, maxHealth)
	}
	if got := character.CurrentHealth(); !statNear(got, larger+largerBonus) {
		t.Errorf("at full health the gem heals to %v, want %v", got, larger+largerBonus)
	}
	gift.Deactivate(sim)
	if got := character.CurrentHealth(); !statNear(got, larger) {
		t.Errorf("at full health the raise fades to %v health, want %v", got, larger)
	}
	if got := character.DamageTakenHealthMetrics.ActualGain; got != damageTaken {
		t.Errorf("damage taken is %v after the raise fades, want %v", got, damageTaken)
	}
}

// A neck that doubles the wearer's armor, a percent armor modifier.
const armorDoublingNeckID int32 = 992741

// Zandalarian Hero Badge 19948 grants armor and defense on 24574's stacks, and each melee or ranged
// hit taken takes one stack's share of each off. A spell hit taken does not. Brittle Armor 24575
// states a stack's armor with A_MOD_ARMOR_NO_MODS, so the full stacks' armor reaches the wearer whole
// past the neck's doubling.
func TestZandalarianHeroBadgeLosesArmorPerHitTaken(t *testing.T) {
	core.AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{{Id: armorDoublingNeckID, Name: "Test Armor Doubling Neck",
		Type: proto.ItemType_ItemTypeNeck, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {}}}}})
	if !core.HasItemEffect(armorDoublingNeckID) {
		core.NewItemEffect(armorDoublingNeckID, func(agent core.Agent) {
			agent.GetCharacter().MultiplyStat(stats.Armor, 2)
		})
	}
	sim, character := trinketWarriorWielding(t, 19948, 0, armorDoublingNeckID)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 19948, core.CooldownTypeSurvival)
	_, stacks := countdownBuff(t, character, 24574)
	full := fullAmounts(character, before, stats.Armor, stats.DefenseRating)
	if full[stats.Armor] <= 0 || full[stats.DefenseRating] <= 0 {
		t.Fatalf("the badge grants %v armor and %v defense rating, want both", full[stats.Armor], full[stats.DefenseRating])
	}
	stackArmor := spelldata.MustFind(24575).EffectN(1)
	if stackArmor.Aura != dbcenums.A_MOD_ARMOR_NO_MODS {
		t.Fatalf("24575's first effect is %v, want A_MOD_ARMOR_NO_MODS", stackArmor.Aura)
	}
	if want := stackArmor.BasePoints * float64(stacks); !statNear(full[stats.Armor], want) {
		t.Errorf("the badge's full stacks grant %v armor, want their %v whole", full[stats.Armor], want)
	}

	enemy := sim.Encounter.ActiveTargetUnits[0]
	takeHit(t, sim, character, meleeSwing(enemy))
	expectCountdown(t, "after a melee hit taken", character, before, full, stacks, 1)
	takeHit(t, sim, character, fireSpell(enemy))
	expectCountdown(t, "after a spell hit taken", character, before, full, stacks, 1)
}

// Zandalarian Hero Medallion 19949 adds melee and ranged damage on 24661's stacks, one stack's share
// less for each hit dealt.
func TestZandalarianHeroMedallionLosesDamagePerHit(t *testing.T) {
	sim, character := trinketWarrior(t, 19949)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 19949, core.CooldownTypeDPS)
	buff, stacks := countdownBuff(t, character, 24661)
	full := fullAmounts(character, before, stats.PhysicalDamage)
	if full[stats.PhysicalDamage] <= 0 {
		t.Fatalf("the medallion adds no damage")
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	expectCountdown(t, "after a hit", character, before, full, stacks, 1)
	for range stacks - 1 {
		dealHit(t, sim, character, meleeSwing(&character.Unit))
	}
	expectCountdown(t, "after a hit per stack", character, before, full, stacks, stacks)
	if buff.IsActive() {
		t.Errorf("the buff is still up with no stacks left")
	}
}

// Zandalarian Hero Charm 19950 grants spell damage and healing on 24658's stacks, one stack's share
// less for each spell cast. A melee cast does not count.
func TestZandalarianHeroCharmLosesPowerPerSpellCast(t *testing.T) {
	sim, character := trinketWarrior(t, 19950)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 19950, core.CooldownTypeDPS)
	_, stacks := countdownBuff(t, character, 24658)
	full := fullAmounts(character, before, stats.SpellDamage, stats.HealingPower)
	if full[stats.SpellDamage] <= 0 || full[stats.HealingPower] <= 0 {
		t.Fatalf("the charm grants %v spell damage and %v healing, want both", full[stats.SpellDamage], full[stats.HealingPower])
	}

	character.OnCastComplete(sim, fireSpell(&character.Unit))
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	expectCountdown(t, "after a spell cast", character, before, full, stacks, 1)

	character.OnCastComplete(sim, &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	expectCountdown(t, "after a melee cast", character, before, full, stacks, 1)
}

func TestGlimmeringMithrilInsigniaGrantsTemporaryResistances(t *testing.T) {
	sim, character := trinketWarrior(t, 10418)
	before := character.GetStats()
	useTrinketAsEntryStates(t, sim, character, 10418, core.CooldownTypeSurvival)
	resistances := []stats.Stat{stats.ArcaneResistance, stats.FireResistance, stats.FrostResistance, stats.NatureResistance, stats.ShadowResistance}
	row := spelldata.MustFind(12733)
	bonus := row.EffectN(2).BaseValue()
	for _, stat := range resistances {
		if got := character.GetStat(stat); got != before[stat]+bonus {
			t.Errorf("active %s is %v, want %v", stat.StatName(), got, before[stat]+bonus)
		}
	}
	stepTo(t, sim, sim.CurrentTime+time.Duration(row.DurationMs)*time.Millisecond)
	for _, stat := range resistances {
		if got := character.GetStat(stat); got != before[stat] {
			t.Errorf("expired %s is %v, want %v", stat.StatName(), got, before[stat])
		}
	}
}

// Petrified Scarab 21685 adds to every resistance on 26463's stacks for the spell's duration, one
// stack's share less for each hostile spell that lands. A melee hit taken does not count.
func TestPetrifiedScarabLosesResistancePerSpellTaken(t *testing.T) {
	sim, character := trinketWarrior(t, 21685)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 21685, core.CooldownTypeSurvival)
	_, stacks := countdownBuff(t, character, 26463)
	full := fullAmounts(character, before, stats.ArcaneResistance, stats.FireResistance, stats.FrostResistance,
		stats.NatureResistance, stats.ShadowResistance)
	for _, stat := range []stats.Stat{stats.ArcaneResistance, stats.FireResistance, stats.FrostResistance, stats.NatureResistance, stats.ShadowResistance} {
		if full[stat] <= 0 || full[stat] != full[stats.ArcaneResistance] {
			t.Errorf("on use the scarab adds %v %s, want as much as every other resistance", full[stat], stat.StatName())
		}
	}

	enemy := sim.Encounter.ActiveTargetUnits[0]
	takeHit(t, sim, character, fireSpell(enemy))
	expectCountdown(t, "after a spell taken", character, before, full, stacks, 1)
	takeHit(t, sim, character, meleeSwing(enemy))
	expectCountdown(t, "after a melee hit taken", character, before, full, stacks, 1)
}

// Everlook Delivery Bot 274760 marks the target with 1295271. Once as many spells or attacks as the
// mark's first two effects bound have landed on it, 1295633 deals its Fire to it. In a Snowy
// area both bounds are halved.
func TestEverlookDeliveryBotDeliversAfterItsCount(t *testing.T) {
	t.Run("anywhere", func(t *testing.T) { checkEverlookDelivery(t, 1) })
	t.Run("Snowy", func(t *testing.T) { checkEverlookDelivery(t, 2, proto.AreaType_AreaTypeSnowy) })
}

func checkEverlookDelivery(t *testing.T, divisor int, areas ...proto.AreaType) {
	sim, character := trinketWarriorFacing(t, 274760, 0, 0, proto.MobType_MobTypeUnknown, areas...)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100, stats.SpellCritPercent: -character.GetStat(stats.SpellCritPercent)})
	target := character.CurrentTarget
	markRow := spelldata.MustFind(1295271)
	fewest, most := int(markRow.EffectN(1).BaseValue())/divisor, int(markRow.EffectN(2).BaseValue())/divisor
	if fewest < 1 || most < fewest {
		t.Fatalf("1295271 bounds the count by %d and %d", fewest, most)
	}

	useTrinketAsEntryStates(t, sim, character, 274760, core.CooldownTypeDPS)
	mark := target.GetAuraByID(core.ActionID{SpellID: 1295271})
	if mark == nil || !mark.IsActive() {
		t.Fatalf("using the bot put no mark on the target")
	}
	delivery := character.GetSpell(core.ActionID{SpellID: 1295633})

	hits := 0
	for mark.IsActive() && hits <= most {
		target.OnSpellHitTaken(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100})
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
		hits++
	}
	if hits < fewest || hits > most {
		t.Errorf("the delivery came after %d hits, want the row's %d to %d", hits, fewest, most)
	}

	stepTo(t, sim, sim.CurrentTime+10*time.Second)
	damage := spelldata.MustFind(1295633).DamageEffect()
	metrics := delivery.SpellMetrics[target.UnitIndex]
	if metrics.Casts != 1 || !damageInRange(metrics, damage) {
		t.Errorf("the delivery cast %d times for %v damage, want once for the row's %v to %v", metrics.Casts, metrics.TotalDamage, damage.Min(), damage.Max())
	}
}

// Darkmoon Card: Heroism 19287's 23689 procs on the wearer's melee hits, and not on its spells, at the
// procs per minute of the item's entry, twice that in Strongholds and Cities.
func TestDarkmoonCardHeroismHealsOnMeleeHits(t *testing.T) {
	procOf := func(character *core.Character) *core.Aura {
		t.Helper()
		proc := character.GetAura("Darkmoon Card: Heroism")
		if proc == nil || proc.Dpm == nil {
			t.Fatal("19287 registers no proc on a procs per minute rate")
		}
		return proc
	}
	sim, character := trinketWarrior(t, 19287)
	proc := procOf(character)
	chance, speed := proc.Dpm.Chance(core.ProcMaskMeleeMHAuto, sim), character.AutoAttacks.MH().SwingSpeed
	if want := itemEntryPPM(t, 19287, 23682) * speed / 60; want <= 0 || want >= 1 || math.Abs(chance-want) > 1e-9 {
		t.Errorf("the heal's chance on a main hand swing is %v, want the entry's procs per minute on the swing's speed, %v", chance, want)
	}
	// Hammer of the Northern Wind 810 is only a weapon of another speed here.
	armedSim, armed := trinketWarriorWielding(t, 19287, 810, 0)
	armedChance, armedSpeed := procOf(armed).Dpm.Chance(core.ProcMaskMeleeMHAuto, armedSim), armed.AutoAttacks.MH().SwingSpeed
	if armedSpeed == speed {
		t.Fatalf("the weapon swings at the unarmed %v, want another speed", speed)
	}
	if !statNear(armedChance/armedSpeed, chance/speed) {
		t.Errorf("the chance is %v on a %v s swing and %v on a %v s one, want it in proportion to the speed", chance, speed, armedChance, armedSpeed)
	}
	citySim, inCity := trinketWarriorFacing(t, 19287, 0, 0, proto.MobType_MobTypeUnknown, proto.AreaType_AreaTypeStrongholdsCities)
	if cityChance := procOf(inCity).Dpm.Chance(core.ProcMaskMeleeMHAuto, citySim); !statNear(cityChance, 2*chance) {
		t.Errorf("the chance in Strongholds and Cities is %v, want twice the %v elsewhere", cityChance, chance)
	}

	heal := character.GetSpell(core.ActionID{SpellID: 23682})
	if heal == nil {
		t.Fatal("19287 registers no heal")
	}
	// Every melee hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -character.GetStat(stats.SpellCritPercent)})
	character.RemoveHealth(sim, character.MaxHealth()/2)

	dealHit(t, sim, character, fireSpell(&character.Unit))
	if got := heal.SpellMetrics[character.UnitIndex].Casts; got != 0 {
		t.Errorf("a spell hit healed %d times, want none", got)
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	amount := spelldata.MustFind(23682).HealEffect()
	metrics := heal.SpellMetrics[character.UnitIndex]
	if metrics.Casts != 1 || metrics.Crits != 0 || metrics.TotalHealing < amount.Min() || metrics.TotalHealing > amount.Max() {
		t.Errorf("a melee hit healed %d times for %v, want once for the row's %v to %v", metrics.Casts, metrics.TotalHealing, amount.Min(), amount.Max())
	}
}

const bleedSpellID = 772 // Rend's id, for the stand-in's bleed.

// A cat druid stand-in that swings its weapons and knows a bleed: a melee special whose landing deals nothing and
// applies a DoT, as Rend's does.
func init() {
	testagent.Register(proto.Player_FeralCatDruid{}, proto.Spec_SpecFeralCatDruid, func(agent *testagent.Agent) {
		agent.EnableMelee()
		agent.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: bleedSpellID},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskMeleeMHSpecial,
			Dot:         core.DotConfig{IsAOE: true, Aura: core.Aura{Label: "Bleed"}, NumberOfTicks: 3, TickLength: time.Second},
		})
	})
}

// Darkmoon Card: Heroism 19287's 23689 rolls nothing on a landed melee hit that deals no damage, a DoT's
// application included.
func TestDarkmoonCardHeroismSkipsHitsThatDealNoDamage(t *testing.T) {
	sim, character := wearing(t, proto.Class_ClassDruid, &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{}},
		map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 19287})
	proc, heal := character.GetAura("Darkmoon Card: Heroism"), character.GetSpell(core.ActionID{SpellID: 23682})
	bleed := character.GetSpell(core.ActionID{SpellID: bleedSpellID})
	if proc == nil || proc.Dpm == nil || heal == nil || bleed == nil {
		t.Fatal("19287 registers no proc or heal, or the stand-in has no bleed")
	}
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)
	for _, spell := range []*core.Spell{bleed, meleeSwing(&character.Unit)} {
		character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit})
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	}
	if got := heal.SpellMetrics[character.UnitIndex].Casts; got != 0 {
		t.Errorf("landed hits that dealt no damage healed %d times, want none", got)
	}
	dealHit(t, sim, character, bleed)
	if got := heal.SpellMetrics[character.UnitIndex].Casts; got != 1 {
		t.Errorf("the bleed's hit that dealt damage healed %d times, want once", got)
	}
}

// Highborne Research Tablet 260205's 1318159 rolls its spell's procs per minute on the main hand's
// speed for a landed main-hand hit that deals damage. A ranged special with no ranged weapon behind
// it rolls on the main hand's speed too, Thunder Clap excepted, which never rolls it.
func TestHighborneResearchTabletProcsOnLandedDamagingHits(t *testing.T) {
	sim, character := trinketWarriorWielding(t, 260205, 810, 0)
	proc := character.GetAura("Highborne Research Tablet")
	damage := character.GetSpell(core.ActionID{SpellID: 1265634})
	if proc == nil || proc.Dpm == nil || damage == nil {
		t.Fatal("260205 registers no proc on a procs per minute rate")
	}
	ppm := float64(spelldata.MustFind(1318159).RPPM)
	want := ppm * character.AutoAttacks.MH().SwingSpeed / 60
	if ppm <= 0 || want >= 1 {
		t.Fatalf("the row's %v procs per minute on the main hand give %v, want a chance between none and certain", ppm, want)
	}
	for _, hit := range []struct {
		name string
		mask core.ProcMask
	}{
		{"main hand swing", core.ProcMaskMeleeMHAuto},
		{"ranged special", core.ProcMaskRangedSpecial},
	} {
		if chance := proc.Dpm.Chance(hit.mask, sim); math.Abs(chance-want) > 1e-9 {
			t.Errorf("the chance on a %s is %v, want the row's procs per minute on the main hand's speed, %v", hit.name, chance, want)
		}
	}

	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)
	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := damage.SpellMetrics[character.CurrentTarget.UnitIndex].Casts; got != 0 {
		t.Errorf("a hit that dealt no damage cast it %d times, want none", got)
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := damage.SpellMetrics[character.CurrentTarget.UnitIndex].Casts; got != 1 {
		t.Errorf("a landed damaging hit cast it %d times, want once", got)
	}

	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee|core.ProcMaskRanged)
	thunderClap := &core.Spell{ProcMask: core.ProcMaskRangedSpecial, SpellSchool: core.SpellSchoolPhysical, DefenseType: core.DefenseTypeMagic,
		ClassFlags: spelldata.MustFind(6343).ClassFlags, Unit: &character.Unit}
	dealHit(t, sim, character, thunderClap)
	if got := damage.SpellMetrics[character.CurrentTarget.UnitIndex].Casts; got != 1 {
		t.Errorf("a landed Thunder Clap cast it %d more times, want none", got-1)
	}
}

// Highborne Research Tablet 260205 prices an instant spell hit at its spell's procs per minute on 1.5 s,
// whatever the weapon in the main hand, for a caster who never swings and for a warrior who does.
func TestHighborneResearchTabletPricesSpellsOnCastTime(t *testing.T) {
	const slow, fast = 810, 776
	if core.GetItemByID(slow).SwingSpeed == core.GetItemByID(fast).SwingSpeed {
		t.Fatal("the two weapons share a speed, want two speeds")
	}
	casterWielding := func(weapon int32) (*core.Simulation, *core.Character) {
		return wearing(t, proto.Class_ClassWarlock, &proto.Player_Warlock{Warlock: &proto.Warlock{}},
			map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 260205, proto.ItemSlot_ItemSlotMainHand: weapon})
	}
	sim, character := casterWielding(slow)
	if character.AutoAttacks.AutoSwingMelee || character.AutoAttacks.AutoSwingRanged {
		t.Fatal("the caster stand-in swings, want no auto attacks")
	}
	if proc := character.GetAura("Highborne Research Tablet"); proc == nil || proc.Dpm == nil || character.GetSpell(core.ActionID{SpellID: 1265634}) == nil {
		t.Fatal("260205 registers no proc on a procs per minute rate")
	}
	instant := castTimeChance(t, 1318159, 0)
	if instant >= 1 {
		t.Fatalf("the row's procs per minute on 1.5 s give %v, want a chance between none and certain", instant)
	}
	fastSim, fastCaster := casterWielding(fast)
	warriorSim, warrior := trinketWarriorWielding(t, 260205, fast, 0)
	for _, w := range []struct {
		name      string
		sim       *core.Simulation
		character *core.Character
	}{
		{"caster", sim, character},
		{"caster with a faster weapon", fastSim, fastCaster},
		{"warrior who swings", warriorSim, warrior},
	} {
		if chance := w.character.GetAura("Highborne Research Tablet").Dpm.Chance(core.ProcMaskSpellDamage, w.sim); math.Abs(chance-instant) > 1e-9 {
			t.Errorf("the chance on an instant spell hit for a %s is %v, want the row's procs per minute on 1.5 s, %v", w.name, chance, instant)
		}
	}
}

// The missile caster stand-in's spell.
const missileSpellID = 133

var missileCastTime time.Duration

func init() {
	testagent.Register(proto.Player_RetributionPaladin{}, proto.Spec_SpecRetributionPaladin, func(agent *testagent.Agent) {
		agent.RegisterSpell(core.SpellConfig{
			ActionID:           core.ActionID{SpellID: missileSpellID},
			SpellSchool:        core.SpellSchoolFire,
			DefenseType:        core.DefenseTypeMagic,
			ProcMask:           core.ProcMaskSpellDamage,
			MissileMinDuration: time.Second,
			Cast: core.CastConfig{
				DefaultCast: core.Cast{GCD: core.GCDDefault},
				ModifyCast: func(_ *core.Simulation, _ *core.Spell, cast *core.Cast, _ *core.Unit) {
					cast.CastTime = missileCastTime
				},
			},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.DealDamageAfterTravel(sim, spell.CalcDamage(sim, target, 100, spell.OutcomeAlwaysHit))
			},
		})
	})
}

// Highborne Research Tablet 260205 prices a spell hit on the cast time of the cast that dealt it, 1.5 s
// at least: a 3 s cast's at 3 s, and a 3 s cast's still in flight when an instant recast of the spell
// starts at 3 s too.
func TestHighborneResearchTabletPricesSpellHitsOnTheirCast(t *testing.T) {
	for _, tc := range []struct {
		name           string
		cast, recast   time.Duration
		recastInFlight bool
	}{
		{"an instant", 0, 0, false},
		{"a 3 s cast", 3 * time.Second, 0, false},
		{"a 3 s cast with an instant recast in flight", 3 * time.Second, 0, true},
	} {
		landings, procs := 0, 0
		for seed := range int64(100) {
			sim, character := tabletMissileCaster(seed + 1)
			spell := character.GetSpell(core.ActionID{SpellID: missileSpellID})
			damage := character.GetSpell(core.ActionID{SpellID: 1265634})
			target := character.CurrentTarget
			for range 30 {
				stepTo(t, sim, max(sim.CurrentTime, character.NextGCDAt())+time.Millisecond)
				missileCastTime = tc.cast
				if !spell.Cast(sim, target) {
					t.Fatalf("%s: the cast failed", tc.name)
				}
				stepTo(t, sim, sim.CurrentTime+tc.cast+time.Millisecond)
				before := damage.SpellMetrics[target.UnitIndex].Casts
				if tc.recastInFlight {
					stepTo(t, sim, sim.CurrentTime+500*time.Millisecond)
					missileCastTime = tc.recast
					if !spell.Cast(sim, target) {
						t.Fatalf("%s: the recast failed", tc.name)
					}
					stepTo(t, sim, sim.CurrentTime+700*time.Millisecond)
				} else {
					stepTo(t, sim, sim.CurrentTime+time.Second+core.SpellBatchWindow+time.Millisecond)
				}
				procs += int(damage.SpellMetrics[target.UnitIndex].Casts - before)
				landings++
			}
		}
		want := castTimeChance(t, 1318159, tc.cast)
		mean, deviation := want*float64(landings), math.Sqrt(want*(1-want)*float64(landings))
		if math.Abs(float64(procs)-mean) > 4*deviation {
			t.Errorf("%d landings of %s cast it %d times, want about %.0f", landings, tc.name, procs, mean)
		}
	}
}

// The missile caster stand-in wearing the tablet, on its own seed.
func tabletMissileCaster(seed int64) (*core.Simulation, *core.Character) {
	player := &proto.Player{
		Name: "Wearer", Class: proto.Class_ClassPaladin, Race: proto.Race_RaceHuman,
		Equipment:   setPieces(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 260205}),
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
	}
	core.WithSpec(player, &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{}})
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: seed},
		Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}},
		Encounter:  &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// Scented Runewood Brooch 269741 rolls 1318323's rate on the main hand's speed for a swing and on 1.5 s for
// an instant spell hit, and casts 1318324 only on a Furbolg.
func TestScentedRunewoodBroochProcsOnlyAgainstFurbolg(t *testing.T) {
	sim, character := trinketWarriorWielding(t, 269741, 810, 0)
	proc := character.GetAura("Scented Runewood Brooch")
	damage := character.GetSpell(core.ActionID{SpellID: 1318324})
	if proc == nil || proc.Dpm == nil || damage == nil {
		t.Fatal("269741 registers no damage spell or no proc on a procs per minute rate")
	}
	ppm := float64(spelldata.MustFind(1318323).RPPM)
	for _, hit := range []struct {
		name, priced string
		mask         core.ProcMask
		want         float64
	}{
		{"main hand swing", "the main hand's speed", core.ProcMaskMeleeMHAuto, ppm * character.AutoAttacks.MH().SwingSpeed / 60},
		{"spell hit", "1.5 s", core.ProcMaskSpellDamage, castTimeChance(t, 1318323, 0)},
	} {
		if hit.want <= 0 || hit.want >= 1 {
			t.Fatalf("1318323's %v procs per minute on %s give %v, want a chance between none and certain", ppm, hit.priced, hit.want)
		}
		if chance := proc.Dpm.Chance(hit.mask, sim); math.Abs(chance-hit.want) > 1e-9 {
			t.Errorf("the chance on a %s is %v, want 1318323's procs per minute on %s, %v", hit.name, chance, hit.priced, hit.want)
		}
	}

	// Every hit now rolls a proc.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee|core.ProcMaskSpellDamage)
	enemy := character.CurrentTarget
	casts := func() int32 { return damage.SpellMetrics[enemy.UnitIndex].Casts }
	if enemy.CreatureFamily == proto.CreatureFamily_CreatureFamilyFurbolg {
		t.Fatal("the target is a Furbolg before the test makes it one")
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	dealHit(t, sim, character, fireSpell(&character.Unit))
	if got := casts(); got != 0 {
		t.Errorf("a swing and a spell hit on another target cast it %d times, want none", got)
	}

	enemy.CreatureFamily = proto.CreatureFamily_CreatureFamilyFurbolg
	lines := damageLines(sim, func() { dealHit(t, sim, character, meleeSwing(&character.Unit)) })
	if got := casts(); got != 1 {
		t.Errorf("a swing on a Furbolg cast it %d times, want once", got)
	}
	if want := ") [Versus Unknown (Furbolg): {ItemID: 269741} proc only]"; len(lines) != 1 || !strings.HasSuffix(lines[0], want) {
		t.Errorf("the swing on a Furbolg logs %q, want one damage line ending with %q", lines, want)
	}
	dealHit(t, sim, character, fireSpell(&character.Unit))
	if got := casts(); got != 2 {
		t.Errorf("a swing and a spell hit on a Furbolg cast it %d times, want twice", got)
	}
}

// Scented Runewood Brooch 269741 prices a caster's instant spell hit on 1.5 s, whatever main hand they hold.
func TestScentedRunewoodBroochProcsOnACastersSpellsOnTheirCastTime(t *testing.T) {
	const slow, fast = 810, 776
	if core.GetItemByID(slow).SwingSpeed == core.GetItemByID(fast).SwingSpeed {
		t.Fatal("the two weapons share a speed, want two speeds")
	}
	want := castTimeChance(t, 1318323, 0)
	for _, weapon := range []int32{slow, fast} {
		sim, character := wearing(t, proto.Class_ClassWarlock, &proto.Player_Warlock{Warlock: &proto.Warlock{}},
			map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 269741, proto.ItemSlot_ItemSlotMainHand: weapon})
		if character.AutoAttacks.AutoSwingMelee || character.AutoAttacks.AutoSwingRanged {
			t.Fatal("the caster stand-in swings, want no auto attacks")
		}
		proc := character.GetAura("Scented Runewood Brooch")
		damage := character.GetSpell(core.ActionID{SpellID: 1318324})
		if proc == nil || proc.Dpm == nil || damage == nil {
			t.Fatal("269741 registers no damage spell or no proc on a procs per minute rate")
		}
		if chance := proc.Dpm.Chance(core.ProcMaskSpellDamage, sim); want >= 1 || math.Abs(chance-want) > 1e-9 {
			t.Errorf("with %d in the main hand an instant spell hit rolls %v, want 1318323's procs per minute on 1.5 s, %v", weapon, chance, want)
		}

		// Every spell hit now rolls a proc.
		*proc.Dpm = *character.NewTargetScaledChanceManager(1, core.ProcMaskSpellDamage, func(*core.Unit) float64 { return 1 })
		enemy := character.CurrentTarget
		dealHit(t, sim, character, fireSpell(&character.Unit))
		if got := damage.SpellMetrics[enemy.UnitIndex].Casts; got != 0 {
			t.Errorf("a spell hit on another target cast it %d times, want none", got)
		}
		enemy.CreatureFamily = proto.CreatureFamily_CreatureFamilyFurbolg
		dealHit(t, sim, character, fireSpell(&character.Unit))
		if got := damage.SpellMetrics[enemy.UnitIndex].Casts; got != 1 {
			t.Errorf("a spell hit on a Furbolg cast it %d times, want once", got)
		}
	}
}

// Left Tusk of Umbrinoth 278990 rolls 1309320 on the cast time, on Demons alone, and on a curse that deals no damage.
func TestLeftTuskOfUmbrinothRollsHarmfulSpellsOnDemonsOnTheirCastTime(t *testing.T) {
	sim, character := itemWearerInEncounter(t, proto.Class_ClassDruid, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 278990}),
		&proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60, MobType: proto.MobType_MobTypeDemon}}, Duration: 7200})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Left Tusk of Umbrinoth")
	damage := character.GetSpell(core.ActionID{SpellID: 1309321})
	if proc == nil || proc.Dpm != nil || damage == nil {
		t.Fatal("278990 registers no 1309321, or no proc that rolls its own chance")
	}
	checkCastTimeRate(t, sim, character, 1309320, func() int32 { return procCasts(sim, damage) })
	stepTo(t, sim, sim.CurrentTime+damage.TravelTime())

	curse := fireSpell(&character.Unit)
	curse.ProcMask = core.ProcMaskEmpty
	// An hour's cast is a chance that cannot fail.
	curse.CurCast.CastTime = time.Hour
	for _, landing := range []struct {
		mobType proto.MobType
		want    int
	}{
		{proto.MobType_MobTypeDemon, 1},
		{proto.MobType_MobTypeUndead, 0},
	} {
		character.CurrentTarget.MobType = landing.mobType
		lines := damageLines(sim, func() {
			result := &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit}
			character.OnCastResult(sim, curse, result)
			character.OnSpellHitDealt(sim, curse, result)
			stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow+damage.TravelTime())
		})
		if len(lines) != landing.want {
			t.Errorf("a curse on a %v logs %q, want %d damage lines", landing.mobType, lines, landing.want)
		}
		if tag := ") [Versus Demon: {ItemID: 278990} proc only]"; len(lines) == 1 && !strings.HasSuffix(lines[0], tag) {
			t.Errorf("a curse on a %v logs %q, want it to end with %q", landing.mobType, lines[0], tag)
		}
	}
}

// Right Tusk of Umbrinoth 280573 rolls 1309322's rate on the main hand's speed for a swing. It casts 1309323 on Demons
// alone, and a landed special that deals no damage rolls it too.
func TestRightTuskOfUmbrinothProcsOnlyAgainstDemons(t *testing.T) {
	sim, character := trinketWarriorWielding(t, 280573, 810, 0)
	proc := character.GetAura("Right Tusk of Umbrinoth")
	damage := character.GetSpell(core.ActionID{SpellID: 1309323})
	if proc == nil || proc.Dpm == nil || damage == nil {
		t.Fatal("280573 registers no damage spell or no proc on a procs per minute rate")
	}
	ppm := float64(spelldata.MustFind(1309322).RPPM)
	want := ppm * character.AutoAttacks.MH().SwingSpeed / 60
	if want <= 0 || want >= 1 {
		t.Fatalf("1309322's %v procs per minute on the main hand's speed give %v, want a chance between none and certain", ppm, want)
	}
	if chance := proc.Dpm.Chance(core.ProcMaskMeleeMHAuto, sim); math.Abs(chance-want) > 1e-9 {
		t.Errorf("the chance on a main hand swing is %v, want 1309322's procs per minute on the main hand's speed, %v", chance, want)
	}

	// Every hit now rolls a proc.
	*proc.Dpm = *character.NewTargetScaledChanceManager(1, core.ProcMaskMeleeOrRanged|core.ProcMaskSpellDamage, func(*core.Unit) float64 { return 1 })
	enemy := character.CurrentTarget
	casts := func() int32 { return damage.SpellMetrics[enemy.UnitIndex].Casts }
	icd := spelldata.MustFind(1309322).ICD()
	hit := func(spell *core.Spell, amount float64) {
		character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: amount})
		stepTo(t, sim, sim.CurrentTime+icd+core.SpellBatchWindow)
	}
	hit(meleeSwing(&character.Unit), 100)
	if got := casts(); got != 0 {
		t.Errorf("a swing on a target of no mob type cast it %d times, want none", got)
	}

	enemy.MobType = proto.MobType_MobTypeDemon
	lines := damageLines(sim, func() {
		hit(meleeSwing(&character.Unit), 100)
		stepTo(t, sim, sim.CurrentTime+damage.TravelTime())
	})
	if got := casts(); got != 1 {
		t.Errorf("a swing on a Demon cast it %d times, want once", got)
	}
	if want := ") [Versus Demon: {ItemID: 280573} proc only]"; len(lines) != 1 || !strings.HasSuffix(lines[0], want) {
		t.Errorf("the swing on a Demon logs %q, want one damage line ending with %q", lines, want)
	}
	for _, landing := range []struct {
		name   string
		spell  *core.Spell
		amount float64
		want   int32
	}{
		{"a ranged shot", rangedShot(&character.Unit), 100, 1},
		{"a special that deals no damage", &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit}, 0, 1},
		{"a spell hit", fireSpell(&character.Unit), 100, 0},
	} {
		before := casts()
		hit(landing.spell, landing.amount)
		if got := casts() - before; got != landing.want {
			t.Errorf("%s on a Demon cast it %d times, want %d", landing.name, got, landing.want)
		}
	}
}

// Dormant Heart of the Mountain 249473's 1249118 answers a heal of any rank of Greater Heal, Healing
// Touch, Healing Wave or Holy Light with 1249119. Another heal, such as Flash of Light, does not.
func TestDormantHeartOfTheMountainAnswersTheFourHeals(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotTrinket1, 249473)
	buff := character.GetAuraByID(core.ActionID{SpellID: 1249119})
	if buff == nil {
		t.Fatal("249473 registers no buff")
	}
	row := spelldata.MustFind(1249119)
	healing, damage := row.FirstAura(dbcenums.A_MOD_HEALING_DONE).Average(), row.FirstAura(dbcenums.A_MOD_DAMAGE_DONE).Average()
	heal := func(spellID int32) {
		t.Helper()
		spell := &core.Spell{ActionID: core.ActionID{SpellID: spellID}, ProcMask: core.ProcMaskSpellHealing, SpellSchool: core.SpellSchoolHoly, Unit: &character.Unit}
		character.OnHealDealt(sim, spell, &core.SpellResult{Target: &character.Unit, Outcome: core.OutcomeHit, Damage: 500})
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	}
	before := character.GetStats()

	heal(19750) // Flash of Light rank 1
	if buff.IsActive() {
		t.Fatalf("Flash of Light raised the buff")
	}

	heal(25292) // Holy Light rank 9
	if !buff.IsActive() {
		t.Fatalf("Holy Light raised no buff")
	}
	if got := gained(character, before, stats.HealingPower); healing <= 0 || got != healing {
		t.Errorf("the buff grants %v healing power, want the row's %v", got, healing)
	}
	if got := gained(character, before, stats.SpellDamage); damage <= 0 || got != damage {
		t.Errorf("the buff grants %v spell damage, want the row's %v", got, damage)
	}
	if got := buff.Duration; got != row.Duration() {
		t.Errorf("the buff lasts %v, want the row's %v", got, row.Duration())
	}

	buff.Deactivate(sim)
	for _, rank := range []int32{2060, 5185, 331} { // Greater Heal, Healing Touch, Healing Wave rank 1
		heal(rank)
		if !buff.IsActive() {
			t.Errorf("rank %d raised no buff", rank)
		}
		buff.Deactivate(sim)
	}
}

// Vigilance Charm 18370's Vigilant 1302264 goes up with its dodge and its charges, and each attack the
// wearer dodges uses one.
func TestVigilanceCharmSpendsAChargePerDodge(t *testing.T) {
	sim, character := trinketWarrior(t, 18370)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 18370, core.CooldownTypeSurvival)
	buff, charges := countdownBuff(t, character, 1302264)
	if got := gained(character, before, stats.DodgePercent); got <= 0 {
		t.Errorf("the buff grants %v dodge, want the row's", got)
	}

	enemy := sim.Encounter.ActiveTargetUnits[0]
	takeHit(t, sim, character, meleeSwing(enemy))
	if got := buff.GetStacks(); !buff.IsActive() || got != charges {
		t.Errorf("after a landed hit taken the buff has %d charges, want all %d", got, charges)
	}

	for dodged := int32(1); dodged < charges; dodged++ {
		dodgeSwing(t, sim, character, enemy)
		if got := buff.GetStacks(); !buff.IsActive() || got != charges-dodged {
			t.Fatalf("after %d dodges the buff has %d charges, want %d", dodged, got, charges-dodged)
		}
	}
	dodgeSwing(t, sim, character, enemy)
	if buff.IsActive() {
		t.Errorf("the buff is still up after %d dodges, want it gone", charges)
	}
}

// Edits the store's row of a spell for the test, restoring it afterwards, and returns the row. The
// effects are copied so an edit to one does not reach the original.
func editSpellRow(t *testing.T, id int32, edit func(*spelldata.Spell)) *spelldata.Spell {
	t.Helper()
	row := spelldata.MustFind(id)
	original := *row
	row.Effects = slices.Clone(row.Effects)
	edit(row)
	t.Cleanup(func() { *row = original })
	return row
}

// A warrior wearing the extra attack item, who swings only when the test deals a hit. The returned
// func counts the procs of the extra attack the spell's first effect grants.
func extraAttackWearer(t *testing.T, itemID int32, rowID int32) (*core.Simulation, *core.Character, func() int32) {
	t.Helper()
	var sim *core.Simulation
	var character *core.Character
	if core.GetItemByID(itemID).Type == proto.ItemType_ItemTypeTrinket {
		sim, character = trinketWarrior(t, itemID)
	} else {
		sim, character = weaponWearer(t, proto.Class_ClassWarrior, itemID, 1)
	}
	character.AutoAttacks.CancelAutoSwing(sim)
	granted := spelldata.MustFind(rowID).EffectN(1).Trigger()
	extraAttack := character.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: granted.ID})
	perProc := int32(granted.ExtraAttacksEffect().BasePoints)
	if extraAttack == nil || perProc <= 0 {
		t.Fatalf("%d registers no extra attack", itemID)
	}
	enemy := character.CurrentTarget
	return sim, character, func() int32 { return extraAttack.SpellMetrics[enemy.UnitIndex].Casts / perProc }
}

// Checks registerExtraAttackVersus's rule for an item: on a target of the family it rolls the spell's
// column, on any other target the column divided by the factor, and states that chance against its
// current target.
func expectExtraAttackVersus(t *testing.T, itemID int32, name string, rowID int32, family proto.CreatureFamily) {
	t.Helper()
	row := editSpellRow(t, rowID, func(s *spelldata.Spell) { s.ICDMs = 0 })
	column, factor := float64(row.ProcChance)/100, row.EffectN(2).BasePoints
	if column <= 0 || factor <= 1 {
		t.Fatalf("%d states a chance of %v and a factor of %v, want a chance and a factor above 1 to tell the two apart", rowID, column, factor)
	}

	for _, target := range []struct {
		family proto.CreatureFamily
		want   float64
	}{{family, column}, {proto.CreatureFamily_CreatureFamilyUnknown, column / factor}} {
		t.Run(target.family.String(), func(t *testing.T) {
			sim, character, procs := extraAttackWearer(t, itemID, rowID)
			enemy := character.CurrentTarget
			enemy.CreatureFamily = target.family
			trigger := character.GetAura(name)
			if trigger == nil || trigger.Dpm == nil {
				t.Fatalf("%d registers no proc on a chance manager", itemID)
			}
			if got := trigger.Dpm.Chance(core.ProcMaskMeleeMHAuto, sim); math.Abs(got-target.want) > 1e-9 {
				t.Errorf("the stated chance against the current target is %v, want %v", got, target.want)
			}
			swing := meleeSwing(&character.Unit)
			const hits = 40000
			for range hits {
				character.OnSpellHitDealt(sim, swing, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
			}
			stepTo(t, sim, sim.CurrentTime+time.Millisecond)

			if spread := 5 * math.Sqrt(hits*target.want*(1-target.want)); math.Abs(float64(procs())-hits*target.want) > spread {
				t.Errorf("%d of %d landed melee hits procced it, want %v within %v", procs(), hits, hits*target.want, spread)
			}

			granted := spelldata.MustFind(rowID).EffectN(1).Trigger()
			extraAttack := character.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: granted.ID})
			lines := damageLines(sim, func() { extraAttack.CalcAndDealDamage(sim, enemy, 100, extraAttack.OutcomeAlwaysHit) })
			wantTag := ""
			if target.family == family {
				wantTag = fmt.Sprintf("%s (%s): {ItemID: %d} x%v proc chance]", strings.TrimPrefix(enemy.MobType.String(), "MobType"), strings.TrimPrefix(family.String(), "CreatureFamily"), itemID, factor)
			}
			if len(lines) != 1 || versusTag(lines[0]) != wantTag {
				t.Errorf("%d's swing on a %v logs %q, want one line tagged %q", itemID, target.family, lines, wantTag)
			}
		})
	}
}

// Hand of Justice 11815 rolls 15600's ProcChance on each landed melee hit on a Dwarf, and on any other
// target the column divided by its second effect's value (the rule registerExtraAttackVersus states).
func TestHandOfJusticeIsLikelierAgainstDwarves(t *testing.T) {
	expectExtraAttackVersus(t, 11815, "Hand of Justice", 15600, proto.CreatureFamily_CreatureFamilyDwarf)
}

// Blackhand's Breadth 13965 marks the target with 1318944's crit chance for the wearer's hits on it,
// doubled on an Orc or an Ogre, where the combat log names the item for all of it. The wearer's stats
// sheet lists the doubling against both families.
func TestBlackhandsBreadthDoublesItsMarkOnOrcsAndOgres(t *testing.T) {
	_, wearer := trinketWarriorFacing(t, 13965, 810, 0, proto.MobType_MobTypeHumanoid)
	playerStats := &proto.PlayerStats{}
	wearer.FillPlayerStats(playerStats)
	if sheet := playerStats.VersusEffects; len(sheet) != 1 || core.ProtoToActionID(sheet[0].Source) != (core.ActionID{ItemID: 13965}) ||
		sheet[0].ItemId != 13965 || sheet[0].Kind != proto.VersusEffectKind_VersusEffectKindCritChance ||
		sheet[0].Multiplier != 2 || !slices.Equal(sheet[0].CreatureFamilies, []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilyOrc, proto.CreatureFamily_CreatureFamilyOgre}) {
		t.Errorf("the stats sheet lists %v, want the crit chance doubled against Orcs and Ogres", sheet)
	}

	crit := spelldata.MustFind(1318944).EffectN(1).BaseValue()
	if crit <= 0 {
		t.Fatal("1318944 states no crit chance")
	}
	for _, c := range []struct {
		family proto.CreatureFamily
		want   float64
		tag    string
	}{
		{proto.CreatureFamily_CreatureFamilyOrc, 2 * crit, fmt.Sprintf("Humanoid (Orc): {ItemID: 13965} +%v%% crit chance]", 2*crit)},
		{proto.CreatureFamily_CreatureFamilyOgre, 2 * crit, fmt.Sprintf("Humanoid (Ogre): {ItemID: 13965} +%v%% crit chance]", 2*crit)},
		{proto.CreatureFamily_CreatureFamilyDwarf, crit, ""},
	} {
		sim, character := trinketWarriorFacing(t, 13965, 810, 0, proto.MobType_MobTypeHumanoid)
		enemy := character.CurrentTarget
		enemy.CreatureFamily = c.family
		table := character.AttackTables[enemy.UnitIndex]
		before := table.BonusCritPercent
		if use := character.GetSpell(core.ActionID{ItemID: 13965}); use == nil || !use.Cast(sim, enemy) {
			t.Fatal("13965 could not be used")
		}
		if got := table.BonusCritPercent - before; got != c.want {
			t.Errorf("the mark on a %v adds %v%% crit, want %v", c.family, got, c.want)
		}

		mainHand := character.AutoAttacks.MHAuto()
		lines := damageLines(sim, func() { mainHand.CalcAndDealDamage(sim, enemy, 100, mainHand.OutcomeAlwaysHit) })
		if len(lines) != 1 || versusTag(lines[0]) != c.tag {
			t.Errorf("a swing on a marked %v logs %q, want one line tagged %q", c.family, lines, c.tag)
		}
	}
}

// Hand of Justice 11815 grants nothing on a landed melee hit inside 15600's cooldown after a proc, and
// rolls again once the cooldown ends.
func TestHandOfJusticeRestsForItsRowsCooldown(t *testing.T) {
	editSpellRow(t, 15600, func(s *spelldata.Spell) {
		s.ProcChance, s.ProcChanceSource = 100, spelldata.ProcChanceColumn
		s.EffectN(2).BasePoints = 1
	})
	cooldown := spelldata.MustFind(15600).ICD()
	if cooldown <= 0 {
		t.Fatalf("15600 states a cooldown of %v, want one", cooldown)
	}

	sim, character, procs := extraAttackWearer(t, 11815, 15600)

	start := sim.CurrentTime
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := procs(); got != 1 {
		t.Fatalf("a landed melee hit procced it %d times, want once", got)
	}
	stepTo(t, sim, start+cooldown-time.Millisecond)
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := procs(); got != 1 {
		t.Errorf("a hit 1 ms before the cooldown ends procced it %d times in all, want once still", got)
	}
	stepTo(t, sim, start+cooldown)
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := procs(); got != 2 {
		t.Errorf("a hit as the cooldown ends procced it %d times in all, want twice", got)
	}
}

// Mark of the Chosen 17774 puts up 21970 for its spell's duration on a melee, ranged or harmful spell
// hit taken, and a heal taken never does. After a proc of any kind every hit rests for 21969's
// cooldown.
func TestMarkOfTheChosenProcsOnHitsTakenAndRests(t *testing.T) {
	editSpellRow(t, 21969, func(s *spelldata.Spell) {
		s.ProcChance, s.ProcChanceSource = 100, spelldata.ProcChanceColumn
	})
	cooldown, duration := spelldata.MustFind(21969).ICD(), spelldata.MustFind(21970).Duration()
	if duration <= 0 || cooldown <= duration {
		t.Fatalf("21969's cooldown is %v and 21970 lasts %v, want a buff that ends inside the cooldown", cooldown, duration)
	}
	wearer := func(t *testing.T) (*core.Simulation, *core.Character, *core.Aura) {
		t.Helper()
		sim, character := trinketWarrior(t, 17774)
		buff := character.GetAura("Mark of the Chosen Proc")
		if buff == nil {
			t.Fatal("17774 registers no proc buff")
		}
		return sim, character, buff
	}

	t.Run("heal taken", func(t *testing.T) {
		sim, character, buff := wearer(t)
		heal := &core.Spell{ProcMask: core.ProcMaskSpellHealing, SpellSchool: core.SpellSchoolHoly, Unit: &character.Unit}
		character.OnHealTaken(sim, heal, &core.SpellResult{Target: &character.Unit, Outcome: core.OutcomeHit, Damage: 100})
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
		if buff.IsActive() {
			t.Error("a heal taken put the buff up, want no buff")
		}
	})

	for _, hit := range []struct {
		name  string
		spell func(*core.Unit) *core.Spell
	}{{"melee", meleeSwing}, {"ranged", rangedShot}, {"spell", fireSpell}} {
		t.Run(hit.name, func(t *testing.T) {
			sim, character, buff := wearer(t)
			takeHit(t, sim, character, hit.spell(sim.Encounter.ActiveTargetUnits[0]))
			if !buff.IsActive() || buff.Duration != duration {
				t.Errorf("after a %s hit taken the buff is active %v and lasts %v, want it active for the row's %v", hit.name, buff.IsActive(), buff.Duration, duration)
			}
		})
	}

	t.Run("cooldown", func(t *testing.T) {
		sim, character, buff := wearer(t)
		enemy := sim.Encounter.ActiveTargetUnits[0]
		start := sim.CurrentTime
		takeHit(t, sim, character, meleeSwing(enemy))
		// stepTo stops after 10,000 steps, fewer than the sim takes to cross the whole cooldown after
		// a hit taken, so the cooldown is crossed in 10 s legs.
		for at := start + 10*time.Second; at < start+cooldown; at += 10 * time.Second {
			stepTo(t, sim, at)
		}
		stepTo(t, sim, start+cooldown-time.Millisecond)
		takeHit(t, sim, character, rangedShot(enemy))
		if buff.IsActive() {
			t.Error("a ranged hit taken 1 ms before a melee proc's cooldown ends put the buff up, want none")
		}
		stepTo(t, sim, start+cooldown)
		takeHit(t, sim, character, fireSpell(enemy))
		if !buff.IsActive() {
			t.Error("a spell hit taken as the cooldown ends left the buff down, want it up")
		}
	})
}

// The Lion Horn of Stormwind 14557 rolls half of 20847's column on a melee hit taken, and the whole
// column when the encounter is in Strongholds and Cities.
func TestLionHornOfStormwindDoublesItsChanceInStrongholdsAndCities(t *testing.T) {
	row := editSpellRow(t, 20847, func(s *spelldata.Spell) { s.ICDMs = 0 })
	column := row.StatedChance()
	if row.ICD() != 0 || column <= 0 || column >= 1 {
		t.Fatalf("20847's copy rests %v and states a chance of %v, want no cooldown and a chance between none and certain", row.ICD(), column)
	}

	for _, tc := range []struct {
		name  string
		areas []proto.AreaType
		want  float64
	}{
		{"outside Strongholds and Cities", nil, column / 2},
		{"in Strongholds and Cities", []proto.AreaType{proto.AreaType_AreaTypeStrongholdsCities}, column},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, character := trinketWarriorFacing(t, 14557, 0, 0, proto.MobType_MobTypeUnknown, tc.areas...)
			buff := character.GetAura("The Lion Horn of Stormwind Proc")
			if buff == nil {
				t.Fatal("14557 registers no proc buff")
			}
			enemy := sim.Encounter.ActiveTargetUnits[0]
			const hits = 4000
			var procs int
			for range hits {
				buff.Deactivate(sim)
				takeHit(t, sim, character, meleeSwing(enemy))
				if buff.IsActive() {
					procs++
				}
			}
			mean, deviation := tc.want*hits, math.Sqrt(tc.want*(1-tc.want)*hits)
			if math.Abs(float64(procs)-mean) > 4*deviation {
				t.Errorf("%d melee hits taken %s procced it %d times, want about %.0f", hits, tc.name, procs, mean)
			}
		})
	}
}

// Each area effect lists its factor under its source on the stats sheet, in an encounter in none of its
// areas as in one of them: the item, or the spell of a set bonus.
func TestAreaFactorsListUnderTheirSourceOnTheSheet(t *testing.T) {
	const (
		heroism, everlook, lionHorn, uthers, secondWind, banana = 19287, 274760, 14557, 11302, 11819, 270226
		kroldok, violet, defias, rotmender                      = 1324298, 1324318, 1324684, 1321560
	)
	cities := []proto.AreaType{proto.AreaType_AreaTypeStrongholdsCities}
	forest := []proto.AreaType{proto.AreaType_AreaTypeForestGrassland}
	trinket := func(id int32) *proto.EquipmentSpec {
		return equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: id})
	}
	kroldokRow, violetRow, defiasRow := spelldata.MustFind(1324296), spelldata.MustFind(1324315), spelldata.MustFind(1324683)
	secondWindRow, bananaRow, siphonRow := spelldata.MustFind(15604), spelldata.MustFind(1287571), spelldata.MustFind(1321558)
	secondEffect := func(row *spelldata.Spell) float64 { return row.EffectN(2).BaseValue() / row.EffectN(1).BaseValue() }
	// The value is the factor, or a flat heal's amount.
	type entry struct {
		source core.ActionID
		kind   proto.VersusEffectKind
		value  float64
		areas  []proto.AreaType
	}
	procChance, effect := proto.VersusEffectKind_VersusEffectKindProcChance, proto.VersusEffectKind_VersusEffectKindEffect
	for _, tc := range []struct {
		name      string
		class     proto.Class
		equipment *proto.EquipmentSpec
		want      []entry
	}{
		{"Darkmoon Card: Heroism", proto.Class_ClassWarrior, trinket(heroism), []entry{{core.ActionID{ItemID: heroism}, procChance, 2, cities}}},
		{"Everlook Delivery Bot", proto.Class_ClassWarrior, trinket(everlook),
			[]entry{{core.ActionID{ItemID: everlook}, proto.VersusEffectKind_VersusEffectKindHitsNeeded, 2, []proto.AreaType{proto.AreaType_AreaTypeSnowy}}}},
		{"The Lion Horn of Stormwind", proto.Class_ClassWarrior, trinket(lionHorn), []entry{{core.ActionID{ItemID: lionHorn}, procChance, 2, cities}}},
		{"Uther's Strength", proto.Class_ClassWarrior, trinket(uthers),
			[]entry{{core.ActionID{ItemID: uthers}, procChance, 2, []proto.AreaType{proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted}}}},
		{"Second Wind", proto.Class_ClassPaladin, trinket(secondWind),
			[]entry{{core.ActionID{ItemID: secondWind}, proto.VersusEffectKind_VersusEffectKindRestore, float64(secondWindRow.AreaMultiplier),
				[]proto.AreaType{proto.AreaType_AreaTypeMountainous}}}},
		{"Golden Banana", proto.Class_ClassWarrior, trinket(banana), []entry{
			{core.ActionID{ItemID: banana}, effect, float64(bananaRow.AreaMultiplier), forest},
			{core.ActionID{ItemID: banana}, proto.VersusEffectKind_VersusEffectKindDuration, float64(bananaRow.AreaDurationMultiplier), forest},
		}},
		{"Krol'dok Battlegear", proto.Class_ClassWarrior, setPieces(kroldokPieces(4)),
			[]entry{{core.ActionID{SpellID: kroldok}, proto.VersusEffectKind_VersusEffectKindFlatHeal, kroldokRow.EffectN(2).BasePoints, cities}}},
		{"Violet Sorcerer's Vestments", proto.Class_ClassPaladin, setPieces(violetFour()), []entry{{core.ActionID{SpellID: violet}, effect, secondEffect(violetRow), cities}}},
		{"Defias Enforcer's Garb", proto.Class_ClassWarrior, setPieces(map[proto.ItemSlot]int32{
			proto.ItemSlot_ItemSlotHead: 287019, proto.ItemSlot_ItemSlotShoulder: 276741, proto.ItemSlot_ItemSlotChest: 287020,
			proto.ItemSlot_ItemSlotLegs: 276746, proto.ItemSlot_ItemSlotFeet: 287021,
		}), []entry{{core.ActionID{SpellID: defias}, effect, secondEffect(defiasRow), []proto.AreaType{proto.AreaType_AreaTypeSwamp}}}},
		{"Rotmender's Raiment", proto.Class_ClassPaladin, setPieces(map[proto.ItemSlot]int32{
			proto.ItemSlot_ItemSlotChest: 286978, proto.ItemSlot_ItemSlotHands: 286979, proto.ItemSlot_ItemSlotWaist: 286980,
			proto.ItemSlot_ItemSlotLegs: 271207,
		}), []entry{{core.ActionID{SpellID: rotmender}, proto.VersusEffectKind_VersusEffectKindRestore, float64(siphonRow.AreaMultiplier),
			[]proto.AreaType{proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted}}}},
	} {
		for _, areas := range [][]proto.AreaType{nil, tc.want[0].areas[:1]} {
			_, character := itemWearerIn(t, tc.class, tc.equipment, areas...)
			playerStats := &proto.PlayerStats{}
			character.FillPlayerStats(playerStats)
			var got []entry
			for _, sheet := range playerStats.VersusEffects {
				if len(sheet.AreaTypes) > 0 {
					value := sheet.Multiplier
					if sheet.Kind == proto.VersusEffectKind_VersusEffectKindFlatHeal {
						value = sheet.Amount
					}
					got = append(got, entry{core.ProtoToActionID(sheet.Source), sheet.Kind, value, sheet.AreaTypes})
				}
			}
			if !slices.EqualFunc(got, tc.want, func(a, b entry) bool {
				return a.source == b.source && a.kind == b.kind && a.value == b.value && slices.Equal(a.areas, b.areas)
			}) {
				t.Errorf("%s in %v: the stats sheet lists %v, want %v", tc.name, areas, got, tc.want)
			}
		}
	}
}

// Draconic Infused Emblem 22268's 1318931 rolls the spell's chance on every landed harmful spell hit,
// one that deals no damage and a magic spell with no proc mask, as a curse is, too, and on nothing
// else. Two worn copies roll once each.
func TestDraconicInfusedEmblemRollsOnLandedSpellHits(t *testing.T) {
	const hurricaneTick, flamestrikeTick = 1278759, 1279990
	if !spelldata.MustFind(hurricaneTick).IsAProc() || spelldata.MustFind(flamestrikeTick).IsAProc() {
		t.Fatalf("want %d's row a proc and %d's not one", hurricaneTick, flamestrikeTick)
	}
	wearer := func(t *testing.T) (*core.Simulation, *core.Character, *core.Aura) {
		t.Helper()
		sim, character := trinketWarrior(t, 22268)
		buff := character.GetAuraByID(core.ActionID{SpellID: 1318930})
		if buff == nil {
			t.Fatal("22268 registers no 1318930")
		}
		return sim, character, buff
	}
	// How many of the given events put the buff up, taking it down before each.
	procs := func(t *testing.T, sim *core.Simulation, buff *core.Aura, events int, event func()) int {
		t.Helper()
		var procs int
		for range events {
			buff.Deactivate(sim)
			event()
			stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
			if buff.IsActive() {
				procs++
			}
		}
		return procs
	}

	chance := spelldata.MustFind(1318931).StatedChance()
	if chance <= 0 || chance >= 1 {
		t.Fatalf("1318931 states a chance of %v, want one between none and certain", chance)
	}
	for _, copies := range []struct {
		name   string
		second int32
		want   float64
	}{
		{"chance", 0, chance},
		{"chance with two copies", 22268, 1 - (1-chance)*(1-chance)},
	} {
		t.Run(copies.name, func(t *testing.T) {
			equipment := equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 22268})
			equipment.Items[proto.ItemSlot_ItemSlotTrinket2].Id = copies.second
			sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, equipment)
			buff := character.GetAuraByID(core.ActionID{SpellID: 1318930})
			if buff == nil {
				t.Fatal("22268 registers no 1318930")
			}
			spell := fireSpell(&character.Unit)
			const hits = 4000
			got := procs(t, sim, buff, hits, func() {
				character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
			})
			mean, deviation := copies.want*hits, math.Sqrt(copies.want*(1-copies.want)*hits)
			if math.Abs(float64(got)-mean) > 4*deviation {
				t.Errorf("%d landed spell hits procced it %d times, want about %.0f", hits, got, mean)
			}
		})
	}

	for _, event := range []struct {
		name string
		want int
		deal func(*core.Simulation, *core.Character, *core.Spell)
	}{
		{"landed hit with no damage", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit})
		}},
		{"landed magic spell with no proc mask", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			spell.ProcMask = core.ProcMaskEmpty
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit})
		}},
		{"landed Judgement", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			spell.ActionID, spell.Flags = core.ActionID{SpellID: 20271}, core.SpellFlagPassiveSpell
			spell.ProcMask, spell.DefenseType = core.ProcMaskEmpty, core.DefenseTypeNone
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit})
		}},
		{"landed heal", 0, func(sim *core.Simulation, character *core.Character, _ *core.Spell) {
			character.OnHealDealt(sim, healSpell(&character.Unit), &core.SpellResult{Target: &character.Unit, Outcome: core.OutcomeHit, Damage: 100})
		}},
		{"cast with no hit", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			character.OnCastComplete(sim, spell)
		}},
		{"miss", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeMiss})
		}},
		{"damage over time tick", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			character.OnPeriodicDamageDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}},
		{"landed hit of a proc", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			spell.Flags |= core.SpellFlagProc
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}},
		{"landed hit of a spell fired as a proc whose row is one", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			spell.Flags |= core.SpellFlagPassiveSpell | core.SpellFlagProc
			spell.ActionID = core.ActionID{SpellID: hurricaneTick}
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}},
		{"landed hit of a spell fired as a proc whose row is not one", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell) {
			spell.Flags |= core.SpellFlagPassiveSpell
			spell.ActionID = core.ActionID{SpellID: flamestrikeTick}
			character.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}},
	} {
		t.Run(event.name, func(t *testing.T) {
			editSpellRow(t, 1318931, func(s *spelldata.Spell) {
				s.ProcChance, s.ProcChanceSource = 100, spelldata.ProcChanceColumn
			})
			sim, character, buff := wearer(t)
			spell := fireSpell(&character.Unit)
			if got := procs(t, sim, buff, 1, func() { event.deal(sim, character, spell) }); got != event.want {
				t.Errorf("a %s procced it %d times, want %d", event.name, got, event.want)
			}
		})
	}
}

// Flamebreak Talisman 280071's use grants 1315878's first Agility, and its second on top when any enemy
// in the encounter is an elemental, by its type or by a family of that type.
func TestFlamebreakTalismanAddsItsSecondAgilityAgainstAnElemental(t *testing.T) {
	row := spelldata.MustFind(1315878)
	first, second := row.EffectN(1).BaseValue(), row.EffectN(2).BaseValue()
	if first <= 0 || second <= 0 {
		t.Fatalf("1315878 grants %v and %v Agility, nothing to check", first, second)
	}
	for _, c := range []struct {
		name   string
		target *proto.Target
		want   float64
	}{
		{"Beast", &proto.Target{Name: "target", Level: 60, MobType: proto.MobType_MobTypeBeast}, first},
		{"Elemental", &proto.Target{Name: "target", Level: 60, MobType: proto.MobType_MobTypeElemental}, first + second},
		{"Fire Elemental family", &proto.Target{Name: "target", Level: 60, CreatureFamily: proto.CreatureFamily_CreatureFamilyFireElemental}, first + second},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, character := itemWearerAgainst(t, proto.Class_ClassWarrior, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 280071}),
				&proto.Target{Name: "other", Level: 60, MobType: proto.MobType_MobTypeHumanoid}, c.target)
			use := character.GetSpell(core.ActionID{ItemID: 280071})
			if use == nil {
				t.Fatal("280071 registers no use")
			}
			before := character.GetStat(stats.Agility)
			use.Cast(sim, character.CurrentTarget)
			if got := character.GetStat(stats.Agility) - before; got != c.want {
				t.Errorf("the use against a %s added %v Agility, want %v", c.name, got, c.want)
			}
		})
	}
}

// Flame Buffet 9658's stacks add their amount to a fire hit at its coefficient, outlast the dragonling, go on expiry.
func TestFlameBuffetStacksRaiseTheFireDamageTakenAtTheSpellsCoefficient(t *testing.T) {
	sim, character := trinketWarrior(t, 16022)
	character.AutoAttacks.CancelAutoSwing(sim)
	dragonling := ownedGuardian(character, "Arcanite Dragonling")
	if dragonling == nil {
		t.Fatal("the wearer of 16022 owns no Arcanite Dragonling")
	}
	taken := spelldata.MustFind(9658).FirstAura(dbcenums.A_MOD_DAMAGE_TAKEN)
	perStack := taken.BasePoints + taken.PPL*float64(dragonling.Level-int32(taken.BaseLevel))
	if perStack <= 0 || taken.Misc != int32(core.SpellSchoolFire) {
		t.Fatalf("9658 states %v fire damage taken a stack, want a positive amount on fire alone", perStack)
	}
	target := character.CurrentTarget
	breath := dragonling.GetSpell(core.ActionID{SpellID: 8873})
	hit := func() float64 {
		result := breath.CalcDamage(sim, target, 100, breath.OutcomeAlwaysHit)
		defer breath.DisposeResult(result)
		return result.Damage
	}

	start := sim.CurrentTime
	character.GetSpell(core.ActionID{ItemID: 16022}).Cast(sim, target)
	stepTo(t, sim, start+spelldata.MustFind(19804).Duration())
	debuff := target.GetAuraByID(core.ActionID{SpellID: 9658})
	if dragonling.IsEnabled() || debuff == nil || !debuff.IsActive() || debuff.GetStacks() == 0 {
		t.Fatal("as the summon runs out, the dragonling is up or its target carries no Flame Buffet stack")
	}
	stacks := float64(debuff.GetStacks())
	with := hit()

	stepTo(t, sim, debuff.ExpiresAt())
	if debuff.IsActive() {
		t.Fatal("the debuff is still up after it expires")
	}
	if got, want := with-hit(), breath.BonusCoefficient*stacks*perStack; breath.BonusCoefficient == 0 || math.Abs(got-want) > 1e-9 {
		t.Errorf("the stacks add %v to a fire hit at coefficient %v, want %v", got, breath.BonusCoefficient, want)
	}
}

// A warrior with or without Arcanite Dragonling 16022 beside the raid's, on two targets with some fire resistance.
func dragonlingFight(worn bool, raid int32, iterations int32) *proto.RaidSimRequest {
	trinket := core.TernaryInt32(worn, 16022, 0)
	resistances := make([]float64, stats.ProtoStatsLen)
	resistances[proto.Stat_StatFireResistance] = 60
	return &proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 7, Iterations: iterations},
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name: "Wearer", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
				ClassOptions: &proto.WarriorOptions{DefaultStance: proto.WarriorStance_WarriorStanceBerserker}}}},
			Equipment:   equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: trinket}),
			Consumables: &proto.ConsumesSpec{},
			Buffs:       &proto.IndividualBuffs{},
			Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{
				Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
					SpellId: core.ActionID{ItemID: 16022}.ToProto()}}}}}},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{ArcaniteDragonlings: raid}),
		Encounter: &proto.Encounter{Duration: 110, Targets: []*proto.Target{
			{Name: "main target", Level: 63, Stats: resistances}, {Name: "second target", Level: 63, Stats: resistances}}},
	}
}

// The Flame Buffets 9658 that land on each target a fight.
func flameBuffetLandings(t *testing.T, fight *proto.RaidSimRequest) (first, second float64) {
	t.Helper()
	result := core.RunRaidSim(fight)
	if result.Error != nil {
		t.Fatalf("the sim failed: %s", result.Error.Message)
	}
	on := func(target *proto.UnitMetrics) float64 {
		for _, aura := range target.Auras {
			if aura.Id.GetSpellId() == 9658 {
				return aura.ProcsAvg
			}
		}
		return 0
	}
	return on(result.EncounterMetrics.Targets[0]), on(result.EncounterMetrics.Targets[1])
}

// Each of the raid's dragonlings lands Flame Buffet 9658 on the raid's target as often as a worn one. The worn one's
// Flame Breath can hold a cast back, so the counts agree within 3%.
func TestTheRaidsArcaniteDragonlingsLandLikeAWornOne(t *testing.T) {
	one, _ := flameBuffetLandings(t, dragonlingFight(true, 0, 4000))
	if one == 0 {
		t.Fatal("a worn Arcanite Dragonling lands no Flame Buffet")
	}
	for _, tc := range []struct {
		worn        bool
		raid        int32
		dragonlings float64
	}{{false, 1, 1}, {true, 2, 3}, {false, 5, 5}} {
		main, second := flameBuffetLandings(t, dragonlingFight(tc.worn, tc.raid, 4000))
		if want := tc.dragonlings * one; math.Abs(main-want) > 0.03*want {
			t.Errorf("worn %v with %d in the raid lands %.3f a fight, want %.3f within 3%%", tc.worn, tc.raid, main, want)
		}
		if second != 0 {
			t.Errorf("worn %v with %d in the raid lands %.3f a fight on the second target, want 0", tc.worn, tc.raid, second)
		}
	}
}

// With the first target not up at the pull, the raid's dragonlings attack the one the raid starts on.
func TestTheRaidsArcaniteDragonlingsAttackTheTargetTheRaidStartsOn(t *testing.T) {
	fight := dragonlingFight(false, 5, 100)
	fight.Encounter.Targets[0].DisabledAtStart = true
	if down, up := flameBuffetLandings(t, fight); down != 0 || up == 0 {
		t.Errorf("they land %.3f a fight on the target that is down and %.3f on the one that is up, want none and some", down, up)
	}
}

// The raid's dragonlings and a worn one stack one Flame Buffet 9658, worth its amount a stack.
func TestTheRaidsArcaniteDragonlingsStackTheWornOnesDebuff(t *testing.T) {
	sim := core.NewSim(dragonlingFight(true, 5, 1), simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	target := sim.Encounter.AllTargets[0]
	debuff := target.GetAuraByID(core.ActionID{SpellID: 9658})
	perStack := spelldata.MustFind(9658).FirstAura(dbcenums.A_MOD_DAMAGE_TAKEN).AverageAt(core.CharacterLevel)
	full := false
	for sim.CurrentTime < 109*time.Second && !sim.Step() {
		full = full || debuff.GetStacks() == debuff.MaxStacks
		if got, want := target.PseudoStats.SchoolBonusSpellDamage[stats.SchoolIndexFire], perStack*float64(debuff.GetStacks()); math.Abs(got-want) > 1e-9 {
			t.Fatalf("at %v the target takes %v more fire damage at %d stacks, want %v", sim.CurrentTime, got, debuff.GetStacks(), want)
		}
	}
	worn := ownedGuardian(sim.Raid.Parties[0].Players[0].GetCharacter(), "Arcanite Dragonling")
	if landed := worn.GetSpell(core.ActionID{SpellID: 9658}).SpellMetrics[target.UnitIndex].Hits; landed == 0 {
		t.Error("the worn dragonling landed no Flame Buffet")
	}
	if !full {
		t.Errorf("6 dragonlings never reached %d stacks", debuff.MaxStacks)
	}
	if debuff.IsActive() {
		t.Error("the debuff is still up 45 s after the dragonlings left")
	}
}

// Two worn copies of Orb of Fire 12805 each cast 13441 on a hit that procs both, and with an ICD on
// the trigger each copy waits out its own.
func TestOrbOfFireWornTwiceCastsOncePerCopy(t *testing.T) {
	const icd = 8 * time.Second
	editSpellRow(t, 16982, func(s *spelldata.Spell) {
		s.ProcChance, s.ProcChanceSource, s.ICDMs = 100, spelldata.ProcChanceColumn, int32(icd.Milliseconds())
	})
	for _, copies := range []struct {
		second int32
		want   int32
	}{{0, 1}, {12805, 2}} {
		equipment := equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 12805})
		equipment.Items[proto.ItemSlot_ItemSlotTrinket2].Id = copies.second
		sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, equipment)
		firebolt := character.GetSpell(core.ActionID{SpellID: 13441})
		if firebolt == nil {
			t.Fatal("12805 registers no 13441")
		}
		casts := func() int32 { return firebolt.SpellMetrics[character.CurrentTarget.UnitIndex].Casts }

		dealHit(t, sim, character, meleeSwing(&character.Unit))
		if got := casts(); got != copies.want {
			t.Errorf("with %d worn a swing cast it %d times, want %d", copies.want, got, copies.want)
		}
		dealHit(t, sim, character, meleeSwing(&character.Unit))
		if got := casts(); got != copies.want {
			t.Errorf("with %d worn a swing inside the ICD cast it %d times in all, want %d", copies.want, got, copies.want)
		}
		stepTo(t, sim, sim.CurrentTime+icd)
		dealHit(t, sim, character, meleeSwing(&character.Unit))
		if got := casts(); got != 2*copies.want {
			t.Errorf("with %d worn a swing after the ICD cast it %d times in all, want %d", copies.want, got, 2*copies.want)
		}
	}
}

// Two worn copies of Scented Runewood Brooch 269741 each price a spell hit on the time of the cast that
// dealt it.
func TestScentedRunewoodBroochWornTwicePricesEachCopyOnTheCastTime(t *testing.T) {
	sim, character := wearing(t, proto.Class_ClassWarlock, &proto.Player_Warlock{Warlock: &proto.Warlock{}},
		map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 269741, proto.ItemSlot_ItemSlotTrinket2: 269741})
	damage := character.GetSpell(core.ActionID{SpellID: 1318324})
	if damage == nil {
		t.Fatal("269741 registers no 1318324")
	}
	enemy := character.CurrentTarget
	enemy.CreatureFamily = proto.CreatureFamily_CreatureFamilyFurbolg
	spell := fireSpell(&character.Unit)
	const castTime, landings = 2 * castTimeFloor, 6000
	for range landings {
		result := &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100}
		spell.CurCast.CastTime = castTime
		character.OnCastResult(sim, spell, result)
		character.OnSpellHitDealt(sim, spell, result)
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	}
	want := castTimeChance(t, 1318323, castTime)
	mean, deviation := 2*want*landings, math.Sqrt(2*want*(1-want)*landings)
	if got := float64(damage.SpellMetrics[enemy.UnitIndex].Casts); math.Abs(got-mean) > 4*deviation {
		t.Errorf("%d hits of a %v cast cast it %v times with two worn, want about %.0f", landings, castTime, got, mean)
	}
}

func TestScentedRunewoodBroochPricesASecondCastInTheInstantOnItsOwnCastTime(t *testing.T) {
	sim, character := wearing(t, proto.Class_ClassWarlock, &proto.Player_Warlock{Warlock: &proto.Warlock{}},
		map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 269741})
	damage := character.GetSpell(core.ActionID{SpellID: 1318324})
	if damage == nil {
		t.Fatal("269741 registers no 1318324")
	}
	enemy := character.CurrentTarget
	enemy.CreatureFamily = proto.CreatureFamily_CreatureFamilyFurbolg
	spell := fireSpell(&character.Unit)
	const hardcast, steps = 3 * castTimeFloor, 6000
	// A spell's results are pooled: the instant cast in the same instant hands back the hardcast's result.
	result := &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100}
	for range steps {
		for _, castTime := range []time.Duration{hardcast, 0} {
			spell.CurCast.CastTime = castTime
			character.OnCastResult(sim, spell, result)
			character.OnSpellHitDealt(sim, spell, result)
		}
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	}
	slow, instant := castTimeChance(t, 1318323, hardcast), castTimeChance(t, 1318323, 0)
	mean := (slow + instant) * steps
	deviation := math.Sqrt((slow*(1-slow) + instant*(1-instant)) * steps)
	if got := float64(damage.SpellMetrics[enemy.UnitIndex].Casts); math.Abs(got-mean) > 4*deviation {
		t.Errorf("%d hardcasts each followed by an instant in the instant cast it %v times, want about %.0f", steps, got, mean)
	}
}

// Shard of the Scale 17064 restores 1305426's mana and Bark of the Scale 278476 1307791's health on the
// kill of a Dragonkin and of nothing else.
func TestScaleTrinketsRestoreOnADragonkinKill(t *testing.T) {
	for _, tc := range []struct {
		itemID int32
		want   float64
		value  func(character *core.Character) float64
	}{
		{17064, spelldata.MustFind(1305426).EnergizeEffect().Average(), (*core.Character).CurrentMana},
		{278476, spelldata.MustFind(1307791).HealEffect().Average(), (*core.Character).CurrentHealth},
	} {
		restored := func(mobType proto.MobType) float64 {
			equipment := equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: tc.itemID})
			sim, character := itemWearerAgainst(t, proto.Class_ClassPaladin, equipment,
				&proto.Target{Name: "target", Level: 60, MobType: mobType}, &proto.Target{Name: "second", Level: 60})
			withoutSpellCrit(sim, character)
			character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}))
			character.RemoveHealth(sim, character.CurrentHealth()/2)
			before := tc.value(character)
			sim.Encounter.AllTargets[0].Die(sim, 1)
			stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
			return tc.value(character) - before
		}
		if got := restored(proto.MobType_MobTypeBeast); got != 0 {
			t.Errorf("%d restored %v on a Beast's death, want none", tc.itemID, got)
		}
		if got := restored(proto.MobType_MobTypeDragonkin); tc.want <= 0 || math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%d restored %v on a Dragonkin's death, want %v", tc.itemID, got, tc.want)
		}
	}
}

// A druid wearing Prism of Duality 278304 against one level 60 target, in an encounter long enough for
// the rate checks, with the two spells its proc casts.
func prismOfDualityWearer(t *testing.T, family proto.CreatureFamily) (*core.Simulation, *core.Character, [2]*core.Spell) {
	t.Helper()
	sim, character := itemWearerInEncounter(t, proto.Class_ClassDruid, equipping(proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 278304}),
		&proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60, CreatureFamily: family}}, Duration: 7200})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Prism of Duality")
	bolts := [2]*core.Spell{character.GetSpell(core.ActionID{SpellID: 1308131}), character.GetSpell(core.ActionID{SpellID: 1308132})}
	if proc == nil || proc.Dpm != nil || bolts[0] == nil || bolts[1] == nil {
		t.Fatal("278304 registers no 1308131 or 1308132, or no proc that rolls its own chance")
	}
	return sim, character, bolts
}

// Prism of Duality 278304 rolls 1308128 on each landed harmful spell at 1308128's procs per minute on the
// cast time of that spell's cast. Each proc casts Nature 1308131 or Arcane 1308132, one in two each.
func TestPrismOfDualityRollsLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	t.Run("cast time", func(t *testing.T) {
		sim, character, bolts := prismOfDualityWearer(t, proto.CreatureFamily_CreatureFamilyUnknown)
		checkCastTimeRate(t, sim, character, 1308128, func() int32 { return procCasts(sim, bolts[0]) + procCasts(sim, bolts[1]) })
	})

	// A landing with no damage rolls only when its spell deals damage over time (EV-0297).
	t.Run("landing with no damage", func(t *testing.T) {
		sim, character, bolts := prismOfDualityWearer(t, proto.CreatureFamily_CreatureFamilyUnknown)
		checkNoDamageLandings(t, sim, character, 1308128, func() int32 { return procCasts(sim, bolts[0]) + procCasts(sim, bolts[1]) })
	})

	t.Run("school", func(t *testing.T) {
		sim, character, bolts := prismOfDualityWearer(t, proto.CreatureFamily_CreatureFamilyUnknown)
		const certain = 400
		for range certain {
			landCastHits(t, sim, character, fireSpell(&character.Unit), time.Hour, 1308128)
		}
		nature, arcane := procCasts(sim, bolts[0]), procCasts(sim, bolts[1])
		if nature+arcane != certain || math.Abs(float64(nature)-certain/2) > 4*math.Sqrt(certain/4) {
			t.Errorf("%d certain procs cast 1308131 %d times and 1308132 %d times, want about half each", certain, nature, arcane)
		}
	})
}

// Both of Prism of Duality 278304's spells deal 1308128's factor times as much to an Elf, and the wearer's
// stats sheet lists the factor against Elves once.
func TestPrismOfDualityDealsItsFactorToElves(t *testing.T) {
	factor := spelldata.MustFind(1308128).EffectAtIndex(0).BaseValue()
	if factor <= 1 {
		t.Fatalf("1308128 states a factor of %v, want one above 1 to tell the targets apart", factor)
	}
	deal := func(family proto.CreatureFamily) ([2]float64, []*proto.VersusEffect) {
		sim, character, bolts := prismOfDualityWearer(t, family)
		target := sim.Encounter.ActiveTargetUnits[0]
		for range 20 {
			bolts[0].Cast(sim, target)
			bolts[1].Cast(sim, target)
		}
		stepTo(t, sim, sim.CurrentTime+bolts[0].TravelTime()+core.SpellBatchWindow)
		playerStats := &proto.PlayerStats{}
		character.FillPlayerStats(playerStats)
		return [2]float64{bolts[0].SpellMetrics[target.UnitIndex].TotalDamage, bolts[1].SpellMetrics[target.UnitIndex].TotalDamage}, playerStats.VersusEffects
	}

	elf, sheet := deal(proto.CreatureFamily_CreatureFamilyElf)
	other, _ := deal(proto.CreatureFamily_CreatureFamilyUnknown)
	for i, id := range []int32{1308131, 1308132} {
		if other[i] <= 0 {
			t.Fatalf("%d dealt %v to a target of no family, want some damage", id, other[i])
		}
		if !core.WithinToleranceFloat64(elf[i], factor*other[i], 1e-6) {
			t.Errorf("%d dealt %v to an Elf, want %v times the %v it dealt to a target of no family", id, elf[i], factor, other[i])
		}
	}
	if len(sheet) != 1 || sheet[0].ItemId != 278304 || sheet[0].Multiplier != factor ||
		!slices.Equal(sheet[0].CreatureFamilies, []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilyElf}) {
		t.Errorf("the stats sheet lists %v, want 278304's factor of %v against Elves", sheet, factor)
	}
}
