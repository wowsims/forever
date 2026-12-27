package core

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

const numDamageAmpTypes = int(proto.DamageAmpType_DamageAmpTypeTargetDebuff) + 1

// Runs an encounter plan's timeline each iteration: the boss's health, the targets' downtimes, the add waves
// and the lanes in plan_moves.go, plan_amps.go, plan_boss_abilities.go, plan_tank_swaps.go and plan_enemy_moves.go. Every time on
// the timeline is a fraction of the rolled fight duration, and every jitter is rolled at reset from the sim's plan
// rand, in lane order (downtimes, boss health, waves, moves, amps, boss abilities, tank swaps, enemy moves), index order inside
// a lane and occurrence order inside an event, so the timeline does not move with gear. An add's lifetime is rolled at its
// spawn. A sim without a plan has none.
type encounterPlan struct {
	config              *proto.EncounterPlan
	numEncounterTargets int      // The encounter's own targets, which come before every wave's pool.
	constructNotes      []string // What construction dropped from the plan, logged at each reset, since no log exists before.

	bossKnots  []HealthKnot
	downtimes  []*planDowntime
	waves      []*planWave
	tankSwaps  []*planTankSwap
	enemyMoves []*planEnemyMove
	targets    []planTargetState // Indexed by Target.Index, over every target of the encounter.

	arrivalHandlers []func(sim *Simulation, enemy *Unit)

	// Filled by registerLanes, once the raid is initialized.
	bossAbilities []*planBossAbility
	moves         []*planMove
	damageAmps    []*planAmp
	ampAuras      []*planAmpAura

	walks []*MovementAction // Per raid player: the latest run a plan's move started, which an avoidable area tick reads.
}

// A target's downtimes are a union: it is down while any of them runs, and comes back when the last one ends,
// only if it was active when the first one took it down.
type planTargetState struct {
	wave              *planWave     // The wave whose pool holds the target, nil for the encounter's own targets.
	addIndex          int32         // The index in the wave's adds of the add the target spawns as.
	nextActiveAt      time.Duration // While downtimes hold the target: the latest end among them, or NeverExpires when it does not come back.
	activeDowntimes   int
	clearingDowntimes int           // The running downtimes that clear the target's debuffs. The raid's come back as the last one ends.
	latestEnd         time.Duration // The latest end among the running downtimes, NeverExpires for one that lasts the fight.
	backAfterDown     bool          // Whether the last downtime's end brings the target back.
	diesAt            time.Duration // The despawn of the add's current life.
	deathAction       PendingAction
	swapsTanks        bool     // Whether a tank swap decides whom the target attacks.
	swapTanks         [2]*Unit // With a tank swap: the tank the target attacks, then the one a window sends its attacks to, nil for one the sim does not model.
	swapWindows       int      // The tank swap windows running on the target.
}

type planDowntime struct {
	config *proto.PlanDowntime
	target *Target // nil when the index is not one of the encounter's own targets.
	start  time.Duration
	end    time.Duration
	down   bool // Whether the downtime has started this iteration.
	action PendingAction
}

// The order of the plan's events at one instant, the first one first. All of them come before the end of a walk and the
// rotations.
const (
	planTankSwapPriority  = ActionPriorityDOT + 2 // Both edges of a tank swap's window.
	planStartPriority     = ActionPriorityDOT + 1 // So a downtime or window that starts as another ends keeps its effect up, and a death frees its target before a spawn.
	planEndPriority       = ActionPriorityDOT     // Spawns and both edges of a damage amp too.
	planBossMovePriority  = ActionPriorityDOT - 1 // He sets off before an enemy that is sent to him.
	planEnemyMovePriority = ActionPriorityDOT - 2 // After the spawns and the ends of downtimes.
)

// An event's occurrences this iteration, run in time order by one action.
type planOccurrences struct {
	fractions []float64 // As rolled, of which times holds those the event keeps.
	times     []time.Duration
	next      int // The occurrence still to come.
	action    PendingAction
}

