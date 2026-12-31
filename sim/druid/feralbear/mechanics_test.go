//go:build with_db

package feralbear

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/druid"
)

func newBear(t *testing.T) (*core.Simulation, *GuardianDruid) {
	return newBearWithTalents(t, "0000000000000000-00000000000100000000-0000000000000000")
}

func newBearWithTalents(t *testing.T, talents string) (*core.Simulation, *GuardianDruid) {
	t.Helper()
	return newBearAgainst(t, talents, 1)
}

func newBearAgainst(t *testing.T, talents string, numTargets int) (*core.Simulation, *GuardianDruid) {
	t.Helper()
	return newBearAgainstTargetsAt(t, talents, make([]float64, numTargets)...)
}

// A bear against one target for each distance to its side, 0 beside the boss.
func newBearAgainstTargetsAt(t *testing.T, talents string, standsAt ...float64) (*core.Simulation, *GuardianDruid) {
	t.Helper()
	targets := make([]*proto.Target, len(standsAt))
	for i, yards := range standsAt {
		targets[i] = &proto.Target{Name: "target", Level: 60, StandsAt: yards}
	}
	items := core.EmptyItemSpecs()
	items[proto.ItemSlot_ItemSlotMainHand].Id = 1613
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1, Iterations: 1},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{{
				Name: "Bear", Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
				TalentsString: talents,
				Spec: &proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{
					Options: &proto.FeralBearDruid_Options{StartingRage: 100},
				}},
				Equipment:   &proto.EquipmentSpec{Items: items},
				Consumables: &proto.ConsumesSpec{},
				Buffs:       &proto.IndividualBuffs{},
				Rotation:    &proto.APLRotation{},
			}},
			Buffs: &proto.PartyBuffs{},
		}}},
		Encounter: &proto.Encounter{Targets: targets, Duration: 60},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*GuardianDruid)
}

func TestDemoralizingRoarReachesEveryTarget(t *testing.T) {
	sim, bear := newBearAgainst(t, "0000000000000000-00000000000000000000-0000000000000000", 3)
	targets := sim.Encounter.ActiveTargetUnits
	for range 20 {
		bear.AddRage(sim, 50, bear.NewRageMetrics(core.ActionID{SpellID: 1}))
		bear.DemoralizingRoar.Cast(sim, bear.CurrentTarget)
		sim.CurrentTime += 2 * time.Second
		debuffed := 0
		for _, target := range targets {
			if bear.DemoralizingRoarAuras.Get(target).IsActive() {
				debuffed++
			}
		}
		if debuffed == len(targets) {
			return
		}
	}
	t.Error("demoralizing roar never debuffed every target")
}

func TestDemoralizingRoarIgnoresDodge(t *testing.T) {
	sim, bear := newBear(t)
	target := sim.Encounter.ActiveTargetUnits[0]
	target.PseudoStats.BaseDodgeChance = 1
	for range 20 {
		bear.AddRage(sim, 50, bear.NewRageMetrics(core.ActionID{SpellID: 1}))
		bear.DemoralizingRoar.Cast(sim, bear.CurrentTarget)
		sim.CurrentTime += 2 * time.Second
		if m := bear.DemoralizingRoar.SpellMetrics[target.UnitIndex]; m.Dodges != 0 {
			t.Fatalf("demoralizing roar was dodged %d times", m.Dodges)
		}
		if bear.DemoralizingRoarAuras.Get(target).IsActive() {
			return
		}
	}
	t.Error("demoralizing roar never landed against a target that dodges every melee attack")
}

// Bash 8983 states a melee defense type and a miss refund: a dodged Bash stuns nothing and gives rage back.
func TestDodgedBashStunsNothingAndRefunds(t *testing.T) {
	sim, bear := newBear(t)
	target := sim.Encounter.ActiveTargetUnits[0]
	target.PseudoStats.BaseDodgeChance = 1
	before := bear.CurrentRage()
	if !bear.Bash.Cast(sim, bear.CurrentTarget) {
		t.Fatal("bash did not cast")
	}
	if m := bear.Bash.SpellMetrics[target.UnitIndex]; m.Dodges != 1 {
		t.Fatalf("bash dodges = %d, want 1", m.Dodges)
	}
	for _, aura := range bear.Bash.RelatedAuraArrays {
		if aura.Get(target).IsActive() {
			t.Error("a dodged bash stunned the target")
		}
	}
	if spent := before - bear.CurrentRage(); spent >= bear.Bash.DefaultCast.Cost {
		t.Errorf("a dodged bash spent %v of its %v rage", spent, bear.Bash.DefaultCast.Cost)
	}
}

func TestBearBarkskinReducesPhysicalDamageWithoutLeavingForm(t *testing.T) {
	sim, bear := newBear(t)
	before := bear.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical]
	if !bear.Barkskin.Cast(sim, &bear.Unit) {
		t.Fatal("Barkskin did not cast")
	}
	if !bear.InForm(druid.Bear) {
		t.Fatal("Barkskin left Bear")
	}
	aura := bear.Barkskin.RelatedSelfBuff
	if aura == nil || !aura.IsActive() {
		t.Fatal("Barkskin aura is inactive")
	}
	want := 1 + spelldata.MustFind(spellBarkskin).EffectN(2).Percent()
	got := bear.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] / before
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("physical damage multiplier %g, want %g", got, want)
	}
	aura.Deactivate(sim)
	if math.Abs(bear.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical]-before) > 1e-9 {
		t.Fatal("Barkskin modifier remained after expiration")
	}
	t.Logf("Barkskin physical damage multiplier=%g, GCD=%s, cooldown=%s", got, bear.Barkskin.DefaultCast.GCD, bear.Barkskin.CD.Duration)
}

