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

// A magic spell of 100 damage that every hit lands, on the enemies in its area or, given jumps, on that many at most.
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
	chain := func(centre HitCentre, radius float64) HitArea {
		return HitArea{Centre: centre, Radius: radius, Chain: true}
	}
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
		{"a chain off the near target", []float64{0, 30, 0, 0}, 0, chain(HitAroundTarget, 10), 3, 0, []int{0, 2, 3}},
		{"a chain walking outward", []float64{5, 15, 25}, 0, chain(HitAroundTarget, 12), 3, 0, []int{0, 1, 2}},
		{"a chain stopped by a gap", []float64{5, 15, 28}, 0, chain(HitAroundTarget, 12), 3, 0, []int{0, 1}},
		{"a chain to the nearest", []float64{25, 15, 5, 11}, 0, chain(HitAroundTarget, 12), 3, 2, []int{1, 2, 3}},
		{"a chain in encounter order at one distance", []float64{5, 5, 5, 5}, 0, chain(HitAroundTarget, 12), 3, 2, []int{0, 2, 3}},
		{"a capped area around the target", []float64{5, 15, 25}, 0, around(HitAroundTarget, 12), 3, 0, []int{0, 1}},
		{"a capped area around the caster", []float64{5, 30, 5, 5}, 0, around(HitAroundCaster, 8), 2, 0, []int{0, 2}},
		{"a capped area takes no nearest enemy first", []float64{5, 7, 3}, 0, around(HitAroundCaster, 8), 2, 0, []int{0, 1}},
		{"a cleave takes the enemy nearest the caster", []float64{5, 7, 3}, 0, chain(HitAroundCaster, 8), 2, 0, []int{0, 2}},
		{"a cleave up to its radius", []float64{5, 7.9, 8.1, 3}, 0, chain(HitAroundCaster, 8), 4, 0, []int{0, 1, 3}},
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
		{"a melee hit, the only enemy between melee reach and the radius", []float64{7}, 20, own, DefenseTypeMelee, true, []int{0}, false},
		{"the player inside the radius of enemies that keep their distance", []float64{30, 9}, 5, own, DefenseTypeMagic, false, nil, true},
		{"an area around a target that keeps its distance", []float64{30, 9}, 5, HitArea{Centre: HitAroundTarget, Radius: 8}, DefenseTypeMagic, false, nil, true},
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

			rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(aplCast(spellID))})
			if warned := len(rot.getStats().PriorityList[0].Validations) > 0; warned != tc.warned {
				t.Errorf("the rotation is told the spell is never cast: %t, want %t", warned, tc.warned)
			}
			inRange := rot.newAPLValue(&proto.APLValue{Value: &proto.APLValue_SpellInRange{SpellInRange: &proto.APLValueSpellInRange{SpellId: spell.ToProto()}}})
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

// A move brings the player no closer to an enemy that keeps its distance, and a cast on the raid needs none in range.
func TestNeverCastWarningWithEveryEnemyKeepingItsDistance(t *testing.T) {
	const spellID = 910301
	castOnSelf := aplCast(spellID)
	castOnSelf.GetCastSpell().Target = &proto.UnitReference{Type: proto.UnitReference_Self}
	move := &proto.APLAction{Action: &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: constValue("5")}}}
	for _, tc := range []struct {
		name     string
		standsAt []float64
		cast     *proto.APLAction
		warned   bool
	}{
		{"a move to 5 yd, the enemies at 30", []float64{30, 30}, aplCast(spellID), true},
		{"a move to 5 yd, one enemy at the player's own distance", []float64{30, 0}, aplCast(spellID), false},
		{"a cast on the player", []float64{30, 30}, castOnSelf, false},
	} {
		_, fw, _ := hitAreaSim(tc.standsAt, func(char *Character) {
			char.RegisterSpell(SpellConfig{ActionID: ActionID{SpellID: spellID}, Flags: SpellFlagAPL, MaxRange: 8, ApplyEffects: func(*Simulation, *Unit, *Spell) {}})
		})
		fw.StartDistanceFromTarget = 20
		rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(tc.cast, move)})
		validations := rot.getStats().PriorityList[0].Validations
		if warned := len(validations) > 0; warned != tc.warned {
			t.Errorf("%s: the rotation is told the spell is never cast: %t, want %t (%v)", tc.name, warned, tc.warned, validations)
		}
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

// A boss, a wave of two adds that walk in for 5 s and one of a single add that walks in for 8 s, all spawning at 0.1.
func twoWavesWalkingIn() *proto.RaidSimRequest {
	pair, single := testAddWave(2, 0.1, 0.5, nil), testAddWave(1, 0.1, 0.5, nil)
	pair.WalkIn, single.WalkIn = 5, 8
	return planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{pair, single}})
}

