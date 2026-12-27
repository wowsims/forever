package core

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

type Encounter struct {
	Duration          time.Duration
	DurationVariation time.Duration
	AllTargets        []*Target
	ActiveTargets     []*Target
	AllTargetUnits    []*Unit
	ActiveTargetUnits []*Unit

	targetConfigs   []*proto.Target // The config of each target in AllTargets, nil for the stand-in target of an encounter without any.
	strandedSwings  []strandedSwing // Raid units whose auto attacks stopped because no target was left to switch to.
	strandedScratch []strandedSwing // The stranded swings being brought back, kept so bringing them back allocates nothing.
	plan            *encounterPlan
	spread          bool // Whether enemies can stand apart: some enemy has yards of its own or walks. Until then all stand in one spot.
	watchedAreas    []watchedArea
	runInEnds       Spot // Where the first player stands once his rotation has walked him in.

	ExecuteProportion_20 float64
	ExecuteProportion_35 float64

	// Every kind of area the fight is in, deduplicated, with the time of day, the season and the water.
	AreaTypes []proto.AreaType

	// The zone the fight is in, by AreaTable id. 0 is no zone.
	ZoneID int32
}

func areaTypeSet(areaTypes []proto.AreaType) []proto.AreaType {
	var set []proto.AreaType
	for _, areaType := range areaTypes {
		if areaType != proto.AreaType_AreaTypeUnknown && !slices.Contains(set, areaType) {
			set = append(set, areaType)
		}
	}
	return set
}

// The terrain, then the time of day, the season and the water that are set.
func encounterAreaTypes(options *proto.Encounter) []proto.AreaType {
	areaTypes := append(slices.Clone(options.AreaTypes), options.TimeOfDay, options.Season)
	if options.InWater {
		areaTypes = append(areaTypes, proto.AreaType_AreaTypeWater)
	}
	return areaTypeSet(areaTypes)
}

func NewEncounter(options *proto.Encounter) Encounter {
	options.ExecuteProportion_35 = max(options.ExecuteProportion_35, options.ExecuteProportion_20)
	totalTargetCount := max(len(options.Targets), 1)

	encounter := Encounter{
		Duration:             DurationFromSeconds(options.Duration),
		DurationVariation:    DurationFromSeconds(options.DurationVariation),
		ExecuteProportion_20: max(options.ExecuteProportion_20, 0),
		ExecuteProportion_35: max(options.ExecuteProportion_35, 0),
		AreaTypes:            encounterAreaTypes(options),
		ZoneID:               options.ZoneId,
		AllTargets:           make([]*Target, 0, totalTargetCount),
		ActiveTargets:        make([]*Target, 0, totalTargetCount),
		AllTargetUnits:       make([]*Unit, 0, totalTargetCount),
		ActiveTargetUnits:    make([]*Unit, 0, totalTargetCount),
		targetConfigs:        make([]*proto.Target, 0, totalTargetCount),
	}

	for targetIndex, targetOptions := range options.Targets {
		target := NewTarget(targetOptions, int32(targetIndex))
		encounter.AllTargets = append(encounter.AllTargets, target)
		encounter.AllTargetUnits = append(encounter.AllTargetUnits, &target.Unit)
		encounter.targetConfigs = append(encounter.targetConfigs, targetOptions)

		if target.IsEnabled() {
			encounter.ActiveTargets = append(encounter.ActiveTargets, target)
			encounter.ActiveTargetUnits = append(encounter.ActiveTargetUnits, &target.Unit)
		}
	}

	if len(encounter.AllTargets) == 0 {
		// Add a dummy target. The only case where targets aren't specified is when
		// computing character stats, and targets won't matter there.
		target := NewTarget(&proto.Target{}, 0)
		encounter.AllTargets = append(encounter.AllTargets, target)
		encounter.ActiveTargets = append(encounter.ActiveTargets, target)
		encounter.AllTargetUnits = append(encounter.AllTargetUnits, &target.Unit)
		encounter.ActiveTargetUnits = append(encounter.ActiveTargetUnits, &target.Unit)
		encounter.targetConfigs = append(encounter.targetConfigs, nil)
	}

	encounter.plan = newEncounterPlan(&encounter, options.Plan)
	encounter.AllTargets[0].standsAt = 0 // The boss, whose distance is the player's own.
	encounter.spread = encounter.plan.movesEnemies() ||
		slices.ContainsFunc(encounter.AllTargets, func(target *Target) bool { return target.standsAt > 0 || target.walkInYards > 0 })

	return encounter
}