func TestFrenziedRegenerationSpendsRageForHealth(t *testing.T) {
	sim, bear := newBear(t)
	bear.AddRage(sim, 100, bear.NewRageMetrics(core.ActionID{SpellID: 1}))
	before := bear.CurrentRage()
	if !bear.FrenziedRegeneration.Cast(sim, bear.CurrentTarget) {
		t.Fatal("frenzied regeneration did not cast")
	}
	for sim.CurrentTime < 1100*time.Millisecond {
		if sim.Step() {
			break
		}
	}
	if spent := before - bear.CurrentRage(); spent < 10 {
		t.Errorf("frenzied regeneration spent %v rage in its first tick, want 10", spent)
	}
	healed := 0.0
	for _, m := range bear.FrenziedRegeneration.SpellMetrics {
		healed += m.TotalHealing
	}
	if healed <= 0 {
		t.Error("frenzied regeneration healed nothing")
	}
}

func TestFurorPreservesEnergyWhenStartingInABearForm(t *testing.T) {
	sim, bear := newBearWithTalents(t, "0000000000000000-05000000000000000000-0000000000000000")
	if !bear.InForm(druid.DireBear) {
		t.Fatal("the bear did not start in dire bear form")
	}
	sim.CurrentTime += 3 * time.Second
	bear.DireBearFormAura.Deactivate(sim)
	sim.CurrentTime += 2 * time.Second
	bear.AddEnergy(sim, bear.MaximumEnergy(), bear.NewEnergyMetrics(core.ActionID{SpellID: 1}))
	if !bear.CatForm.Cast(sim, bear.CurrentTarget) {
		t.Fatal("cat form did not cast")
	}
	// The pull starts at full energy, which remains capped after the caster interlude.
	if got := bear.CurrentEnergy(); got != 100 {
		t.Errorf("energy in cat form after starting in dire bear form = %v, want 100", got)
	}
}

func TestFirstLacerateHitsForItsOwnStack(t *testing.T) {
	sim, bear := newBear(t)
	target := bear.CurrentTarget
	metrics := bear.NewRageMetrics(core.ActionID{SpellID: 1})
	for range 20 {
		bear.AddRage(sim, 50, metrics)
		bear.Lacerate.Cast(sim, target)
		if bear.Lacerate.Dot(target).IsActive() {
			break
		}
		sim.CurrentTime += 2 * time.Second
	}
	if !bear.Lacerate.Dot(target).IsActive() {
		t.Fatal("lacerate never landed")
	}
	if got := bear.GetSpell(core.ActionID{SpellID: lacerateHitID}).SpellMetrics[target.UnitIndex].TotalDamage; got <= 0 {
		t.Errorf("the first lacerate dealt %v, want damage for the stack it adds", got)
	}
}

const (
	lacerateHitID          = 414647                                                   // The weapon hit every rank casts by script.
	naturalInstinctTalents = "0000000000000000-00000000000100020000-0000000000000000" // Feral talents taking Lacerate and Natural Instinct 2/2.
)

// Natural Instinct's mask covers the hit's class flags and the rank's, so the hit and a tick of the
// bleed both crit for the talent's crit damage on top of the melee base.
func TestLacerateHitCritsWithNaturalInstinct(t *testing.T) {
	sim, bear := newBearWithTalents(t, naturalInstinctTalents)
	if !bear.Talents.Lacerate || bear.Talents.NaturalInstinct != 2 {
		t.Fatalf("talents give Lacerate %v and Natural Instinct %d, want true and 2", bear.Talents.Lacerate, bear.Talents.NaturalInstinct)
	}
	const meleeCrit = 2.0
	bonus := spelldata.Talent(1223242, 2).Rank(bear.Talents.NaturalInstinct).EffectN(1).Percent()
	if bonus <= 0 {
		t.Fatalf("Natural Instinct's crit damage bonus %v, want a positive percent", bonus)
	}
	want := 1 + (meleeCrit-1)*(1+bonus)
	// One landed cast on a fresh sim of the same seed, so a crit and a normal hit roll the same weapon damage.
	cast := func(critPercent float64) (damage float64, crits int32) {
		sim, bear := newBearWithTalents(t, naturalInstinctTalents)
		target := bear.CurrentTarget
		target.PseudoStats.BaseDodgeChance = 0
		target.PseudoStats.BaseParryChance = 0
		bear.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
		bear.AddStatDynamic(sim, stats.PhysicalCritPercent, critPercent)
		if !bear.Lacerate.Cast(sim, target) {
			t.Fatal("lacerate did not cast")
		}
		metric := bear.GetSpell(core.ActionID{SpellID: lacerateHitID}).SpellMetrics[target.UnitIndex]
		return metric.TotalDamage, metric.Crits
	}
	normal, normalCrits := cast(-200)
	crit, crits := cast(200)
	if normalCrits != 0 || crits != 1 || normal <= 0 {
		t.Fatalf("the casts crit %d and %d times for %v and %v, want 0 and 1 and damage", normalCrits, crits, normal, crit)
	}
	if got := crit / normal; math.Abs(got-want) > 1e-9 {
		t.Errorf("Lacerate's hit crits ×%v (%v over %v), want ×%v", got, crit, normal, want)
	}

	target := bear.CurrentTarget
	tick := func(critPercent float64) float64 {
		bear.AddStatDynamic(sim, stats.PhysicalCritPercent, critPercent)
		defer bear.AddStatDynamic(sim, stats.PhysicalCritPercent, -critPercent)
		metric := &bear.Lacerate.SpellMetrics[target.UnitIndex]
		before := metric.TotalDamage
		bear.Lacerate.Dot(target).TickOnce(sim)
		return metric.TotalDamage - before
	}
	bear.Lacerate.Dot(target).Apply(sim)
	bear.Lacerate.Dot(target).SetStacks(sim, 1)
	normalTick, critTick := tick(-200), tick(200)
	if normalTick <= 0 || math.Abs(critTick/normalTick-want) > 1e-9 {
		t.Errorf("a Lacerate tick crits ×%v (%v over %v), want ×%v", critTick/normalTick, critTick, normalTick, want)
	}
}