// An add walking in is outside every area and chain, but for one centred on it, which takes in the adds of its wave that
// walk in with it and no other enemy.
func TestAreaHitsLeaveOutTheAddsWalkingIn(t *testing.T) {
	aroundTarget, aroundCaster := HitArea{Centre: HitAroundTarget, Radius: 8}, HitArea{Centre: HitAroundCaster, Radius: 8}
	chain := HitArea{Centre: HitAroundTarget, Radius: 8, Chain: true}
	for _, tc := range []struct {
		name   string
		after  time.Duration // Since the adds' spawn.
		area   HitArea
		jumps  int32
		castOn int
		hit    []int
	}{
		{"around the boss", time.Second, aroundTarget, 0, 0, []int{0}},
		{"around an add walking in", time.Second, aroundTarget, 0, 1, []int{1, 2}},
		{"around an add of the other wave", time.Second, aroundTarget, 0, 3, []int{3}},
		{"around the caster", time.Second, aroundCaster, 0, 0, []int{0}},
		{"around the caster, cast on an add walking in", time.Second, aroundCaster, 0, 1, []int{0}},
		{"a chain off the boss", time.Second, chain, 4, 0, []int{0}},
		{"a chain off an add walking in", time.Second, chain, 4, 1, []int{1, 2}},
		{"no radius, on the boss", time.Second, HitArea{}, 0, 0, []int{0}},
		{"no radius, on an add walking in", time.Second, HitArea{}, 0, 1, []int{1, 2}},
		{"the pair in place, around the boss", 6 * time.Second, aroundTarget, 0, 0, []int{0, 1, 2}},
		{"the pair in place, around the add still walking in", 6 * time.Second, aroundTarget, 0, 3, []int{3}},
		{"every add in place", 9 * time.Second, aroundTarget, 0, 3, []int{0, 1, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var spell *Spell
			sim, _ := setupPlanSim(twoWavesWalkingIn(), func(char *Character) { spell = registerAreaHit(char, 910301, tc.area, tc.jumps) })
			spell.finalize()
			runLifecycleUntil(sim, planAt(0.1)+tc.after)

			targets := sim.Encounter.AllTargetUnits
			spell.SkipCastAndApplyEffects(sim, targets[tc.castOn])
			if hit := damagedBy(spell, targets); !slices.Equal(hit, tc.hit) {
				t.Errorf("cast on target %d, expected hits on %v, got %v", tc.castOn, tc.hit, hit)
			}
		})
	}
}

// With a plan, an area around the caster cast before the pull reaches the boss as one around the boss does. Damage before
// the pull counts in no metric.
func TestAreaHitBeforeThePullWithAPlan(t *testing.T) {
	for _, centre := range []HitCentre{HitAroundCaster, HitAroundTarget} {
		var spell *Spell
		var reached []*Unit
		sim, _ := setupPlanSim(walkInRequest(2), func(char *Character) {
			spell = registerAreaHit(char, 910301, HitArea{Centre: centre, Radius: 8}, 0)
			char.RegisterPrepullAction(-time.Second, func(sim *Simulation) {
				spell.SkipCastAndApplyEffects(sim, char.CurrentTarget)
				reached = slices.Clone(spell.ReachedTargets(sim))
			})
		})
		spell.finalize()
		runLifecycleUntil(sim, 0)
		if boss := sim.Encounter.AllTargetUnits[0]; !slices.Equal(reached, []*Unit{boss}) {
			t.Errorf("centre %v: reached %d enemies, want the boss alone", centre, len(reached))
		}
	}
}

// A ground effect of 7 ticks, a second apart, reaches an add from its arrival. Placed on an add, it hits the boss from the
// add's arrival or death on, and an add spawned in the dead one's slot is one walking in as any other.
func TestGroundEffectTicksWhileAddsWalkInAndDie(t *testing.T) {
	wave := func(lifetime, walkIn float64, repeat *proto.PlanRepeat) *proto.RaidSimRequest {
		wave := testAddWave(1, 0.1, lifetime, repeat)
		wave.WalkIn = walkIn
		return planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
	}
	for _, tc := range []struct {
		name          string
		request       *proto.RaidSimRequest
		after         time.Duration // The cast, since the add's spawn.
		castOn        int
		onBoss, onAdd int32
	}{
		{"on the boss, the add in at 4.5 s", wave(0.5, 4.5, nil), 0, 0, 7, 3},
		{"on the add, in at 4.5 s", wave(0.5, 4.5, nil), 0, 1, 3, 7},
		{"on the add, dead at 3 s on its way in", wave(0.03, 6, nil), 500 * time.Millisecond, 1, 5, 2},
		{"on an add in place, dead at 10 s and up again at 11 s", wave(0.1, 6, &proto.PlanRepeat{Interval: 0.11}), 8500 * time.Millisecond, 1, 7, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tick, ground *Spell
			sim, _ := setupPlanSim(tc.request, func(char *Character) {
				tick = registerAreaHit(char, 910301, HitArea{Centre: HitAroundTarget, Radius: 8}, 0)
				ground = char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: 910303},
					ProcMask: ProcMaskEmpty,
					Dot: DotConfig{
						Aura: Aura{Label: "Ground"}, IsAOE: true, NumberOfTicks: 7, TickLength: time.Second,
						OnTick: func(sim *Simulation, target *Unit, _ *Dot) { tick.Cast(sim, target) },
					},
					ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
						spell.AOEDot().Apply(sim)
						tick.LayArea()
					},
				})
			})
			tick.finalize()
			ground.finalize()
			targets := sim.Encounter.AllTargetUnits
			castAt := planAt(0.1) + tc.after
			runLifecycleUntil(sim, castAt)
			ground.SkipCastAndApplyEffects(sim, targets[tc.castOn])
			runLifecycleUntil(sim, castAt+9*time.Second)
			if onBoss, onAdd := tick.SpellMetrics[targets[0].UnitIndex].Hits, tick.SpellMetrics[targets[1].UnitIndex].Hits; onBoss != tc.onBoss || onAdd != tc.onAdd {
				t.Errorf("expected %d hits on the boss and %d on the add, got %d and %d", tc.onBoss, tc.onAdd, onBoss, onAdd)
			}
		})
	}
}

