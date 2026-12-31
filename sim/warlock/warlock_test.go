package warlock

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func init() {
	RegisterWarlock()
	common.RegisterAllEffects()
}

// Each suite runs a build preset from ui/specs/warlock/dps/builds, the file the UI's build of that name reads.
func TestDemonologyFireBrand(t *testing.T) {
	runBuildSuite(t, "Fire Brand", "demo_fire_brand", proto.Race_RaceHuman)
}

func TestDemonologyShadowBrand(t *testing.T) {
	runBuildSuite(t, "Shadow Brand", "demo_shadow_brand", proto.Race_RaceHuman)
}

func TestDestruction(t *testing.T) {
	runBuildSuite(t, "Destruction", "destro", proto.Race_RaceGnome)
}

func TestAfflictionWrack(t *testing.T) {
	runBuildSuite(t, "Wrack", "aff_wrack", proto.Race_RaceOrc)
}

func runBuildSuite(t *testing.T, label string, buildFile string, otherRace proto.Race) {
	build := core.GetTestBuildFromJSON(proto.Class_ClassWarlock, "../../ui/specs/warlock/dps/builds", buildFile, core.ItemFilter{}, nil, nil)
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{
		{
			Class:       proto.Class_ClassWarlock,
			Race:        build.Race,
			OtherRaces:  []proto.Race{otherRace},
			SpecOptions: core.SpecOptionsCombo{Label: label, SpecOptions: build.SpecOptions.SpecOptions},
			GearSet:     core.GetGearSet("../../ui/specs/warlock/dps/gear_sets", buildFile),
			Talents:     build.Talents,
			Consumables: build.Consumables,
			Profession1: build.Profession1,
			Profession2: build.Profession2,
			Rotation:    core.RotationCombo{Label: buildFile, Rotation: build.Rotation.Rotation},
			// The UI preset's distance, from which the demon walks in
			StartingDistance: 20,
			ItemFilter: core.ItemFilter{
				WeaponTypes: []proto.WeaponType{
					proto.WeaponType_WeaponTypeDagger,
					proto.WeaponType_WeaponTypeStaff,
					proto.WeaponType_WeaponTypeSword,
				},
				ArmorType: proto.ArmorType_ArmorTypeCloth,
				RangedWeaponTypes: []proto.RangedWeaponType{
					proto.RangedWeaponType_RangedWeaponTypeWand,
				},
				IDBlacklist: []int32{28556},
			},
		},
	}))
}

// A reset sim of one ungeared warlock with no rotation.
func newWarlockSim(talents string, options *proto.WarlockOptions, encounter *proto.Encounter) (*core.Simulation, *Warlock) {
	raid := core.SinglePlayerRaidProto(warlockPlayer("Warlock", talents, options), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	sim := core.NewTestSim(raid, encounter)
	return sim, sim.Raid.Parties[0].Players[0].(*Warlock)
}

// An ungeared warlock with no rotation.
func warlockPlayer(name string, talents string, options *proto.WarlockOptions) *proto.Player {
	return &proto.Player{
		Name:          name,
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarlock,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Spec:          &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.Warlock_Options{ClassOptions: options}}},
		Rotation:      &proto.APLRotation{},
	}
}

// Steps to the moment the targets cross 35% health, at least one millisecond on.
func stepToExecute35(t *testing.T, sim *core.Simulation) {
	t.Helper()
	at := time.Duration((1 - sim.Encounter.ExecuteProportion_35) * float64(sim.Duration))
	core.StepFor(t, sim, max(at-sim.CurrentTime, time.Millisecond))
}

// Soul Fire takes the Soul Shard its spell states, and none while Decimation's buff (440873) is up.
func TestSoulFireShardAndDecimation(t *testing.T) {
	sim, warlock := newWarlockSim("-000000000002", &proto.WarlockOptions{SoulShards: 1}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	soulFire := warlock.Soulfire
	decimation := warlock.GetAuraByID(core.ActionID{SpellID: 440873})
	if decimation == nil {
		t.Fatalf("Decimation 2/2 registers no buff 440873")
	}

	if !soulFire.ExtraCastCondition(sim, target) {
		t.Fatalf("Soul Fire cannot be cast with 1 Soul Shard")
	}
	soulFire.SkipCastAndApplyEffects(sim, target)
	if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
		t.Fatalf("%d Soul Shards left after Soul Fire, want 0", got)
	}
	if soulFire.ExtraCastCondition(sim, target) {
		t.Errorf("Soul Fire can be cast with no Soul Shard and no Decimation")
	}

	decimation.Activate(sim)
	if !soulFire.ExtraCastCondition(sim, target) {
		t.Errorf("Soul Fire cannot be cast with no Soul Shard under Decimation")
	}
	soulFire.SkipCastAndApplyEffects(sim, target)
	if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
		t.Errorf("%d Soul Shards after Soul Fire under Decimation, want 0 and none spent", got)
	}
}

// A demon's melee and spell crit are the warlock's spell crit, and follow it when it changes in combat.
func TestDemonCritIsTheWarlocksSpellCrit(t *testing.T) {
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus}, core.MakeSingleTargetEncounter(0))
	sayaad := warlock.Succubus
	if !sayaad.IsEnabled() {
		t.Fatalf("Sayaad not summoned at the start")
	}

	check := func(when string) {
		spellCrit := warlock.GetStat(stats.SpellCritPercent)
		if spellCrit <= 0 {
			t.Fatalf("%s: warlock has %.2f%% spell crit, want some to inherit", when, spellCrit)
		}
		for _, stat := range []stats.Stat{stats.PhysicalCritPercent, stats.SpellCritPercent} {
			if got := sayaad.GetStat(stat); got != spellCrit {
				t.Errorf("%s: Sayaad %s %.2f%%, want the warlock's spell crit %.2f%%", when, stat.StatName(), got, spellCrit)
			}
		}
	}
	check("at the start")
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: 5})
	core.StepFor(t, sim, core.PetUpdateInterval)
	check("a pet update after +5% spell crit")
}

// A troll warlock's Berserking reaches the demon's swing or cast at the next pet update, a resummon included.
func TestDemonTakesTheWarlocksBerserking(t *testing.T) {
	for _, summon := range []proto.WarlockOptions_Summon{proto.WarlockOptions_Succubus, proto.WarlockOptions_Imp} {
		player := warlockPlayer("Warlock", "", &proto.WarlockOptions{Summon: summon})
		player.Race = proto.Race_RaceTroll
		sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), core.MakeSingleTargetEncounter(0))
		warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
		demon := warlock.ActivePet
		speeds := func() (float64, float64) {
			if summon == proto.WarlockOptions_Imp {
				return 1 / demon.CastSpeed, 1 / warlock.CastSpeed
			}
			return 1 / float64(demon.AutoAttacks.MainhandSwingSpeed()), warlock.TotalMeleeHasteMultiplier()
		}
		demonBefore, warlockBefore := speeds()
		check := func(when string) {
			demonNow, warlockNow := speeds()
			if got, want := demonNow/demonBefore, warlockNow/warlockBefore; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v %s: demon speed x%.4f, warlock x%.4f", summon, when, got, want)
			}
		}

		berserking := warlock.GetAura("Berserking")
		berserking.Activate(sim)
		core.StepFor(t, sim, core.PetUpdateInterval)
		check("under Berserking")
		// A resummon before the next pet update takes the change once.
		berserking.Deactivate(sim)
		warlock.summonDemon(sim, demon)
		core.StepFor(t, sim, core.PetUpdateInterval)
		check("after Berserking and a resummon")
	}
}

// The warlock's haste rating reaches the demon's swing and cast at the summon and at the next pet update after a change.
func TestDemonTakesTheWarlocksHasteRating(t *testing.T) {
	for _, summon := range []proto.WarlockOptions_Summon{proto.WarlockOptions_Succubus, proto.WarlockOptions_Imp} {
		sim, warlock := newWarlockSim("", &proto.WarlockOptions{Summon: summon}, core.MakeSingleTargetEncounter(0))
		demon := warlock.ActivePet
		swing, cast := demon.TotalMeleeHasteMultiplier(), demon.TotalSpellHasteMultiplier()
		check := func(when string, want float64) {
			t.Helper()
			core.StepFor(t, sim, core.PetUpdateInterval)
			if got := demon.TotalMeleeHasteMultiplier() / swing; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v %s: demon attack speed x%.4f, want x%.4f", summon, when, got, want)
			}
			if got := demon.TotalSpellHasteMultiplier() / cast; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v %s: demon cast speed x%.4f, want x%.4f", summon, when, got, want)
			}
		}

		warlock.AddStatDynamic(sim, stats.HasteRating, 2*core.HasteRatingPerHastePercent)
		check("with 2% haste rating", 1.02)
		warlock.AddStatDynamic(sim, stats.HasteRating, 3*core.HasteRatingPerHastePercent)
		check("with 5% haste rating", 1.05)
		warlock.summonDemon(sim, demon)
		check("resummoned with 5% haste rating", 1.05)
		warlock.AddStatDynamic(sim, stats.HasteRating, -5*core.HasteRatingPerHastePercent)
		warlock.summonDemon(sim, demon)
		check("resummoned as the haste rating goes", 1)
	}
}

// The Imp starts a Firebolt (11763) on autocast steps only, so cast speed counts once it saves a whole step (EV-0187).
func TestImpStartsFireboltsOnAutocastSteps(t *testing.T) {
	for _, tc := range []struct {
		castSpeed float64
		steps     time.Duration // from one Firebolt to the next
	}{{1.2, 3}, {1.3, 2}} {
		sim, warlock := newWarlockSim("", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp}, core.MakeSingleTargetEncounter(0))
		firebolt := warlock.Imp.AutoCastAbilities[0]
		var castEnds []time.Duration
		applyEffects := firebolt.ApplyEffects
		firebolt.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			castEnds = append(castEnds, sim.CurrentTime)
			applyEffects(sim, target, spell)
		}
		warlock.Imp.MultiplyCastSpeed(sim, tc.castSpeed)
		core.StepFor(t, sim, 15*time.Second)

		if len(castEnds) < 4 {
			t.Fatalf("the Imp cast %d Firebolts in 15 s, want 4 or more", len(castEnds))
		}
		for i := 1; i < len(castEnds); i++ {
			if got, want := castEnds[i]-castEnds[i-1], tc.steps*core.PetAutocastStep; got != want {
				t.Errorf("at cast speed x%.1f a Firebolt follows the last by %v, want %d autocast steps, %v", tc.castSpeed, got, tc.steps, want)
			}
		}
	}
}

// A demon takes the warlock's spell hit whole as spell hit, and 8/17 of it as melee hit.
func TestDemonHitIsTheWarlocksSpellHit(t *testing.T) {
	_, warlock := newWarlockSim("", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	inherited := warlock.petStatInheritance(0)(stats.Stats{stats.SpellHitPercent: 17})
	if got := inherited[stats.SpellHitPercent]; got != 17 {
		t.Errorf("demon spell hit %.4f%% from 17%% spell hit, want 17%%", got)
	}
	if got := inherited[stats.PhysicalHitPercent]; got != 8 {
		t.Errorf("demon melee hit %.4f%% from 17%% spell hit, want 8%%", got)
	}
}

// Demonic Brand's hit counts the flat damage its target takes extra from the brand's school as the warlock's spell
// power of that school: the Imp's brand deals the same with 240 Fire damage taken on the target as with 240 Fire
// spell power on the warlock.
func TestDemonicBrandCountsFlatSchoolDamageTakenAsSpellPower(t *testing.T) {
	const flat = 240
	brandDamage := func(setup func(sim *core.Simulation, warlock *Warlock, target *core.Unit)) float64 {
		sim, warlock := newWarlockSim("-0005000000000301050", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp}, core.MakeSingleTargetEncounter(0))
		target := sim.Encounter.AllTargetUnits[0]
		if warlock.Talents.DemonicBrand == 0 {
			t.Fatalf("the talents string takes no Demonic Brand")
		}
		brandHit := warlock.Imp.GetSpell(core.ActionID{SpellID: 1293698})
		if brandHit == nil {
			t.Fatalf("the Imp registers no Demonic Brand hit 1293698")
		}
		setup(sim, warlock, target)

		brand := warlock.DemonicBrandAuras.Get(target)
		brand.Activate(sim)
		brand.SetStacks(sim, brand.MaxStacks)
		core.StepFor(t, sim, 30*time.Second)
		metrics := brandHit.SpellMetrics[target.UnitIndex]
		if metrics.Hits+metrics.Crits == 0 {
			t.Fatalf("the Imp's brand landed no hit in 30 s on a branded target")
		}
		return metrics.TotalDamage
	}

	plain := brandDamage(func(*core.Simulation, *Warlock, *core.Unit) {})
	taken := brandDamage(func(_ *core.Simulation, _ *Warlock, target *core.Unit) {
		target.PseudoStats.SchoolBonusSpellDamage[stats.SchoolIndexFire] += flat
	})
	spellPower := brandDamage(func(sim *core.Simulation, warlock *Warlock, _ *core.Unit) {
		warlock.AddStatsDynamic(sim, stats.Stats{stats.FireDamage: flat})
	})
	if taken <= plain {
		t.Fatalf("the brand dealt %.3f with %d Fire damage taken on the target and %.3f without, want more", taken, flat, plain)
	}
	if math.Abs(taken-spellPower) > 1e-6 {
		t.Errorf("the brand dealt %.3f with %d Fire damage taken on the target, want the %.3f of %d more Fire spell power",
			taken, flat, spellPower, flat)
	}
}