func TestLacerateMissesABleedImmuneTarget(t *testing.T) {
	sim, bear := newBear(t)
	target := bear.CurrentTarget
	target.BleedImmune = true
	metrics := bear.NewRageMetrics(core.ActionID{SpellID: 1})
	for range 20 {
		bear.AddRage(sim, 50, metrics)
		bear.Lacerate.Cast(sim, target)
		sim.CurrentTime += 2 * time.Second
	}
	if bear.Lacerate.Dot(target).IsActive() {
		t.Fatal("lacerate left a bleed on a bleed-immune target")
	}
	hit := bear.GetSpell(core.ActionID{SpellID: lacerateHitID}).SpellMetrics[target.UnitIndex]
	if hit.TotalDamage != 0 || hit.Hits+hit.Crits != 0 {
		t.Errorf("lacerate hit a bleed-immune target %d times for %v", hit.Hits+hit.Crits, hit.TotalDamage)
	}
}

func TestLacerateStacksToFive(t *testing.T) {
	sim, bear := newBear(t)
	if !bear.InForm(druid.Bear) {
		t.Fatal("the bear did not start in bear form")
	}
	target := bear.CurrentTarget
	metrics := bear.NewRageMetrics(core.ActionID{SpellID: 1})
	for range 40 {
		bear.AddRage(sim, 50, metrics)
		bear.Lacerate.Cast(sim, target)
		sim.CurrentTime += 2 * time.Second
		if bear.Lacerate.Dot(target).GetStacks() >= 5 {
			break
		}
	}
	if got := bear.Lacerate.Dot(target).GetStacks(); got != 5 {
		t.Errorf("lacerate stacks = %d, want 5", got)
	}
}

func TestMaulReplacesTheNextSwing(t *testing.T) {
	sim, bear := newBear(t)
	if bear.TryMaul(sim, nil) != nil {
		t.Fatal("maul replaced a swing before it was queued")
	}
	if !bear.Maul.Cast(sim, bear.CurrentTarget) {
		t.Fatal("maul did not queue")
	}
	for sim.CurrentTime < 100*time.Millisecond {
		if sim.Step() {
			break
		}
	}
	replaced := bear.TryMaul(sim, nil)
	if replaced == nil || replaced.ActionID.SpellID != 9881 {
		t.Fatalf("the queued swing was %v, want maul 9881", replaced)
	}
}

func TestFeralChargeCastsOutsideMelee(t *testing.T) {
	sim, bear := newBearWithTalents(t, "0000000000000000-00000000100000000000-0000000000000000")
	bear.StandAt(sim, 10)
	if !bear.FeralCharge.Cast(sim, bear.CurrentTarget) {
		t.Fatal("feral charge did not cast at 10 yards")
	}
	if bear.FeralCharge.CD.Timer != nil {
		bear.FeralCharge.CD.Reset()
	}
	bear.StandAt(sim, 0)
	if bear.FeralCharge.CanCast(sim, bear.CurrentTarget) {
		t.Error("feral charge could be cast in melee")
	}
}

// A bear's swing takes the two-hander rage factor: 4.5 rage per second of its 2.5 second swing is 11.25,
// and a crit doubles it, for 22.5.
func TestBearSwingRageTakesTheTwoHandFactor(t *testing.T) {
	for _, c := range []struct {
		outcome core.HitOutcome
		want    float64
	}{{core.OutcomeHit, 11.25}, {core.OutcomeCrit, 22.5}} {
		sim, bear := newBear(t)
		bear.SpendRage(sim, bear.CurrentRage(), bear.NewRageMetrics(core.ActionID{SpellID: 1}))
		result := &core.SpellResult{Target: bear.CurrentTarget, Outcome: c.outcome, Damage: 100}
		before := bear.CurrentRage()
		bear.Unit.OnSpellHitDealt(sim, bear.AutoAttacks.MHAuto(), result)
		if got := bear.CurrentRage() - before; math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v swing grants %g rage, want %g", c.outcome, got, c.want)
		}
	}
}