// A spell last cast on an add in its first life counts the adds walking in with it in its second.
func TestReachedTargetsAroundAnAddUpAgain(t *testing.T) {
	wave := testAddWave(2, 0.1, 0.1, &proto.PlanRepeat{Interval: 0.11})
	wave.WalkIn = 6
	var spell *Spell
	sim, _ := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}), func(char *Character) {
		spell = registerAreaHit(char, 910301, HitArea{Centre: HitAroundTarget, Radius: 8}, 0)
	})
	spell.finalize()
	adds := sim.Encounter.AllTargetUnits[1:]
	runLifecycleUntil(sim, planAt(0.1)+8*time.Second)
	spell.SkipCastAndApplyEffects(sim, adds[0])
	runLifecycleUntil(sim, planAt(0.21)+time.Second)
	if reached := spell.ReachedTargetsAround(sim, adds[0]); len(reached) != 2 || !slices.Contains(reached, adds[0]) || !slices.Contains(reached, adds[1]) {
		t.Errorf("an area around an add walking in again reaches %d enemies, want the 2 adds of its wave", len(reached))
	}
}

// With an add walking in as the target and the boss down or 20 yd away, a spell cast from as far as its radius around the
// caster waits until the add is in, whatever its defense type. Beside the boss it goes off and hits the boss.
func TestCastAroundTheCasterWaitsForAnAddWalkingIn(t *testing.T) {
	bossDown := walkInRequest(2)
	bossDown.Encounter.Targets[0].DisabledAtStart = true
	for _, tc := range []struct {
		name    string
		request *proto.RaidSimRequest
		player  float64
		walking []int // Whom the cast hits 1 s after the add's spawn, which walks in for 2 s. None refuses the cast.
		arrived []int
	}{
		{"the boss 20 yd away", standsAtRequest(7), 20, nil, []int{1}},
		{"the boss down", bossDown, 0, nil, []int{1}},
		{"beside the boss", walkInRequest(2), 0, []int{0}, []int{0, 1}},
		{"no distance of its own, the player too far", walkInRequest(2), 20, nil, nil},
	} {
		for _, defense := range []DefenseType{DefenseTypeMagic, DefenseTypeMelee} {
			for after, want := range map[time.Duration][]int{time.Second: tc.walking, 3 * time.Second: tc.arrived} {
				var spell *Spell
				sim, fw := setupPlanSim(tc.request, func(char *Character) {
					spell = registerMeleeAreaHit(char, HitArea{Centre: HitAroundCaster, Radius: 8})
					spell.DefenseType = defense
				})
				spell.finalize()
				targets := sim.Encounter.AllTargetUnits[:2]
				runLifecycleUntil(sim, planAt(0.1)+after)
				fw.CurrentTarget, fw.DistanceFromTarget = targets[1], tc.player
				castable := spell.CanCast(sim, targets[1])
				if castable != (want != nil) {
					t.Errorf("%s, %s after the add's spawn, defense type %v: castable %t, want %t", tc.name, after, defense, castable, want != nil)
				}
				if castable {
					spell.Cast(sim, targets[1])
				}
				if hit := damagedBy(spell, targets); !slices.Equal(hit, want) {
					t.Errorf("%s, %s after the add's spawn, defense type %v: hits on %v, want %v", tc.name, after, defense, hit, want)
				}
			}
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
		rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(aplCast(910301))})
		if warned := len(rot.getStats().PriorityList[0].Validations) > 0; warned != tc.warned {
			t.Errorf("an area centred at %d: the rotation is told the spell is never cast %t, want %t", tc.centre, warned, tc.warned)
		}
	}
}