// In execute, Decimation's buff (440873) comes with the cast of a Shadow Bolt or Searing Pain whose hit lands;
// a miss grants nothing, and the bolt's impact grants nothing either.
func TestDecimationGrantedOnLandedCast(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 3600
	encounter.ExecuteProportion_35 = 1
	sim, warlock := newWarlockSim("-000000000002", &proto.WarlockOptions{}, encounter)
	stepToExecute35(t, sim)
	warlock.StandAt(sim, 30)
	target := sim.Encounter.AllTargetUnits[0]
	decimation := warlock.GetAuraByID(core.ActionID{SpellID: 440873})
	if warlock.ShadowBolt.TravelTime() <= 2*core.SpellBatchWindow {
		t.Fatalf("Shadow Bolt travels %v, too short to tell its cast from its impact", warlock.ShadowBolt.TravelTime())
	}
	granted, missed := 0, 0
	for i := range 400 {
		spell := warlock.SearingPain
		if i%2 == 1 {
			spell = warlock.ShadowBolt
		}
		decimation.Deactivate(sim)
		misses := spell.SpellMetrics[target.UnitIndex].Misses
		spell.SkipCastAndApplyEffects(sim, target)
		landed := spell.SpellMetrics[target.UnitIndex].Misses == misses
		if decimation.IsActive() != landed {
			t.Fatalf("%s at %v landed %v and left Decimation up %v, want the buff on a landed cast only",
				spell.ActionID, sim.CurrentTime, landed, decimation.IsActive())
		}
		if landed {
			granted++
		} else {
			missed++
		}
		decimation.Deactivate(sim)
		core.StepFor(t, sim, warlock.ShadowBolt.TravelTime()+core.SpellBatchWindow)
		if decimation.IsActive() {
			t.Fatalf("%s's impact at %v granted Decimation, want it granted at the cast only", spell.ActionID, sim.CurrentTime)
		}
	}
	if granted == 0 || missed == 0 {
		t.Fatalf("%d casts granted Decimation and %d missed, want both", granted, missed)
	}

}

// Bane of Agony's base ramps in thirds while each tick reads the spell power of the moment, with its share
// unramped, and Amplify Curse (talent 9) raises the whole tick for the whole of the Bane it landed with, used or
// not. The last tick clears the dot's snapshot base as the dot ends, so the test reads the first 11.
func TestBaneOfAgonyTicksFollowSpellPower(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 600
	sim, warlock := newWarlockSim("000000001", &proto.WarlockOptions{}, encounter)
	target := sim.Encounter.AllTargetUnits[0]
	agony := warlock.BaneOfAgony
	dot := agony.Dot(target)
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellDamage: 300, stats.SpellHitPercent: 100})

	// The snapshot base of the first 11 ticks of one cast, with spellPower more spell power from the third on.
	castTicks := func(amplified bool, spellPower float64) []float64 {
		if amplified {
			warlock.AmplifyCurseAura.Activate(sim)
		}
		agony.SkipCastAndApplyEffects(sim, target)
		if !dot.IsActive() {
			t.Fatalf("Bane of Agony did not land")
		}
		warlock.AmplifyCurseAura.Deactivate(sim)
		var ticks []float64
		for len(ticks) < 11 {
			before := dot.TickCount()
			for dot.TickCount() == before && !sim.Step() {
			}
			ticks = append(ticks, dot.SnapshotBaseDamage)
			if len(ticks) == 2 {
				warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellDamage: spellPower})
			}
		}
		return ticks
	}

	plain := castTicks(false, 500)
	coefficient := dot.BonusCoefficient
	if got, want := plain[2]-plain[1], 500*coefficient; math.Abs(got-want) > 1e-6 {
		t.Fatalf("500 spell power gained mid-dot moved the next tick by %.3f, want %.3f", got, want)
	}
	base := 2 * (plain[4] - plain[3])
	if step := plain[8] - plain[7]; base <= 0 || math.Abs(step-base/2) > 1e-6 {
		t.Fatalf("thirds %.3f, %.3f, %.3f do not ramp at half, one and one and a half of a base", plain[3], plain[4], plain[8])
	}
	share := plain[3] - base/2

	amplified := castTicks(true, 0)
	for i, ramp := range []float64{0.5, 1, 1.5} {
		want := (base*ramp + share) * warlock.AmplifyCurseMultiplier
		if got := amplified[4*i]; math.Abs(got-want) > 1e-6 {
			t.Errorf("amplified third %d tick %.3f, want %.3f: the base %.3f plus the share of now %.3f, amplified",
				i+1, got, want, base*ramp, share)
		}
	}
}

// A Bane of Agony that lands uses Amplify Curse, and one that misses leaves it up. The tooltip names the Bane, but
// neither of Amplify Curse's class masks in the game files does.
func TestBaneOfAgonySpendsAmplifyCurseWhenItLands(t *testing.T) {
	sim, warlock := newWarlockSim("000000001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	agony := warlock.BaneOfAgony

	warlock.AmplifyCurseAura.Activate(sim)
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -200})
	if !agony.Cast(sim, target) {
		t.Fatalf("Bane of Agony did not cast")
	}
	if agony.SpellMetrics[target.UnitIndex].Misses != 1 {
		t.Fatalf("Bane of Agony at -200%% spell hit did not miss")
	}
	if !warlock.AmplifyCurseAura.IsActive() {
		t.Fatalf("a Bane of Agony that missed spent Amplify Curse")
	}

	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 300})
	agony.SkipCastAndApplyEffects(sim, target)
	if !agony.Dot(target).IsActive() {
		t.Fatalf("Bane of Agony at +100%% spell hit did not land")
	}
	if warlock.AmplifyCurseAura.IsActive() {
		t.Fatalf("Amplify Curse is still up after a Bane of Agony landed")
	}
}

// A Bane of Agony recast at an instant its tick is due deals that tick as the old Bane ends at the ramp of its time
// since the old Bane landed: at its first tick, the same as the new Bane's first tick.
func TestBaneOfAgonyRecastAtADueTickKeepsItsRamp(t *testing.T) {
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -100})

	dot := warlock.BaneOfAgony.Dot(target)
	dot.Apply(sim)
	start, period := sim.CurrentTime, dot.TickPeriod()
	sim.AddPendingAction(&core.PendingAction{NextActionAt: start + period, Priority: core.ActionPriorityDOT, OnAction: dot.Apply})

	var ticks []dotTick
	metrics := &warlock.BaneOfAgony.SpellMetrics[target.UnitIndex]
	for len(ticks) < 2 {
		damage := metrics.TotalDamage
		if sim.Step() {
			break
		}
		if metrics.TotalDamage > damage {
			ticks = append(ticks, dotTick{sim.CurrentTime, metrics.TotalDamage - damage})
		}
	}
	if got, want := tickTimes(ticks, start), []time.Duration{period, 2 * period}; !slices.Equal(got, want) {
		t.Fatalf("Bane of Agony ticked at %v, want %v", got, want)
	}
	if got := ticks[0].damage / ticks[1].damage; math.Abs(got-1) > 1e-9 {
		t.Errorf("the tick dealt as the recast ended the old Bane is %.4f times the new Bane's first tick, want 1", got)
	}
}

// The Imp's Blood Pact is up on the party's players while the Imp is out, and drops when the Imp is dismissed or
// sacrificed.
func TestBloodPactLastsWhileTheImpIsOut(t *testing.T) {
	bloodPact := buffs.BloodPactValue(0)
	encounter := core.MakeSingleTargetEncounter(0)
	imp := &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp}
	voidwalker := &proto.WarlockOptions{Summon: proto.WarlockOptions_Voidwalker}
	bloodPactOf := func(member *Warlock, warlock *Warlock) *core.Aura {
		return member.GetAura("Blood Pact-" + warlock.Label)
	}
	party := func(players ...*proto.Player) *proto.Raid {
		return &proto.Raid{Parties: []*proto.Party{{Players: players, Buffs: &proto.PartyBuffs{}}}, Buffs: &proto.RaidBuffs{}, Debuffs: &proto.Debuffs{}}
	}
	_, alone := newWarlockSim("", imp, encounter)
	withImp := alone.GetStat(stats.Stamina)

	t.Run("summon and dismiss", func(t *testing.T) {
		sim, warlock := newWarlockSim("", imp, encounter)
		aura := bloodPactOf(warlock, warlock)
		if aura == nil {
			t.Fatalf("A warlock with an Imp registers no Blood Pact of its own")
		}
		if !aura.IsActive() {
			t.Fatalf("Blood Pact is not up with the Imp out at the start")
		}

		warlock.summonDemon(sim, warlock.Voidwalker)
		if aura.IsActive() {
			t.Errorf("Blood Pact is still up after the Voidwalker replaces the Imp")
		}
		if got := withImp - warlock.GetStat(stats.Stamina); math.Abs(got-bloodPact) > 1e-9 {
			t.Errorf("dismissing the Imp lowers Stamina by %.2f, want Blood Pact's %.2f", got, bloodPact)
		}

		warlock.summonDemon(sim, warlock.Imp)
		if !aura.IsActive() {
			t.Errorf("Blood Pact is not up after the Imp is summoned again")
		}
	})

	t.Run("ticked takes over", func(t *testing.T) {
		raid := core.SinglePlayerRaidProto(warlockPlayer("Warlock", "", imp), &proto.PartyBuffs{BloodPact: true}, &proto.RaidBuffs{}, &proto.Debuffs{})
		sim := core.NewTestSim(raid, encounter)
		ticked := sim.Raid.Parties[0].Players[0].(*Warlock)
		if got := ticked.GetStat(stats.Stamina); math.Abs(got-withImp) > 1e-9 {
			t.Errorf("Stamina %.2f with the Imp and a ticked Blood Pact, want the Imp's alone %.2f", got, withImp)
		}
		ticked.summonDemon(sim, ticked.Voidwalker)
		if got := ticked.GetStat(stats.Stamina); math.Abs(got-withImp) > 1e-9 {
			t.Errorf("Stamina %.2f after the Imp leaves with a ticked Blood Pact, want the ticked one's %.2f", got, withImp)
		}
	})

	t.Run("sacrifice", func(t *testing.T) {
		sim, sacrificer := newWarlockSim("-0000000001", imp, encounter)
		if !sacrificer.Talents.DemonicSacrifice {
			t.Fatalf("the talents string takes no Demonic Sacrifice")
		}
		if !sacrificer.DemonicSacrifice.Cast(sim, &sacrificer.Unit) {
			t.Fatalf("Demonic Sacrifice cannot be cast with the Imp out")
		}
		if bloodPactOf(sacrificer, sacrificer).IsActive() {
			t.Errorf("Blood Pact is still up after the Imp is sacrificed")
		}
	})

	t.Run("sheet", func(t *testing.T) {
		sheetStamina := func(options *proto.WarlockOptions) float64 {
			raid := core.SinglePlayerRaidProto(warlockPlayer("Warlock", "", options), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
			result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: encounter})
			return result.RaidStats.Parties[0].Players[0].FinalStats.Stats[stats.Stamina]
		}
		if got := sheetStamina(imp) - sheetStamina(voidwalker); math.Abs(got-bloodPact) > 1e-9 {
			t.Errorf("the Imp out at the start adds %.2f Stamina to the stats, want Blood Pact's %.2f", got, bloodPact)
		}
	})

	t.Run("party member", func(t *testing.T) {
		sim := core.NewTestSim(party(warlockPlayer("Warlock", "", imp), warlockPlayer("Second Warlock", "", voidwalker)), encounter)
		owner, member := sim.Raid.Parties[0].Players[0].(*Warlock), sim.Raid.Parties[0].Players[1].(*Warlock)
		if !bloodPactOf(member, owner).IsActive() {
			t.Errorf("Blood Pact is not up on a party member with the Imp out")
		}
		owner.summonDemon(sim, owner.Voidwalker)
		if bloodPactOf(member, owner).IsActive() {
			t.Errorf("Blood Pact is still up on a party member after the Imp is dismissed")
		}
	})

	t.Run("two warlocks", func(t *testing.T) {
		sim := core.NewTestSim(party(warlockPlayer("Warlock", "", imp), warlockPlayer("Second Warlock", "", imp)), encounter)
		first, second := sim.Raid.Parties[0].Players[0].(*Warlock), sim.Raid.Parties[0].Players[1].(*Warlock)
		before := []float64{first.GetStat(stats.Stamina), second.GetStat(stats.Stamina)}

		first.summonDemon(sim, first.Voidwalker)
		for i, player := range []*Warlock{first, second} {
			if !bloodPactOf(player, second).IsActive() {
				t.Errorf("the second warlock's Blood Pact is not up on %s after the first dismisses its Imp", player.Label)
			}
			if got := player.GetStat(stats.Stamina); math.Abs(got-before[i]) > 1e-9 {
				t.Errorf("%s has %.2f Stamina after the first Imp leaves, want %.2f from the second's Blood Pact", player.Label, got, before[i])
			}
		}

		second.summonDemon(sim, second.Voidwalker)
		for i, player := range []*Warlock{first, second} {
			if got := before[i] - player.GetStat(stats.Stamina); math.Abs(got-bloodPact) > 1e-9 {
				t.Errorf("%s loses %.2f Stamina once both Imps are gone, want Blood Pact's %.2f", player.Label, got, bloodPact)
			}
		}
	})
}