func newPlanOccurrences(count int, priority ActionPriority, onAction func(*Simulation)) planOccurrences {
	return planOccurrences{
		fractions: make([]float64, 0, count),
		times:     make([]time.Duration, 0, count),
		action:    PendingAction{Priority: priority, OnAction: onAction},
	}
}

// Rolls the iteration's fractions, leaving the event to fill times and queue the first.
func (occurrences *planOccurrences) roll(sim *Simulation, start *proto.PlanTime, repeat *proto.PlanRepeat) {
	occurrences.next = 0
	occurrences.times = occurrences.times[:0]
	occurrences.fractions = rollOccurrences(sim, start, repeat, occurrences.fractions)
}

// Rolls the iteration's occurrences, keeps those inside the fight and queues the first.
func (occurrences *planOccurrences) schedule(sim *Simulation, start *proto.PlanTime, repeat *proto.PlanRepeat) {
	occurrences.roll(sim, start, repeat)
	for _, fraction := range occurrences.fractions {
		if at := planTime(sim, fraction); at < sim.Duration {
			occurrences.times = append(occurrences.times, at)
		}
	}
	occurrences.queueFirst(sim)
}

func (occurrences *planOccurrences) queueFirst(sim *Simulation) {
	if len(occurrences.times) > 0 {
		occurrences.action.NextActionAt = occurrences.times[0]
		sim.AddPendingAction(&occurrences.action)
	}
}

// Steps past the occurrence that is running and queues the one after it.
func (occurrences *planOccurrences) advance(sim *Simulation) {
	occurrences.next++
	if occurrences.next < len(occurrences.times) {
		occurrences.action.NextActionAt = occurrences.times[occurrences.next]
		sim.AddPendingAction(&occurrences.action)
	}
}

// The occurrence still to come, or NeverExpires.
func (occurrences *planOccurrences) nextAt() time.Duration {
	if occurrences.next < len(occurrences.times) {
		return occurrences.times[occurrences.next]
	}
	return NeverExpires
}

// Occurrences that open a window each, all of one length, whose ends come in the same order from an action of their own.
type planWindows struct {
	planOccurrences
	ends      []time.Duration
	nextEnd   int
	endAction PendingAction
}

func newPlanWindows(count int, startPriority, endPriority ActionPriority, onStart, onEnd func(*Simulation)) planWindows {
	return planWindows{
		planOccurrences: newPlanOccurrences(count, startPriority, onStart),
		ends:            make([]time.Duration, 0, count),
		endAction:       PendingAction{Priority: endPriority, OnAction: onEnd},
	}
}

// Rolls the iteration's windows, one roll of the end giving each its length, keeps those that start inside the fight and
// queues the first. False with none when the end rolled comes by the first start.
func (windows *planWindows) scheduleWindows(sim *Simulation, start, end *proto.PlanTime, repeat *proto.PlanRepeat) bool {
	windows.nextEnd, windows.ends = 0, windows.ends[:0]
	windows.roll(sim, start, repeat)
	length := rollPlanTime(sim, end) - windows.fractions[0]
	if length <= 0 {
		return false
	}
	for _, fraction := range windows.fractions {
		if at := planTime(sim, fraction); at < sim.Duration {
			windows.times = append(windows.times, at)
			windows.ends = append(windows.ends, planTime(sim, fraction+length))
		}
	}
	windows.queueFirst(sim)
	return true
}

// Steps past the window that starts now, whose index it returns, and queues the next start and the next end.
func (windows *planWindows) open(sim *Simulation) int {
	window := windows.next
	windows.advance(sim)
	if windows.nextEnd == window {
		windows.queueEnd(sim)
	}
	return window
}

// Steps past the window that ends now, whose index it returns, and queues the end of the one after it once that is open.
func (windows *planWindows) close(sim *Simulation) int {
	window := windows.nextEnd
	windows.nextEnd++
	if windows.nextEnd < windows.next {
		windows.queueEnd(sim)
	}
	return window
}