// n disabled targets built from template, appended to the encounter. Only NewEncounter may call it: the
// construct phase lists the encounter's units and points the raid at them right after.
func (encounter *Encounter) allocatePoolTargets(template *proto.Target, n int) []*Target {
	pool := make([]*Target, 0, n)
	for range n {
		target := NewTarget(template, int32(len(encounter.AllTargets)))
		target.enabled = false
		encounter.AllTargets = append(encounter.AllTargets, target)
		encounter.AllTargetUnits = append(encounter.AllTargetUnits, &target.Unit)
		encounter.targetConfigs = append(encounter.targetConfigs, template)
		pool = append(pool, target)
	}
	return pool
}

// The enabled target with the lowest index, or nil.
func (encounter *Encounter) preferredActiveTarget() *Target {
	for _, target := range encounter.AllTargets {
		if target.IsEnabled() {
			return target
		}
	}
	return nil
}

// The enabled target a raid unit moves to when its target goes. An add to attack first comes before all others, but a tank takes
// what is on him before one that is not, if he runs to it or reaches it.
func (encounter *Encounter) nextTargetFor(unit *Unit) *Target {
	canAttackFirst := func(target *Target) bool { return encounter.canAttackFirst(unit, target) }
	isOnUnit := func(target *Target) bool {
		return target.isOn(unit) && (!encounter.spread || unit.meleeOnly() || unit.inReach(&target.Unit))
	}
	first := encounter.pickTarget(unit, canAttackFirst)
	if first == nil {
		return encounter.pickTarget(unit, func(*Target) bool { return true })
	}
	if his := encounter.pickTarget(unit, func(target *Target) bool { return isOnUnit(target) && canAttackFirst(target) }); his != nil {
		return his
	}
	if his := encounter.pickTarget(unit, isOnUnit); his != nil {
		return his
	}
	return first
}

// The enabled target of those allowed with the lowest index in the unit's reach, else the nearest, which a melee unit runs to.
// While the target it goes back to is up, a unit takes no other target of the encounter's own (homeOf).
func (encounter *Encounter) pickTarget(unit *Unit, allowed func(*Target) bool) *Target {
	var nearest *Target
	home := encounter.homeOf(unit)
	for _, target := range encounter.AllTargets {
		if !target.IsEnabled() || !allowed(target) || home != nil && target != home && encounter.isOwn(target) {
			continue
		}
		if !encounter.spread || unit.inReach(&target.Unit) {
			return target
		}
		if nearest == nil || unit.DistanceTo(&target.Unit) < unit.DistanceTo(&nearest.Unit) {
			nearest = target
		}
	}
	return nearest
}

// Whether the target is an add to attack first, in place, that the unit can get to. A unit that also attacks at range does not run
// to it, and waits until it is back from a planned move, since its reach counts from there.
func (encounter *Encounter) canAttackFirst(unit *Unit, target *Target) bool {
	return target.attackFirst && target.movementAction == nil &&
		(unit.meleeOnly() || !unit.heldOut && (!encounter.spread || unit.inReach(&target.Unit)))
}

// Whether the target attacks the unit, or does so again after a tank swap's turn of the other tank.
func (target *Target) isOn(unit *Unit) bool {
	return target.defaultTarget == unit || target.swingsAt() == unit
}

// Turns the unit to an add to attack first. It stays on another such add, on a target its rotation chose and on what it tanks.
func (encounter *Encounter) turnToAttackFirst(sim *Simulation, unit *Unit, add *Target) {
	current := unit.CurrentTarget
	if current == nil || current.Type != EnemyUnit || !add.IsEnabled() || !encounter.canAttackFirst(unit, add) {
		return
	}
	if on := encounter.AllTargets[current.Index]; on.IsEnabled() && (unit.choseTarget || on.attackFirst || on.isOn(unit)) {
		return
	}
	unit.SetCurrentTarget(sim, &add.Unit)
	unit.choseTarget = false
	wakeRotation(sim, unit)
}

// Whether the unit, which also attacks at range, is on an enemy that is up and out of its reach.
func (encounter *Encounter) tooFar(unit *Unit) bool {
	current := unit.CurrentTarget
	return encounter.spread && current != nil && current.Type == EnemyUnit && current.IsEnabled() && !unit.meleeOnly() && !unit.inReach(current)
}

// Turns such a unit to an enemy in its reach, if one is up.
func (encounter *Encounter) leaveFarTarget(sim *Simulation, unit *Unit) {
	if !encounter.tooFar(unit) {
		return
	}
	if next := encounter.nextTargetFor(unit); unit.inReach(&next.Unit) {
		unit.SetCurrentTarget(sim, &next.Unit)
		unit.choseTarget = false
		wakeRotation(sim, unit)
	}
}

func (encounter *Encounter) turnRaidTo(sim *Simulation, add *Target) {
	for _, unit := range sim.Raid.AllUnits {
		encounter.turnToAttackFirst(sim, unit, add)
	}
}

// Whether the target is one of the encounter's own, which no plan kills.
func (encounter *Encounter) isOwn(target *Target) bool {
	return encounter.plan == nil || encounter.plan.targets[target.Index].wave == nil
}

