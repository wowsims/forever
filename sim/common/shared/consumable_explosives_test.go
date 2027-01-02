package shared

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

const (
	explosivesCategory   int32 = 24
	explosivesCategoryMs int32 = 60000
)

// A test consumable under Goblin Sapper Charge's id 10646 (13241), which the spec selects by its flag,
// and test explosives standing in for Ez-Thro Dynamite II 18588 (23000), Crystal Charge 11566 (15239)
// and Stratholme Holy Water 13180 (17291).
const (
	goblinSapperID     int32 = 10646
	testDynamiteID     int32 = 991202
	testCrystalID      int32 = 991203
	testUnskilledSapID int32 = 991204
	testHolyWaterID    int32 = 991205
	testGrenadeID      int32 = 991206
	testBrimstoneID    int32 = 991207
	testBrimstoneTwoID int32 = 991208
)

func init() {
	explosive := func(id int32, spellID int32, cooldownMs int32, profession proto.Profession) *proto.Consumable {
		return &proto.Consumable{Id: id, Name: "Test Explosive", Type: proto.ConsumableType_ConsumableTypeExplosive,
			ItemEffects:        []*proto.ItemEffect{testOnUse(spellID, cooldownMs, explosivesCategory, explosivesCategoryMs)},
			RequiredProfession: profession}
	}
	core.AddToDatabase(&proto.SimDatabase{Consumables: []*proto.Consumable{
		explosive(goblinSapperID, 13241, 300000, proto.Profession_Engineering),
		explosive(testDynamiteID, 23000, 0, proto.Profession_ProfessionUnknown),
		explosive(testCrystalID, 15239, 0, proto.Profession_ProfessionUnknown),
		explosive(testUnskilledSapID, 13241, 300000, proto.Profession_Engineering),
		explosive(testHolyWaterID, 17291, 0, proto.Profession_ProfessionUnknown),
		explosive(testGrenadeID, 4068, 0, proto.Profession_ProfessionUnknown),
		explosive(testBrimstoneID, 143, 0, proto.Profession_ProfessionUnknown),
		explosive(testBrimstoneTwoID, 143, 0, proto.Profession_ProfessionUnknown),
	}})
	for _, id := range []int32{goblinSapperID, testDynamiteID, testCrystalID, testUnskilledSapID, testHolyWaterID, testGrenadeID, testBrimstoneID, testBrimstoneTwoID} {
		NewSpellDataExplosive(id)
	}
}

// A caster with the given profession carrying the consumables, against the given number of level 60
// targets, its spells certain to hit. Only a spell with no defense type crits, at the class base spell crit.
func newExplosiveSim(t *testing.T, consumes *proto.ConsumesSpec, profession proto.Profession, targetCount int) (*core.Simulation, *testCaster) {
	t.Helper()
	return newExplosiveSimAt(t, consumes, profession, targetCount, 60)
}

func newExplosiveSimAt(t *testing.T, consumes *proto.ConsumesSpec, profession proto.Profession, targetCount int, level int32) (*core.Simulation, *testCaster) {
	t.Helper()
	targets := make([]*proto.Target, targetCount)
	for i := range targets {
		targets[i] = &proto.Target{Name: "target", Level: level, MobType: proto.MobType_MobTypeDemon}
	}
	return newExplosiveSimAgainst(t, consumes, profession, targets)
}

func newExplosiveSimAgainst(t *testing.T, consumes *proto.ConsumesSpec, profession proto.Profession, targets []*proto.Target) (*core.Simulation, *testCaster) {
	t.Helper()

	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{
		Players: []*proto.Player{{
			Name:        "Caster",
			Class:       proto.Class_ClassShaman,
			Race:        proto.Race_RaceTroll,
			Buffs:       &proto.IndividualBuffs{},
			Spec:        &proto.Player_ElementalShaman{},
			Equipment:   &proto.EquipmentSpec{},
			Consumables: consumes,
			Profession1: profession,
			Rotation:    &proto.APLRotation{},
		}},
		Buffs: &proto.PartyBuffs{},
	}}}, &proto.Encounter{Targets: targets, Duration: 180})

	caster := sim.Raid.Parties[0].Players[0].(*testCaster)
	caster.AddStatsDynamic(sim, stats.Stats{
		stats.SpellHitPercent:  100,
		stats.SpellCritPercent: -caster.GetStat(stats.SpellCritPercent),
	})
	return sim, caster
}