// An end at or after the fight's end never comes.
func (windows *planWindows) queueEnd(sim *Simulation) {
	if end := windows.ends[windows.nextEnd]; end < sim.Duration {
		windows.endAction.NextActionAt = end
		sim.AddPendingAction(&windows.endAction)
	}
}

// An add wave, whose pool holds, for each of its adds, the most lives of that add alive at once, each built from
// the add's own template. Each spawn takes, for each add, the free slot of that add with the lowest index. A
// template TankIndex makes Enable pull that tank onto every add spawned from it.
type planWave struct {
	plan        *encounterPlan
	index       int
	config      *proto.AddWave
	pool        []*Target // perAdd slots for each add in turn, so add i holds pool[i*perAdd:(i+1)*perAdd].
	perAdd      int
	adds        []int32         // The index in config.Adds of add i, which skips the adds without a target.
	knots       [4]HealthKnot   // An add's health over its life, from the wave's execute proportions.
	occurrences planOccurrences // This iteration's spawns.
	free        []*Target       // The slots a spawn takes, one per add.
}

// The plan of the encounter, with every wave's targets appended to the encounter, or nil when the plan
// has no event in any lane. Only NewEncounter may call it, after its own targets.
func newEncounterPlan(encounter *Encounter, config *proto.EncounterPlan) *encounterPlan {
	if config == nil || (len(config.Downtimes) == 0 && len(config.BossHealth) == 0 && len(config.AddWaves) == 0 &&
		len(config.Moves) == 0 && len(config.DamageAmps) == 0 && len(config.BossAbilities) == 0 && len(config.TankSwaps) == 0 && len(config.EnemyMoves) == 0) {
		return nil
	}

	plan := &encounterPlan{
		config:              config,
		numEncounterTargets: len(encounter.AllTargets),
	}

	plan.bossKnots = plan.bossHealthKnots(config.BossHealth)

	for _, config := range config.Downtimes {
		downtime := &planDowntime{config: config, target: plan.ownTarget(encounter, config.TargetIndex)}
		if downtime.target == nil {
			plan.note("downtime %d names target %d, which the encounter does not have; skipped.", len(plan.downtimes)+1, config.TargetIndex)
		}
		downtime.action = PendingAction{
			OnAction: func(sim *Simulation) { sim.Encounter.plan.runDowntime(sim, downtime) },
		}
		plan.downtimes = append(plan.downtimes, downtime)
	}

	for index, config := range config.AddWaves {
		plan.waves = append(plan.waves, plan.newPlanWave(encounter, index, config))
	}

	plan.targets = make([]planTargetState, len(encounter.AllTargets))
	for _, wave := range plan.waves {
		for slot, target := range wave.pool {
			state := &plan.targets[target.Index]
			state.wave = wave
			state.addIndex = wave.adds[slot/wave.perAdd]
			state.deathAction = PendingAction{
				Priority: planStartPriority,
				OnAction: func(sim *Simulation) { wave.despawn(sim, target) },
			}
		}
	}

	plan.newTankSwaps(encounter)
	plan.newEnemyMoves(encounter)

	return plan
}

func (plan *encounterPlan) note(format string, vals ...any) {
	plan.constructNotes = append(plan.constructNotes, fmt.Sprintf(format, vals...))
}

// The encounter's own target of the index, nil for an index it does not have.
func (plan *encounterPlan) ownTarget(encounter *Encounter, index int32) *Target {
	if index < 0 || int(index) >= plan.numEncounterTargets {
		return nil
	}
	return encounter.AllTargets[index]
}

func planEventName(name string, index int) string {
	return cmp.Or(name, strconv.Itoa(index+1))
}