// Bane Is Active On All Targets counts any of the warlock's Banes on each target that is up, and Assigned Curse
// Is Active On All Targets the assigned curse. A target that is down is skipped, and with no curse assigned the
// curse value reads false.
func TestBaneAndAssignedCurseOnAllTargets(t *testing.T) {
	down := core.FreshDefaultTargetConfig()
	down.DisabledAtStart = true
	encounter := &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.NewDefaultTarget(), core.NewDefaultTarget(), down}}
	baneValue := &proto.APLValue{Value: &proto.APLValue_WarlockBaneIsActiveOnAllTargets{WarlockBaneIsActiveOnAllTargets: &proto.APLValueWarlockBaneIsActiveOnAllTargets{}}}
	curseValue := &proto.APLValue{Value: &proto.APLValue_WarlockAssignedCurseIsActiveOnAllTargets{WarlockAssignedCurseIsActiveOnAllTargets: &proto.APLValueWarlockAssignedCurseIsActiveOnAllTargets{}}}

	// Bane of Havoc is the 13th destruction talent.
	sim, warlock := newWarlockSim("--0000000000001", &proto.WarlockOptions{CurseOptions: proto.WarlockOptions_Elements}, encounter)
	first, second := sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[1]
	bane, curse := warlock.NewAPLValue(warlock.Rotation, baneValue), warlock.NewAPLValue(warlock.Rotation, curseValue)

	warlock.BaneOfDoom.Dot(first).Apply(sim)
	if bane.GetBool(sim) {
		t.Errorf("Bane Is Active On All Targets is true with Doom on the first target alone")
	}
	warlock.BaneOfAgony.Dot(second).Apply(sim)
	if !bane.GetBool(sim) {
		t.Errorf("Bane Is Active On All Targets is false with Doom on the first target, Agony on the second and the third down")
	}
	warlock.BaneOfAgony.Dot(second).Deactivate(sim)
	warlock.BaneOfHavocAuras.Get(second).Activate(sim)
	if !bane.GetBool(sim) {
		t.Errorf("Bane Is Active On All Targets is false with Havoc in place of Agony on the second target")
	}

	warlock.CurseOfElementsAuras.Get(first).Activate(sim)
	if curse.GetBool(sim) {
		t.Errorf("Assigned Curse Is Active On All Targets is true with Curse of the Elements on the first target alone")
	}
	warlock.CurseOfElementsAuras.Get(second).Activate(sim)
	if !curse.GetBool(sim) {
		t.Errorf("Assigned Curse Is Active On All Targets is false with Curse of the Elements on both targets that are up")
	}

	sim, warlock = newWarlockSim("", &proto.WarlockOptions{CurseOptions: proto.WarlockOptions_NoCurse}, encounter)
	if warlock.NewAPLValue(warlock.Rotation, curseValue).GetBool(sim) {
		t.Errorf("Assigned Curse Is Active On All Targets is true with no curse assigned")
	}
}

// Cast Assigned Curse aimed at the warlock curses the current target. With no curse assigned the line is never ready.
func TestAssignedCurseAimedAtTheWarlockCursesTheTarget(t *testing.T) {
	line := &proto.APLAction{Action: &proto.APLAction_CastWarlockAssignedCurse{CastWarlockAssignedCurse: &proto.APLActionCastWarlockAssignedCurse{
		Target: &proto.UnitReference{Type: proto.UnitReference_Self},
	}}}
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{CurseOptions: proto.WarlockOptions_Elements}, core.MakeSingleTargetEncounter(0))
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	warlock.NewAPLAction(warlock.Rotation, line).Execute(sim)
	if !warlock.CurseOfElementsAuras.Get(warlock.CurrentTarget).IsActive() {
		t.Errorf("Curse of the Elements is not up on the target")
	}

	sim, warlock = newWarlockSim("", &proto.WarlockOptions{CurseOptions: proto.WarlockOptions_NoCurse}, core.MakeSingleTargetEncounter(0))
	if warlock.NewAPLAction(warlock.Rotation, line).IsReady(sim) {
		t.Errorf("Cast Assigned Curse is ready with no curse assigned")
	}
}

// Bane of Havoc copies its share of a hit on another enemy, less the health that enemy's level adds, and no hit on its own
// target or on the warlock.
func TestBaneOfHavocCopiesHitsOnOtherEnemiesAlone(t *testing.T) {
	// Bane of Havoc is the 13th destruction talent.
	sim, warlock, cursed, other := newTwoTargetWarlockSim("--0000000000001", &proto.WarlockOptions{})
	warlock.BaneOfHavocAuras.Get(&cursed.Unit).Activate(sim)
	copies := warlock.GetSpell(core.ActionID{SpellID: spellData.BaneOfHavoc.ByID(1225228).ID, Tag: 1})

	for _, tc := range []struct {
		name   string
		target *core.Unit
		want   int32
	}{
		{"another enemy", &other.Unit, 1},
		{"the cursed target", &cursed.Unit, 0},
		{"the warlock", &warlock.Unit, 0},
	} {
		before := copies.SpellMetrics[cursed.UnitIndex].Hits
		warlock.ShadowBolt.CalcAndDealDamage(sim, tc.target, 100, warlock.ShadowBolt.OutcomeAlwaysHit)
		if got := copies.SpellMetrics[cursed.UnitIndex].Hits - before; got != tc.want {
			t.Errorf("a hit on %s was copied %d times, want %d", tc.name, got, tc.want)
		}
	}
	want := 100 * spellData.BaneOfHavoc.ByID(1225228).EffectN(1).Percent() * other.LevelBasedDamageMultiplier()
	if got := copies.SpellMetrics[cursed.UnitIndex].TotalDamage; math.Abs(got-want) > 1e-6 {
		t.Errorf("the copy of a hit of 100 dealt %.3f, want %.3f", got, want)
	}
}

// A lower rank of Bane of Agony landing under a higher one leaves the higher rank up and its own dot off. A higher
// rank landing over a lower one replaces it.
func TestBaneOfAgonyLowerRankLeavesTheHigherUp(t *testing.T) {
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	low, high := warlock.GetSpell(core.ActionID{SpellID: spellData.BaneOfAgony.Rank(1).ID}), warlock.BaneOfAgony

	high.SkipCastAndApplyEffects(sim, target)
	low.SkipCastAndApplyEffects(sim, target)
	if !high.Dot(target).IsActive() || low.Dot(target).IsActive() {
		t.Errorf("lower rank landed under the top rank: top up %v, lower up %v, want true and false",
			high.Dot(target).IsActive(), low.Dot(target).IsActive())
	}

	high.Dot(target).Deactivate(sim)
	low.SkipCastAndApplyEffects(sim, target)
	high.SkipCastAndApplyEffects(sim, target)
	if !high.Dot(target).IsActive() || low.Dot(target).IsActive() {
		t.Errorf("top rank landed over a lower rank: top up %v, lower up %v, want true and false",
			high.Dot(target).IsActive(), low.Dot(target).IsActive())
	}
}

// A reset sim of one warlock against two targets, so the first can die while the second stays up.
func newTwoTargetWarlockSim(talents string, options *proto.WarlockOptions) (*core.Simulation, *Warlock, *core.Target, *core.Target) {
	encounter := &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.FreshDefaultTargetConfig(), core.FreshDefaultTargetConfig()}}
	sim, warlock := newWarlockSim(talents, options, encounter)
	return sim, warlock, sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]
}

// A target that dies with any rank of Drain Soul's channel on it returns a Soul Shard, whoever gets the kill. A
// death with the channel on another target returns none.
func TestDrainSoulShardWhenTheChannelledTargetDies(t *testing.T) {
	spellData.DrainSoul.Trained().Each(func(_ int32, rank *spelldata.Spell) {
		sim, warlock, first, _ := newTwoTargetWarlockSim("", &proto.WarlockOptions{})
		warlock.GetSpell(core.ActionID{SpellID: rank.ID}).Dot(&first.Unit).Apply(sim)
		first.Die(sim, 0)
		core.StepFor(t, sim, 2*core.SpellBatchWindow)
		if got := warlock.SoulShardsAura.GetStacks(); got != 1 {
			t.Errorf("%d Soul Shards after the target channelled by %s died with no kill credit, want 1", got, rank.RankedName())
		}
	})

	sim, warlock, first, second := newTwoTargetWarlockSim("", &proto.WarlockOptions{})
	warlock.DrainSoul.Dot(&second.Unit).Apply(sim)
	first.Die(sim, 1)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
		t.Errorf("%d Soul Shards after a kill with the channel on the other target, want 0", got)
	}
}

// A warlock carries at most 32 Soul Shards: more carried into the fight count as 32, and a shard returned
// at 32 is lost.
func TestSoulShardsCapAt32(t *testing.T) {
	sim, warlock, first, _ := newTwoTargetWarlockSim("", &proto.WarlockOptions{SoulShards: 40})
	if got := warlock.SoulShardsAura.GetStacks(); got != 32 {
		t.Fatalf("%d Soul Shards carried in from 40, want 32", got)
	}
	warlock.DrainSoul.Dot(&first.Unit).Apply(sim)
	first.Die(sim, 0)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	if got := warlock.SoulShardsAura.GetStacks(); got != 32 {
		t.Errorf("%d Soul Shards after a shard returned at 32, want 32", got)
	}
}