// The encounter's own target a melee unit goes back to, nil for none: a tank's is the first one up that is on it, else the
// boss while he is up. A unit that tanks nothing goes back to the boss only once the encounter spreads the enemies. In a fight
// with neither a plan nor distances, nobody goes back.
func (encounter *Encounter) homeOf(unit *Unit) *Target {
	if !encounter.spread && encounter.plan == nil || !unit.meleeOnly() {
		return nil
	}
	goesToBoss := encounter.spread || encounter.plan.swapsOnto(unit)
	for _, target := range encounter.AllTargets {
		if target.defaultTarget != unit {
			continue
		}
		if target.IsEnabled() && encounter.isOwn(target) {
			return target
		}
		goesToBoss = true
	}
	if boss := encounter.AllTargets[0]; goesToBoss && boss.IsEnabled() {
		return boss
	}
	return nil
}

// Whether the target is near enough for the unit's attacks: melee range for a unit that attacks in melee alone, else its
// rangedReach. A target too close to shoot at counts, since the unit strikes it or steps back.
func (unit *Unit) inReach(target *Unit) bool {
	return unit.DistanceTo(target) <= unit.attackReach()
}

func (unit *Unit) attackReach() float64 {
	if unit.meleeOnly() {
		return MaxMeleeRange
	}
	return unit.rangedReach()
}

// How far a unit that does not attack in melee alone reaches: its ranged auto attack's range or, without one, the
// longest range among the damaging spells its rotation casts. With neither, nothing limits it.
func (unit *Unit) rangedReach() float64 {
	var reach float64
	if unit.AutoAttacks.AutoSwingRanged {
		reach = unit.AutoAttacks.ranged.spell.EffectiveMaxRange()
	} else {
		for _, spell := range unit.Rotation.spellDamageCasts() {
			reach = max(reach, spell.EffectiveMaxRange())
		}
	}
	return TernaryFloat64(reach > 0, reach, math.Inf(1))
}

// Rebuilds the active target lists in index order, which removing a target scrambles.
func (encounter *Encounter) resetActiveTargetOrder() {
	encounter.ActiveTargets = encounter.ActiveTargets[:0]
	encounter.ActiveTargetUnits = encounter.ActiveTargetUnits[:0]
	for _, target := range encounter.AllTargets {
		if target.IsEnabled() {
			encounter.ActiveTargets = append(encounter.ActiveTargets, target)
			encounter.ActiveTargetUnits = append(encounter.ActiveTargetUnits, &target.Unit)
		}
	}
}

// The share of its damage an area with no MaxTargets deals each of the targets it reaches: all of it
// up to 20 targets, 20 / targets past them (R-0061). With no target the division gives +Inf, which
// the min keeps at 1.
// TODO: In-game testing required: whether a target the area misses counts among the targets. The
// logs hold no miss past 20 targets (EV-0236).
func AOECapMultiplierOf(targets int) float64 {
	return min(20/float64(targets), 1)
}

func (encounter *Encounter) addActiveTarget(target *Target) {
	if !slices.Contains(encounter.AllTargets, target) {
		panic("Target was not defined during the construction phase of the encounter!")
	}

	if slices.Contains(encounter.ActiveTargets, target) {
		panic("Target is already present in active target list!")
	}

	encounter.ActiveTargets = append(encounter.ActiveTargets, target)
	encounter.ActiveTargetUnits = append(encounter.ActiveTargetUnits, &target.Unit)
}

func (encounter *Encounter) removeInactiveTarget(target *Target) {
	if idx := slices.Index(encounter.ActiveTargets, target); idx != -1 {
		encounter.ActiveTargets = removeBySwappingToBack(encounter.ActiveTargets, idx)
		encounter.ActiveTargetUnits = removeBySwappingToBack(encounter.ActiveTargetUnits, idx)
	} else {
		panic("Target is not present in active target list!")
	}
}

func (encounter *Encounter) doneIteration(sim *Simulation) {
	for _, target := range encounter.AllTargets {
		target.doneIteration(sim)
	}
}

func (encounter *Encounter) GetMetricsProto() *proto.EncounterMetrics {
	metrics := &proto.EncounterMetrics{
		Targets: make([]*proto.UnitMetrics, len(encounter.AllTargets)),
	}

	for idx, target := range encounter.AllTargets {
		metrics.Targets[idx] = target.GetMetricsProto()
		metrics.Targets[idx].PlanAdd = encounter.planAdd(target)
	}

	return metrics
}