// Bear Form (Passive2) 21178 raises threat by its amount while a bear form is up, and only then.
func TestBearFormsRaiseThreatByTheirPassive(t *testing.T) {
	want := 1 + spelldata.MustFind(21178).EffectN(1).Percent()
	sim, bear := newBear(t)
	if got := bear.PseudoStats.ThreatMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("threat multiplier in Dire Bear Form is %g, want %g", got, want)
	}
	bear.DireBearFormAura.Deactivate(sim)
	if got := bear.PseudoStats.ThreatMultiplier; math.Abs(got-1) > 1e-9 {
		t.Errorf("threat multiplier out of form is %g, want 1", got)
	}
	bear.BearFormAura.Activate(sim)
	if got := bear.PseudoStats.ThreatMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("threat multiplier in Bear Form is %g, want %g", got, want)
	}
}

// A landed Faerie Fire in Dire Bear Form threatens for twice the caster's level, in Cat Form for none.
func TestFaerieFireThreatensInBearFormOnly(t *testing.T) {
	cast := func(level int32, inCat bool) (threat, multiplier float64) {
		sim, bear := newBear(t)
		bear.Level = level
		if inCat {
			bear.DireBearFormAura.Deactivate(sim)
			bear.CatFormAura.Activate(sim)
			bear.AddEnergy(sim, bear.MaximumEnergy(), bear.NewEnergyMetrics(core.ActionID{SpellID: 1}))
		}
		target := bear.CurrentTarget
		bear.AddStatDynamic(sim, stats.SpellHitPercent, 100)
		bear.AddMana(sim, bear.MaxMana(), bear.NewManaMetrics(core.ActionID{SpellID: 1}))
		if !bear.FaerieFire.Cast(sim, target) {
			t.Fatalf("level %d: faerie fire did not cast", level)
		}
		if !bear.FaerieFireAuras.Get(target).IsActive() {
			t.Fatalf("level %d: faerie fire did not land", level)
		}
		multiplier = bear.PseudoStats.ThreatMultiplier * bear.PseudoStats.SchoolThreatMultiplier[stats.SchoolIndexNature]
		return bear.FaerieFire.SpellMetrics[target.UnitIndex].TotalThreat, multiplier
	}
	for _, level := range []int32{60, 40} {
		threat, multiplier := cast(level, false)
		if want := 2 * float64(level) * multiplier; math.Abs(threat-want) > 1e-9 {
			t.Errorf("level %d: faerie fire in Dire Bear Form threatens for %g, want %g", level, threat, want)
		}
	}
	if threat, _ := cast(60, true); threat != 0 {
		t.Errorf("faerie fire in Cat Form threatens for %g, want 0", threat)
	}
}

// Lacerate's hit threatens for 1.5 of its damage and each tick of its bleed for 2.3, which the form's threat
// multiplier raises.
func TestLacerateHitAndTicksThreatenForTheirMultiples(t *testing.T) {
	sim, bear := newBear(t)
	target := bear.CurrentTarget
	target.PseudoStats.BaseDodgeChance = 0
	target.PseudoStats.BaseParryChance = 0
	bear.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	if !bear.Lacerate.Cast(sim, target) {
		t.Fatal("lacerate did not cast")
	}
	form := bear.PseudoStats.ThreatMultiplier * bear.PseudoStats.SchoolThreatMultiplier[stats.SchoolIndexPhysical]
	multiplier := 1.5 * form
	hit := bear.GetSpell(core.ActionID{SpellID: lacerateHitID}).SpellMetrics[target.UnitIndex]
	if hit.TotalDamage <= 0 || math.Abs(hit.TotalThreat-hit.TotalDamage*multiplier) > 1e-6 {
		t.Errorf("the hit dealt %g and threatened for %g, want %g", hit.TotalDamage, hit.TotalThreat, hit.TotalDamage*multiplier)
	}
	metric := &bear.Lacerate.SpellMetrics[target.UnitIndex]
	damage, threat := metric.TotalDamage, metric.TotalThreat
	bear.Lacerate.Dot(target).TickOnce(sim)
	tickDamage, tickThreat := metric.TotalDamage-damage, metric.TotalThreat-threat
	multiplier = 2.3 * form
	if tickDamage <= 0 || math.Abs(tickThreat-tickDamage*multiplier) > 1e-6 {
		t.Errorf("a tick dealt %g and threatened for %g, want %g", tickDamage, tickThreat, tickDamage*multiplier)
	}
}

// A Lacerate dose between two ticks keeps the tick grid of the first application and ends the bleed the
// rank's duration after the dose.
func TestLacerateDoseKeepsTheTickGrid(t *testing.T) {
	sim, bear := newBear(t)
	target := bear.CurrentTarget
	target.PseudoStats.BaseDodgeChance = 0
	target.PseudoStats.BaseParryChance = 0
	bear.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	if !bear.Lacerate.Cast(sim, target) {
		t.Fatal("the first lacerate did not cast")
	}
	dot := bear.Lacerate.Dot(target)
	period := dot.TickPeriod()
	first := dot.NextTickAt()
	if first != sim.CurrentTime+period {
		t.Fatalf("the first tick is due at %v, want one period after the application at %v", first, sim.CurrentTime)
	}
	for sim.CurrentTime < first+period/2 && !sim.Step() {
	}
	if (sim.CurrentTime-first)%period == 0 {
		t.Fatalf("the dose at %v falls on a tick", sim.CurrentTime)
	}
	next := dot.NextTickAt()
	bear.AddRage(sim, bear.MaximumRage(), bear.NewRageMetrics(core.ActionID{SpellID: 1}))
	if !bear.Lacerate.Cast(sim, target) {
		t.Fatal("the dose did not cast")
	}
	if dot.GetStacks() != 2 {
		t.Fatalf("lacerate holds %d stacks after the dose, want 2", dot.GetStacks())
	}
	if got := dot.NextTickAt(); got != next {
		t.Errorf("the dose at %v moved the next tick from %v to %v", sim.CurrentTime, next, got)
	}
	duration := spelldata.MustFind(bear.Lacerate.ActionID.SpellID).Duration()
	if got, want := dot.ExpiresAt(), sim.CurrentTime+duration; got != want {
		t.Errorf("the bleed ends at %v, want %v, its duration after the dose", got, want)
	}
}