// 13241 rolls its damage on every enemy around the thrower, each target rolling its own, and the
// thrower's own damage on the thrower.
func TestSapperDamagesEveryEnemyAndTheThrower(t *testing.T) {
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{goblinSapperID}}, proto.Profession_Engineering, 3)
	sapper := onUseSpell(t, caster, goblinSapperID)
	self := caster.GetSpell(core.ActionID{ItemID: goblinSapperID}.WithTag(1))
	if self == nil {
		t.Fatalf("the sapper registered no spell for its damage to the thrower")
	}
	if self.ProcMask != core.ProcMaskSpellDamage {
		t.Errorf("the thrower's half carries proc mask %v, want spell damage", self.ProcMask)
	}
	if sapper.BonusHitPercent != 0 || self.BonusHitPercent != 0 {
		t.Errorf("the sapper carries %v%% bonus hit and its thrower's half %v%%, want none", sapper.BonusHitPercent, self.BonusHitPercent)
	}

	row := spelldata.MustFind(13241)
	enemy, thrower := row.DamageEffect(), row.CasterDamageEffect()
	health := caster.CurrentHealth()
	if !sapper.Cast(sim, sim.Encounter.ActiveTargetUnits[0]) {
		t.Fatalf("the sapper could not be used")
	}

	var dealt []float64
	for i, target := range sim.Encounter.ActiveTargetUnits {
		d := sapper.SpellMetrics[target.UnitIndex].TotalDamage
		dealt = append(dealt, d)
		if low, high := enemy.Min(), enemy.Max(); d < low || d > high {
			t.Errorf("target %d took %v, want one roll of %v to %v", i, d, low, high)
		}
	}
	if dealt[0] == dealt[1] && dealt[1] == dealt[2] {
		t.Errorf("every target took %v, want a roll of its own each", dealt[0])
	}

	took := health - caster.CurrentHealth()
	if low, high := thrower.Min(), thrower.Max(); took < low || took > high {
		t.Errorf("the thrower took %v, want one roll of %v to %v", took, low, high)
	}
}

// An area explosive whose spell names the creature types it hits damages the enemies of those types in
// its area and no other (17291).
func TestAnAreaExplosiveHitsOnlyTheCreatureTypesItsRowNames(t *testing.T) {
	row := spelldata.MustFind(17291)
	named := spelldata.MobTypes(row.TargetCreatureType)
	if len(named) == 0 || !row.DamageEffect().HitsAnArea() {
		t.Fatalf("17291 names creature types %v over an area %v, nothing to check", named, row.DamageEffect().HitsAnArea())
	}
	other := proto.MobType_MobTypeBeast
	if slices.Contains(named, other) {
		t.Fatalf("17291 names %v among its types, want a type it does not name", other)
	}
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{testHolyWaterID}}, proto.Profession_ProfessionUnknown, 2)
	hit, missed := sim.Encounter.ActiveTargetUnits[0], sim.Encounter.ActiveTargetUnits[1]
	hit.MobType, missed.MobType = named[0], other
	water := onUseSpell(t, caster, testHolyWaterID)
	if !water.Cast(sim, hit) {
		t.Fatalf("the holy water could not be used")
	}
	sim.Step()
	if got := water.SpellMetrics[hit.UnitIndex].TotalDamage; got <= 0 {
		t.Errorf("the %v enemy took %v, want the row's damage", named[0], got)
	}
	if got := water.SpellMetrics[missed.UnitIndex].TotalDamage; got != 0 {
		t.Errorf("the %v enemy took %v, want none", other, got)
	}
}

