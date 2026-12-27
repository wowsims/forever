package core

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

func planValue(t *testing.T, rot *APLRotation, name string, config *proto.APLValue) APLValue {
	t.Helper()
	config.Uuid = &proto.UUID{Value: name}
	got := rot.newAPLValue(config)
	if got == nil {
		t.Fatalf("%s: got no value", name)
	}
	return got
}

type valueCheck struct {
	name string
	got  any
	want any
}

func checkValues(t *testing.T, sim *Simulation, checks ...valueCheck) {
	t.Helper()
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("at %s, %s: expected %v, got %v", sim.CurrentTime, c.name, c.want, c.got)
		}
	}
}

type planValues struct {
	active0, active1           APLValue
	adds                       APLValue
	untilActive0, untilActive1 APLValue
	untilDies0, untilDies1     APLValue
	untilMove, moveDuration    APLValue
	ampActive, untilAmp        APLValue
}

func buildPlanValues(t *testing.T, rot *APLRotation, addIndex int32) *planValues {
	t.Helper()
	boss, add := targetValueRef(0), targetValueRef(addIndex)
	amp := proto.DamageAmpType_DamageAmpTypeEnvironmentBuff
	return &planValues{
		active0:      planValue(t, rot, "active0", &proto.APLValue{Value: &proto.APLValue_TargetIsActive{TargetIsActive: &proto.APLValueTargetIsActive{TargetUnit: boss}}}),
		active1:      planValue(t, rot, "active1", &proto.APLValue{Value: &proto.APLValue_TargetIsActive{TargetIsActive: &proto.APLValueTargetIsActive{TargetUnit: add}}}),
		adds:         planValue(t, rot, "adds", &proto.APLValue{Value: &proto.APLValue_NumActiveAdds{NumActiveAdds: &proto.APLValueNumActiveAdds{}}}),
		untilActive0: planValue(t, rot, "untilActive0", &proto.APLValue{Value: &proto.APLValue_TimeUntilTargetActive{TimeUntilTargetActive: &proto.APLValueTimeUntilTargetActive{TargetUnit: boss}}}),
		untilActive1: planValue(t, rot, "untilActive1", &proto.APLValue{Value: &proto.APLValue_TimeUntilTargetActive{TimeUntilTargetActive: &proto.APLValueTimeUntilTargetActive{TargetUnit: add}}}),
		untilDies0:   planValue(t, rot, "untilDies0", &proto.APLValue{Value: &proto.APLValue_TimeUntilTargetDies{TimeUntilTargetDies: &proto.APLValueTimeUntilTargetDies{TargetUnit: boss}}}),
		untilDies1:   planValue(t, rot, "untilDies1", &proto.APLValue{Value: &proto.APLValue_TimeUntilTargetDies{TimeUntilTargetDies: &proto.APLValueTimeUntilTargetDies{TargetUnit: add}}}),
		untilMove:    planValue(t, rot, "untilMove", &proto.APLValue{Value: &proto.APLValue_TimeUntilNextMove{TimeUntilNextMove: &proto.APLValueTimeUntilNextMove{}}}),
		moveDuration: planValue(t, rot, "moveDuration", &proto.APLValue{Value: &proto.APLValue_NextMoveDuration{NextMoveDuration: &proto.APLValueNextMoveDuration{}}}),
		ampActive:    planValue(t, rot, "ampActive", &proto.APLValue{Value: &proto.APLValue_AmpIsActive{AmpIsActive: &proto.APLValueAmpIsActive{AmpType: amp}}}),
		untilAmp:     planValue(t, rot, "untilAmp", &proto.APLValue{Value: &proto.APLValue_TimeUntilAmp{TimeUntilAmp: &proto.APLValueTimeUntilAmp{AmpType: amp}}}),
	}
}

func TestValuePlanPlainEncounter(t *testing.T) {
	sim, fw := setupPlanSim(planTestRequest(2, nil), nil)
	values := buildPlanValues(t, fw.Rotation, 1)

	if got := values.untilMove.GetDuration(sim); got != NeverExpires {
		t.Errorf("time until next move: expected never, got %s", got)
	}
	if got := values.moveDuration.GetDuration(sim); got != 0 {
		t.Errorf("next move duration: expected 0, got %s", got)
	}
	if values.ampActive.GetBool(sim) {
		t.Error("amp is active: expected false")
	}
	if got := values.untilAmp.GetDuration(sim); got != NeverExpires {
		t.Errorf("time until amp: expected never, got %s", got)
	}
}