// Blood Frenzy's rage threatens for the rage gained at the rage rate, which the bear form's threat
// multiplier does not scale.
func TestBloodFrenzyRageThreatIsUnscaled(t *testing.T) {
	sim, bear := newBearWithTalents(t, naturalReactionTalents)
	chance := spelldata.Talent(16958, 2).Rank(bear.Talents.BloodFrenzy).EffectN(1).Percent()
	if bear.Talents.BloodFrenzy == 0 || chance != 1 || bear.PseudoStats.ThreatMultiplier == 1 {
		t.Fatalf("Blood Frenzy %d with chance %v and threat multiplier %v, want the talent at a sure chance and a multiplier other than 1",
			bear.Talents.BloodFrenzy, chance, bear.PseudoStats.ThreatMultiplier)
	}
	target := bear.CurrentTarget
	target.PseudoStats.BaseDodgeChance = 0
	target.PseudoStats.BaseParryChance = 0
	bear.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	bear.AddStatDynamic(sim, stats.PhysicalCritPercent, 200)
	bear.AutoAttacks.CancelAutoSwing(sim)
	// Rage up to the Swipe's cost only, so the cast leaves the bar empty and the rage gained is not capped.
	metrics := bear.NewRageMetrics(core.ActionID{SpellID: 1})
	bear.SpendRage(sim, bear.CurrentRage(), metrics)
	bear.AddRage(sim, bear.Swipe.Cost.GetCurrentCost(), metrics)
	gain := bear.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain})
	before := gain.SpellMetrics[target.UnitIndex].TotalThreat
	if !bear.Swipe.Cast(sim, target) {
		t.Fatal("swipe did not cast")
	}
	if m := bear.Swipe.SpellMetrics[target.UnitIndex]; m.Crits != 1 {
		t.Fatalf("swipe crit %d times, want 1", m.Crits)
	}
	until := sim.CurrentTime + 100*time.Millisecond
	for sim.CurrentTime < until && !sim.Step() {
	}
	rage := spelldata.MustFind(16959).EnergizeEffect().Tenths()
	got := gain.SpellMetrics[target.UnitIndex].TotalThreat - before
	if want := rage * core.ThreatPerRageGained; rage <= 0 || math.Abs(got-want) > 1e-9 {
		t.Errorf("Blood Frenzy's %v rage threatened for %v, want %v", rage, got, want)
	}
}

// Natural Reaction 5/5, which the Bear preset leaves out.
const naturalReactionTalents = "0500220000000000-50200322123102125510-0500000000000000"

// Natural Reaction 5/5 (417051): every dodge in a bear form grants 417053's 5 rage.
func TestNaturalReactionGivesRageOnDodges(t *testing.T) {
	req := bearRequest(selectedAdaptiveBearAPL(), 20)
	req.Raid.Parties[0].Players[0].TalentsString = naturalReactionTalents
	result := core.RunSim(req, nil, simsignals.CreateSignals())
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	for _, r := range result.RaidMetrics.Parties[0].Players[0].Resources {
		if r.Id.GetSpellId() == 417053 {
			if r.Events == 0 || math.Abs(r.Gain/float64(r.Events)-5) > 1e-9 {
				t.Fatalf("Natural Reaction gave %g rage over %d events, want 5 each", r.Gain, r.Events)
			}
			return
		}
	}
	t.Fatal("Natural Reaction never gave rage")
}

// Swipe 9908 adds 3% of attack power to each hit, an override on the row.
func TestSwipeGainsThreePercentOfAttackPower(t *testing.T) {
	sim, bear := newBear(t)
	bear.AddStatDynamic(sim, stats.PhysicalCritPercent, -100)
	bear.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	bear.CurrentTarget.PseudoStats.BaseDodgeChance = 0
	hit := func() float64 {
		bear.AddRage(sim, 100, bear.NewRageMetrics(core.ActionID{SpellID: 1}))
		before := bear.Swipe.SpellMetrics[bear.CurrentTarget.UnitIndex].TotalDamage
		if !bear.Swipe.Cast(sim, bear.CurrentTarget) {
			t.Fatal("swipe did not cast")
		}
		sim.CurrentTime += 2 * time.Second
		return bear.Swipe.SpellMetrics[bear.CurrentTarget.UnitIndex].TotalDamage - before
	}
	low := hit()
	bear.AddStatDynamic(sim, stats.AttackPower, 1000)
	high := hit()
	armor, _ := bear.Swipe.ResistanceMultiplier(sim, false, bear.AttackTables[bear.CurrentTarget.UnitIndex])
	if got, want := high-low, 30*armor; math.Abs(got-want) > 1e-6 {
		t.Errorf("1000 attack power adds %g to a Swipe, want %g", got, want)
	}
}