// A target that dies within Shadowburn's debuff window returns a Soul Shard, whoever gets the kill. Once the
// window has passed, or for a later spawn in the dead target's slot, its death returns none. Shadowburn is the
// 8th destruction talent.
func TestShadowburnShardWhenTheTargetDiesInTheWindow(t *testing.T) {
	shadowburnOn := func() (*core.Simulation, *Warlock, *core.Target) {
		sim, warlock, first, _ := newTwoTargetWarlockSim("--00000001", &proto.WarlockOptions{SoulShards: 1})
		warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
		warlock.Shadowburn.SkipCastAndApplyEffects(sim, &first.Unit)
		if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
			t.Fatalf("%d Soul Shards after Shadowburn, want its reagent spent", got)
		}
		return sim, warlock, first
	}

	sim, warlock, first := shadowburnOn()
	core.StepFor(t, sim, time.Second)
	first.Die(sim, 0)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	if got := warlock.SoulShardsAura.GetStacks(); got != 1 {
		t.Errorf("%d Soul Shards after the target died 1 sec after Shadowburn with no kill credit, want 1", got)
	}

	// The same slot spawns again inside the first target's window and dies with no Shadowburn of its own.
	first.Enable(sim)
	core.StepFor(t, sim, time.Second)
	first.Die(sim, 0)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	if got := warlock.SoulShardsAura.GetStacks(); got != 1 {
		t.Errorf("%d Soul Shards after a respawn in the slot died within the window of its predecessor's Shadowburn, want 1", got)
	}

	sim, warlock, first = shadowburnOn()
	core.StepFor(t, sim, spellData.Shadowburn.ByID(18871).Duration()+time.Second)
	first.Die(sim, 1)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
		t.Errorf("%d Soul Shards after a kill past Shadowburn's window, want 0", got)
	}
}

// A credited kill of a target with Drain Soul on it, here rank 1, grants Soul Harvest (1242853) and its mana regen;
// a death without the kill, or a kill without Drain Soul on the target, grants nothing. Soul Harvest 2/2 is the 5th
// affliction talent.
func TestSoulHarvestOnADrainSoulKill(t *testing.T) {
	killWith := func(drainSoul bool, killShare float64) (*Warlock, *core.Aura) {
		sim, warlock, first, _ := newTwoTargetWarlockSim("00002", &proto.WarlockOptions{})
		if drainSoul {
			warlock.GetSpell(core.ActionID{SpellID: spellData.DrainSoul.Rank(1).ID}).Dot(&first.Unit).Apply(sim)
		}
		first.Die(sim, killShare)
		core.StepFor(t, sim, 2*core.SpellBatchWindow)
		return warlock, warlock.GetAuraByID(core.ActionID{SpellID: 1242853})
	}

	if _, buff := killWith(true, 0); buff.IsActive() {
		t.Errorf("Soul Harvest is up after the Drain Soul target died with no kill credit")
	}
	if _, buff := killWith(false, 1); buff.IsActive() {
		t.Errorf("Soul Harvest is up after a kill with no Drain Soul on the target")
	}

	warlock, buff := killWith(true, 1)
	if !buff.IsActive() {
		t.Fatalf("Soul Harvest is not up after a credited kill of the Drain Soul target")
	}
	talent := spellData.SoulHarvest.Rank(2)
	if got, want := warlock.PseudoStats.SpiritRegenMultiplier, 1+talent.EffectN(1).Percent(); math.Abs(got-want) > 1e-9 {
		t.Errorf("mana regen multiplier %.3f under Soul Harvest 2/2, want %.3f", got, want)
	}
	if got, want := warlock.PseudoStats.SpiritRegenRateCasting, talent.EffectN(2).Percent(); math.Abs(got-want) > 1e-9 {
		t.Errorf("mana regen while casting %.3f under Soul Harvest 2/2, want %.3f", got, want)
	}
}

// Decimation raises Shadow Bolt's and Searing Pain's damage by its effect 4 against a target above and below 35%
// health alike, while a cast that lands grants its buff (440873) only against a target below 35%.
func TestDecimationBonusAtAnyHealthBuffBelow35(t *testing.T) {
	sim, warlock := newWarlockSim("-000000000002", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	plainSim, plain := newWarlockSim("", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target, plainTarget := sim.Encounter.AllTargetUnits[0], plainSim.Encounter.AllTargetUnits[0]
	decimation := warlock.GetAuraByID(core.ActionID{SpellID: 440873})
	want := 1 + spellData.Decimation.Rank(2).EffectN(4).Percent()
	if want == 1 {
		t.Fatal("Decimation 2/2 states no damage bonus on effect 4, so the checks below prove nothing")
	}

	checkBonus := func(phase string) {
		t.Helper()
		for _, pair := range [][2]*core.Spell{{warlock.ShadowBolt, plain.ShadowBolt}, {warlock.SearingPain, plain.SearingPain}} {
			got := pair[0].ExpectedInitialDamage(sim, target) / pair[1].ExpectedInitialDamage(plainSim, plainTarget)
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("%s against a target %s is %.4f times that with no Decimation, want %.4f", pair[0].ActionID, phase, got, want)
			}
		}
	}
	// Casts until one lands, and reports whether it left the buff up.
	buffFromLandedCast := func() bool {
		for range 100 {
			decimation.Deactivate(sim)
			misses := warlock.SearingPain.SpellMetrics[target.UnitIndex].Misses
			warlock.SearingPain.SkipCastAndApplyEffects(sim, target)
			if warlock.SearingPain.SpellMetrics[target.UnitIndex].Misses == misses {
				return decimation.IsActive()
			}
		}
		t.Fatal("no Searing Pain landed in 100 casts")
		return false
	}

	checkBonus("above 35%")
	if buffFromLandedCast() {
		t.Errorf("a Searing Pain that landed on a target above 35%% granted Decimation's buff")
	}
	stepToExecute35(t, sim)
	stepToExecute35(t, plainSim)
	checkBonus("below 35%")
	if !buffFromLandedCast() {
		t.Errorf("a Searing Pain that landed on a target below 35%% granted no Decimation buff")
	}
}

// A Shadow Bolt grants Decimation's buff (440873) only at a target below 35% health, and Soul Fire keeps its bonus
// against the target above until the buff runs out. Another cast at the low target refreshes it.
func TestDecimationBuffCarriesToAnotherTarget(t *testing.T) {
	sim, warlock, low, full := newTwoTargetWarlockSim("-000000000002", &proto.WarlockOptions{SoulShards: 1})
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	row := spellData.DecimationTriggered.ByID(440873)
	buff := warlock.GetAuraByID(core.ActionID{SpellID: row.ID})
	soulFire := warlock.Soulfire
	baseCastTime := soulFire.CastTimeMultiplier

	warlock.ShadowBolt.SkipCastAndApplyEffects(sim, &full.Unit)
	if misses := warlock.ShadowBolt.SpellMetrics[full.UnitIndex].Misses; misses != 0 {
		t.Fatalf("%d Shadow Bolts missed the full-health target at 100%% spell hit, want it landed", misses)
	}
	if buff.IsActive() {
		t.Fatal("a Shadow Bolt at a full-health target granted Decimation")
	}

	low.SetHealthCurve(sim, sim.CurrentTime, time.Minute, core.HealthKnot{At: 0, Percent: 30})
	warlock.ShadowBolt.SkipCastAndApplyEffects(sim, &low.Unit)
	if !buff.IsActive() {
		t.Fatal("a Shadow Bolt at a target below 35% health did not grant Decimation")
	}

	wantCastTime := baseCastTime + spellData.Decimation.Rank(2).EffectN(1).Percent()
	if got := soulFire.CastTimeMultiplier; math.Abs(got-wantCastTime) > 1e-9 {
		t.Errorf("Soul Fire's cast time multiplier %.3f under Decimation, want %.3f", got, wantCastTime)
	}
	soulFire.SkipCastAndApplyEffects(sim, &full.Unit)
	if got := warlock.SoulShardsAura.GetStacks(); got != 1 {
		t.Errorf("%d Soul Shards after Soul Fire at the full-health target under Decimation, want 1 and none spent", got)
	}

	core.StepFor(t, sim, row.Duration()/2)
	warlock.ShadowBolt.SkipCastAndApplyEffects(sim, &low.Unit)
	if got, want := buff.ExpiresAt(), sim.CurrentTime+row.Duration(); got != want {
		t.Errorf("Decimation expires at %v after another cast at the low target, want %v", got, want)
	}

	core.StepFor(t, sim, row.Duration()+core.SpellBatchWindow)
	if buff.IsActive() {
		t.Fatalf("Decimation is up past its %v", row.Duration())
	}
	if got := soulFire.CastTimeMultiplier; math.Abs(got-baseCastTime) > 1e-9 {
		t.Errorf("Soul Fire's cast time multiplier %.3f after Decimation, want %.3f", got, baseCastTime)
	}
	soulFire.SkipCastAndApplyEffects(sim, &full.Unit)
	if got := warlock.SoulShardsAura.GetStacks(); got != 0 {
		t.Errorf("%d Soul Shards after Soul Fire with Decimation gone, want 0", got)
	}
}

// Every trainer rank of Shadow Bolt, Immolate, Corruption and Searing Pain, and every rank of Incinerate, Shadowburn
// and Conflagrate register, the book ranks do not, and Conflagrate consumes an Immolate of the trainer's top rank.
func TestTrainerRanksWithoutBookRanks(t *testing.T) {
	sim, warlock := newWarlockSim("--0050355103101351", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	for _, id := range []int32{11661, 686, 695, 1106, 11668, 348, 11672, 172, 17923, 5676, 1293813, 1293812, 412758, 17877, 1293817} {
		if warlock.GetSpell(core.ActionID{SpellID: id}) == nil {
			t.Errorf("spell %d is not registered", id)
		}
	}
	for _, id := range []int32{25307, 25309, 25311} {
		if warlock.GetSpell(core.ActionID{SpellID: id}) != nil {
			t.Errorf("book rank %d is registered", id)
		}
	}

	// The dot is applied directly and Conflagrate retried, since a warlock with no hit rating can miss.
	warlock.conflagrateKeepsImmolate = 0
	immolate := warlock.GetSpell(core.ActionID{SpellID: 11668}).Dot(target)
	immolate.Apply(sim)
	if !warlock.Conflagrate.ExtraCastCondition(sim, target) {
		t.Fatalf("Conflagrate cannot be cast on Immolate rank 7")
	}
	for range 20 {
		if !immolate.IsActive() {
			break
		}
		warlock.Conflagrate.SkipCastAndApplyEffects(sim, target)
	}
	if immolate.IsActive() {
		t.Errorf("Immolate rank 7 still burns after 20 Conflagrates")
	}
}

// A dot whose spell marks Periodic Can Crit expects its tick with the crit share in it, as the tick
// itself rolls it: more spell crit raises what Corruption's tick is expected to deal.
func TestExpectedDotTickCountsItsCrits(t *testing.T) {
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	if !spellData.Corruption.ByID(warlock.Corruption.SpellID).PeriodicCanCrit() {
		t.Fatal("Corruption's row no longer marks Periodic Can Crit, so the check below proves nothing")
	}

	plain := warlock.Corruption.ExpectedTickDamage(sim, target)
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: 50})
	if raised := warlock.Corruption.ExpectedTickDamage(sim, target); raised <= plain {
		t.Errorf("Corruption's expected tick is %.3f with more spell crit and %.3f without, want it higher", raised, plain)
	}
}