// Creature type caps in R-0058.
func TestAnAreaExplosivesCapCountsOnlyTheCreatureTypesItsRowNames(t *testing.T) {
	row := spelldata.MustFind(17291)
	effect := row.DamageEffect()
	named := spelldata.MobTypes(row.TargetCreatureType)
	if len(named) == 0 || !effect.HitsAnArea() || row.MaxTargets != 0 || row.SplitsDamage {
		t.Fatalf("17291 names creature types %v over an uncapped area %v without a split, nothing to check", named, effect.HitsAnArea())
	}
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{testHolyWaterID}}, proto.Profession_ProfessionUnknown, 40)
	hit := sim.Encounter.ActiveTargetUnits[3]
	hit.MobType = named[0]
	water := onUseSpell(t, caster, testHolyWaterID)
	if !water.Cast(sim, sim.Encounter.ActiveTargetUnits[0]) {
		t.Fatalf("the holy water could not be used")
	}
	sim.Step()

	metrics, low, high := water.SpellMetrics[hit.UnitIndex], effect.Min(), effect.Max()
	if metrics.Crits > 0 {
		low, high = 2*low, 2*high
	}
	if got := metrics.TotalDamage; got < low || got > high {
		t.Errorf("the %v enemy took %v, want one whole roll of %v to %v", named[0], got, low, high)
	}
	for _, other := range sim.Encounter.ActiveTargetUnits {
		if got := water.SpellMetrics[other.UnitIndex].TotalDamage; other != hit && got != 0 {
			t.Errorf("target %d of mob type %v took %v, want none", other.UnitIndex, other.MobType, got)
		}
	}
}

// A bomb thrown at a pack 30 yd away (Ez-Thro Dynamite 23000, 5 yd) hits the pack and not the target beside the thrower,
// and a sapper (13241, 10 yd) the reverse.
func TestExplosivesReachTheEnemiesAroundTheirCentre(t *testing.T) {
	target := func(yards float64) *proto.Target {
		return &proto.Target{Name: "target", Level: 60, MobType: proto.MobType_MobTypeDemon, StandsAt: yards}
	}
	sim, caster := newExplosiveSimAgainst(t, &proto.ConsumesSpec{ExtraIds: []int32{goblinSapperID, testDynamiteID}}, proto.Profession_Engineering,
		[]*proto.Target{target(0), target(30), target(33)})
	sim.PrePull()
	stepPast(t, sim, time.Millisecond)
	targets := sim.Encounter.ActiveTargetUnits
	for _, tc := range []struct {
		item   int32
		castOn int
		hit    [3]bool
	}{
		{testDynamiteID, 1, [3]bool{false, true, true}},
		{goblinSapperID, 0, [3]bool{true, false, false}},
	} {
		bomb := onUseSpell(t, caster, tc.item)
		bomb.SkipCastAndApplyEffects(sim, targets[tc.castOn])
		for sim.CurrentTime < 5*time.Second && bomb.SpellMetrics[targets[tc.castOn].UnitIndex].TotalDamage == 0 {
			sim.Step()
		}
		for i, want := range tc.hit {
			if got := bomb.SpellMetrics[targets[i].UnitIndex].TotalDamage > 0; got != want {
				t.Errorf("item %d on target %d: hits target %d %t, want %t", tc.item, tc.castOn, i, got, want)
			}
		}
	}
}

// An explosive whose damage lands on an area around the thrower and whose spell states no range reaches
// as far as the area's radius: 13241 is usable from its 10 yd and not a yard past it.
func TestAnExplosiveAroundTheThrowerReachesOnlyItsRadius(t *testing.T) {
	row := spelldata.MustFind(13241)
	effect := row.DamageEffect()
	if !effect.HitsAroundTheCaster() || row.MaxRange != 0 {
		t.Fatalf("13241 states range %v and area around the thrower %v, nothing to check", row.MaxRange, effect.HitsAroundTheCaster())
	}
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{goblinSapperID}}, proto.Profession_Engineering, 1)
	sapper := onUseSpell(t, caster, goblinSapperID)
	target := sim.Encounter.ActiveTargetUnits[0]

	caster.StandAt(sim, float64(effect.RadiusMax))
	if !sapper.CanCast(sim, target) {
		t.Errorf("the sapper cannot be used from its %v yd radius", effect.RadiusMax)
	}
	caster.StandAt(sim, float64(effect.RadiusMax)+1)
	if sapper.CanCast(sim, target) {
		t.Errorf("the sapper can be used from %v yd, past its %v yd radius", caster.DistanceTo(caster.CurrentTarget), effect.RadiusMax)
	}
}