func TestValuePlanReadsDowntimesAndWaves(t *testing.T) {
	plan := &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{downtime(0, 0.25, 0.5, false)},
		AddWaves:  []*proto.AddWave{testAddWave(1, 0.6, 0.2, nil)},
	}
	sim, fw := setupPlanSim(planTestRequest(1, plan), nil)
	values := buildPlanValues(t, fw.Rotation, 1)

	runLifecycleUntil(sim, planAt(0.1))
	checkValues(t, sim,
		valueCheck{"boss active", values.active0.GetBool(sim), true},
		valueCheck{"add active", values.active1.GetBool(sim), false},
		valueCheck{"adds", values.adds.GetInt(sim), int32(0)},
		valueCheck{"boss until active", values.untilActive0.GetDuration(sim), time.Duration(0)},
		valueCheck{"add until active", values.untilActive1.GetDuration(sim), planAt(0.5)},
		valueCheck{"boss until dies", values.untilDies0.GetDuration(sim), planAt(0.9)},
		valueCheck{"add until dies", values.untilDies1.GetDuration(sim), planAt(0.7)},
	)

	runLifecycleUntil(sim, planAt(0.3))
	checkValues(t, sim,
		valueCheck{"boss active", values.active0.GetBool(sim), false},
		valueCheck{"boss until active", values.untilActive0.GetDuration(sim), planAt(0.2)},
		valueCheck{"boss until dies", values.untilDies0.GetDuration(sim), planAt(0.7)},
	)

	runLifecycleUntil(sim, planAt(0.7))
	checkValues(t, sim,
		valueCheck{"boss active", values.active0.GetBool(sim), true},
		valueCheck{"add active", values.active1.GetBool(sim), true},
		valueCheck{"adds", values.adds.GetInt(sim), int32(1)},
		valueCheck{"add until active", values.untilActive1.GetDuration(sim), time.Duration(0)},
		valueCheck{"add until dies", values.untilDies1.GetDuration(sim), planAt(0.1)},
	)

	runLifecycleUntil(sim, planAt(0.85))
	checkValues(t, sim,
		valueCheck{"add active", values.active1.GetBool(sim), false},
		valueCheck{"adds", values.adds.GetInt(sim), int32(0)},
		valueCheck{"add until active", values.untilActive1.GetDuration(sim), NeverExpires},
		valueCheck{"add until dies", values.untilDies1.GetDuration(sim), NeverExpires},
	)
}

func planBossAbilityValues(t *testing.T, rot *APLRotation, name string) (APLValue, APLValue) {
	t.Helper()
	active := planValue(t, rot, name+" active", bossAbilityIsActiveConfig(name, nil))
	until := planValue(t, rot, name+" until", timeUntilBossAbilityConfig(name, nil))
	return active, until
}

// A window kind is active while a window is open, an instant kind never, and a name's time until is its soonest start.
func TestValuePlanReadsBossAbilities(t *testing.T) {
	named := func(name string, ability *proto.PlanBossAbility) *proto.PlanBossAbility {
		ability.Name = name
		return ability
	}
	bolt := planBossWindow(proto.PlanBossAbility_SpellHit, 0.7, 1)
	bolt.MinDamage = 100
	bolt.MaxDamage = 100
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{
		named("Fire", planPulse(0.2, 0.3, 1)),
		named("Fire", planAreaHit(0.15)),
		named("Slow", planSwingTiming(0.5, 0.6, 2)),
		named("Bolt", bolt),
	}}
	sim, fw := setupPlanSim(planTankRequest(plan), nil)
	fireActive, untilFire := planBossAbilityValues(t, fw.Rotation, "Fire")
	slowActive, untilSlow := planBossAbilityValues(t, fw.Rotation, "Slow")
	boltActive, untilBolt := planBossAbilityValues(t, fw.Rotation, "Bolt")

	until := func(next float64) time.Duration { return planAt(next) - sim.CurrentTime }

	runLifecycleUntil(sim, planAt(0.1))
	checkValues(t, sim,
		valueCheck{"Fire active", fireActive.GetBool(sim), false},
		valueCheck{"until Fire, the area hit first", untilFire.GetDuration(sim), until(0.15)},
		valueCheck{"Slow active", slowActive.GetBool(sim), false},
		valueCheck{"until Slow", untilSlow.GetDuration(sim), until(0.5)},
		valueCheck{"until Bolt", untilBolt.GetDuration(sim), until(0.7)},
	)
	runLifecycleUntil(sim, planAt(0.17))
	checkValues(t, sim, valueCheck{"until Fire, the pulse next", untilFire.GetDuration(sim), until(0.2)})
	runLifecycleUntil(sim, planAt(0.25))
	checkValues(t, sim,
		valueCheck{"Fire active", fireActive.GetBool(sim), true},
		valueCheck{"until Fire", untilFire.GetDuration(sim), time.Duration(0)},
	)
	runLifecycleUntil(sim, planAt(0.35))
	checkValues(t, sim,
		valueCheck{"Fire active", fireActive.GetBool(sim), false},
		valueCheck{"until Fire", untilFire.GetDuration(sim), NeverExpires},
	)
	runLifecycleUntil(sim, planAt(0.55))
	checkValues(t, sim,
		valueCheck{"Slow active", slowActive.GetBool(sim), true},
		valueCheck{"until Slow", untilSlow.GetDuration(sim), time.Duration(0)},
	)
	runLifecycleUntil(sim, planAt(0.65))
	checkValues(t, sim,
		valueCheck{"Slow active", slowActive.GetBool(sim), false},
		valueCheck{"until Slow", untilSlow.GetDuration(sim), NeverExpires},
		valueCheck{"until Bolt", untilBolt.GetDuration(sim), until(0.7)},
	)
	runLifecycleUntil(sim, planAt(0.75))
	checkValues(t, sim,
		valueCheck{"Bolt active", boltActive.GetBool(sim), false},
		valueCheck{"until Bolt", untilBolt.GetDuration(sim), NeverExpires},
	)
}