// Target is an enemy/boss that can be the target of player attacks/spells.
type Target struct {
	Unit

	AI       TargetAI       // A preset target's scripted abilities, nil for none.
	Schedule TargetSchedule // Set by the AI that spawns and despawns the target, nil for none.

	health healthCurve

	standsAt      float64         // Its yards from the first player as it comes in, 0 beside the boss.
	side          proto.EnemySide // The side of the player on which it stands and from which it walks in.
	walkInYards   float64         // How far from its place an add spawns.
	walkInSeconds float64         // How long it then walks, 0 for run speed.
	attackFirst   bool            // Whether players leave their target for it and take it before any other enemy.

	raidDebuffsLanding PendingAction // Puts the raid's debuffs on at the time ApplyRaidDebuffsAt gave.
	raidDebuffs        []*Aura       // The target's auras with SourceExternalDebuff, gathered at their first hold or landing.
	aurasReset         bool          // Whether the target's reset has run in this iteration.
}

func NewTarget(options *proto.Target, targetIndex int32) *Target {
	unitStats := stats.Stats{}
	if options.Stats != nil {
		unitStats = stats.FromProtoArray(options.Stats)
	}

	target := &Target{
		Unit: Unit{
			Type:           EnemyUnit,
			Index:          targetIndex,
			Label:          "Target " + strconv.Itoa(int(targetIndex)+1),
			Level:          options.Level,
			MobType:        targetMobType(options),
			CreatureFamily: options.CreatureFamily,
			CreatureMana:   options.UnitClass == proto.Class_ClassPaladin,
			BleedImmune:    options.BleedImmune,
			Mounted:        options.Mounted,
			auraTracker:    newAuraTracker(),
			stats:          unitStats,
			PseudoStats:    stats.NewPseudoStats(),
			Metrics:        NewUnitMetrics(),

			StatDependencyManager: stats.NewStatDependencyManager(),
			ReactionTime:          BossGCD,
			enabled:               !options.DisabledAtStart,
		},
		standsAt: max(options.StandsAt, 0),
		side:     options.Side,
	}
	target.raidDebuffsLanding = PendingAction{Priority: ActionPriorityDOT, OnAction: target.landRaidDebuffs, consumed: true}
	defaultRaidBossLevel := int32(CharacterLevel + 3)
	target.GCD = target.NewTimer()
	target.RotationTimer = target.NewTimer()
	if target.Level == 0 {
		target.Level = defaultRaidBossLevel
	}
	// Stun immunity in EV-0088.
	target.StunImmune = target.Level >= defaultRaidBossLevel

	// Default Crit chance for NPCs depends only on their level relative to the level of their
	// player target. Any specified CritRating will be applied as an OFFSET to the default
	// level-based values, rather than as a replacement.
	target.stats[stats.PhysicalCritPercent] += UnitLevelFloat64(target.Level-CharacterLevel, 5.0, 5.2, 5.4, 5.6)
	target.addUniversalStatDependencies()

	if target.Level == 63 && options.SuppressDodge {
		// Sunwell boss Dodge Suppression. -20% dodge and -5% miss chance.
		target.PseudoStats.DodgeReduction += 0.2
		target.PseudoStats.IncreasedMissChance -= 0.05
	}

	target.PseudoStats.CanBlock = true
	target.PseudoStats.CanParry = true
	target.PseudoStats.CanCrush = options.CanCrush
	target.PseudoStats.ParryHaste = options.ParryHaste
	target.PseudoStats.InFrontOfTarget = true
	target.PseudoStats.DamageSpread = options.DamageSpread
	target.PseudoStats.CreatureMeleeDamageMod = options.CreatureMeleeDamageMod

	preset := GetPresetTargetWithID(options.Id)
	if preset != nil && preset.AI != nil {
		target.AI = preset.AI()
	}

	return target
}

func (target *Target) Reset(sim *Simulation) {
	target.Unit.reset(sim, nil)
	target.aurasReset = true
	target.CurrentTarget = target.defaultTarget

	if !target.IsEnabled() && (target.CurrentTarget != nil) {
		target.retargetOwnTarget()
	}

	target.SetGCDTimer(sim, 0)

	if target.AI != nil {
		target.AI.Reset(sim)
	}
}

func (target *Target) Enable(sim *Simulation) {
	comesIn := !target.IsEnabled()
	if comesIn {
		target.appear(sim)
		target.enabled = true
		sim.Encounter.addActiveTarget(target)
	}
	if target.defaultTarget != nil {
		target.turnTank(sim)
		target.CurrentTarget = target.defaultTarget
	}

	target.AutoAttacks.EnableAutoSwing(sim)

	// Randomize GCD and swing timings to prevent fake APL-Haste couplings.
	target.ExtendGCDUntil(sim, sim.CurrentTime+DurationFromSeconds(sim.RandomFloat("Specials Timing")*BossGCD.Seconds()))
	target.AutoAttacks.RandomizeMeleeTiming(sim)

	if comesIn {
		sim.Encounter.returnStrandedRaid(sim)
		if sim.Encounter.spread {
			for _, unit := range sim.Raid.AllUnits {
				if unit.CurrentTarget == &target.Unit { // One who stayed on it while it was away.
					unit.startChase(sim)
				}
			}
			sim.scheduleRangeEdge() // Its walk in started before it was up.
		}
	}
}