// Wrack's half points on the warlock's Corruption, Siphon Life and Bane of Agony, each tick in full, Agony's ramp and
// Siphon Life's heal included, and the metric wrack holding their damage (EV-0085). Another target's effects and a
// second warlock's tick as without Wrack. Windows are in seconds from the application. One with no end runs out.
// Siphon Life is the 14th affliction talent, Wrack the 17th.
func TestWrackTicksTheHalfPointsOfTheWarlocksDots(t *testing.T) {
	type window struct{ from, to float64 }
	corruption := func(w *Warlock) *core.Spell { return w.Corruption }
	siphonLife := func(w *Warlock) *core.Spell { return w.SiphonLife }
	agony := func(w *Warlock) *core.Spell { return w.BaneOfAgony }
	cases := []struct {
		name    string
		spell   func(*Warlock) *core.Spell
		period  float64 // The effect's period and duration in seconds, which the ticks are written for.
		dur     float64
		windows []window
		want    []float64
	}{
		{name: "Corruption, Wrack from 3.2 s to 5.94 s", spell: corruption, period: 3, dur: 18,
			windows: []window{{3.2, 5.94}}, want: []float64{3, 4.5, 6, 9, 12, 15, 18}},
		{name: "Corruption, Wrack from 3.36 s to 7.84 s", spell: corruption, period: 3, dur: 18,
			windows: []window{{3.36, 7.84}}, want: []float64{3, 4.5, 6, 7.5, 9, 12, 15, 18}},
		{name: "Corruption, Wrack from 3.43 s to 9.26 s and 9.55 s to 9.75 s", spell: corruption, period: 3, dur: 18,
			windows: []window{{3.43, 9.26}, {9.55, 9.75}}, want: []float64{3, 4.5, 6, 7.5, 9, 12, 15, 18}},
		{name: "Corruption, Wrack run out from its tick at 3 s", spell: corruption, period: 3, dur: 18,
			windows: []window{{3, 0}}, want: []float64{3, 4.5, 6, 7.5, 9, 12, 15, 18}},
		{name: "Siphon Life, Wrack from 1.66 s to 7.5 s", spell: siphonLife, period: 3, dur: 30,
			windows: []window{{1.66, 7.5}}, want: []float64{3, 4.5, 6, 9, 12, 15, 18, 21, 24, 27, 30}},
		{name: "Siphon Life, Wrack one global cooldown after it, run out and recast as it ends", spell: siphonLife, period: 3, dur: 30,
			windows: []window{{1.5, 0}, {7.5, 0}}, want: []float64{1.5, 3, 4.5, 6, 7.5, 9, 10.5, 12, 15, 18, 21, 24, 27, 30}},
		{name: "Bane of Agony, Wrack from 4.84 s to 9.32 s", spell: agony, period: 2, dur: 24,
			windows: []window{{4.84, 9.32}}, want: []float64{2, 4, 5, 6, 7, 8, 9, 10, 12, 14, 16, 18, 20, 22, 24}},
		{name: "Bane of Agony, Wrack from 14.6 s to 17.4 s", spell: agony, period: 2, dur: 24,
			windows: []window{{14.6, 17.4}}, want: []float64{2, 4, 6, 8, 10, 12, 14, 15, 16, 17, 18, 20, 22, 24}},
		{name: "Bane of Agony, Wrack run out from 3 s, an odd second after it", spell: agony, period: 2, dur: 24,
			windows: []window{{3, 0}}, want: []float64{2, 3, 4, 5, 6, 7, 8, 10, 12, 14, 16, 18, 20, 22, 24}},
	}
	seconds := func(s float64) time.Duration { return time.Duration(math.Round(s*1000)) * time.Millisecond }
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			encounter := &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.FreshDefaultTargetConfig(), core.FreshDefaultTargetConfig()}}
			raid := &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{
				warlockPlayer("Warlock", "00000000000001001", &proto.WarlockOptions{}),
				warlockPlayer("Second Warlock", "00000000000001001", &proto.WarlockOptions{}),
			}, Buffs: &proto.PartyBuffs{}}}, Buffs: &proto.RaidBuffs{}, Debuffs: &proto.Debuffs{}}
			sim := core.NewTestSim(raid, encounter)
			warlock, second := sim.Raid.Parties[0].Players[0].(*Warlock), sim.Raid.Parties[0].Players[1].(*Warlock)
			target, otherTarget := sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[1]
			// A crit would hide whether a tick is a full one.
			warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -100})

			spell := c.spell(warlock)
			dots := []*core.Dot{spell.Dot(target), spell.Dot(otherTarget), c.spell(second).Dot(target)}
			for _, dot := range dots {
				dot.Apply(sim)
			}
			start, period := sim.CurrentTime, dots[0].TickPeriod()
			if period != seconds(c.period) || dots[0].ExpiresAt()-start != seconds(c.dur) {
				t.Fatalf("%s ticks every %v for %v, the case is written for %vs and %vs", c.name, period, dots[0].ExpiresAt()-start, c.period, c.dur)
			}
			if fast := wrackPeriod(period); fast != period/2 {
				t.Fatalf("Wrack ticks the effect every %v, the case is written for half its period", fast)
			}
			wrack := warlock.Wrack.Dot(target)
			for _, w := range c.windows {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: start + seconds(w.from), OnAction: wrack.Apply})
				if w.to > 0 {
					sim.AddPendingAction(&core.PendingAction{NextActionAt: start + seconds(w.to), OnAction: wrack.Deactivate})
				}
			}
			ticks := recordDotTicks(sim, dots...)
			sim.Cleanup()

			sped := ticks[0]
			if len(sped) != len(c.want) {
				t.Fatalf("ticked at %v, want %v", tickTimes(sped, start), c.want)
			}
			var halves int32
			var halvesDamage float64
			for i, tick := range sped {
				elapsed := tick.at - start
				if elapsed != seconds(c.want[i]) {
					t.Errorf("tick %d at %v, want %vs", i+1, elapsed, c.want[i])
				}
				if elapsed%period != 0 {
					halves++
					halvesDamage += tick.damage
				}
				want := 1.0
				if c.spell(warlock) == warlock.BaneOfAgony {
					// The ramp's thirds from the first tick's: once, twice or three times it.
					switch duration := seconds(c.dur); {
					case 3*elapsed > 2*duration:
						want = 3
					case 3*elapsed > duration:
						want = 2
					}
				}
				if got := tick.damage / sped[0].damage; math.Abs(got-want) > 1e-9 {
					t.Errorf("tick %d at %v dealt %.4f times the first tick, want %.0f", i+1, elapsed, got, want)
				}
			}

			got := wrackMetric(warlock, spell, target)
			if got == nil {
				t.Fatalf("recorded no Wrack contribution, want %.3f over %d ticks", halvesDamage, halves)
			}
			if total := got.Avg * float64(got.AggregatorData.N); got.AggregatorData.N != halves || math.Abs(total-halvesDamage) > 1e-6 {
				t.Errorf("Wrack contributed %.3f over %d ticks, want the half-point ticks' %.3f over %d", total, got.AggregatorData.N, halvesDamage, halves)
			}

			for i, name := range []string{"the warlock's effect on the other target", "the second warlock's effect on the channelled target"} {
				var want []time.Duration
				for at := period; at <= seconds(c.dur); at += period {
					want = append(want, at)
				}
				if got := tickTimes(ticks[i+1], start); !slices.Equal(got, want) {
					t.Errorf("%s ticked at %v, want %v", name, got, want)
				}
			}
			if got := wrackMetric(warlock, spell, otherTarget); got != nil {
				t.Errorf("the warlock's effect on the other target recorded a Wrack contribution over %d ticks, want none", got.AggregatorData.N)
			}
			if spell == warlock.SiphonLife {
				var heals int32
				var healed, dealt float64
				for _, resource := range warlock.GetMetricsProto().Resources {
					if resource.Type == proto.ResourceType_ResourceTypeHealth && resource.Id.GetSpellId() == spell.SpellID {
						heals, healed = heals+resource.Events, healed+resource.Gain
					}
				}
				for _, tick := range append(slices.Clone(ticks[0]), ticks[1]...) {
					dealt += tick.damage
				}
				owed := dealt * target.LevelBasedDamageMultiplier()
				if want := int32(len(ticks[0]) + len(ticks[1])); heals != want || math.Abs(healed-owed) > 1e-6 {
					t.Errorf("Siphon Life healed %.3f over %d heals, want %.3f for the %.3f its %d ticks dealt", healed, heals, owed, dealt, want)
				}
			}
			if got := wrackMetric(second, c.spell(second), target); got != nil {
				t.Errorf("the second warlock's effect recorded a Wrack contribution over %d ticks, want none", got.AggregatorData.N)
			}
		})
	}
}

// The ticks' times from the effect's application.
func tickTimes(ticks []dotTick, start time.Duration) []time.Duration {
	return core.MapSlice(ticks, func(tick dotTick) time.Duration { return tick.at - start })
}

type dotTick struct {
	at     time.Duration
	damage float64
}

// Steps the sim until every dot has ended, recording each dot's ticks, its own and any extra one, and the damage its
// spell dealt the dot's target in the step.
func recordDotTicks(sim *core.Simulation, dots ...*core.Dot) [][]dotTick {
	ticks := make([][]dotTick, len(dots))
	for running := true; running; {
		counts, damages := make([]int32, len(dots)), make([]float64, len(dots))
		for i, dot := range dots {
			counts[i], damages[i] = dealtTicks(dot), dot.Spell.SpellMetrics[dot.Unit.UnitIndex].TotalDamage
		}
		if sim.Step() {
			break
		}
		running = false
		for i, dot := range dots {
			if dealtTicks(dot) > counts[i] {
				ticks[i] = append(ticks[i], dotTick{sim.CurrentTime, dot.Spell.SpellMetrics[dot.Unit.UnitIndex].TotalDamage - damages[i]})
			}
			running = running || dot.IsActive()
		}
	}
	return ticks
}

// The ticks the dot's spell has dealt its target, landed or missed.
func dealtTicks(dot *core.Dot) int32 {
	metrics := dot.Spell.SpellMetrics[dot.Unit.UnitIndex]
	return metrics.Ticks + metrics.TickMisses
}

// The period Wrack gives a dot that otherwise ticks every period.
func wrackPeriod(period time.Duration) time.Duration {
	return time.Duration(float64(period) / (1 + spellData.Wrack.ByID(1316697).EffectN(2).Percent())).Round(time.Millisecond)
}

// Wrack's channel starting or ending at a time in seconds from Corruption's application, queued at the priority given.
type wrackEvent struct {
	at       float64
	start    bool
	priority core.ActionPriority
}