// The wave with its targets appended to the encounter, none for a wave that skips.
func (plan *encounterPlan) newPlanWave(encounter *Encounter, index int, config *proto.AddWave) *planWave {
	wave := &planWave{plan: plan, index: index, config: config}
	p20 := Clamp(config.ExecuteProportion_20, 0, 1)
	p35 := max(Clamp(config.ExecuteProportion_35, 0, 1), p20)
	wave.knots = [4]HealthKnot{{At: 0, Percent: 100}, {At: 1 - p35, Percent: 35}, {At: 1 - p20, Percent: 20}, {At: 1, Percent: 0}}
	occurrences := maxOccurrences(config.GetSpawn(), config.Repeat)
	wave.occurrences = newPlanOccurrences(occurrences, planEndPriority, wave.spawn)
	if skip := wave.skipReason(); skip != "" {
		plan.note("wave %s %s; skipped.", wave.name(), skip)
		return wave
	}

	templates := make([]*proto.Target, 0, len(config.Adds))
	for addIndex, template := range config.Adds {
		if template == nil {
			plan.note("wave %s add %d has no target; skipped.", wave.name(), addIndex+1)
			continue
		}
		templates = append(templates, template)
		wave.adds = append(wave.adds, int32(addIndex))
	}
	if len(templates) == 0 {
		return wave
	}

	// The cap splits evenly, so every add keeps the same number of slots.
	wave.perAdd = maxConcurrentOccurrences(config, occurrences)
	if len(templates)*wave.perAdd > MaxPlanWaveTargets {
		wave.perAdd = MaxPlanWaveTargets / len(templates)
		plan.note("wave %s holds at most %d adds at once.", wave.name(), len(templates)*wave.perAdd)
	}
	for _, template := range templates {
		wave.pool = append(wave.pool, encounter.allocatePoolTargets(template, wave.perAdd)...)
	}
	for _, target := range wave.pool {
		if target.standsAt == 0 {
			target.standsAt, target.side = max(config.StandsAt, 0), config.Side
		}
		target.walkInYards, target.walkInSeconds = max(config.WalkInYards, 0), max(config.WalkInSeconds, 0)
		target.attackFirst = config.AttackFirst
	}
	wave.free = make([]*Target, 0, len(templates))
	return wave
}

// Builds the boss abilities, moves and damage amps, which need the initialized raid: a target's swing and the
// players' pets exist only then.
func (plan *encounterPlan) registerLanes(env *Environment) {
	if plan == nil {
		return
	}
	plan.registerBossAbilities(&env.Encounter)
	plan.registerMoves(env)
	plan.registerAmps(env)
}

// The boss's curve from the keyframes in time order, each one's time clamped into the fight, its health into
// 0 to 100 and to at most the keyframe's before it, since health only falls. The boss starts at full health
// and dies at the fight's end: a first keyframe after the pull gets (0, 100) before it, and a last one before
// the end still above 0 gets (1, 0) after it. Past the most knots a curve holds, the first ones that fit are
// kept.
func (plan *encounterPlan) bossHealthKnots(keyframes []*proto.HealthKeyframe) []HealthKnot {
	if len(keyframes) == 0 {
		return nil
	}
	knots := make([]HealthKnot, 0, len(keyframes)+2)
	clamped := false
	for _, keyframe := range keyframes {
		knot := HealthKnot{At: Clamp(keyframe.At, 0, 1), Percent: Clamp(keyframe.HealthPercent, 0, 100)}
		clamped = clamped || knot.At != keyframe.At || knot.Percent != keyframe.HealthPercent
		knots = append(knots, knot)
	}
	slices.SortStableFunc(knots, func(a, b HealthKnot) int { return cmp.Compare(a.At, b.At) })
	for i := 1; i < len(knots); i++ {
		if knots[i].Percent > knots[i-1].Percent {
			knots[i].Percent = knots[i-1].Percent
			clamped = true
		}
	}
	if clamped {
		plan.note("boss health keyframes outside the fight, outside 0 to 100 or rising are clamped.")
	}
	if knots[0].At > 0 {
		knots = slices.Insert(knots, 0, HealthKnot{At: 0, Percent: 100})
	}
	if last := knots[len(knots)-1]; last.At < 1 && last.Percent > 0 {
		knots = append(knots, HealthKnot{At: 1, Percent: 0})
	}
	if len(knots) > MaxHealthKnots {
		plan.note("the boss health curve holds %d knots, %d given; the first %d are kept.", MaxHealthKnots, len(knots), MaxHealthKnots)
		knots = knots[:MaxHealthKnots]
	}
	return knots
}

