package core

import (
	"math"
	"slices"
	"testing"
	"time"
)

// A sim of the fake Protection Warrior against one target per entry, each standing at its yards, 0 at the player's own.
func hitAreaSim(standsAt []float64, register func(char *Character)) (*Simulation, *FakeFearWarrior, []*Unit) {
	request := planTestRequest(len(standsAt), nil)
	for i, yards := range standsAt {
		request.Encounter.Targets[i].StandsAt = yards
	}
	sim, fw := setupPlanSim(request, register)
	return sim, fw, sim.Encounter.AllTargetUnits
}

// A magic spell of 100 damage that every hit lands, on the enemies in its area or, given jumps, as a chain of that many hits.
func registerAreaHit(char *Character, spellID int32, area HitArea, jumps int32) *Spell {
	return char.RegisterSpell(SpellConfig{
		ActionID:         ActionID{SpellID: spellID},
		SpellSchool:      SpellSchoolArcane,
		DefenseType:      DefenseTypeMagic,
		ProcMask:         ProcMaskSpellDamage,
		Flags:            SpellFlagNoPartialResist,
		Area:             area,
		DamageMultiplier: 1,
		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			if jumps > 0 {
				spell.CalcAndDealCleaveDamage(sim, target, jumps, 100, spell.OutcomeAlwaysHit)
			} else {
				spell.CalcAndDealAoeDamage(sim, 100, spell.OutcomeAlwaysHit)
			}
		},
	})
}

// The indexes of the targets the spell has damaged.
func damagedBy(spell *Spell, targets []*Unit) []int {
	var hit []int
	for i, target := range targets {
		if spell.SpellMetrics[target.UnitIndex].TotalDamage > 0 {
			hit = append(hit, i)
		}
	}
	return hit
}

func TestAreaHitsReachTheEnemiesInTheirRadius(t *testing.T) {
	around := func(centre HitCentre, radius float64) HitArea { return HitArea{Centre: centre, Radius: radius} }
	for _, tc := range []struct {
		name     string
		standsAt []float64
		player   float64 // The player's own distance.
		area     HitArea
		jumps    int32
		castOn   int
		hit      []int
	}{
		{"around the caster", []float64{30, 5, 8, 9}, 0, around(HitAroundCaster, 8), 0, 1, []int{1, 2}},
		{"around the caster, a target at the player's own distance", []float64{0, 5}, 25, around(HitAroundCaster, 8), 0, 1, []int{1}},
		{"around a far target", []float64{5, 30, 34, 36}, 0, around(HitAroundTarget, 5), 0, 1, []int{1, 2}},
		{"around the near target", []float64{0, 30}, 0, around(HitAroundTarget, 5), 0, 0, []int{0}},
		{"a chain off the near target", []float64{0, 30, 0, 0}, 0, around(HitAroundTarget, 10), 3, 0, []int{0, 2, 3}},
		{"a capped area around the caster", []float64{5, 30, 5, 5}, 0, around(HitAroundCaster, 8), 2, 0, []int{0, 2}},
		{"no radius stated", []float64{0, 30}, 0, HitArea{}, 0, 0, []int{0, 1}},
		{"no target with a distance of its own", []float64{0, 0}, 25, around(HitAroundCaster, 8), 0, 0, []int{0, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var spell *Spell
			sim, fw, targets := hitAreaSim(tc.standsAt, func(char *Character) { spell = registerAreaHit(char, 910301, tc.area, tc.jumps) })
			spell.finalize()
			fw.DistanceFromTarget = tc.player
			runLifecycleUntil(sim, time.Second)

			spell.SkipCastAndApplyEffects(sim, targets[tc.castOn])
			if hit := damagedBy(spell, targets); !slices.Equal(hit, tc.hit) {
				t.Errorf("targets at %v yd, cast on target %d: expected hits on %v, got %v", tc.standsAt, tc.castOn, tc.hit, hit)
			}
		})
	}
}