// An APL line with no name names no ability, an unnamed one included.
func TestValuePlanWarnsForAnUnknownBossAbility(t *testing.T) {
	named := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{planAreaHit(0.1)}}
	named.BossAbilities[0].Name = "Fire"
	unnamed := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{planAreaHit(0.1)}}
	for label, c := range map[string]struct {
		request *proto.RaidSimRequest
		name    string
	}{
		"another name": {planTestRequest(1, named), "Frost"},
		"no name":      {planTestRequest(1, unnamed), ""},
		"no plan":      {planTestRequest(1, nil), "Frost"},
	} {
		_, fw := setupPlanSim(c.request, nil)
		withUuid := func(config *proto.APLValue, uuid string) *proto.APLValue {
			config.Uuid = &proto.UUID{Value: uuid}
			return config
		}
		configs := map[string]*proto.APLValue{
			"Boss Ability Is Active":           withUuid(bossAbilityIsActiveConfig(c.name, nil), "a"),
			"Time Until Boss Ability":          withUuid(timeUntilBossAbilityConfig(c.name, nil), "b"),
			"Boss Ability Cast Time Remaining": withUuid(castTimeRemainingConfig(c.name, nil), "c"),
		}
		for name, config := range configs {
			if value := fw.Rotation.newAPLValue(config); value != nil {
				t.Errorf("%s, %s: got a value for an unknown ability, want none", label, name)
			}
			if warnings := fw.Rotation.uuidValidations[config.Uuid]; len(warnings) != 1 || warnings[0].LogLevel != proto.LogLevel_Warning {
				t.Errorf("%s, %s: validations = %v, want one warning", label, name, warnings)
			}
		}
		known := withUuid(bossAbilityIsKnownConfig(c.name, nil), "d")
		if value, ok := fw.Rotation.newAPLValue(known).(*APLValueConst); !ok || value.boolVal {
			t.Errorf("%s, Boss Ability Is Known: expected a constant false, got %v", label, value)
		}
		if warnings := fw.Rotation.uuidValidations[known.Uuid]; len(warnings) != 0 {
			t.Errorf("%s, Boss Ability Is Known: validations = %v, want none", label, warnings)
		}
	}
}

func planNamedSpellHit(name string, targetIndex int32, start float64, castTime time.Duration) *proto.PlanBossAbility {
	ability := planBossWindow(proto.PlanBossAbility_SpellHit, start, 1)
	ability.Name = name
	ability.TargetIndex = targetIndex
	ability.MinDamage, ability.MaxDamage = 100, 100
	ability.CastTime = castTime.Seconds()
	return ability
}

func castTimeRemainingConfig(name string, target *proto.UnitReference) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_BossAbilityCastTimeRemaining{BossAbilityCastTimeRemaining: &proto.APLValueBossAbilityCastTimeRemaining{AbilityName: name, TargetUnit: target}}}
}