// The most occurrences an event with the repeat has in one iteration: the first and count repeats, or with a
// count of 0 every repeat whose time before its jitter is inside the fight at the earliest first time.
func maxOccurrences(start *proto.PlanTime, repeat *proto.PlanRepeat) int {
	if repeat.GetInterval() <= 0 {
		return 1
	}
	if repeat.Count > 0 {
		return min(int(repeat.Count)+1, MaxPlanOccurrences)
	}
	repeats := (1 - (start.GetAt() - max(start.GetJitter(), 0))) / repeat.Interval
	return int(Clamp(repeats, 0, MaxPlanOccurrences-1)) + 1
}

// The most lives of a wave alive at once, with every jitter at its worst: a life lasts the lifetime and its jitter,
// and two spawns are at least the interval less twice the repeat jitter apart.
func maxConcurrentOccurrences(config *proto.AddWave, occurrences int) int {
	if occurrences <= 1 {
		return 1
	}
	spacing := config.Repeat.Interval - 2*max(config.Repeat.Jitter, 0)
	if spacing <= 0 {
		return occurrences
	}
	alive := (max(config.Lifetime, 0) + max(config.LifetimeJitter, 0) + 2*max(config.GetSpawn().GetJitter(), 0)) / spacing
	return min(int(alive)+1, occurrences)
}

func planRandSeed(rseed int64) int64 {
	return makeTestRandSeed(rseed, "Encounter Plan")
}

// A fraction of the fight moved by up to jitter either way, drawn from the plan rand. No draw without jitter.
func rollPlanJitter(sim *Simulation, at float64, jitter float64) float64 {
	if jitter <= 0 {
		return at
	}
	return at + jitter*(2*sim.planRand.NextFloat64()-1)
}

func rollPlanTime(sim *Simulation, at *proto.PlanTime) float64 {
	return rollPlanJitter(sim, at.GetAt(), at.GetJitter())
}

// The time of a fraction of the fight, clamped into the fight.
func planTime(sim *Simulation, fraction float64) time.Duration {
	return time.Duration(Clamp(fraction, 0, 1) * float64(sim.Duration))
}

// Rolls the occurrences of an event first at start: repeat k lands at the first occurrence plus k intervals,
// moved by its own jitter. Count repeats follow the first, or with a count of 0 every repeat whose time before
// its jitter is inside the fight. The fractions go into dst[:0] in time order, up to dst's capacity. Size dst
// with maxOccurrences.
func rollOccurrences(sim *Simulation, start *proto.PlanTime, repeat *proto.PlanRepeat, dst []float64) []float64 {
	first := rollPlanTime(sim, start)
	dst = append(dst[:0], first)
	if interval := repeat.GetInterval(); interval > 0 {
		for k := 1; len(dst) < cap(dst); k++ {
			at := first + float64(k)*interval
			if (repeat.Count > 0 && k > int(repeat.Count)) || (repeat.Count <= 0 && at > 1) {
				break
			}
			dst = append(dst, rollPlanJitter(sim, at, repeat.Jitter))
		}
	}
	slices.Sort(dst)
	return dst
}

// Holds the raid's debuffs off every wave's pool before the targets reset, so each pool target's reset leaves them
// off until a spawn lands them.
func (plan *encounterPlan) holdAddRaidDebuffs(sim *Simulation) {
	if plan == nil {
		return
	}
	for _, wave := range plan.waves {
		for _, target := range wave.pool {
			target.DisableRaidDebuffs(sim)
		}
	}
}