// A warlock with Wrack and no crit, the warlock's Corruption on the target, Wrack's channel there and the time
// Corruption was applied. Each start and end of the channel with Corruption up leaves Corruption's application,
// duration, expiry, period and own next tick as they were.
func newWrackOnCorruption(t *testing.T) (*core.Simulation, *Warlock, *core.Dot, *core.Dot, time.Duration) {
	t.Helper()
	sim, warlock := newWarlockSim("00000000000001001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -100})
	corruption, wrack := warlock.Corruption.Dot(target), warlock.Wrack.Dot(target)
	// Applied off the warlock's mana ticks, every 0.1 s, so at Corruption's ticks nothing else is due.
	sim.AddPendingAction(&core.PendingAction{NextActionAt: 137 * time.Millisecond, OnAction: corruption.Apply})
	core.StepFor(t, sim, 137*time.Millisecond)
	start := sim.CurrentTime
	if corruption.TickPeriod() != 3*time.Second || corruption.ExpiresAt()-start != 18*time.Second || wrack.Duration != 6*time.Second {
		t.Fatalf("Corruption ticks every %v for %v and Wrack runs %v, the cases are written for 3 s, 18 s and 6 s",
			corruption.TickPeriod(), corruption.ExpiresAt()-start, wrack.Duration)
	}

	watch := func(sim *core.Simulation, change func()) {
		if !corruption.IsActive() {
			change()
			if corruption.IsActive() {
				t.Errorf("at %v the channel put Corruption up, which was down", sim.CurrentTime-start)
			}
			return
		}
		startedAt, duration, expiresAt := corruption.StartedAt(), corruption.Duration, corruption.ExpiresAt()
		period, nextTickAt := corruption.TickPeriod(), corruption.NextTickAt()
		change()
		if corruption.StartedAt() != startedAt || corruption.Duration != duration || corruption.ExpiresAt() != expiresAt {
			t.Errorf("at %v Corruption started at %v for %v to %v, want it unchanged from %v for %v to %v", sim.CurrentTime-start,
				corruption.StartedAt()-start, corruption.Duration, corruption.ExpiresAt()-start, startedAt-start, duration, expiresAt-start)
		}
		if corruption.TickPeriod() != period || corruption.NextTickAt() != nextTickAt {
			t.Errorf("at %v Corruption ticks every %v from %v, want its own %v from %v", sim.CurrentTime-start,
				corruption.TickPeriod(), corruption.NextTickAt()-start, period, nextTickAt-start)
		}
	}
	onGain, onExpire := wrack.OnGain, wrack.OnExpire
	wrack.OnGain = func(aura *core.Aura, sim *core.Simulation) { watch(sim, func() { onGain(aura, sim) }) }
	wrack.OnExpire = func(aura *core.Aura, sim *core.Simulation) { watch(sim, func() { onExpire(aura, sim) }) }

	return sim, warlock, corruption, wrack, start
}

// Queues the events, each at its priority.
func queueWrackEvents(sim *core.Simulation, wrack *core.Dot, start time.Duration, events []wrackEvent) {
	for _, e := range events {
		at := start + time.Duration(math.Round(e.at*1000))*time.Millisecond
		sim.AddPendingAction(&core.PendingAction{NextActionAt: at, Priority: e.priority, OnAction: func(sim *core.Simulation) {
			if e.start {
				wrack.Apply(sim)
			} else {
				wrack.Deactivate(sim)
			}
		}})
	}
}

// Checks the ticks against their times in seconds from the application, each a full tick.
func checkFullTicks(t *testing.T, ticks []dotTick, start time.Duration, want []float64) {
	t.Helper()
	seconds := func(s float64) time.Duration { return time.Duration(math.Round(s*1000)) * time.Millisecond }
	if got := tickTimes(ticks, start); !slices.Equal(got, core.MapSlice(want, seconds)) {
		t.Fatalf("Corruption ticked at %v, want %v", got, want)
	}
	for i, tick := range ticks {
		if got := tick.damage / ticks[0].damage; math.Abs(got-1) > 1e-9 {
			t.Errorf("tick %d at %v dealt %.4f times the first tick, want a full tick", i+1, tick.at-start, got)
		}
	}
}

// Wrack's channel starting, ending or recast at an instant Corruption has a tick or a half point due is settled
// before the half point at any priority, the lowest included as the event is queued before the point: a start on the tick at 3 s ticks it once, a start on the
// half point 4.5 s ticks that point at once, an end on the half point 7.5 s leaves it, and an end there with a
// recast at that instant ticks it once.
func TestWrackEdgeOnADuePointIsSettledFirst(t *testing.T) {
	cases := []struct {
		name   string
		events func(priority core.ActionPriority) []wrackEvent
		want   []float64
	}{
		{
			name:   "starts on the tick at 3 s",
			events: func(p core.ActionPriority) []wrackEvent { return []wrackEvent{{at: 3, start: true, priority: p}} },
			want:   []float64{3, 4.5, 6, 7.5, 9, 12, 15, 18},
		},
		{
			name:   "starts on the half point 4.5 s",
			events: func(p core.ActionPriority) []wrackEvent { return []wrackEvent{{at: 4.5, start: true, priority: p}} },
			want:   []float64{3, 4.5, 6, 7.5, 9, 12, 15, 18},
		},
		{
			name: "ends on the half point 7.5 s",
			events: func(p core.ActionPriority) []wrackEvent {
				return []wrackEvent{{at: 3.2, start: true}, {at: 7.5, priority: p}}
			},
			want: []float64{3, 4.5, 6, 9, 12, 15, 18},
		},
		{
			name: "ends on the half point 7.5 s and is recast there",
			events: func(p core.ActionPriority) []wrackEvent {
				return []wrackEvent{{at: 3.2, start: true}, {at: 7.5, priority: p}, {at: 7.5, start: true, priority: p}}
			},
			want: []float64{3, 4.5, 6, 7.5, 9, 10.5, 12, 15, 18},
		},
	}
	priorities := []struct {
		label    string
		priority core.ActionPriority
	}{
		{"a dot's priority", core.ActionPriorityDOT},
		{"the global cooldown's", core.ActionPriorityGCD},
		{"the lowest", core.ActionPriorityLow},
	}
	for _, c := range cases {
		for _, p := range priorities {
			t.Run(c.name+", at "+p.label, func(t *testing.T) {
				sim, _, corruption, wrack, start := newWrackOnCorruption(t)
				queueWrackEvents(sim, wrack, start, c.events(p.priority))
				ticks := recordDotTicks(sim, corruption)[0]
				sim.Cleanup()
				checkFullTicks(t, ticks, start, c.want)
			})
		}
	}
}

// Wrack's channel running out on Corruption's half point 7.5 s leaves that point, and a channel recast at that
// instant ticks it once, whether the recast runs before the channel's expiry or after it.
func TestWrackRunningOutOnAHalfPointLeavesIt(t *testing.T) {
	cases := []struct {
		name   string
		events []wrackEvent
		want   []float64
	}{
		{name: "run out", events: []wrackEvent{{at: 1.5, start: true}},
			want: []float64{1.5, 3, 4.5, 6, 9, 12, 15, 18}},
		{name: "run out and recast before the expiry", events: []wrackEvent{{at: 1.5, start: true}, {at: 7.5, start: true, priority: core.ActionPriorityDOT + 1}},
			want: []float64{1.5, 3, 4.5, 6, 7.5, 9, 10.5, 12, 15, 18}},
		{name: "run out and recast after the expiry", events: []wrackEvent{{at: 1.5, start: true}, {at: 7.5, start: true}},
			want: []float64{1.5, 3, 4.5, 6, 7.5, 9, 10.5, 12, 15, 18}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, _, corruption, wrack, start := newWrackOnCorruption(t)
			queueWrackEvents(sim, wrack, start, c.events)
			ticks := recordDotTicks(sim, corruption)[0]
			sim.Cleanup()
			checkFullTicks(t, ticks, start, c.want)
		})
	}
}

// Wrack's channel moved to a second target at 5 s ends it on the first, which keeps only its half point 4.5 s, and
// gives the second's Corruption its points 7.5 s and 10.5 s. A first target dying at 5 s takes no half point after.
func TestWrackHalfPointsFollowTheChannelsTarget(t *testing.T) {
	encounter := &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.FreshDefaultTargetConfig(), core.FreshDefaultTargetConfig()}}
	for _, c := range []struct {
		name        string
		at5         func(sim *core.Simulation, warlock *Warlock, targets []*core.Unit)
		first, then []float64
	}{
		{name: "moved to the second target", at5: func(sim *core.Simulation, warlock *Warlock, targets []*core.Unit) {
			warlock.Wrack.Dot(targets[1]).Apply(sim)
		}, first: []float64{3, 4.5, 6, 9, 12, 15, 18}, then: []float64{3, 6, 7.5, 9, 10.5, 12, 15, 18}},
		{name: "the first target dies", at5: func(sim *core.Simulation, _ *Warlock, _ []*core.Unit) {
			sim.Encounter.ActiveTargets[0].Disable(sim, true)
		}, first: []float64{3, 4.5}, then: []float64{3, 6, 9, 12, 15, 18}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, warlock := newWarlockSim("00000000000001001", &proto.WarlockOptions{}, encounter)
			warlock.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -100})
			targets := sim.Encounter.AllTargetUnits
			first, second := warlock.Corruption.Dot(targets[0]), warlock.Corruption.Dot(targets[1])
			first.Apply(sim)
			second.Apply(sim)
			start := sim.CurrentTime
			sim.AddPendingAction(&core.PendingAction{NextActionAt: start + 3200*time.Millisecond, OnAction: warlock.Wrack.Dot(targets[0]).Apply})
			sim.AddPendingAction(&core.PendingAction{NextActionAt: start + 5*time.Second, OnAction: func(sim *core.Simulation) {
				c.at5(sim, warlock, targets)
			}})
			ticks := recordDotTicks(sim, first, second)
			sim.Cleanup()
			checkFullTicks(t, ticks[0], start, c.first)
			checkFullTicks(t, ticks[1], start, c.then)
		})
	}
}

// A 6 s channel ticks two of Corruption's half points wherever it starts: on a half point, on Corruption's own
// tick, or a few milliseconds either side of one.
func TestWrackTicksAsManyHalfPointsWhereverItStarts(t *testing.T) {
	for _, from := range []float64{1.5, 1.497, 1.503, 3, 2.997, 3.003} {
		t.Run(fmt.Sprintf("from %v s", from), func(t *testing.T) {
			sim, warlock, corruption, wrack, start := newWrackOnCorruption(t)
			queueWrackEvents(sim, wrack, start, []wrackEvent{{at: from, start: true}})
			recordDotTicks(sim, corruption)
			sim.Cleanup()
			got := wrackMetric(warlock, warlock.Corruption, corruption.Unit)
			if got == nil || got.AggregatorData.N != 2 {
				t.Errorf("the channel ticked %v half points, want 2", got)
			}
		})
	}
}

// Wrack's channel running out at the instant Corruption expires, with its expiry handled while Corruption is still
// up, leaves Corruption's last tick at the expiry dealt once, in full.
func TestWrackEndingAtTheExpiryDealsTheLastTickOnce(t *testing.T) {
	sim, warlock, corruption, wrack, start := newWrackOnCorruption(t)
	// When the channel sits before Corruption on the target, the channel's expiry is handled before Corruption's at an
	// instant both expire: the curse taken off swaps the channel into its place.
	curse := warlock.CurseOfRecklessnessAuras.Get(corruption.Unit)
	corruption.Deactivate(sim)
	curse.Activate(sim)
	corruption.Apply(sim)
	sim.AddPendingAction(&core.PendingAction{NextActionAt: start + 12*time.Second, OnAction: func(sim *core.Simulation) {
		wrack.Apply(sim)
		curse.Deactivate(sim)
	}})
	upAtEnd := false
	onExpire := wrack.OnExpire
	wrack.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
		upAtEnd = corruption.IsActive() && corruption.ExpiresAt() == sim.CurrentTime
		onExpire(aura, sim)
	}
	ticks := recordDotTicks(sim, corruption)[0]
	sim.Cleanup()

	if !upAtEnd {
		t.Fatal("Corruption was not up at its expiry as the channel ran out, so the case is not reached")
	}
	checkFullTicks(t, ticks, start, []float64{3, 6, 9, 12, 13.5, 15, 16.5, 18})
}

// Wrack's channel leaves an effect that is not up alone: Siphon Life and Bane of Agony, never applied, stay down
// through a channel, and so does Corruption once it has expired.
func TestWrackLeavesAnEffectThatIsNotUpAlone(t *testing.T) {
	sim, warlock, corruption, wrack, start := newWrackOnCorruption(t)
	target := corruption.Unit
	queueWrackEvents(sim, wrack, start, []wrackEvent{{at: 3.2, start: true}, {at: 5}, {at: 20, start: true}, {at: 23}})
	ticks := recordDotTicks(sim, corruption)[0]
	core.StepFor(t, sim, 10*time.Second)
	sim.Cleanup()

	checkFullTicks(t, ticks, start, []float64{3, 4.5, 6, 9, 12, 15, 18})
	if corruption.IsActive() {
		t.Error("Corruption is up again after a channel started once it had expired")
	}
	for _, spell := range []*core.Spell{warlock.SiphonLife, warlock.BaneOfAgony} {
		if spell.Dot(target).IsActive() || spell.SpellMetrics[target.UnitIndex].TotalDamage != 0 {
			t.Errorf("%s is up or dealt damage after channels with it never applied", spell.ActionID)
		}
	}
}