// Swipe on an add 3 yd away takes the add 8 yd from the bear, past melee reach, and neither the one 9 yd away nor the boss
// 20 yd away.
func TestSwipeReachesPastMeleeReach(t *testing.T) {
	sim, bear := newBearAgainstTargetsAt(t, "", 0, 9, 3, 8)
	bear.StartDistanceFromTarget = 20
	sim.Cleanup()
	sim.Reset()
	sim.PrePull()
	for sim.CurrentTime < time.Millisecond {
		sim.Step()
	}
	targets := sim.Encounter.AllTargetUnits
	for range 20 {
		bear.Swipe.SkipCastAndApplyEffects(sim, targets[2])
	}
	for i, want := range []bool{false, false, true, true} {
		if got := bear.Swipe.SpellMetrics[targets[i].UnitIndex].TotalDamage; (got > 0) != want {
			t.Errorf("20 Swipes dealt %v to enemy %d, want some %t", got, i, want)
		}
	}
}

// The bear forms scale the items' bonus armor by their 180% or 360% (A_MOD_BONUS_ARMOR_PCT) as well as
// their base armor, and Thick Hide adds the level times 3 plus $m1/100 = 3 base armor per point of bonus
// defense, which the form scales too.
func TestBearFormsScaleBonusArmorAndThickHideDefense(t *testing.T) {
	sim := core.NewSim(bearRequest(selectedAdaptiveBearAPL(), 1), simsignals.CreateSignals())
	sim.Reset()
	bear := sim.Raid.Parties[0].Players[0].(*GuardianDruid)
	inBear := bear.GetStat(stats.Armor)
	bear.DireBearFormAura.Deactivate(sim)
	caster := bear.GetStat(stats.Armor)
	equip := bear.EquipStats()
	if equip[stats.BonusArmor] == 0 || bear.GetStat(stats.DefenseRating) == 0 {
		t.Fatal("the bear gear has no bonus armor or defense")
	}
	thickHide := 60*3 + 3*bear.GetStat(stats.DefenseRating)
	want := 3.6*(equip[stats.Armor]+equip[stats.BonusArmor]) + 4.6*thickHide
	if got := inBear - caster; math.Abs(got-want) > 1e-6 {
		t.Errorf("Dire Bear adds %g armor, want %g", got, want)
	}
}

// Enrage takes its share of the item armor and bonus armor after the form's multiplier and of the 2 armor per
// Agility, and gives it back when it ends.
func TestEnrageReducesItemBonusAndAgilityArmor(t *testing.T) {
	for _, c := range []struct {
		form         druid.DruidForm
		multiplier   float64
		armorPenalty float64
	}{
		{druid.Bear, 2.8, 0.27},
		{druid.DireBear, 4.6, 0.16},
	} {
		t.Run(fmt.Sprint(c.form), func(t *testing.T) {
			sim := core.NewSim(bearRequest(&proto.APLRotation{}, 1), simsignals.CreateSignals())
			sim.Reset()
			bear := sim.Raid.Parties[0].Players[0].(*GuardianDruid)
			bear.ClearForm(sim)
			itemArmor := bear.EquipStats()[stats.Armor]
			bonusArmor := bear.EquipStats()[stats.BonusArmor]
			if c.form == druid.Bear {
				bear.BearFormAura.Activate(sim)
			} else {
				bear.DireBearFormAura.Activate(sim)
			}
			agility := math.Floor(bear.GetStat(stats.Agility))
			if itemArmor == 0 || bonusArmor == 0 || agility == 0 {
				t.Fatal("the bear has no item armor, bonus armor or Agility")
			}
			before := bear.GetStat(stats.Armor)
			if !bear.Enrage.Cast(sim, bear.CurrentTarget) {
				t.Fatal("Enrage did not cast")
			}
			want := c.armorPenalty * (c.multiplier*(itemArmor+bonusArmor) + 2*agility)
			if got := before - bear.GetStat(stats.Armor); math.Abs(got-want) > 1e-6 {
				t.Errorf("Enrage takes %g armor, want %g", got, want)
			}
			bear.EnrageAura.Deactivate(sim)
			if got := bear.GetStat(stats.Armor); math.Abs(got-before) > 1e-6 {
				t.Errorf("armor after Enrage ends is %g, want %g", got, before)
			}
		})
	}
}

// Level armor in EV-0039.
// Dire Bear Form scales it by 360%, 4.6 times in all.
func TestThickHideArmorIsLevelTimesRank(t *testing.T) {
	armorAt := func(rank int) float64 {
		talents := "0000000000000000-00000" + string(rune('0'+rank)) + "00000000000000-0000000000000000"
		_, bear := newBearWithTalents(t, talents)
		return bear.GetStat(stats.Armor)
	}
	base := armorAt(0)
	for rank := 1; rank <= 3; rank++ {
		want := 4.6 * 60 * float64(rank)
		if got := armorAt(rank) - base; math.Abs(got-want) > 1e-6 {
			t.Errorf("Thick Hide %d/3 adds %g armor in Dire Bear Form, want %g", rank, got, want)
		}
	}
}