// Turns the target's tank to it. A tank leaves its target only for what it can hit, or once he is back from a planned move.
func (target *Target) turnTank(sim *Simulation) {
	if tank := target.defaultTarget; !sim.Encounter.spread || tank.inReach(&target.Unit) {
		tank.SetCurrentTarget(sim, &target.Unit)
	} else {
		tank.missedAdds = append(tank.missedAdds, &target.Unit)
	}
}

func (target *Target) Disable(sim *Simulation, expireAuras bool) {
	if !target.IsEnabled() {
		return
	}

	// A hardcast still running would land at its end, after the target has gone. The interrupt comes
	// before the GCD stops, since it sets the GCD again.
	target.Interrupt(sim)
	target.CancelGCDTimer(sim)
	target.AutoAttacks.CancelAutoSwing(sim)

	// A channel on the target ends with no further tick, before the expiry below could land one. A ground
	// channel lives on its caster and runs on. While the sim resets, the raid still holds the last
	// iteration's state: the target only starts the iteration disabled, and the pull moves the raid off it.
	if !sim.isResetting {
		for _, unit := range sim.Raid.AllUnits {
			if channel := unit.ChanneledDot; channel != nil && channel.Unit == &target.Unit {
				channel.stopTicking(sim)
				channel.Deactivate(sim)
			}
			unit.energyBar.dropComboPointsOn(sim, &target.Unit)
		}
	}

	target.enabled = false
	sim.Encounter.removeInactiveTarget(target)

	if expireAuras {
		target.auraTracker.expireAll(sim)
	}

	target.CurrentTarget = nil
	sim.Encounter.moveRaidOffTarget(sim, target)
	target.halt(sim)
}

// Points the unit this target attacks at the next active target, or leaves it on this one when none
// is left, and clears this target's own target.
func (target *Target) retargetOwnTarget() {
	if next := target.NextActiveTarget(); next != nil {
		target.CurrentTarget.CurrentTarget = &next.Unit
	}
	target.CurrentTarget = nil
}

// Switches the unit's target mid-fight. A target at another distance can bring the auto attacks into or out of range, as
// a walk does. A switch that does neither leaves them as they are, stopped ones included.
func (unit *Unit) SetCurrentTarget(sim *Simulation, target *Unit) {
	aa := &unit.AutoAttacks
	melee, ranged := aa.mh.IsInRange(), aa.ranged.IsInRange()
	if unit.CurrentTarget != target {
		unit.CurrentTarget = target
		unit.logTarget(sim)
	}
	if aa.mh.IsInRange() != melee || aa.ranged.IsInRange() != ranged {
		aa.updateRange(sim)
	}
	if target != nil && !target.IsEnabled() {
		sim.Encounter.strand(sim, unit, melee, ranged)
	} else if len(sim.Encounter.strandedSwings) > 0 {
		sim.Encounter.takeUpSwings(sim, unit)
	}
	sim.scheduleRangeEdge()
	unit.startChase(sim)
}

// The results page's movement view reads the player's target from this line, so keep its words.
func (unit *Unit) logTarget(sim *Simulation) {
	if sim.Log != nil && unit.CurrentTarget != nil {
		unit.Log(sim, "Targets %s", unit.CurrentTarget.Label)
	}
}

// A swing a raid unit had running when its last target went away, or one that only waited for the target's range.
type strandedSwing struct {
	unit   *Unit
	melee  bool
	ranged bool
}

// Moves every raid unit on the disabled target to its next active target (nextTargetFor) and has its rotation
// look again, since what it waited on is gone. With none left, the unit keeps the disabled target, so its target
// is never nil, and its auto attacks stop until a target comes.
func (encounter *Encounter) moveRaidOffTarget(sim *Simulation, target *Target) {
	for _, unit := range sim.Raid.AllUnits {
		if unit.CurrentTarget != &target.Unit {
			continue
		}
		if next := encounter.nextTargetFor(unit); next != nil {
			unit.SetCurrentTarget(sim, &next.Unit)
			unit.choseTarget = false
			wakeRotation(sim, unit)
			continue
		}
		encounter.strand(sim, unit, unit.AutoAttacks.mh.IsInRange(), unit.AutoAttacks.ranged.IsInRange())
	}
}

// Stops the auto attacks of a unit on a target that is down, until a target comes or the unit turns to one that is up.
// One out of the last target's range only waited for it, and one stopped in range stays stopped.
func (encounter *Encounter) strand(sim *Simulation, unit *Unit, inMelee, inShot bool) {
	aa := &unit.AutoAttacks
	swing := strandedSwing{
		unit:   unit,
		melee:  aa.mh.enabled || aa.oh.enabled || aa.AutoSwingMelee && !inMelee,
		ranged: aa.ranged.enabled || aa.AutoSwingRanged && !inShot,
	}
	if swing.melee || swing.ranged {
		encounter.strandedSwings = append(encounter.strandedSwings, swing)
		aa.CancelAutoSwing(sim)
	}
}