func timeUntilBossAbilityConfig(name string, target *proto.UnitReference) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_TimeUntilBossAbility{TimeUntilBossAbility: &proto.APLValueTimeUntilBossAbility{AbilityName: name, TargetUnit: target}}}
}

func bossAbilityIsActiveConfig(name string, target *proto.UnitReference) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_BossAbilityIsActive{BossAbilityIsActive: &proto.APLValueBossAbilityIsActive{AbilityName: name, TargetUnit: target}}}
}

func bossAbilityIsKnownConfig(name string, target *proto.UnitReference) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_BossAbilityIsKnown{BossAbilityIsKnown: &proto.APLValueBossAbilityIsKnown{AbilityName: name, TargetUnit: target}}}
}

// The time left on a spell hit's or Boss area hit's hardcast, 0 outside it. A name with neither reads 0 with a warning.
func TestValuePlanReadsBossAbilityCastTimeRemaining(t *testing.T) {
	const castTime = 2 * time.Second
	fire := planAreaHit(0.2)
	fire.Name = "Fire"
	fire.CastTime = castTime.Seconds()
	blaze := planBossCast(planAreaHit(0.6), castTime)
	blaze.Name = "Blaze"
	pyre := planBossCast(planPulse(0.8, 0.9, 1), castTime)
	pyre.Name = "Pyre"
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{
		planNamedSpellHit("Bolt", 0, 0.4, castTime),
		fire,
		planNamedSpellHit("Instant", 0, 0.5, 0),
		blaze,
		pyre,
	}}
	sim, fw := setupPlanSim(planTestRequest(1, plan), nil)
	bolt := planValue(t, fw.Rotation, "Bolt", castTimeRemainingConfig("Bolt", nil))
	blazeRemaining := planValue(t, fw.Rotation, "Blaze", castTimeRemainingConfig("Blaze", nil))
	pyreRemaining := planValue(t, fw.Rotation, "Pyre", castTimeRemainingConfig("Pyre", nil))

	for _, c := range []struct {
		name      string
		remaining APLValue
		at        time.Duration
		want      time.Duration
	}{
		{"before the cast", bolt, planAt(0.3), 0},
		{"during the cast", bolt, planAt(0.4) + 500*time.Millisecond, castTime - 500*time.Millisecond},
		{"as it lands", bolt, planAt(0.4) + castTime, 0},
		{"during the Boss area hit's cast", blazeRemaining, planAt(0.6) + 500*time.Millisecond, castTime - 500*time.Millisecond},
		{"during the Boss pulse's cast", pyreRemaining, planAt(0.8) + 500*time.Millisecond, castTime - 500*time.Millisecond},
		{"while the Boss pulse ticks", pyreRemaining, planAt(0.8) + castTime + time.Second, 0},
	} {
		runLifecycleUntil(sim, c.at)
		if got := c.remaining.GetDuration(sim); got != c.want {
			t.Errorf("%s: expected %s, got %s", c.name, c.want, got)
		}
	}

	for label, name := range map[string]string{"an Environment area hit with a cast time": "Fire", "a spell hit with no cast time": "Instant"} {
		config := castTimeRemainingConfig(name, nil)
		config.Uuid = &proto.UUID{Value: name}
		value, ok := fw.Rotation.newAPLValue(config).(*APLValueConst)
		if !ok || value.Type() != proto.APLValueType_ValueTypeDuration || value.GetDuration(sim) != 0 {
			t.Errorf("%s: expected a constant 0ms, got %v", label, value)
		}
		if warnings := fw.Rotation.uuidValidations[config.Uuid]; len(warnings) != 1 || warnings[0].LogLevel != proto.LogLevel_Warning {
			t.Errorf("%s: validations = %v, want one warning", label, warnings)
		}
	}
}