func TestMaulQueueSpendsRageAtTheSwing(t *testing.T) {
	sim, bear := newBear(t)
	before := bear.CurrentRage()
	if !bear.Maul.Cast(sim, bear.CurrentTarget) {
		t.Fatal("Maul did not queue")
	}
	if bear.CurrentRage() != before {
		t.Fatal("queueing Maul spent rage")
	}
	for sim.CurrentTime < 100*time.Millisecond {
		if sim.Step() {
			break
		}
	}
	maul := bear.TryMaul(sim, nil)
	if maul == nil {
		t.Fatal("queued Maul was missing")
	}
	cost := maul.Cost.GetCurrentCost()
	if !maul.Cast(sim, bear.CurrentTarget) {
		t.Fatal("funded Maul did not cast")
	}
	if got := bear.CurrentRage(); got >= before || got < before-cost {
		t.Errorf("swing rage %g, expected cost or avoidance refund from %g", got, before)
	}
}

func TestMaulFallsBackWhenTheQueuedSwingIsUnaffordable(t *testing.T) {
	sim, bear := newBear(t)
	if !bear.Maul.Cast(sim, bear.CurrentTarget) {
		t.Fatal("Maul did not queue")
	}
	for sim.CurrentTime < 100*time.Millisecond {
		if sim.Step() {
			break
		}
	}
	bear.SpendRage(sim, bear.CurrentRage(), bear.NewRageMetrics(core.ActionID{SpellID: 1}))
	if bear.TryMaul(sim, nil) != nil {
		t.Fatal("unaffordable Maul replaced the swing")
	}
}

// The share of 1000 landed hits of the bear's spell that proc Omen of Clarity, its cooldown reset before each.
func omenProcRate(t *testing.T, spellOf func(sim *core.Simulation, bear *GuardianDruid) *core.Spell) float64 {
	t.Helper()
	const hits = 1000
	sim, bear := newBear(t)
	bear.AutoAttacks.CancelAutoSwing(sim)
	spell := spellOf(sim, bear)
	procs := 0
	bear.ClearcastingAura.ApplyOnGain(func(_ *core.Aura, _ *core.Simulation) { procs++ })
	for i := range hits {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: time.Duration(i+1) * 50 * time.Millisecond, OnAction: func(sim *core.Simulation) {
			bear.ClearcastingAura.Deactivate(sim)
			bear.OmenOfClarityAura.Icd.Set(0)
			spell.CalcAndDealOutcome(sim, bear.CurrentTarget, spell.OutcomeAlwaysHit)
		}})
	}
	for !sim.Step() {
	}
	return float64(procs) / hits
}

// Maul procs Omen of Clarity at the rate of the other specials, the 2 per minute at the 2.5 s paw.
func TestMaulProcsOmenOfClarityAtTheSpecialRate(t *testing.T) {
	maul := omenProcRate(t, func(_ *core.Simulation, bear *GuardianDruid) *core.Spell {
		return bear.GetSpell(bear.Maul.ActionID.WithTag(1))
	})
	claw := omenProcRate(t, func(_ *core.Simulation, bear *GuardianDruid) *core.Spell { return bear.Claw.Spell })
	if claw == 0 || maul/claw < 0.8 || maul/claw > 1.25 {
		t.Errorf("Omen of Clarity procs on %.3f of Mauls and %.3f of Claws, want the same rate", maul, claw)
	}
}

// Faster, lighter swings (Juju Flurry) take their factor off a white swing's chance to proc Omen of Clarity and
// leave a special's alone.
func TestWeaponSpeedCutsOmenOfClarityOnWhiteSwings(t *testing.T) {
	const factor = 4 // Far above the game's, so the cut stands clear of the noise.
	swing := func(bear *GuardianDruid) *core.Spell { return bear.AutoAttacks.MHAuto() }
	claw := func(bear *GuardianDruid) *core.Spell { return bear.Claw.Spell }
	for _, hit := range []struct {
		name  string
		spell func(bear *GuardianDruid) *core.Spell
		want  float64
	}{
		{"a white swing", swing, 1.0 / factor},
		{"Claw", claw, 1},
	} {
		rate := func(speed float64) float64 {
			return omenProcRate(t, func(sim *core.Simulation, bear *GuardianDruid) *core.Spell {
				bear.MultiplyWeaponSpeed(sim, speed)
				return hit.spell(bear)
			})
		}
		plain, faster := rate(1), rate(factor)
		if plain == 0 || faster/plain < hit.want-0.2 || faster/plain > hit.want+0.2 {
			t.Errorf("%s procs Omen of Clarity at %.3f and at %.3f with faster swings, want %.2f of the first", hit.name, plain, faster, hit.want)
		}
	}
}