// 25 targets in reach and 5 out of it: each of the 25 takes 20/25 of the damage (R-0061).
func TestAOECapCountsTheTargetsReached(t *testing.T) {
	standsAt := slices.Concat(slices.Repeat([]float64{5}, 25), slices.Repeat([]float64{30}, 5))
	var area, single *Spell
	sim, _, targets := hitAreaSim(standsAt, func(char *Character) {
		area = registerAreaHit(char, 910301, HitArea{Centre: HitAroundCaster, Radius: 8}, 0)
		single = registerAreaHit(char, 910302, HitArea{}, 1)
	})
	area.finalize()
	single.finalize()
	runLifecycleUntil(sim, time.Second)
	area.SkipCastAndApplyEffects(sim, targets[0])
	single.SkipCastAndApplyEffects(sim, targets[0])

	index := targets[0].UnitIndex
	if got, expected := area.SpellMetrics[index].TotalDamage, 0.8*single.SpellMetrics[index].TotalDamage; expected == 0 || math.Abs(got-expected) > 1e-6 {
		t.Errorf("an area hit on 25 of 30 targets: expected %v damage each, got %v", expected, got)
	}
}

// A ground effect placed on the far target ticks there while the player's target is the near one, and an area left on the
// ground stays with the enemies around it once its caster walks off.
func TestGroundAreasStayWhereTheyWerePut(t *testing.T) {
	var tick, channel, laid *Spell
	sim, fw, targets := hitAreaSim([]float64{0, 30}, func(char *Character) {
		tick = registerAreaHit(char, 910301, HitArea{Centre: HitAroundTarget, Radius: 5}, 0)
		laid = registerAreaHit(char, 910302, HitArea{Centre: HitAroundCaster, Radius: 8}, 0)
		channel = char.RegisterSpell(SpellConfig{
			ActionID: ActionID{SpellID: 910303},
			ProcMask: ProcMaskEmpty,
			Dot: DotConfig{
				Aura: Aura{Label: "Ground"}, IsAOE: true, NumberOfTicks: 2, TickLength: time.Second,
				OnTick: func(sim *Simulation, target *Unit, _ *Dot) { tick.Cast(sim, target) },
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) { spell.AOEDot().Apply(sim) },
		})
	})
	for _, spell := range []*Spell{tick, channel, laid} {
		spell.finalize()
	}
	runLifecycleUntil(sim, time.Second)

	channel.SkipCastAndApplyEffects(sim, targets[1])
	runLifecycleUntil(sim, 4*time.Second)
	if hit := damagedBy(tick, targets); !slices.Equal(hit, []int{1}) {
		t.Errorf("a ground effect on the target 30 yd away: expected ticks on it alone, got hits on %v", hit)
	}

	laid.LayArea()
	fw.MoveTo(20, sim)
	runLifecycleUntil(sim, 9*time.Second)
	laid.SkipCastAndApplyEffects(sim, targets[0])
	if hit := damagedBy(laid, targets); !slices.Equal(hit, []int{0}) {
		t.Errorf("an area laid beside the near target, its caster now 20 yd away: expected a hit on it alone, got hits on %v", hit)
	}
}

// A melee area hit follows melee reach, so its radius does not matter.
func TestMeleeAreaHitsFollowMeleeReach(t *testing.T) {
	var spell *Spell
	sim, _, targets := hitAreaSim([]float64{0, 4, 7}, func(char *Character) {
		spell = char.RegisterSpell(SpellConfig{
			ActionID: ActionID{SpellID: 910301}, SpellSchool: SpellSchoolPhysical, DefenseType: DefenseTypeMelee, ProcMask: ProcMaskMeleeMHSpecial,
			Area: HitArea{Centre: HitAroundCaster, Radius: 8}, DamageMultiplier: 1,
			ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
				spell.CalcAndDealAoeDamage(sim, 100, spell.OutcomeAlwaysHit)
			},
		})
	})
	spell.finalize()
	runLifecycleUntil(sim, time.Second)
	spell.SkipCastAndApplyEffects(sim, targets[0])
	if hit := damagedBy(spell, targets); !slices.Equal(hit, []int{0, 1}) {
		t.Errorf("targets at 0, 4 and 7 yd: expected hits on the two in melee reach, got %v", hit)
	}
}