// Is Known folds to a constant with no unit or a fixed target, and with a current target to false when no target has
// an ability of the name.
func TestValuePlanBossAbilityIsKnownFolds(t *testing.T) {
	fire := planAreaHit(0.2)
	fire.Name = "Fire"
	blaze := planBossCast(planAreaHit(0.2), 0)
	blaze.Name = "Blaze"
	blaze.TargetIndex = 1
	// The targets do not swing, so construction skips a swing timing.
	slow := planSwingTiming(0.2, 0.4, 2)
	slow.Name = "Slow"
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{planNamedSpellHit("Bolt", 1, 0.4, time.Second), fire, slow, blaze}}
	sim, fw := setupPlanSim(planTestRequest(2, plan), nil)
	current := &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}

	for _, c := range []struct {
		label  string
		name   string
		target *proto.UnitReference
		want   bool
	}{
		{"a known name", "Bolt", nil, true},
		{"an unknown name", "Frost", nil, false},
		{"on the add, its target", "Bolt", targetValueRef(1), true},
		{"on the boss", "Bolt", targetValueRef(0), false},
		{"an area hit with no unit", "Fire", nil, true},
		{"an area hit on the boss", "Fire", targetValueRef(0), false},
		{"a skipped ability", "Slow", nil, false},
		{"an unknown name on the current target", "Frost", current, false},
		{"an area hit on the current target", "Fire", current, false},
		{"a Boss area hit on the add, its target", "Blaze", targetValueRef(1), true},
		{"a Boss area hit on the boss", "Blaze", targetValueRef(0), false},
	} {
		config := bossAbilityIsKnownConfig(c.name, c.target)
		config.Uuid = &proto.UUID{Value: c.label}
		value, ok := fw.Rotation.newAPLValue(config).(*APLValueConst)
		if !ok || value.boolVal != c.want {
			t.Errorf("%s: expected a constant %v, got %v", c.label, c.want, value)
		}
		if warnings := fw.Rotation.uuidValidations[config.Uuid]; len(warnings) != 0 {
			t.Errorf("%s: validations = %v, want none", c.label, warnings)
		}
	}

	slowConfig := bossAbilityIsActiveConfig("Slow", nil)
	slowActive := planValue(t, fw.Rotation, "Slow active", slowConfig)
	if warnings := fw.Rotation.uuidValidations[slowConfig.Uuid]; len(warnings) != 0 {
		t.Errorf("Boss Ability Is Active of a skipped ability: validations = %v, want none", warnings)
	}
	runLifecycleUntil(sim, planAt(0.3))
	if slowActive.GetBool(sim) {
		t.Error("Boss Ability Is Active of a skipped ability inside its window: expected false")
	}
}

// Is Known with a current target reads the target at each evaluation.
func TestValuePlanBossAbilityIsKnownReadsTheCurrentTarget(t *testing.T) {
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{planNamedSpellHit("Bolt", 1, 0.4, time.Second)}}
	sim, fw := setupPlanSim(planTestRequest(2, plan), nil)
	config := bossAbilityIsKnownConfig("Bolt", &proto.UnitReference{Type: proto.UnitReference_CurrentTarget})
	config.Uuid = &proto.UUID{Value: "known"}
	known := fw.Rotation.newAPLValue(config)
	if _, folded := known.(*APLValueConst); folded || known == nil {
		t.Fatalf("expected a value read at each evaluation, got %v", known)
	}
	if warnings := fw.Rotation.uuidValidations[config.Uuid]; len(warnings) != 0 {
		t.Errorf("validations = %v, want none", warnings)
	}
	if known.GetBool(sim) {
		t.Error("on the boss, the current target: expected false")
	}
	fw.CurrentTarget = &sim.Encounter.AllTargets[1].Unit
	if !known.GetBool(sim) {
		t.Error("on the add, the current target: expected true")
	}
}

// With a set unit Is Active reads only the windows of that unit's copy of the name.
func TestValuePlanBossAbilityIsActiveOnASetTarget(t *testing.T) {
	window := func(targetIndex int32, start, end float64) *proto.PlanBossAbility {
		ability := planSwingTiming(start, end, 2)
		ability.Name = "Slow"
		ability.TargetIndex = targetIndex
		return ability
	}
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{window(0, 0.2, 0.4), window(1, 0.5, 0.7)}}
	request := planTestRequest(2, plan)
	for _, target := range request.Encounter.Targets {
		target.SwingSpeed = planBossSwingSpeed.Seconds()
		target.MinBaseDamage = 1000
	}
	sim, fw := setupPlanSim(request, nil)
	isActive := func(name string, target *proto.UnitReference) APLValue {
		return planValue(t, fw.Rotation, name, bossAbilityIsActiveConfig("Slow", target))
	}
	onAdd := isActive("on the add", targetValueRef(1))
	onCurrent := isActive("on the current target", &proto.UnitReference{Type: proto.UnitReference_CurrentTarget})

	runLifecycleUntil(sim, planAt(0.3))
	checkValues(t, sim,
		valueCheck{"on the add, the boss's window open", onAdd.GetBool(sim), false},
		valueCheck{"on the current target, the boss", onCurrent.GetBool(sim), true},
	)
	runLifecycleUntil(sim, planAt(0.6))
	checkValues(t, sim,
		valueCheck{"on the add, its window open", onAdd.GetBool(sim), true},
		valueCheck{"on the current target, the boss", onCurrent.GetBool(sim), false},
	)
	fw.CurrentTarget = &sim.Encounter.AllTargets[1].Unit
	checkValues(t, sim, valueCheck{"on the current target, the add", onCurrent.GetBool(sim), true})
}