// With Wrack learnt and not channelled, the warlock's Corruption, Siphon Life and Bane of Agony record no Wrack
// contribution. Siphon Life is the 14th affliction talent, Wrack the 17th.
func TestNoWrackContributionWithoutTheChannel(t *testing.T) {
	sim, warlock := newWarlockSim("00000000000001001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	spells := []*core.Spell{warlock.Corruption, warlock.SiphonLife, warlock.BaneOfAgony}
	dots := make([]*core.Dot, len(spells))
	for i, spell := range spells {
		dots[i] = spell.Dot(target)
		dots[i].Apply(sim)
	}
	recordDotTicks(sim, dots...)
	sim.Cleanup()

	for _, spell := range spells {
		if spell.SpellMetrics[target.UnitIndex].TotalDamage <= 0 {
			t.Fatalf("%s dealt no damage, so the check below proves nothing", spell.ActionID)
		}
		if got := wrackMetric(warlock, spell, target); got != nil {
			t.Errorf("%s recorded a Wrack contribution over %d ticks with no Wrack channelled, want none", spell.ActionID, got.AggregatorData.N)
		}
	}
}

// Time To Half Tick reads the time until the effect's next point halfway between two of its normal ticks, counted
// back from its expiry, whether Wrack is channelled or not. A point due at the instant reads as passed, and an
// effect that is down or has no point left reads 0. Any rank of Corruption is read. Siphon Life is the 14th
// affliction talent, Wrack the 17th.
func TestTimeToHalfTick(t *testing.T) {
	type read struct{ at, want float64 } // Seconds from the effect's application.
	corruption := func(w *Warlock) *core.Spell { return w.Corruption }
	cases := []struct {
		name  string
		dot   proto.APLValueWarlockTimeToHalfTick_WrackDot
		spell func(*Warlock) *core.Spell
		wrack float64 // When Wrack's channel starts, or 0 for none.
		reads []read
	}{
		{name: "Corruption", dot: proto.APLValueWarlockTimeToHalfTick_Corruption, spell: corruption,
			reads: []read{{0, 1.5}, {1.5, 3}, {2, 2.5}, {16.4, 0.1}, {16.5, 0}, {17.9, 0}}},
		{name: "Corruption under Wrack from 3.2 s", dot: proto.APLValueWarlockTimeToHalfTick_Corruption, spell: corruption, wrack: 3.2,
			reads: []read{{3.3, 1.2}, {5, 2.5}}},
		{name: "Corruption at a lower rank", dot: proto.APLValueWarlockTimeToHalfTick_Corruption,
			spell: func(w *Warlock) *core.Spell {
				for _, spell := range w.afflictionDots {
					if spell.Matches(WarlockSpellCorruption) && spell != w.Corruption {
						return spell
					}
				}
				return nil
			},
			reads: []read{{0, 1.5}, {10, 0.5}}},
		{name: "Siphon Life", dot: proto.APLValueWarlockTimeToHalfTick_SiphonLife, spell: func(w *Warlock) *core.Spell { return w.SiphonLife },
			reads: []read{{0, 1.5}, {28, 0.5}, {28.5, 0}}},
		{name: "Bane of Agony", dot: proto.APLValueWarlockTimeToHalfTick_BaneOfAgony, spell: func(w *Warlock) *core.Spell { return w.BaneOfAgony },
			reads: []read{{0, 1}, {0.25, 0.75}, {22.9, 0.1}, {23, 0}}},
	}
	seconds := func(s float64) time.Duration { return time.Duration(math.Round(s*1000)) * time.Millisecond }
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, warlock := newWarlockSim("00000000000001001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
			target := sim.Encounter.AllTargetUnits[0]
			value := warlock.NewAPLValue(warlock.Rotation, &proto.APLValue{Value: &proto.APLValue_WarlockTimeToHalfTick{
				WarlockTimeToHalfTick: &proto.APLValueWarlockTimeToHalfTick{Dot: c.dot},
			}})
			if value == nil {
				t.Fatalf("Time To Half Tick(%s) did not resolve", c.dot)
			}
			if got := value.GetDuration(sim); got != 0 {
				t.Errorf("read %v with the effect down, want 0", got)
			}
			dot := c.spell(warlock).Dot(target)
			// Applied off the warlock's mana ticks, every 0.1 s, so nothing else is due at a read.
			sim.AddPendingAction(&core.PendingAction{NextActionAt: 137 * time.Millisecond, OnAction: dot.Apply})
			core.StepFor(t, sim, 137*time.Millisecond)
			start := sim.CurrentTime
			if c.wrack > 0 {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: start + seconds(c.wrack), OnAction: warlock.Wrack.Dot(target).Apply})
			}
			got := make([]time.Duration, len(c.reads))
			for i, r := range c.reads {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: start + seconds(r.at), Priority: core.ActionPriorityLow,
					OnAction: func(sim *core.Simulation) { got[i] = value.GetDuration(sim) }})
			}
			core.StepFor(t, sim, seconds(c.reads[len(c.reads)-1].at)+time.Millisecond)
			for i, r := range c.reads {
				if got[i] != seconds(r.want) {
					t.Errorf("read %v at %vs, want %vs", got[i], r.at, r.want)
				}
			}
		})
	}

	t.Run("Corruption while it is cast", func(t *testing.T) {
		sim, warlock := newWarlockSim("00000000000001001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
		target := sim.Encounter.AllTargetUnits[0]
		value := warlock.NewAPLValue(warlock.Rotation, &proto.APLValue{Value: &proto.APLValue_WarlockTimeToHalfTick{
			WarlockTimeToHalfTick: &proto.APLValueWarlockTimeToHalfTick{Dot: proto.APLValueWarlockTimeToHalfTick_Corruption},
		}})
		// A cast longer than half the period puts a point of the landed effect's grid inside the cast, which
		// the read has to skip.
		castTime := warlock.Corruption.CastTime()
		if castTime <= 1500*time.Millisecond {
			t.Fatalf("Corruption casts in %v, the case is written for a cast longer than 1.5 s", castTime)
		}
		if !warlock.Corruption.Cast(sim, target) {
			t.Fatalf("Corruption was not cast")
		}
		if got, want := value.GetDuration(sim), castTime+1500*time.Millisecond; got != want {
			t.Errorf("read %v as the cast starts, want %v: 1.5 s after the cast lands", got, want)
		}
	})

	t.Run("Siphon Life not learnt", func(t *testing.T) {
		_, warlock := newWarlockSim("00000000000000001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
		if value := warlock.NewAPLValue(warlock.Rotation, &proto.APLValue{Value: &proto.APLValue_WarlockTimeToHalfTick{
			WarlockTimeToHalfTick: &proto.APLValueWarlockTimeToHalfTick{Dot: proto.APLValueWarlockTimeToHalfTick_SiphonLife},
		}}); value != nil {
			t.Errorf("Time To Half Tick(SiphonLife) resolved to %s without Siphon Life, want it dropped", value)
		}
	})
}

// A Corruption ticking under Wrack before the pull records no Wrack contribution, as its damage is not counted.
func TestNoWrackContributionBeforeThePull(t *testing.T) {
	sim, warlock := newWarlockSim("00000000000000001", &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	sim.CurrentTime = -20 * time.Second

	corruption := warlock.Corruption.Dot(target)
	corruption.Apply(sim)
	warlock.Wrack.Dot(target).Apply(sim)
	ticks := recordDotTicks(sim, corruption)[0]
	sim.Cleanup()

	if len(ticks) <= int(corruption.BaseTickCount) || ticks[len(ticks)-1].at >= 0 {
		t.Fatalf("Corruption ticked %d times, the last at %v, want more than its %d under Wrack, all before the pull", len(ticks), ticks[len(ticks)-1].at, corruption.BaseTickCount)
	}
	if got := wrackMetric(warlock, warlock.Corruption, target); got != nil {
		t.Errorf("Corruption recorded a Wrack contribution over %d ticks before the pull, want none", got.AggregatorData.N)
	}
}

// The Wrack contribution the spell recorded on the target, read from the warlock's metrics once the iteration is
// done (sim.Cleanup), or nil when it recorded none.
func wrackMetric(warlock *Warlock, spell *core.Spell, target *core.Unit) *proto.DistributionMetrics {
	for _, action := range warlock.GetMetricsProto().Actions {
		if action.Id.GetSpellId() != spell.SpellID || action.Id.GetTag() != spell.Tag {
			continue
		}
		for _, targetMetrics := range action.Targets {
			if targetMetrics.UnitIndex != target.UnitIndex {
				continue
			}
			for _, custom := range targetMetrics.CustomMetrics {
				if custom.Key == "wrack" {
					return custom.Range
				}
			}
		}
	}
	return nil
}

// Soul Siphon raises Drain Life by its share per Corruption, Siphon Life and Bane of Agony of the warlock's on the
// target, and not for Bane of Doom or a curse. Siphon Life is the 14th affliction talent and Soul Siphon 3/3 the 15th.
func TestSoulSiphonCountsCorruptionSiphonLifeAndAgony(t *testing.T) {
	sim, warlock := newWarlockSim("000000000000013", &proto.WarlockOptions{CurseOptions: proto.WarlockOptions_Recklessness}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.AllTargetUnits[0]
	plain := warlock.DrainLife.ExpectedTickDamage(sim, target)

	warlock.BaneOfDoom.Dot(target).Apply(sim)
	warlock.CurseOfRecklessnessAuras.Get(target).Activate(sim)
	if got := warlock.DrainLife.ExpectedTickDamage(sim, target) / plain; math.Abs(got-1) > 1e-9 {
		t.Errorf("Drain Life is %.4f times its plain tick with Bane of Doom and Curse of Recklessness on the target, want 1", got)
	}

	warlock.BaneOfDoom.Dot(target).Deactivate(sim)
	for _, spell := range []*core.Spell{warlock.Corruption, warlock.SiphonLife, warlock.BaneOfAgony} {
		spell.Dot(target).Apply(sim)
	}
	want := 1 + 3*spellData.SoulSiphon.FractionAt(3)
	if got := warlock.DrainLife.ExpectedTickDamage(sim, target) / plain; math.Abs(got-want) > 1e-9 {
		t.Errorf("Drain Life is %.4f times its plain tick with Corruption, Siphon Life and Bane of Agony on the target, want %.4f", got, want)
	}
}

// Hellfire Effect and the Rain of Fire wave are cast by their channels, so Judgement of Wisdom on the target
// hears their hits only when the hit's spell is flagged Not a Proc or the judgement's spell can proc from procs.
func TestChannelEffectsReturnJudgementOfWisdomManaAsTheirRowsAllow(t *testing.T) {
	raid := core.SinglePlayerRaidProto(warlockPlayer("Warlock", "", &proto.WarlockOptions{}), &proto.PartyBuffs{}, &proto.RaidBuffs{},
		&proto.Debuffs{JudgementOfWisdom: true})
	sim := core.NewTestSim(raid, core.MakeSingleTargetEncounter(0))
	warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
	target := sim.Encounter.ActiveTargetUnits[0]
	warlock.AddStatDynamic(sim, stats.SpellHitPercent, 100)
	judgementHearsProcs := spelldata.MustFind(buffs.JudgementOfWisdomMaxRank.SpellID).CanProcFromProcs()

	manaReturns := func(spell *core.Spell) int32 {
		before := int32(0)
		if warlock.JowManaMetrics != nil {
			before = warlock.JowManaMetrics.Events
		}
		for range 100 {
			spell.SkipCastAndApplyEffects(sim, target)
			core.StepFor(t, sim, 100*time.Millisecond)
		}
		if warlock.JowManaMetrics == nil {
			return 0
		}
		return warlock.JowManaMetrics.Events - before
	}

	if manaReturns(warlock.SearingPain) == 0 {
		t.Fatal("Searing Pain returned no Judgement of Wisdom mana")
	}
	var effects []*core.Spell
	for _, spell := range warlock.Spellbook {
		if spell.Matches(WarlockSpellHellfire|WarlockSpellRainOfFire) && spell.Flags.Matches(core.SpellFlagPassiveSpell) {
			effects = append(effects, spell)
		}
	}
	if want := int(spellData.Hellfire.Trained().Len() + spellData.RainOfFire.Trained().Len()); len(effects) != want {
		t.Fatalf("found %d channel effects, want %d: Hellfire Effect and the Rain of Fire wave at every rank", len(effects), want)
	}
	for _, spell := range effects {
		row := spelldata.MustFind(spell.ActionID.SpellID)
		want := !row.IsAProc() || judgementHearsProcs
		if got := manaReturns(spell) > 0; got != want {
			t.Errorf("%s returned Judgement of Wisdom mana: %v, want %v", row.Name, got, want)
		}
	}
}

// A Rain of Fire cast lands on every enemy in its area as the channel starts, so Judgement of Wisdom on each
// of them rolls, and one cast can return its mana once for each. Hellfire's cast lands on no enemy and
// returns none.
func TestRainOfFireCastReturnsJudgementOfWisdomManaFromEachEnemy(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 600
	encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	raid := core.SinglePlayerRaidProto(warlockPlayer("Warlock", "", &proto.WarlockOptions{}), &proto.PartyBuffs{}, &proto.RaidBuffs{},
		&proto.Debuffs{JudgementOfWisdom: true})
	sim := core.NewTestSim(raid, encounter)
	warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
	target := sim.Encounter.ActiveTargetUnits[0]

	// The most payments one cast returned, each channel ended before its first tick.
	mostPerCast := func(channel *core.Spell) (most int32) {
		for range 100 {
			before := int32(0)
			if warlock.JowManaMetrics != nil {
				before = warlock.JowManaMetrics.Events
			}
			channel.SkipCastAndApplyEffects(sim, target)
			core.StepFor(t, sim, 100*time.Millisecond)
			channel.AOEDot().Deactivate(sim)
			if warlock.JowManaMetrics != nil {
				most = max(most, warlock.JowManaMetrics.Events-before)
			}
			core.StepFor(t, sim, time.Second)
		}
		return most
	}

	if got, want := mostPerCast(warlock.RainOfFire), int32(len(sim.Encounter.ActiveTargetUnits)); got != want {
		t.Errorf("a Rain of Fire cast returned Judgement of Wisdom mana at most %d times, want once for each of the %d enemies", got, want)
	}
	if got := mostPerCast(warlock.Hellfire); got != 0 {
		t.Errorf("a Hellfire cast returned Judgement of Wisdom mana %d times, want none", got)
	}
}

// Rolls per enemy in EV-0115.
func TestRainOfFireCastRollsDraconicInfusedEmblemPerEnemy(t *testing.T) {
	const casts, enemies = 2000, 5
	player := warlockPlayer("Warlock", "", &proto.WarlockOptions{})
	items := core.EmptyItemSpecs()
	items[proto.ItemSlot_ItemSlotTrinket1].Id = 22268
	player.Equipment = &proto.EquipmentSpec{Items: items}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = casts * 9
	for range enemies - 1 {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
	warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
	buff := warlock.GetAuraByID(core.ActionID{SpellID: 1318930})
	if buff == nil {
		t.Fatal("22268 registers no 1318930")
	}

	// The proc is deferred by the spell batch window, one pending action each, so each step deals at most
	// one, and the buff comes down before the next roll can refresh it.
	var atCast, onWaves int
	for range casts {
		start := sim.CurrentTime
		warlock.RainOfFire.SkipCastAndApplyEffects(sim, warlock.CurrentTarget)
		for warlock.RainOfFire.AOEDot().IsActive() || sim.CurrentTime < start+100*time.Millisecond {
			if sim.Step() {
				t.Fatal("the encounter ended before the casts did")
			}
			if buff.IsActive() {
				if sim.CurrentTime < start+100*time.Millisecond {
					atCast++
				} else {
					onWaves++
				}
				buff.Deactivate(sim)
			}
		}
	}

	chance := spelldata.MustFind(1318931).StatedChance()
	if chance <= 0 || chance >= 1 {
		t.Fatalf("1318931 states a chance of %v, want one between none and certain", chance)
	}
	rolls := float64(casts * enemies)
	if mean, deviation := chance*rolls, math.Sqrt(chance*(1-chance)*rolls); math.Abs(float64(atCast)-mean) > 4*deviation {
		t.Errorf("%d Rain of Fire casts on %d enemies procced it %d times at the cast, want about %.0f", casts, enemies, atCast, mean)
	}
	if onWaves != 0 {
		t.Errorf("Rain of Fire waves procced it %d times, want none", onWaves)
	}
}

// Touch of the Grave needs a hit that deals damage, and the Rain of Fire and Hellfire casts deal none, so
// neither drains.
func TestChannelCastsDrainNoTouchOfTheGrave(t *testing.T) {
	player := warlockPlayer("Warlock", "", &proto.WarlockOptions{})
	player.Race = proto.Race_RaceUndead
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 3600
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
	warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
	target := sim.Encounter.ActiveTargetUnits[0]
	warlock.AddStatDynamic(sim, stats.SpellHitPercent, 100)
	drain := warlock.GetSpell(core.ActionID{SpellID: 1260198})
	if drain == nil {
		t.Fatal("the Undead warlock has no Touch of the Grave drain")
	}

	// Drains over casts spaced past the drain's cooldown, each channel ended before its first tick.
	drains := func(spell *core.Spell) int32 {
		before := drain.SpellMetrics[target.UnitIndex].Casts
		for range 40 {
			spell.SkipCastAndApplyEffects(sim, target)
			core.StepFor(t, sim, 100*time.Millisecond)
			if spell.AOEDot() != nil {
				spell.AOEDot().Deactivate(sim)
			}
			core.StepFor(t, sim, 16*time.Second)
		}
		return drain.SpellMetrics[target.UnitIndex].Casts - before
	}

	if drains(warlock.SearingPain) == 0 {
		t.Fatal("Searing Pain never drained with Touch of the Grave")
	}
	for _, channel := range []*core.Spell{warlock.RainOfFire, warlock.Hellfire} {
		if got := drains(channel); got != 0 {
			t.Errorf("%s casts drained with Touch of the Grave %d times, want none", spelldata.MustFind(channel.SpellID).Name, got)
		}
	}
}

// Burn modifiers and crits in EV-0229.
func TestHellfireBurnTakesFireModifiersAndCrits(t *testing.T) {
	burnRatios := func(talents string) (modified float64, crit float64) {
		sim, warlock := newWarlockSim(talents, &proto.WarlockOptions{}, core.MakeSingleTargetEncounter(0))
		channel := warlock.Hellfire.AOEDot()
		channel.Apply(sim)
		burn := func() float64 {
			warlock.SetCurrentHealthPercent(1)
			channel.TickOnce(sim)
			return warlock.MaxHealth() - warlock.CurrentHealth()
		}

		warlock.AddStatDynamic(sim, stats.SpellCritPercent, -200)
		plain := burn()
		if plain <= 0 {
			t.Fatalf("Hellfire burned %.1f health, want some", plain)
		}
		warlock.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFire] *= 1.3
		modified = burn() / plain
		warlock.AddStatDynamic(sim, stats.SpellCritPercent, 400)
		crit = burn() / plain / modified
		if want := warlock.Hellfire.CritDamageMultiplier(nil); math.Abs(crit-want) > 1e-9 {
			t.Errorf("a crit burn is %.4f times the plain burn, want the channel's crit damage %.4f", crit, want)
		}
		return modified, crit
	}

	modified, plainCrit := burnRatios("")
	if math.Abs(modified-1.3) > 1e-9 {
		t.Errorf("Hellfire's burn is %.4f times as much with Fire damage done 1.3 times, want 1.3", modified)
	}
	if _, ruinCrit := burnRatios("--0000005"); ruinCrit <= plainCrit {
		t.Errorf("a crit burn is %.4f times the plain burn with Ruin and %.4f without, want more with Ruin", ruinCrit, plainCrit)
	}
}

// A demon takes the same shares of the warlock's spell damage against a mob type as of its plain spell damage, as
// attack power and as spell damage.
func TestDemonTakesItsShareOfTheWarlocksVersusSpellDamage(t *testing.T) {
	sim, warlock := newWarlockSim("", &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus}, core.MakeSingleTargetEncounter(0))
	target := sim.Encounter.ActiveTargetUnits[0]
	bonus := stats.Stats{stats.SpellDamage: 100}
	warlock.AddMobTypeBonusStats(core.ActionID{ItemID: 1}, bonus, target.MobType)

	versus, plain := warlock.Succubus.AttackTables[target.UnitIndex].VersusStats, warlock.petStatInheritance(0)(bonus)
	for _, stat := range []stats.Stat{stats.AttackPower, stats.SpellDamage} {
		if versus[stat] <= 0 || versus[stat] != plain[stat] {
			t.Errorf("the Sayaad takes %v %s against the mob type, want the %v it takes of plain spell damage", versus[stat], stat.StatName(), plain[stat])
		}
	}
}

// The boss goes down and the warlock's target becomes an enemy 5 yd to his side. Only the demon that is out swings at it.
func TestDemonsNotOutDoNotSwingWhenTheTargetChanges(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 100
	side := core.FreshDefaultTargetConfig()
	side.StandsAt = 5
	encounter.Targets = append(encounter.Targets, side)
	encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{{Start: &proto.PlanTime{At: 0.3}, End: &proto.PlanTime{At: 0.6}}}}
	player := warlockPlayer("Warlock", "", &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus})
	player.DistanceFromTarget = 28
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
	sim.PrePull()
	for !sim.Step() {
	}
	second := sim.Encounter.AllTargets[1].UnitIndex
	for _, pet := range sim.Raid.Parties[0].Players[0].GetCharacter().Pets {
		if auto := pet.AutoAttacks.MHAuto(); auto != nil && (auto.SpellMetrics[second].Casts > 0) != pet.IsEnabled() {
			t.Errorf("%s, out %t, swings %d times at the second enemy", pet.Label, pet.IsEnabled(), auto.SpellMetrics[second].Casts)
		}
	}
}