// Starts the auto attacks again that strand stopped, now that the unit is on a target that is up.
func (encounter *Encounter) takeUpSwings(sim *Simulation, unit *Unit) {
	encounter.strandedSwings = slices.DeleteFunc(encounter.strandedSwings, func(swing strandedSwing) bool {
		if swing.unit == unit {
			swing.takeUp(sim)
		}
		return swing.unit == unit
	})
}

// Starts what reaches the target. The step that brings one into range starts the rest (updateRange).
func (swing strandedSwing) takeUp(sim *Simulation) {
	aa := &swing.unit.AutoAttacks
	if aa.waitsForTarget() {
		return // The rotation has turned to one that is down since, for which strand holds a record of its own.
	}
	if swing.melee && aa.mh.IsInRange() {
		aa.EnableMeleeSwing(sim)
	}
	if swing.ranged && aa.ranged.IsInRange() {
		aa.EnableRangedSwing(sim)
	}
}

// Runs at the pull, once the auto attacks have started: a raid unit on a target that starts disabled leaves
// it as from a Disable at 0, since a target that is never enabled is never disabled either.
func (encounter *Encounter) moveRaidOffDisabledTargets(sim *Simulation) {
	for _, target := range encounter.AllTargets {
		if !target.IsEnabled() {
			encounter.moveRaidOffTarget(sim, target)
		}
	}
}

// Brings back the raid units a disabled target stranded once a target is active again: a unit on a
// disabled enemy moves to its next active target (nextTargetFor), the auto attacks moveRaidOffTarget stopped start
// again, and each of these units looks at its rotation again. A unit that also attacks at range does not run after a
// target, so it leaves one out of its reach once another is up that is in it. A unit whose last target went away goes to the one
// it goes back to (homeOf) once that is up. It finishes a wave's add first, while a target of the encounter's own can live as
// long as the fight. A switch of its rotation's own stands, and a tank stays on a target of the encounter's own that is his.
func (encounter *Encounter) returnStrandedRaid(sim *Simulation) {
	// A rotation woken here may record fresh swings or run this again, so the swings move into the scratch
	// slice, which this call holds until it is done, and a nested call works on its own copy.
	swings := append(encounter.strandedScratch[:0], encounter.strandedSwings...)
	encounter.strandedScratch = nil
	encounter.strandedSwings = encounter.strandedSwings[:0]
	for _, unit := range sim.Raid.AllUnits {
		current := unit.CurrentTarget
		if current == nil || current.Type != EnemyUnit {
			continue
		}
		tooFar := encounter.tooFar(unit)
		home := encounter.homeOf(unit)
		on := encounter.AllTargets[current.Index]
		goesBack := home != nil && !unit.choseTarget && on != home && encounter.isOwn(on) && on.defaultTarget != unit
		if current.IsEnabled() && !tooFar && !goesBack {
			continue
		}
		next := &encounter.nextTargetFor(unit).Unit
		if tooFar && !unit.inReach(next) {
			continue
		}
		if goesBack {
			next = &home.Unit
		}
		unit.SetCurrentTarget(sim, next)
		unit.choseTarget = false
		if !slices.ContainsFunc(swings, func(swing strandedSwing) bool { return swing.unit == unit }) {
			wakeRotation(sim, unit)
		}
	}
	for _, swing := range swings {
		if !swing.unit.IsEnabled() {
			continue
		}
		swing.takeUp(sim)
		wakeRotation(sim, swing.unit)
	}
	encounter.strandedScratch = swings[:0]
}

func wakeRotation(sim *Simulation, unit *Unit) {
	if unit.IsEnabled() && !sim.Options.Interactive {
		unit.ReactToEvent(sim, false, true)
	}
}

// The first enabled target after this one in index order, wrapping around and ending on this one, or nil
// when no target is enabled.
func (target *Target) NextActiveTarget() *Target {
	count := target.Env.TotalTargetCount()
	for step := int32(1); step <= count; step++ {
		if next := target.Env.GetTargetByIndex((target.Index + step) % count); next.IsEnabled() {
			return next
		}
	}
	return nil
}

// The first enabled target before this one in index order, wrapping around and ending on this one, or nil
// when no target is enabled.
func (target *Target) PreviousActiveTarget() *Target {
	count := target.Env.TotalTargetCount()
	for step := int32(1); step <= count; step++ {
		if prev := target.Env.GetTargetByIndex((target.Index - step + count) % count); prev.IsEnabled() {
			return prev
		}
	}
	return nil
}