// Every test explosive names category 24: using one puts the others out of reach, and the test
// sapper's own cooldown runs beside it.
func TestExplosivesShareTheirCategoryCooldown(t *testing.T) {
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExplosiveId: testDynamiteID, ExtraIds: []int32{goblinSapperID}}, proto.Profession_Engineering, 1)
	sapper, dynamite := onUseSpell(t, caster, goblinSapperID), onUseSpell(t, caster, testDynamiteID)
	target := sim.Encounter.ActiveTargetUnits[0]

	if !sapper.Cast(sim, target) {
		t.Fatalf("the sapper could not be used")
	}
	start := sim.CurrentTime
	if got := dynamite.ReadyAt(); got != start+time.Minute {
		t.Errorf("the dynamite is ready at %v after the sapper was used at %v, want 60 s later", got, start)
	}
	if got := sapper.ReadyAt(); got != start+5*time.Minute {
		t.Errorf("the sapper is ready again at %v after it was used at %v, want 5 min later", got, start)
	}
}

// A copy of 23000 flying at 14 yards a second: from 14 yards the dynamite lands 1 s after the cast its
// spell states completes.
func TestDynamiteLandsAfterItsCastAndFlight(t *testing.T) {
	editRow(t, 23000, func(s *spelldata.Spell) { s.Speed = 14 })
	cast := spelldata.MustFind(23000).CastTime()
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExplosiveId: testDynamiteID}, proto.Profession_ProfessionUnknown, 1)
	dynamite := onUseSpell(t, caster, testDynamiteID)
	target := sim.Encounter.ActiveTargetUnits[0]
	metrics := &dynamite.SpellMetrics[target.UnitIndex]
	if got := dynamite.DefaultCast.CastTime; got != cast {
		t.Errorf("the dynamite casts in %v, want the row's %v", got, cast)
	}

	caster.StandAt(sim, 14)
	start := sim.CurrentTime
	if !dynamite.Cast(sim, target) {
		t.Fatalf("the dynamite could not be used from 14 yards")
	}
	stepPast(t, sim, start+cast+time.Second-time.Millisecond)
	if metrics.TotalDamage != 0 {
		t.Errorf("the dynamite dealt %v before its cast and 1 s flight ended", metrics.TotalDamage)
	}
	stepPast(t, sim, start+cast+time.Second+time.Millisecond)
	if metrics.TotalDamage == 0 {
		t.Errorf("the dynamite had dealt nothing 1 s after its cast completed")
	}
}

// 15239 states the stun mechanic: a level 63 target, stun-immune as a raid boss is, takes none of its
// damage.
func TestStunExplosiveMissesAStunImmuneTarget(t *testing.T) {
	for _, c := range []struct {
		level int32
		hits  bool
	}{{60, true}, {63, false}} {
		sim, caster := newExplosiveSimAt(t, &proto.ConsumesSpec{ExplosiveId: testCrystalID}, proto.Profession_ProfessionUnknown, 1, c.level)
		charge := onUseSpell(t, caster, testCrystalID)
		target := sim.Encounter.ActiveTargetUnits[0]
		if !charge.Cast(sim, target) {
			t.Fatalf("the charge could not be used on the level %d target", c.level)
		}
		stepPast(t, sim, sim.CurrentTime+5*time.Second)
		metrics := charge.SpellMetrics[target.UnitIndex]
		if c.hits && metrics.TotalDamage == 0 {
			t.Errorf("the charge dealt nothing to the level %d target", c.level)
		}
		if !c.hits && (metrics.TotalDamage != 0 || metrics.Misses == 0) {
			t.Errorf("the charge dealt %v to the stun-immune level %d target (%d misses), want a miss", metrics.TotalDamage, c.level, metrics.Misses)
		}
	}
}