// How Demonheart Raiment's 5pc combines with Improved Life Tap and Demonic Energies in EV-0349.
func TestDemonheartRaimentMultipliesWithImprovedLifeTap(t *testing.T) {
	fivePieces := []*proto.ItemSpec{{Id: 280887}, {Id: 273942}, {Id: 280883}, {Id: 273941}, {Id: 273940}}
	manaPerHealth := func(talents string, worn []*proto.ItemSpec) float64 {
		player := warlockPlayer("Warlock", talents+"-00000002", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp})
		player.Equipment.Items = worn
		sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), core.MakeSingleTargetEncounter(0))
		warlock := sim.Raid.Parties[0].Players[0].(*Warlock)
		warlock.SpendMana(sim, warlock.CurrentMana(), warlock.NewManaMetrics(core.ActionID{}))
		demon := warlock.ActivePet
		demon.SpendMana(sim, demon.CurrentMana(), demon.NewManaMetrics(core.ActionID{}))
		health := warlock.CurrentHealth()
		if !warlock.LifeTap.Cast(sim, &warlock.Unit) {
			t.Fatal("Life Tap was not cast")
		}
		if want := warlock.CurrentMana() * warlock.lifeTapPetShare; want <= 0 || math.Abs(demon.CurrentMana()-want) > 1e-9 {
			t.Errorf("the demon gains %.4f mana from Life Tap with %d pieces, want its Demonic Energies share of the warlock's gain, %.4f", demon.CurrentMana(), len(worn), want)
		}
		return warlock.CurrentMana() / (health - warlock.CurrentHealth())
	}
	talent, set, both := manaPerHealth("2", nil), manaPerHealth("", fivePieces), manaPerHealth("2", fivePieces)
	if talent <= 1 || set <= 1 {
		t.Fatalf("Life Tap gains %.4f mana a health with Improved Life Tap and %.4f with 5 pieces, want over 1 each", talent, set)
	}
	if want := talent * set; math.Abs(both-want) > 1e-9 {
		t.Errorf("Life Tap gains %.4f mana a health with both, want the talent's %.4f times the set's %.4f, %.4f", both, talent, set, want)
	}
}

// The Infernal takes the demon's place, keeps Demonic Sacrifice's effect and leaves with Subjugate Demon (20882).
func TestInfernalTakesTheDemonsPlace(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 2 * subjugateDemonRow.Duration().Seconds()
	const demonicSacrifice = "-0000000001"

	sim, warlock := newWarlockSim(demonicSacrifice, &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus}, encounter)
	target := sim.Encounter.AllTargetUnits[0]
	warlock.Inferno.SkipCastAndApplyEffects(sim, target)
	if warlock.Succubus.IsEnabled() || !warlock.Infernal.IsEnabled() {
		t.Errorf("after Inferno the Succubus is out: %t, the Infernal: %t, want the Infernal alone", warlock.Succubus.IsEnabled(), warlock.Infernal.IsEnabled())
	}
	warlock.summonDemon(sim, warlock.Succubus)
	if !warlock.Succubus.IsEnabled() || warlock.Infernal.IsEnabled() {
		t.Errorf("after the next summon the Succubus is out: %t, the Infernal: %t, want the Succubus alone", warlock.Succubus.IsEnabled(), warlock.Infernal.IsEnabled())
	}

	sim, warlock = newWarlockSim(demonicSacrifice, &proto.WarlockOptions{SacrificedDemon: proto.WarlockOptions_Imp}, encounter)
	target = sim.Encounter.AllTargetUnits[0]
	warlock.Inferno.SkipCastAndApplyEffects(sim, target)
	if !warlock.DemonicSacrificeAuras[proto.WarlockOptions_Imp].IsActive() {
		t.Errorf("Inferno ended Demonic Sacrifice's effect")
	}
	core.StepFor(t, sim, subjugateDemonRow.Duration()-time.Second)
	if !warlock.Infernal.IsEnabled() {
		t.Errorf("the Infernal left before Subjugate Demon ended")
	}
	core.StepFor(t, sim, 2*time.Second)
	if warlock.Infernal.IsEnabled() {
		t.Errorf("the Infernal is still out after Subjugate Demon ended")
	}
}