func (target *Target) GetMetricsProto() *proto.UnitMetrics {
	metrics := target.Metrics.ToProto()
	metrics.Name = target.Label
	metrics.UnitIndex = target.UnitIndex
	metrics.Auras = target.auraTracker.GetMetricsProto()
	return metrics
}

type DynamicDamageDoneByCaster func(sim *Simulation, spell *Spell, attackTable *AttackTable) float64
type DynamicThreatDoneByCaster DynamicDamageDoneByCaster

// The crit chance, in percentage points, a target-side aura adds to one of its caster's spells.
type DynamicCritChanceByCaster func(spell *Spell) float64

// Holds cached values for outcome/damage calculations, for a specific attacker+defender pair.
// These are updated dynamically when attacker or defender stats change.
type AttackTable struct {
	Attacker *Unit
	Defender *Unit

	BaseSpellMissChance float64
	BaseCrushChance     float64

	AuraCritSuppression float64 // The most of the attacker's crit beyond base and Agility crit that a defender 3 or more levels above takes off.

	MH     AttackTableHand
	OH     AttackTableHand
	Ranged AttackTableHand

	// Raised only by A_MOD_CRIT_PERCENT_VERSUS effects. The game files state one only on Humanoid Slaying
	// 19151, which no class learns. A_MOD_DAMAGE_DONE_VERSUS effects raise damage alone.
	CritMultiplier float64

	DamageDealtMultiplier       float64 // attacker buff, applied in applyAttackerModifiers()
	DamageTakenMultiplier       float64 // defender debuff, applied in applyTargetModifiers()
	HealingDealtMultiplier      float64
	IgnoreArmor                 bool    // Ignore defender's armor for specifically this attacker's attacks
	ArmorIgnoreFactor           float64 // Percentage of armor to ignore for this attacker's attacks
	BonusSpellCritPercent       float64 // Analagous to Defender.PseudoStats.BonusSpellCritPercentTaken, but only for this attacker specifically
	BonusCritPercent            float64 // The crit chance the defender's auras add to every attack of this attacker alone, as A_MOD_CRIT_CHANCE_FOR_CASTER does.
	RangedDamageTakenMultiplier float64
	// This is for "Apply Aura: Mod Damage Done By Caster" effects.
	// If set, the damage taken multiplier is multiplied by the callbacks result.
	DamageDoneByCasterMultiplier DynamicDamageDoneByCaster

	VersusStats stats.Stats // The attacker's stats against the defender's mob type.

	// When you need more then 1 active, default to using the above one
	// Used with EnableDamageDoneByCaster/DisableDamageDoneByCaster
	DamageDoneByCasterExtraMultiplier []DynamicDamageDoneByCaster

	// The crit chance target-side auras add to this attacker's spells alone, indexed the way
	// DamageDoneByCasterExtraMultiplier is.
	// Used with EnableCritChanceByCaster/DisableCritChanceByCaster
	CritChanceByCasterBonus []DynamicCritChanceByCaster

	versusCritChances []*versusCritChance // The sources of BonusCritPercent the defender's mob type or family grants, for the combat log.
}

func NewAttackTable(attacker *Unit, defender *Unit) *AttackTable {
	table := &AttackTable{
		Attacker: attacker,
		Defender: defender,

		CritMultiplier:              1,
		DamageDealtMultiplier:       1,
		DamageTakenMultiplier:       1,
		RangedDamageTakenMultiplier: 1,
		HealingDealtMultiplier:      1,
	}

	if defender.Type == EnemyUnit {
		levelDiff := combatLevelDiff(attacker, defender)

		table.BaseSpellMissChance = spellMissChance(levelDiff)
		// No aura crit suppression applies against targets 1 or 2 levels above (EV-0090).
		if levelDiff >= 3 {
			table.AuraCritSuppression = 0.018
		}

		table.setWeapons(nil, nil, nil)
	} else {
		levelDiff := combatLevelDiff(defender, attacker)
		levelDelta := -0.002 * float64(levelDiff)

		table.BaseSpellMissChance = spellMissChance(-levelDiff)
		table.BaseCrushChance = TernaryFloat64(levelDiff >= 3, 0.15, 0)

		table.MH = AttackTableHand{
			BaseMissChance:      0.05 + levelDelta,
			BaseDodgeChance:     levelDelta,
			BaseParryChance:     0.05 + levelDelta,
			BaseBlockChance:     0.05 + levelDelta,
			BaseSpellMissChance: table.BaseSpellMissChance,
		}
		table.OH = table.MH
		table.Ranged = table.MH
	}

	return table
}

func combatLevelDiff(attacker *Unit, defender *Unit) int32 {
	return min(defender.Level-attacker.Level, 3)
}

// The level-based spell miss for the defender's level minus the attacker's: 4% at equal level, one point
// per level either side, 0% at -4 and below, and 17% at +3 and above.
func spellMissChance(levelDiff int32) float64 {
	if levelDiff >= 3 {
		return 0.17
	}
	return max(0, 0.04+0.01*float64(levelDiff))
}