// Iron Grenade 4068 stuns every target its area hits, and a stun-immune target takes no stun.
func TestStunExplosiveStunsEveryTargetItHits(t *testing.T) {
	for _, c := range []struct {
		level   int32
		stunned bool
	}{{60, true}, {63, false}} {
		sim, caster := newExplosiveSimAt(t, &proto.ConsumesSpec{ExplosiveId: testGrenadeID}, proto.Profession_ProfessionUnknown, 3, c.level)
		grenade := onUseSpell(t, caster, testGrenadeID)
		landed := sim.CurrentTime + grenade.DefaultCast.CastTime + time.Millisecond
		if !grenade.Cast(sim, sim.Encounter.ActiveTargetUnits[0]) {
			t.Fatalf("the grenade could not be thrown at the level %d targets", c.level)
		}
		stepPast(t, sim, landed)
		for _, target := range sim.Encounter.ActiveTargetUnits {
			if got := target.HasActiveAuraWithTag(core.StunAuraTag); got != c.stunned {
				t.Errorf("level %d target %d is stunned: %v, want %v", c.level, target.UnitIndex, got, c.stunned)
			}
		}
	}
}

// Throwing the dynamite half a second before a swing is due leaves the swing timer running: the swing
// lands on time inside the cast, and the one after it a swing later.
func TestDynamiteLeavesTheSwingTimerRunning(t *testing.T) {
	player := shaman("Thrower", nil)
	player.Consumables = &proto.ConsumesSpec{ExplosiveId: testDynamiteID}
	sim := newAuraSim(player)
	thrower := auraTesterAt(sim, 0)
	target := sim.Encounter.ActiveTargetUnits[0]
	dynamite := thrower.GetSpell(core.ActionID{ItemID: testDynamiteID})
	if dynamite == nil {
		t.Fatalf("the dynamite registered no on-use spell")
	}
	if dynamite.DefaultCast.CastTime < time.Second {
		t.Fatalf("the dynamite casts in %v, want a cast that covers the swing", dynamite.DefaultCast.CastTime)
	}

	thrower.AutoAttacks.EnableAutoSwing(sim)
	stepPast(t, sim, sim.CurrentTime+time.Millisecond)
	due := thrower.AutoAttacks.MainhandSwingAt()
	swings := &thrower.AutoAttacks.MHAuto().SpellMetrics[target.UnitIndex]
	landed := swings.Casts

	stepPast(t, sim, due-500*time.Millisecond)
	if !dynamite.Cast(sim, target) {
		t.Fatalf("the dynamite could not be thrown")
	}
	stepPast(t, sim, due+time.Millisecond)
	if swings.Casts != landed+1 {
		t.Errorf("%d swings landed by the time one was due inside the cast, want %d", swings.Casts, landed+1)
	}
	if got, want := thrower.AutoAttacks.MainhandSwingAt(), due+thrower.AutoAttacks.MainhandSwingSpeed(); got != want {
		t.Errorf("the next swing is due at %v, want %v, a swing after the one due inside the cast", got, want)
	}
}

// An instant copy of 15239 flying at 14 yards a second: from 14 yards the charge lands 1 s after it is
// used.
func TestCrystalChargeLandsAfterItsFlight(t *testing.T) {
	editRow(t, 15239, func(s *spelldata.Spell) { s.Speed, s.CastTimeMs = 14, 0 })
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExplosiveId: testCrystalID}, proto.Profession_ProfessionUnknown, 1)
	charge := onUseSpell(t, caster, testCrystalID)
	target := sim.Encounter.ActiveTargetUnits[0]

	caster.StandAt(sim, 14)
	start := sim.CurrentTime
	if !charge.Cast(sim, target) {
		t.Fatalf("the charge could not be used from 14 yards")
	}
	if got := charge.SpellMetrics[target.UnitIndex].TotalDamage; got != 0 {
		t.Errorf("the charge dealt %v when it was used, want nothing until it lands", got)
	}
	stepPast(t, sim, start+time.Second+time.Millisecond)
	if charge.SpellMetrics[target.UnitIndex].TotalDamage == 0 {
		t.Errorf("the charge had dealt nothing 1 s after it was used")
	}
}

