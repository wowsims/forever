package core

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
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

// An area laid beside the boss is off the ground in the next iteration, so the hit is around its caster there.
func TestLaidAreaIsGoneInTheNextIteration(t *testing.T) {
	var laid *Spell
	sim, fw, targets := hitAreaSim([]float64{0, 30}, func(char *Character) {
		laid = registerAreaHit(char, 910301, HitArea{Centre: HitAroundCaster, Radius: 8}, 0)
	})
	laid.finalize()
	laid.LayArea()
	sim.Cleanup()
	sim.Reset()
	fw.DistanceFromTarget = 30
	laid.SkipCastAndApplyEffects(sim, targets[0])
	if hit := damagedBy(laid, targets); !slices.Equal(hit, nil) {
		t.Errorf("a caster 30 yd from both targets hits %v with an area laid last iteration, want none", hit)
	}
}

// An area placed on the boss 30 yd away stays with the target that has those yards, not with the caster's own.
func TestAreaLaidOnATargetStaysWhenTheCasterWalks(t *testing.T) {
	var burn *Spell
	sim, fw, targets := hitAreaSim([]float64{0, 30, 10}, func(char *Character) {
		burn = registerAreaHit(char, 910301, HitArea{Centre: HitAroundTarget, Radius: 5}, 0)
	})
	burn.finalize()
	fw.DistanceFromTarget = 30
	burn.LayArea()
	fw.DistanceFromTarget = 10
	burn.SkipCastAndApplyEffects(sim, targets[0])
	if hit := damagedBy(burn, targets); !slices.Equal(hit, []int{0, 1}) {
		t.Errorf("an area laid on the target at 30 yd, its caster now at 10 yd, hits %v, want the two targets at 30 yd", hit)
	}
}

// Only a cast that hits around its caster goes off with the target out of range, and only once distances are stated.
func TestCastAroundTheCasterNeedsAnyEnemyInItsArea(t *testing.T) {
	const spellID = 910301
	own := HitArea{Centre: HitAroundCaster, Radius: 8}
	for _, tc := range []struct {
		name     string
		standsAt []float64
		player   float64
		area     HitArea
		defense  DefenseType
		castable bool
		hit      []int
		warned   bool // Whether the rotation is told the spell is never cast.
	}{
		{"an enemy in the area", []float64{30, 6}, 20, own, DefenseTypeMagic, true, []int{1}, false},
		{"no enemy in the area", []float64{30, 9}, 20, own, DefenseTypeMagic, false, nil, true},
		{"no distances", []float64{0, 0}, 20, own, DefenseTypeMagic, false, nil, true},
		{"an area around the target", []float64{30, 6}, 20, HitArea{Centre: HitAroundTarget, Radius: 8}, DefenseTypeMagic, false, nil, false},
		{"a melee hit, an enemy in reach", []float64{0, 3}, 20, own, DefenseTypeMelee, true, []int{1}, false},
		{"a melee hit, an enemy out of melee reach in the area", []float64{0, 7}, 20, own, DefenseTypeMelee, true, []int{1}, false},
		{"a melee hit, no enemy in the area", []float64{0, 9}, 20, own, DefenseTypeMelee, false, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var spell *Spell
			sim, fw, targets := hitAreaSim(tc.standsAt, func(char *Character) {
				spell = char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: spellID}, SpellSchool: SpellSchoolArcane, DefenseType: tc.defense, ProcMask: ProcMaskSpellDamage,
					Flags: SpellFlagAPL | SpellFlagNoPartialResist, MaxRange: 8, Area: tc.area, DamageMultiplier: 1,
					ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
						spell.CalcAndDealAoeDamage(sim, 100, spell.OutcomeAlwaysHit)
					},
				})
			})
			spell.finalize()
			fw.CurrentTarget = targets[0]
			fw.DistanceFromTarget, fw.StartDistanceFromTarget = tc.player, tc.player

			id := ActionID{SpellID: spellID}.ToProto()
			rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
				Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: id}},
			}}}})
			if warned := len(rot.getStats().PriorityList[0].Validations) > 0; warned != tc.warned {
				t.Errorf("the rotation is told the spell is never cast: %t, want %t", warned, tc.warned)
			}
			inRange := rot.newAPLValue(&proto.APLValue{Value: &proto.APLValue_SpellInRange{SpellInRange: &proto.APLValueSpellInRange{SpellId: id}}})
			if got := inRange.GetBool(sim); got != tc.castable {
				t.Errorf("Spell In Range is %t, want %t", got, tc.castable)
			}
			if got := spell.CanCast(sim, targets[0]); got != tc.castable {
				t.Fatalf("castable %t, want %t", got, tc.castable)
			} else if got {
				spell.Cast(sim, targets[0])
			}
			if hit := damagedBy(spell, targets); !slices.Equal(hit, tc.hit) {
				t.Errorf("hits on %v, want %v", hit, tc.hit)
			}
		})
	}
}