// The parts of an attack table that depend on the weapon skill of the attacking hand.
type AttackTableHand struct {
	BaseMissChance       float64
	BaseDodgeChance      float64
	BaseParryChance      float64
	BaseBlockChance      float64
	BaseGlanceChance     float64
	GlanceMultiplierMin  float64
	GlanceMultiplierMax  float64
	MeleeCritSuppression float64
	BaseSpellMissChance  float64 // The spell table's miss with the level difference taken from the hand's skill.
}

func newAttackTableHand(attacker *Unit, defender *Unit, weapon *Item, slot proto.ItemSlot) AttackTableHand {
	levelDiff := combatLevelDiff(attacker, defender)
	bonus := GetWeaponSkill(attacker, weapon, slot)
	skillDiff := float64(levelDiff*5) - bonus
	// Parry, glance chance and crit suppression count skill only up to the level-based maximum.
	baseSkillDiff := float64(levelDiff*5) - min(bonus, 0)
	// The spell table's level difference, capped at +3, less skill above the level-based maximum / 5,
	// truncated toward zero.
	skillLevelDiff := int32(float64(levelDiff) - bonus/5)

	hand := AttackTableHand{
		BaseDodgeChance:     0.05 + skillDiff*0.001,
		BaseBlockChance:     min(0.05, 0.05+skillDiff*0.001),
		BaseGlanceChance:    Clamp(0.1+baseSkillDiff*0.02, 0, 1),
		GlanceMultiplierMin: Clamp(1.3-0.05*skillDiff, 0.01, 0.91),
		GlanceMultiplierMax: Clamp(1.2-0.03*skillDiff, 0.2, 0.99),
		BaseSpellMissChance: spellMissChance(skillLevelDiff),
	}
	if skillDiff > 10 {
		hand.BaseMissChance = 0.05 + skillDiff*0.002
	} else {
		hand.BaseMissChance = 0.05 + skillDiff*0.001
	}
	if baseSkillDiff > 10 {
		hand.BaseParryChance = 0.05 + baseSkillDiff*0.006
	} else {
		hand.BaseParryChance = 0.05 + baseSkillDiff*0.001
	}
	if baseSkillDiff > 0 {
		hand.MeleeCritSuppression = baseSkillDiff * 0.002
	} else {
		hand.MeleeCritSuppression = baseSkillDiff * 0.0004
	}
	return hand
}

// Recomputes the hand entries against an enemy defender from the weapons in each hand.
func (at *AttackTable) setWeapons(mh *Item, oh *Item, ranged *Item) {
	at.MH = newAttackTableHand(at.Attacker, at.Defender, mh, proto.ItemSlot_ItemSlotMainHand)
	at.OH = newAttackTableHand(at.Attacker, at.Defender, oh, proto.ItemSlot_ItemSlotOffHand)
	at.Ranged = newAttackTableHand(at.Attacker, at.Defender, ranged, proto.ItemSlot_ItemSlotRanged)
}

// Hand returns the entry of the hand the spell attacks with.
func (at *AttackTable) Hand(spell *Spell) *AttackTableHand {
	if spell.ProcMask.Matches(ProcMaskRanged) {
		return &at.Ranged
	}
	if spell.ProcMask.Matches(ProcMaskMeleeOH) && !spell.ProcMask.Matches(ProcMaskMeleeMH) {
		return &at.OH
	}
	return &at.MH
}

// Puts a handler in slot index of one of an attack table's caster slices, which is made maxIndex long
// on first use.
func setCasterSlot[T any](slots *[]T, index int, maxIndex int, handler T) {
	if *slots == nil {
		*slots = make([]T, maxIndex)
	}
	(*slots)[index] = handler
}

func EnableDamageDoneByCaster(index int, maxIndex int, attackTable *AttackTable, handler DynamicDamageDoneByCaster) {
	setCasterSlot(&attackTable.DamageDoneByCasterExtraMultiplier, index, maxIndex, handler)
}

func DisableDamageDoneByCaster(index int, attackTable *AttackTable) {
	attackTable.DamageDoneByCasterExtraMultiplier[index] = nil
}

func EnableCritChanceByCaster(index int, maxIndex int, attackTable *AttackTable, handler DynamicCritChanceByCaster) {
	setCasterSlot(&attackTable.CritChanceByCasterBonus, index, maxIndex, handler)
}

func DisableCritChanceByCaster(index int, attackTable *AttackTable) {
	attackTable.CritChanceByCasterBonus[index] = nil
}

// The percentage points of crit chance the handlers add to the spell.
func (attackTable *AttackTable) critChanceByCaster(spell *Spell) float64 {
	bonus := 0.0
	for _, handler := range attackTable.CritChanceByCasterBonus {
		if handler != nil {
			bonus += handler(spell)
		}
	}
	return bonus
}