// Fireball 143 from two sources, as from Brimstone and a mage: each has its burn, and the later one takes the other off.
func TestASpellFromTwoSourcesKeepsOneBurn(t *testing.T) {
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExplosiveId: testBrimstoneID, ExtraIds: []int32{testBrimstoneTwoID}}, proto.Profession_ProfessionUnknown, 1)
	first, second := onUseSpell(t, caster, testBrimstoneID), onUseSpell(t, caster, testBrimstoneTwoID)
	target := sim.Encounter.ActiveTargetUnits[0]

	first.Dot(target).Apply(sim)
	if !first.Dot(target).IsActive() || second.Dot(target).IsActive() {
		t.Fatalf("burning %v and %v after the first's burn, want the first alone", first.Dot(target).IsActive(), second.Dot(target).IsActive())
	}
	second.Dot(target).Apply(sim)
	if first.Dot(target).IsActive() || !second.Dot(target).IsActive() {
		t.Errorf("burning %v and %v after the second's burn, want the second alone", first.Dot(target).IsActive(), second.Dot(target).IsActive())
	}
}

// The sapper requires Engineering: a thrower without it has no sapper to use.
func TestExplosiveNeedsTheProfessionItRequires(t *testing.T) {
	_, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExplosiveId: testUnskilledSapID}, proto.Profession_Blacksmithing, 1)
	if spell := caster.GetSpell(core.ActionID{ItemID: testUnskilledSapID}); spell != nil {
		t.Errorf("a thrower without Engineering has the sapper %v", spell.ActionID)
	}
}

// 13241 with the magic defense type: its half on the thrower loses damage to the thrower's Fire resistance.
func TestSapperMeetsTheThrowersResistance(t *testing.T) {
	const uses = 200
	editRow(t, 13241, func(s *spelldata.Spell) { s.DefenseType = core.DefenseTypeMagic })
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{goblinSapperID}}, proto.Profession_Engineering, 1)
	caster.AddStatsDynamic(sim, stats.Stats{stats.FireResistance: 200})
	sapper := onUseSpell(t, caster, goblinSapperID)
	self := caster.GetSpell(core.ActionID{ItemID: goblinSapperID}.WithTag(1))

	for range uses {
		sapper.CD.Reset()
		sapper.SharedCD.Reset()
		sapper.Cast(sim, sim.Encounter.ActiveTargetUnits[0])
		caster.GainHealth(sim, caster.MaxHealth(), self.HealthMetrics(&caster.Unit))
	}
	if m := self.SpellMetrics[caster.UnitIndex]; m.ResistedHits+m.ResistedCrits == 0 {
		t.Errorf("no hit of %d lost damage to the thrower's resistance", uses)
	}
}

// 13241's half on the thrower lands however poor the thrower's hit, while the half on the enemies
// rolls the hit table and, with no hit at all, misses.
func TestSapperAlwaysHitsTheThrower(t *testing.T) {
	sim, caster := newExplosiveSim(t, &proto.ConsumesSpec{ExtraIds: []int32{goblinSapperID}}, proto.Profession_Engineering, 1)
	caster.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -1000})
	sapper := onUseSpell(t, caster, goblinSapperID)
	self := caster.GetSpell(core.ActionID{ItemID: goblinSapperID}.WithTag(1))
	target := sim.Encounter.ActiveTargetUnits[0]
	thrower := spelldata.MustFind(13241).CasterDamageEffect()

	const uses = 20
	for range uses {
		sapper.CD.Reset()
		sapper.SharedCD.Reset()
		health := caster.CurrentHealth()
		if !sapper.Cast(sim, target) {
			t.Fatalf("the sapper could not be used")
		}
		if took := health - caster.CurrentHealth(); took < thrower.Min() {
			t.Errorf("the thrower took %v, want at least %v", took, thrower.Min())
		}
		caster.GainHealth(sim, caster.MaxHealth(), self.HealthMetrics(&caster.Unit))
	}

	if metrics := sapper.SpellMetrics[target.UnitIndex]; metrics.Misses != uses {
		t.Errorf("the enemy half missed %d of %d uses with no hit, want every one", metrics.Misses, uses)
	}
}