// Sets the encounter back to the plan's start, after the targets reset and before the raid does: every
// encounter target enabled unless it starts disabled, every wave's pool disabled at full health, the boss on
// its health curve, and each lane's events rolled and scheduled. Events at the pull run once the pull has
// started, so a target gone at 0 takes the raid's swings with it.
func (plan *encounterPlan) reset(sim *Simulation) {
	if plan == nil {
		return
	}
	encounter := &sim.Encounter
	if sim.Log != nil {
		for _, note := range plan.constructNotes {
			sim.Log("Encounter plan: %s", note)
		}
	}

	for _, target := range encounter.AllTargets {
		state := &plan.targets[target.Index]
		state.nextActiveAt = NeverExpires
		state.activeDowntimes = 0
		state.clearingDowntimes = 0
		state.latestEnd = 0
		state.backAfterDown = false
		state.diesAt = NeverExpires
		state.swapWindows = 0

		config := encounter.targetConfigs[target.Index]
		target.enabled = state.wave == nil && (config == nil || !config.DisabledAtStart)
		target.CurrentTarget = nil
		if target.enabled {
			target.CurrentTarget = target.defaultTarget
		}
		if state.wave != nil {
			target.SetHealthCurve(sim, 0, 0, HealthKnot{At: 0, Percent: 100})
		}
	}
	encounter.resetActiveTargetOrder()

	if len(plan.bossKnots) > 0 {
		encounter.AllTargets[0].SetHealthCurve(sim, 0, sim.Duration, plan.bossKnots...)
	}

	plan.scheduleDowntimes(sim)
	plan.scheduleWaves(sim)
	plan.scheduleMoves(sim)
	plan.scheduleAmps(sim)
	plan.scheduleBossAbilities(sim)
	plan.scheduleTankSwaps(sim)
	plan.scheduleEnemyMoves(sim)
}

func (plan *encounterPlan) scheduleDowntimes(sim *Simulation) {
	for _, downtime := range plan.downtimes {
		downtime.down = false
		if downtime.target == nil {
			continue
		}
		downtime.start = planTime(sim, rollPlanTime(sim, downtime.config.Start))
		downtime.end = planTime(sim, rollPlanTime(sim, downtime.config.End))
		if downtime.start >= sim.Duration || downtime.end <= downtime.start {
			continue
		}
		downtime.action.NextActionAt = downtime.start
		downtime.action.Priority = planStartPriority
		sim.AddPendingAction(&downtime.action)
	}
}

func (plan *encounterPlan) scheduleWaves(sim *Simulation) {
	for _, wave := range plan.waves {
		if wave.pool != nil {
			wave.occurrences.schedule(sim, wave.config.Spawn, wave.config.Repeat)
		}
	}
}

// Takes the downtime's target away at its start, clearing its debuffs when the downtime says so even with the
// target already down, and at its end, once no other downtime holds the target, brings it back if it was active
// when the first of them started. The raid's debuffs a downtime cleared land again as the last running one that
// clears ends, whether or not the target is back. An end at or after the fight's end never comes.
func (plan *encounterPlan) runDowntime(sim *Simulation, downtime *planDowntime) {
	target := downtime.target
	state := &plan.targets[target.Index]
	if downtime.down {
		downtime.down = false
		state.activeDowntimes--
		back := state.activeDowntimes == 0 && state.backAfterDown
		// The results page's movement view reads this line, so keep its words.
		if sim.Log != nil {
			target.Log(sim, "Downtime ends (target back: %t).", back)
		}
		if downtime.config.ClearDebuffs {
			state.clearingDowntimes--
			if state.clearingDowntimes == 0 {
				target.ApplyRaidDebuffsAt(sim, sim.CurrentTime)
			}
		}
		if state.activeDowntimes > 0 {
			return
		}
		state.nextActiveAt = NeverExpires
		state.latestEnd = 0
		if back {
			target.Enable(sim)
			plan.reapplyBossAbilities(sim, target)
			plan.enemyArrived(sim, target)
		}
		return
	}

	downtime.down = true
	if state.activeDowntimes == 0 {
		state.backAfterDown = target.IsEnabled()
	}
	state.activeDowntimes++
	end := NeverExpires
	if downtime.end < sim.Duration {
		end = downtime.end
		downtime.action.NextActionAt = end
		downtime.action.Priority = planEndPriority
		sim.AddPendingAction(&downtime.action)
	}
	state.latestEnd = max(state.latestEnd, end)
	state.nextActiveAt = NeverExpires
	if state.backAfterDown {
		state.nextActiveAt = state.latestEnd
	}

	// The results page's movement view reads this line, so keep its words.
	if sim.Log != nil {
		target.Log(sim, "Downtime starts (debuffs cleared: %t).", downtime.config.ClearDebuffs)
	}
	if target.IsEnabled() {
		target.Disable(sim, downtime.config.ClearDebuffs)
	} else if downtime.config.ClearDebuffs {
		target.auraTracker.expireAll(sim)
	}
	if downtime.config.ClearDebuffs {
		state.clearingDowntimes++
		target.DisableRaidDebuffs(sim)
	}
}