// A melee hit around its caster reaches the enemies within its radius, whether an enemy has a distance of its own or not.
// One with no area, or with one around its target, reaches those in melee reach.
func TestMeleeAreaHitsFollowTheirRadiusAroundTheCaster(t *testing.T) {
	for _, tc := range []struct {
		name   string
		player float64
		area   HitArea
		hit    []int
	}{
		{"around the caster", 7, HitArea{Centre: HitAroundCaster, Radius: 8}, []int{0, 1, 2}},
		{"around the caster, the player's own distance outside", 9, HitArea{Centre: HitAroundCaster, Radius: 8}, []int{1, 2}},
		{"around the target", 7, HitArea{Centre: HitAroundTarget, Radius: 5}, []int{1}},
		{"no area", 7, HitArea{}, []int{1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var spell *Spell
			sim, fw, targets := hitAreaSim([]float64{0, 4, 7, 9}, func(char *Character) { spell = registerMeleeAreaHit(char, tc.area) })
			spell.finalize()
			fw.DistanceFromTarget = tc.player
			spell.SkipCastAndApplyEffects(sim, targets[1])
			if hit := damagedBy(spell, targets); !slices.Equal(hit, tc.hit) {
				t.Errorf("the player at %v yd and targets at 0, 4, 7 and 9: hits on %v, want %v", tc.player, hit, tc.hit)
			}
		})
	}
}

// With the add walking in as the target and the boss 20 yd away, a melee hit around its caster is cast once the add is in.
func TestMeleeCastAroundTheCasterWaitsForAnAddWalkingIn(t *testing.T) {
	var spell *Spell
	sim, fw := setupPlanSim(standsAtRequest(7), func(char *Character) {
		spell = registerMeleeAreaHit(char, HitArea{Centre: HitAroundCaster, Radius: 8})
	})
	spell.finalize()
	add := &sim.Encounter.AllTargets[1].Unit
	for _, tc := range []struct {
		after    time.Duration // Since the add's spawn, which walks in for 2 s.
		castable bool
	}{{time.Second, false}, {3 * time.Second, true}} {
		runLifecycleUntil(sim, planAt(0.1)+tc.after)
		fw.CurrentTarget, fw.DistanceFromTarget = add, 20
		if got := spell.CanCast(sim, add); got != tc.castable {
			t.Errorf("%s after the add's spawn: castable %t, want %t", tc.after, got, tc.castable)
		}
	}
}

// A melee area hit of 100 damage that every hit lands, cast from as far as its radius.
func registerMeleeAreaHit(char *Character, area HitArea) *Spell {
	return char.RegisterSpell(SpellConfig{
		ActionID: ActionID{SpellID: 910301}, SpellSchool: SpellSchoolPhysical, DefenseType: DefenseTypeMelee, ProcMask: ProcMaskMeleeMHSpecial,
		MaxRange: area.Radius, Area: area, DamageMultiplier: 1,
		ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
			spell.CalcAndDealAoeDamage(sim, 100, spell.OutcomeAlwaysHit)
		},
	})
}

// A radius mod that is not up yet may lengthen the range of a spell whose range is its radius, and of no other.
func TestInactiveRadiusModSilencesTheRangeWarningOfAnAreaAroundTheCaster(t *testing.T) {
	for _, tc := range []struct {
		centre HitCentre
		warned bool
	}{{HitAroundCaster, false}, {HitAroundTarget, true}} {
		_, fw, _ := hitAreaSim([]float64{0}, func(char *Character) {
			spell := registerMeleeAreaHit(char, HitArea{Centre: tc.centre, Radius: 8})
			spell.Flags |= SpellFlagAPL
			char.AddDynamicMod(SpellModConfig{Kind: SpellMod_Radius_Pct, FloatValue: 0.2, ProcMask: ProcMaskMeleeMHSpecial})
		})
		fw.StartDistanceFromTarget = 20
		rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
			Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: ActionID{SpellID: 910301}.ToProto()}},
		}}}})
		if warned := len(rot.getStats().PriorityList[0].Validations) > 0; warned != tc.warned {
			t.Errorf("an area centred at %d: the rotation is told the spell is never cast %t, want %t", tc.centre, warned, tc.warned)
		}
	}
}