// The values read only the set unit's copy of a shared name, a current or next target's at each read, else every copy.
func TestValuePlanBossAbilityUnitFilter(t *testing.T) {
	const castTime = 2 * time.Second
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{
		planNamedSpellHit("Bolt", 0, 0.3, castTime),
		planNamedSpellHit("Bolt", 1, 0.5, castTime),
	}}
	sim, fw := setupPlanSim(planTestRequest(2, plan), nil)
	rot := fw.Rotation
	current := &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}
	untilAny := planValue(t, rot, "until any", timeUntilBossAbilityConfig("Bolt", nil))
	untilAdd := planValue(t, rot, "until add", timeUntilBossAbilityConfig("Bolt", targetValueRef(1)))
	untilCurrent := planValue(t, rot, "until current", timeUntilBossAbilityConfig("Bolt", current))
	untilNext := planValue(t, rot, "until next", timeUntilBossAbilityConfig("Bolt", &proto.UnitReference{Type: proto.UnitReference_NextTarget}))
	castAny := planValue(t, rot, "cast any", castTimeRemainingConfig("Bolt", nil))
	castAdd := planValue(t, rot, "cast add", castTimeRemainingConfig("Bolt", targetValueRef(1)))

	until := func(next float64) time.Duration { return planAt(next) - sim.CurrentTime }

	runLifecycleUntil(sim, planAt(0.1))
	checkValues(t, sim,
		valueCheck{"until any, the boss's first", untilAny.GetDuration(sim), until(0.3)},
		valueCheck{"until the add's", untilAdd.GetDuration(sim), until(0.5)},
		valueCheck{"until the current target's, the boss's", untilCurrent.GetDuration(sim), until(0.3)},
		valueCheck{"until the next target's, the add's", untilNext.GetDuration(sim), until(0.5)},
	)
	fw.CurrentTarget = &sim.Encounter.AllTargets[1].Unit
	checkValues(t, sim,
		valueCheck{"until the current target's, the add's", untilCurrent.GetDuration(sim), until(0.5)},
		valueCheck{"until the next target's, the boss's", untilNext.GetDuration(sim), until(0.3)},
	)

	runLifecycleUntil(sim, planAt(0.3)+time.Second)
	checkValues(t, sim,
		valueCheck{"any cast, the boss casting", castAny.GetDuration(sim), castTime - time.Second},
		valueCheck{"the add's cast, the boss casting", castAdd.GetDuration(sim), time.Duration(0)},
	)
	runLifecycleUntil(sim, planAt(0.5)+time.Second)
	checkValues(t, sim,
		valueCheck{"any cast, the add casting", castAny.GetDuration(sim), castTime - time.Second},
		valueCheck{"the add's cast", castAdd.GetDuration(sim), castTime - time.Second},
	)
}

func TestValuePlanWarnsForAnUnknownAmp(t *testing.T) {
	_, fw := setupPlanSim(planTestRequest(1, nil), nil)
	amps := map[string]*proto.APLValue{
		"Amp Is Active":  {Uuid: &proto.UUID{Value: "c"}, Value: &proto.APLValue_AmpIsActive{AmpIsActive: &proto.APLValueAmpIsActive{AmpType: 7}}},
		"Time Until Amp": {Uuid: &proto.UUID{Value: "d"}, Value: &proto.APLValue_TimeUntilAmp{TimeUntilAmp: &proto.APLValueTimeUntilAmp{AmpType: -1}}},
	}
	for name, config := range amps {
		if value := fw.Rotation.newAPLValue(config); value != nil {
			t.Errorf("%s: got a value for an unknown amp type, want none", name)
		}
		if warnings := fw.Rotation.uuidValidations[config.Uuid]; len(warnings) != 1 || warnings[0].LogLevel != proto.LogLevel_Warning {
			t.Errorf("%s: validations = %v, want one warning", name, warnings)
		}
	}
}