// Why the wave spawns nothing, or "" when it spawns.
func (wave *planWave) skipReason() string {
	switch {
	case len(wave.config.Adds) == 0:
		return "spawns no adds"
	case len(wave.config.Adds) > MaxPlanWaveTargets:
		return fmt.Sprintf("spawns %d adds at once, more than the %d a wave holds", len(wave.config.Adds), MaxPlanWaveTargets)
	case wave.config.Lifetime <= 0:
		return "has no lifetime"
	}
	return ""
}

func (wave *planWave) name() string {
	return planEventName(wave.config.Name, wave.index)
}

func (wave *planWave) lifetime(sim *Simulation) time.Duration {
	return time.Duration(max(wave.config.Lifetime, 0) * float64(sim.Duration))
}

func (wave *planWave) rollLifetime(sim *Simulation) time.Duration {
	life := rollPlanJitter(sim, wave.config.Lifetime, wave.config.LifetimeJitter)
	return max(time.Duration(life*float64(sim.Duration)), time.Millisecond)
}

// Brings one free slot of each add in, each on the wave's health curve over a lifetime of its own and dying at its end
// when that comes before the fight ends, with the raid's debuffs at the wave's delay and its jitter rolled for each
// add unless the wave holds them, and walks each one in. With an add that has no free slot, the spawn is skipped.
func (wave *planWave) spawn(sim *Simulation) {
	wave.occurrences.advance(sim)

	numAdds := len(wave.pool) / wave.perAdd
	free := wave.free[:0]
	for slots := range slices.Chunk(wave.pool, wave.perAdd) {
		if index := slices.IndexFunc(slots, func(target *Target) bool { return !target.IsEnabled() }); index >= 0 {
			free = append(free, slots[index])
		}
	}
	if len(free) < numAdds {
		if sim.Log != nil {
			sim.Log("Encounter plan: wave %s has %d of %d adds free; spawn skipped.", wave.name(), len(free), numAdds)
		}
		return
	}

	delay := DurationFromSeconds(max(wave.config.DebuffDelay, 0))
	jitter := DurationFromSeconds(max(wave.config.DebuffJitter, 0))
	for _, target := range free {
		lifetime := wave.rollLifetime(sim)
		diesAt := sim.CurrentTime + lifetime
		state := &wave.plan.targets[target.Index]
		state.diesAt = diesAt
		state.deathAction.Cancel(sim)
		if diesAt < sim.Duration {
			state.deathAction.NextActionAt = diesAt
			sim.AddPendingAction(&state.deathAction)
		}

		target.SetHealthCurve(sim, sim.CurrentTime, lifetime, wave.knots[:]...)
		if !wave.config.HoldDebuffs {
			target.ApplyRaidDebuffsAt(sim, sim.CurrentTime+rollAddDebuffDelay(sim, delay, jitter))
		}
		// The results page's movement view starts each add's life at this line, so keep its words.
		if sim.Log != nil {
			target.Log(sim, "Encounter plan: spawns from wave %s.", wave.name())
		}
		target.Enable(sim)
		wave.plan.queueWaveMoves(sim, wave, target)
		wave.plan.enemyArrived(sim, target)
		if target.movementAction == nil {
			sim.Encounter.turnRaidTo(sim, target)
		}
	}
	if sim.Log != nil {
		sim.Log("Encounter plan: wave %s spawned %d adds.", wave.name(), numAdds)
	}
}