func TestSapperPreservesFormsAndResources(t *testing.T) {
	for _, form := range []druid.DruidForm{druid.Cat, druid.Bear, druid.DireBear} {
		t.Run(fmt.Sprint(form), func(t *testing.T) {
			req := bearNakedRequest()
			p := req.Raid.Parties[0].Players[0]
			p.Profession1 = proto.Profession_Engineering
			p.Consumables = &proto.ConsumesSpec{ExtraIds: []int32{10646}}
			p.Rotation = &proto.APLRotation{}
			sim := core.NewSim(req, simsignals.CreateSignals())
			sim.Reset()
			bear := sim.Raid.Parties[0].Players[0].(*GuardianDruid)
			bear.ClearForm(sim)
			switch form {
			case druid.Cat:
				bear.CatFormAura.Activate(sim)
			case druid.Bear:
				bear.BearFormAura.Activate(sim)
			case druid.DireBear:
				bear.DireBearFormAura.Activate(sim)
			}
			mana, energy, gcd, health := bear.CurrentMana(), bear.CurrentEnergy(), bear.GCD.ReadyAt(), bear.CurrentHealth()
			sapper := bear.GetSpell(core.ActionID{ItemID: 10646})
			if !sapper.Cast(sim, bear.CurrentTarget) {
				t.Fatal("Sapper failed in form")
			}
			if !bear.InForm(form) || bear.CurrentMana() != mana || bear.CurrentEnergy() != energy || bear.GCD.ReadyAt() != gcd {
				t.Fatal("Sapper changed form, mana, energy or GCD")
			}
			if bear.CurrentHealth() >= health || sapper.SpellMetrics[bear.CurrentTarget.UnitIndex].TotalDamage == 0 {
				t.Fatal("Sapper did not damage both the user and target")
			}
		})
	}
}

func TestBearChargeMovement(t *testing.T) {
	for _, distance := range []float64{8, 25} {
		t.Run(fmt.Sprintf("distance_%g", distance), func(t *testing.T) {
			req := bearNakedRequest()
			req.Raid.Tanks = nil
			player := req.Raid.Parties[0].Players[0]
			player.TalentsString = "000000-0000000010000000001"
			player.Rotation = &proto.APLRotation{}
			player.DistanceFromTarget = distance
			sim := core.NewSim(req, simsignals.CreateSignals())
			bear := sim.Raid.Parties[0].Players[0].(*GuardianDruid)
			for range 2 {
				sim.Reset()
				speed := bear.GetMovementSpeed()
				bear.AddRage(sim, 20, bear.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRefund}))
				rage := bear.CurrentRage()
				gcd := bear.NextGCDAt()
				if !bear.FeralCharge.Cast(sim, bear.CurrentTarget) {
					t.Fatal("Bear Charge did not cast")
				}
				if bear.CurrentRage() != rage-bear.FeralCharge.DefaultCast.Cost {
					t.Fatal("Charge spent the wrong amount of rage")
				}
				if bear.NextGCDAt() != gcd {
					t.Fatal("Bear Charge triggered the global cooldown")
				}
				if !bear.Moving || bear.DistanceTo(bear.CurrentTarget) != distance || bear.GetMovementSpeed() != speed*3 {
					t.Fatal("Charge did not begin accelerated movement from the starting distance")
				}
				if bear.AutoAttacks.MHAuto().SpellMetrics[bear.CurrentTarget.UnitIndex].Casts != 0 {
					t.Fatal("Charge triggered an out-of-range swing")
				}
				for bear.Moving {
					if sim.Step() {
						t.Fatal("simulation ended during Charge")
					}
				}
				if bear.DistanceTo(bear.CurrentTarget) != core.MaxMeleeRange-1 || math.Abs(bear.GetMovementSpeed()-speed) > 1e-9 {
					t.Fatal("Charge did not finish in melee and restore movement speed")
				}
				if sim.CurrentTime <= 0 || sim.CurrentTime > time.Second+time.Millisecond {
					t.Fatalf("unexpected arrival time %s", sim.CurrentTime)
				}
				for bear.AutoAttacks.MHAuto().SpellMetrics[bear.CurrentTarget.UnitIndex].Casts == 0 {
					if sim.Step() {
						t.Fatal("simulation ended before the first melee swing")
					}
				}
				if sim.CurrentTime > time.Second+time.Millisecond {
					t.Fatal("Charge added a landing swing delay")
				}
				for !sim.Step() {
				}
				sim.Cleanup()
			}
		})
	}
}

func TestBearChargeRequiresRangeRageAndTalent(t *testing.T) {
	for _, tc := range []struct {
		name           string
		distance, rage float64
		talents        string
	}{
		{"too_close", 5, 20, "000000-0000000010000000001"},
		{"too_far", 26, 20, "000000-0000000010000000001"},
		{"no_rage", 25, 0, "000000-0000000010000000001"},
		{"no_talent", 25, 20, "000000-0000000000000000001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := bearNakedRequest()
			req.Raid.Tanks = nil
			player := req.Raid.Parties[0].Players[0]
			player.Rotation = &proto.APLRotation{}
			player.TalentsString = tc.talents
			player.DistanceFromTarget = tc.distance
			sim := core.NewSim(req, simsignals.CreateSignals())
			sim.Reset()
			bear := sim.Raid.Parties[0].Players[0].(*GuardianDruid)
			bear.AddRage(sim, tc.rage, bear.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRefund}))
			speed := bear.GetMovementSpeed()
			if bear.FeralCharge.Cast(sim, bear.CurrentTarget) {
				t.Fatal("Charge cast without meeting its requirements")
			}
			if bear.Moving || bear.DistanceTo(bear.CurrentTarget) != tc.distance || bear.GetMovementSpeed() != speed || bear.CurrentRage() != tc.rage {
				t.Fatal("Failed Charge changed movement or rage")
			}
		})
	}
}