// Kills the add at the end of its life, with the wave's kill share, and leaves it idle at full health without the
// raid's debuffs.
func (wave *planWave) despawn(sim *Simulation, target *Target) {
	state := &wave.plan.targets[target.Index]
	state.diesAt = NeverExpires
	wave.plan.cancelWaveMoves(sim, wave, target)
	// The results page's movement view reads this line, so keep its words.
	if sim.Log != nil {
		target.Log(sim, "Encounter plan: despawns from wave %s.", wave.name())
	}
	target.Die(sim, wave.config.KillShare)
	target.DisableRaidDebuffs(sim)
	target.SetHealthCurve(sim, 0, 0, HealthKnot{At: 0, Percent: 100})
}

// Has the rotations of the units on the enemy look again.
func (target *Target) wakeRotations(sim *Simulation) {
	for _, unit := range sim.Raid.AllUnits {
		if unit.CurrentTarget == &target.Unit {
			wakeRotation(sim, unit)
		}
	}
}

// Runs the handler each time the encounter's plan brings an enemy in: an add at its spawn, a target as its downtimes end,
// with the debuffs a downtime kept still on it, and an enemy as it ends a walk or crosses the edge of a watched area
// (WatchArea).
func (encounter *Encounter) OnEnemyArrival(handler func(sim *Simulation, enemy *Unit)) {
	if plan := encounter.plan; plan != nil {
		plan.arrivalHandlers = append(plan.arrivalHandlers, handler)
	}
}

func (plan *encounterPlan) enemyArrived(sim *Simulation, enemy *Target) {
	for _, handler := range plan.arrivalHandlers {
		handler(sim, &enemy.Unit)
	}
}

// Whether the encounter has a plan, which can bring an enemy in at any time.
func (encounter *Encounter) HasPlan() bool {
	return encounter.plan != nil
}

// The wave and add a pool target spawns as, nil for the encounter's own targets.
func (encounter *Encounter) planAdd(target *Target) *proto.PlanAdd {
	if encounter.plan == nil {
		return nil
	}
	state := &encounter.plan.targets[target.Index]
	if state.wave == nil {
		return nil
	}
	return &proto.PlanAdd{WaveIndex: int32(state.wave.index), AddIndex: state.addIndex}
}

// The start of the plan's next move not yet started, or NeverExpires.
func (encounter *Encounter) NextMoveAt(_ *Simulation) time.Duration {
	if move := encounter.plan.nextMove(); move != nil {
		return move.occurrences.nextAt()
	}
	return NeverExpires
}

// How long the plan's next move not yet started takes the player at his run speed now, out and back, or 0.
func (encounter *Encounter) NextMoveDuration(player *Unit) time.Duration {
	if move := encounter.plan.nextMove(); move != nil {
		return move.duration(player)
	}
	return 0
}

// Whether a damage amp window of the type is running.
func (encounter *Encounter) AmpActive(_ *Simulation, ampType proto.DamageAmpType) bool {
	if encounter.plan != nil {
		for _, amp := range encounter.plan.damageAmps {
			if amp.config.Type == ampType && amp.open > 0 {
				return true
			}
		}
	}
	return false
}

// The current time while a damage amp window of the type runs, else the start of the next one, or NeverExpires.
func (encounter *Encounter) NextAmpAt(sim *Simulation, ampType proto.DamageAmpType) time.Duration {
	next := NeverExpires
	if encounter.plan != nil {
		for _, amp := range encounter.plan.damageAmps {
			if amp.config.Type == ampType {
				next = min(next, amp.nextAt(sim))
			}
		}
	}
	return next
}
