package core

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// Each ability's spells carry this plus the ability's index as their tag, which no spell id reaches, so an
// extra attack's tag names no spell. ENCOUNTER_PLAN_ABILITY_TAG in ui/sim/proto/action_id/index.ts mirrors it.
const planBossAbilityTag int32 = 2_000_000

const (
	planSpellHitSpellID int32 = 18282 // Dummy Spell
	planStrikeSpellID   int32 = 15284 // Cleave
)

const planMaxTicks = 10_000 // Ticks of one pulse per iteration. Past it the pulse ticks no more.

// A boss ability of the plan. A spell hit, a strike or an area hit happens at its start and at each repeat inside
// the fight, and its end plays no part. For a thrash, swing timing or pulse window the end gives only the window's
// length, from the start to the end, and each repeat opens a window of that length wherever it falls.
type planBossAbility struct {
	index  int
	config *proto.PlanBossAbility
	target *Target // nil when the index is not one of the encounter's own targets. Target 0 for an Environment pulse or area hit.
	skip   bool    // Set when construction dropped the ability, with a construct note saying why.

	spell   *Spell    // The spell hit's, the strike's, the pulse's or the area hit's.
	aura    *Aura     // The thrash or swing timing window's, permanent while a window runs.
	fears   AuraArray // A pulse's or area hit's Fear on each player and pet, nil when it fears no one.
	striker *planStriker

	occurrences planOccurrences // This iteration's starts.
	ends        []time.Duration
	applied     []bool // Whether each window took effect, which a disabled target's does not, nor a pulse's, which has no aura.
	nextEnd     int
	running     int // The windows running at once.
	open        int // The windows open on the timeline, the target active or not.
	armed       bool
	ticks       planOccurrences // A pulse's ticks this iteration, over all its windows in time order.
	tickWindows []planPulseTick // The ticks again, in the same order, each with its window.
	cast        []bool          // Whether each window of a Boss pulse had its cast complete, which its later ticks need.
	casting     int             // The Boss pulse window of the last cast begun.
	ticking     bool            // Set while a tick, not a cast's completion, applies a pulse's spell.

	endAction PendingAction
}

type planPulseTick struct {
	at     time.Duration
	window int
}

// The strikes of one target, which replace its next main-hand swing in index order while any is armed.
type planStriker struct {
	target    *Target
	strikes   []*planBossAbility
	installed bool
	replace   ReplaceMHSwing
	previous  ReplaceMHSwing // The target's own replacement, back on the swing once no strike is armed.
}

// Registers the spells and auras of the plan's boss abilities on their targets.
func (plan *encounterPlan) registerBossAbilities(encounter *Encounter) {
	strikers := make(map[*Target]*planStriker)
	for index, config := range plan.config.BossAbilities {
		ability := &planBossAbility{index: index, config: config}
		if ability.targetless() {
			ability.target = encounter.AllTargets[0]
		} else if targetIndex := int(config.TargetIndex); targetIndex >= 0 && targetIndex < plan.numEncounterTargets {
			ability.target = encounter.AllTargets[targetIndex]
		}
		plan.bossAbilities = append(plan.bossAbilities, ability)
		if skip := ability.skipReason(); skip != "" {
			ability.skip = true
			plan.constructNotes = append(plan.constructNotes, fmt.Sprintf("boss ability %d %s; skipped.", index+1, skip))
			continue
		}

		occurrences := maxOccurrences(config.GetStart(), config.Repeat)
		ability.occurrences = newPlanOccurrences(occurrences, planStartPriority, ability.start)
		ability.ends = make([]time.Duration, 0, occurrences)
		ability.applied = make([]bool, 0, occurrences)
		ability.endAction = PendingAction{Priority: planEndPriority, OnAction: ability.end}

		switch config.Kind {
		case proto.PlanBossAbility_SpellHit:
			ability.registerSpellHit()
		case proto.PlanBossAbility_Strike:
			ability.registerStrike()
			striker := strikers[ability.target]
			if striker == nil {
				striker = &planStriker{target: ability.target}
				striker.replace = striker.replaceSwing
				strikers[ability.target] = striker
			}
			striker.strikes = append(striker.strikes, ability)
			ability.striker = striker
		case proto.PlanBossAbility_Thrash:
			ability.registerThrash()
		case proto.PlanBossAbility_SwingTiming:
			ability.registerSwingTiming()
		case proto.PlanBossAbility_Pulse:
			ability.registerArea(plan)
			ticks := maxPulseTicks(config, occurrences, encounter.Duration+encounter.DurationVariation)
			if ticks > planMaxTicks {
				ticks = planMaxTicks
				plan.constructNotes = append(plan.constructNotes, fmt.Sprintf("boss ability %d ticks at most %d times a fight.", index+1, planMaxTicks))
			}
			ability.ticks = planOccurrences{
				times:  make([]time.Duration, 0, ticks),
				action: PendingAction{Priority: planEndPriority, OnAction: ability.tick},
			}
			ability.tickWindows = make([]planPulseTick, 0, ticks)
			ability.cast = make([]bool, 0, occurrences)
		case proto.PlanBossAbility_AreaHit:
			ability.registerArea(plan)
			// After a move that starts at the same time, as a pulse's tick is, so an avoidable hit misses its walk.
			ability.occurrences.action.Priority = planEndPriority
		}
	}
}

// The most ticks a pulse has in one iteration of the longest fight: each of its windows at its longest, with
// the first tick at the window's start.
func maxPulseTicks(config *proto.PlanBossAbility, occurrences int, maxDuration time.Duration) int {
	length := (config.GetEnd().GetAt() + max(config.GetEnd().GetJitter(), 0)) - (config.GetStart().GetAt() - max(config.GetStart().GetJitter(), 0))
	perWindow := Clamp(length, 0, 1) * maxDuration.Seconds() / config.TickInterval
	return occurrences * (int(min(perWindow, planMaxTicks)) + 1)
}

// Why the ability does nothing, or "" when it acts.
func (ability *planBossAbility) skipReason() string {
	config := ability.config
	if ability.target == nil {
		return fmt.Sprintf("names target %d, which the encounter does not have", config.TargetIndex)
	}
	if config.Kind != proto.PlanBossAbility_SpellHit && !ability.isArea() && !ability.target.AutoAttacks.AutoSwingMelee {
		return "is a melee ability of a target that does not swing"
	}
	if ability.isWindow() && config.GetEnd().GetAt() <= config.GetStart().GetAt() {
		return "has a window that ends by its start"
	}
	if ability.isArea() && config.MaxDamage <= 0 && config.FearDuration <= 0 {
		return "deals no damage and fears no one"
	}
	switch config.Kind {
	case proto.PlanBossAbility_Pulse:
		if config.TickInterval <= 0 {
			return "ticks at no interval"
		}
	case proto.PlanBossAbility_Strike:
		if config.WeaponPercent <= 0 {
			return "deals no weapon damage"
		}
	case proto.PlanBossAbility_Thrash:
		if config.ProcChance <= 0 || config.ExtraAttacks <= 0 {
			return "grants no extra attacks"
		}
	case proto.PlanBossAbility_SwingTiming:
		if config.SwingSpeedMultiplier < 0 {
			return "has a negative swing speed multiplier"
		}
	}
	return ""
}

func (ability *planBossAbility) tag() int32 {
	return planBossAbilityTag + int32(ability.index)
}

func (ability *planBossAbility) isWindow() bool {
	switch ability.config.Kind {
	case proto.PlanBossAbility_Thrash, proto.PlanBossAbility_SwingTiming, proto.PlanBossAbility_Pulse:
		return true
	}
	return false
}

func (ability *planBossAbility) isArea() bool {
	return ability.config.Kind == proto.PlanBossAbility_Pulse || ability.config.Kind == proto.PlanBossAbility_AreaHit
}

// A pulse or an area hit from the environment, which no target casts.
func (ability *planBossAbility) targetless() bool {
	return ability.isArea() && ability.config.Source != proto.PlanBossAbility_Boss
}

// The hardcast of a spell hit or a Boss pulse or area hit: the ability's cast time, not hasted, which holds the
// caster's swing unless the ability keeps the swing timer.
func (ability *planBossAbility) hardcast() (CastConfig, SpellFlag) {
	var flags SpellFlag
	if ability.config.KeepsSwingTimer {
		flags = SpellFlagKeepsSwingTimer
	}
	return CastConfig{
		DefaultCast: Cast{CastTime: DurationFromSeconds(max(ability.config.CastTime, 0))},
		IgnoreHaste: true,
	}, flags
}

// A hardcast spell whose damage is rolled between the ability's minimum and maximum. One of a magic school is resisted
// in full or not at all.
func (ability *planBossAbility) registerSpellHit() {
	config := ability.config
	label := fmt.Sprintf("Encounter Plan Spell Hit %d", ability.index+1)
	cast, castFlags := ability.hardcast()
	school := SpellSchoolFromProto(config.School)
	binary := !school.Matches(SpellSchoolPhysical)
	if binary {
		castFlags |= SpellFlagBinary
	}
	ability.spell = ability.target.RegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: planSpellHitSpellID, Tag: ability.tag()},
		SpellSchool: school,
		DefenseType: DefenseTypeMagic,
		// The tank's listeners on harmful spells taken hear it, Shield Specialization's on a block among them.
		ProcMask: ProcMaskSpellDamage,
		Flags:    castFlags,

		Cast: cast,

		DamageMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			if target == spell.Unit {
				return // Cast at a tank the sim does not model.
			}
			baseDamage := sim.RollWithLabel(config.MinDamage, config.MaxDamage, label)
			outcome := spell.OutcomeEnemySpellHit
			if binary {
				outcome = spell.OutcomeEnemyBinarySpellHit
			}
			spell.CalcAndDealDamage(sim, target, baseDamage, outcome)
		},
	})
}

// A main-hand strike that deals the ability's percent of the weapon's damage.
func (ability *planBossAbility) registerStrike() {
	ability.spell = ability.target.RegisterSpell(SpellConfig{
		ActionID:         ActionID{SpellID: planStrikeSpellID, Tag: ability.tag()},
		SpellSchool:      SpellSchoolPhysical,
		DefenseType:      DefenseTypeMelee,
		ProcMask:         ProcMaskMeleeMHSpecial,
		Flags:            SpellFlagMeleeMetrics,
		DamageMultiplier: ability.config.WeaponPercent / 100,

		Cast: CastConfig{IgnoreHaste: true},

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			baseDamage := spell.Unit.AutoAttacks.MH().EnemyWeaponDamage(sim, spell.MeleeAttackPower(target), spell.Unit.PseudoStats.DamageSpread, spell.Unit.PseudoStats.CreatureMeleeDamageMod)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeEnemyMeleeWhite)
		},
	})
}

// A pulse's tick or an area hit: damage rolled between the ability's minimum and maximum for every player and
// every active pet, skipping a player a plan's move has out (movedOut) when the ability is avoidable, and each player
// and pet the spare chance leaves out. Each one it hits, its damage landed, takes its Fear. An Environment
// one belongs to target 0, for its level and its metrics, and is applied with no cast, so it lands while target 0
// is down or dead. A Boss one belongs to its target, which hardcasts it: an area hit lands when the cast completes,
// and so does a pulse window's first tick. The boss's own damage modifiers leave either alone. A resistible one
// rolls the spell hit and the partial resist of a spell of its school, armor for a physical one. Any other lands
// in full. Damage taken modifiers and absorbs apply to both, and the damage taken callbacks hear it as a boss
// spell's.
func (ability *planBossAbility) registerArea(plan *encounterPlan) {
	config := ability.config
	label := fmt.Sprintf("Encounter Plan Area Damage %d", ability.index+1)
	flags := SpellFlagIgnoreAttackerModifiers | SpellFlagNoOnCastComplete
	if !config.Resistible {
		flags |= SpellFlagIgnoreResists
	}
	var cast CastConfig
	if !ability.targetless() {
		var castFlags SpellFlag
		cast, castFlags = ability.hardcast()
		flags |= castFlags
	}

	ability.spell = ability.target.RegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: planSpellHitSpellID, Tag: ability.tag()},
		SpellSchool: SpellSchoolFromProto(config.School),
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       flags,

		Cast: cast,

		DamageMultiplier: 1,

		ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
			if config.Kind == proto.PlanBossAbility_Pulse && !ability.ticking {
				ability.cast[ability.casting] = true
			}
			outcome := spell.OutcomeAlwaysHit
			if config.Resistible {
				outcome = spell.OutcomeMagicHit
			}
			hit := func(unit *Unit) {
				if config.MaxDamage > 0 {
					baseDamage := sim.RollWithLabel(config.MinDamage, config.MaxDamage, label)
					if !spell.CalcAndDealDamage(sim, unit, baseDamage, outcome).Landed() {
						return
					}
				}
				if ability.fears != nil {
					ApplyFear(sim, ability.fears.Get(unit))
				}
			}
			for i, player := range sim.Raid.AllPlayerUnits {
				spared := ability.spares(sim)
				if !player.IsEnabled() {
					continue
				}
				if spared {
					if sim.Log != nil {
						player.Log(sim, "Encounter plan: boss ability %d leaves the player out.", ability.index+1)
					}
					continue
				}
				if config.Avoidable && plan.movedOut(sim, i) {
					if sim.Log != nil {
						player.Log(sim, "Encounter plan: avoids boss ability %d, moving.", ability.index+1)
					}
					continue
				}
				hit(player)
			}
			for _, unit := range sim.Raid.AllUnits {
				if unit.Type == PetUnit && !ability.spares(sim) && unit.IsEnabled() {
					hit(unit)
				}
			}
		},
	})

	if config.FearDuration > 0 {
		label := fmt.Sprintf("Encounter Plan Fear %d", ability.index+1)
		ability.fears = ability.target.NewAllyAuraArray(func(unit *Unit) *Aura {
			return unit.RegisterFearAura(label, ActionID{SpellID: planSpellHitSpellID, Tag: ability.tag()}, DurationFromSeconds(config.FearDuration))
		})
	}
}

// Whether the occurrence leaves out the next player or pet. Every player and pet draws from the plan rand, whether
// enabled or not, so gear and pet summons move no other draw. An ability with no spare chance draws nothing.
func (ability *planBossAbility) spares(sim *Simulation) bool {
	return ability.config.SpareChance > 0 && sim.planRand.NextFloat64()*100 < ability.config.SpareChance
}

// While a window runs, a landed white swing grants the ability's extra attacks at its chance, once per ICD.
func (ability *planBossAbility) registerThrash() {
	config := ability.config
	unit := &ability.target.Unit
	trigger := ProcTrigger{
		Name:       fmt.Sprintf("Encounter Plan Thrash %d", ability.index+1),
		Duration:   NeverExpires,
		Callback:   CallbackOnSpellHitDealt,
		ProcMask:   ProcMaskMeleeWhiteHit,
		Outcome:    OutcomeLanded,
		ProcChance: config.ProcChance / 100,
		ICD:        DurationFromSeconds(max(config.Icd, 0)),
	}
	onInit := unit.ExtraAttackProc(&trigger, ability.tag(), int(config.ExtraAttacks))
	ability.aura = unit.MakeProcTriggerAura(trigger).ApplyOnInit(onInit)
}

// While a window runs, the target's melee speed is multiplied by the ability's multiplier, or its swing is
// stopped for a multiplier of 0 and starts again at the window's end while the target is active.
func (ability *planBossAbility) registerSwingTiming() {
	multiplier := ability.config.SwingSpeedMultiplier
	target := ability.target
	aura := Aura{
		Label:    fmt.Sprintf("Encounter Plan Swing Timing %d", ability.index+1),
		Duration: NeverExpires,
	}
	if multiplier == 0 {
		aura.OnGain = func(_ *Aura, sim *Simulation) {
			target.AutoAttacks.CancelAutoSwing(sim)
		}
		aura.OnExpire = func(_ *Aura, sim *Simulation) {
			if target.IsEnabled() && sim.CurrentTime < sim.Duration && !sim.Encounter.plan.swingPaused(target) {
				target.AutoAttacks.EnableAutoSwing(sim)
			}
		}
	} else {
		aura.OnGain = func(_ *Aura, sim *Simulation) {
			target.MultiplyMeleeSpeed(sim, multiplier)
		}
		aura.OnExpire = func(_ *Aura, sim *Simulation) {
			target.MultiplyMeleeSpeed(sim, 1/multiplier)
		}
	}
	ability.aura = target.RegisterAura(aura)
}

// The lowest-index armed strike, which the swing becomes, disarmed. The target's own replacement comes back
// on the swing once no strike is armed.
func (striker *planStriker) replaceSwing(_ *Simulation, mhSwingSpell *Spell) *Spell {
	spell := mhSwingSpell
	armed := false
	for _, strike := range striker.strikes {
		if !strike.armed {
			continue
		}
		if spell == mhSwingSpell {
			strike.armed = false
			spell = strike.spell
			continue
		}
		armed = true
	}
	if !armed {
		striker.uninstall()
	}
	return spell
}

func (striker *planStriker) arm(strike *planBossAbility) {
	strike.armed = true
	if !striker.installed {
		striker.previous = striker.target.AutoAttacks.mh.replaceSwing
		striker.target.AutoAttacks.SetReplaceMHSwing(striker.replace)
		striker.installed = true
	}
}

func (striker *planStriker) uninstall() {
	if !striker.installed {
		return
	}
	striker.target.AutoAttacks.SetReplaceMHSwing(striker.previous)
	striker.previous = nil
	striker.installed = false
}

// Puts back what bringing the target in undoes: a running pause stops the swing Enable has started again.
// Thrash and speed windows hold through it, their auras being permanent, and an armed strike stays armed.
func (plan *encounterPlan) reapplyBossAbilities(sim *Simulation, target *Target) {
	if plan.swingPaused(target) {
		target.AutoAttacks.CancelAutoSwing(sim)
	}
}

// Whether a swing timing window with a multiplier of 0 runs on the target, of any ability.
func (plan *encounterPlan) swingPaused(target *Target) bool {
	for _, ability := range plan.bossAbilities {
		if ability.target == target && ability.running > 0 &&
			ability.config.Kind == proto.PlanBossAbility_SwingTiming && ability.config.SwingSpeedMultiplier == 0 {
			return true
		}
	}
	return false
}

// Schedules the iteration's boss abilities on their target: a spell hit with its hardcast, a strike that
// replaces the next swing, a thrash window of extra attacks, a swing timing window that scales or pauses
// the swing, a pulse window of area ticks or an area hit.
func (plan *encounterPlan) scheduleBossAbilities(sim *Simulation) {
	for _, ability := range plan.bossAbilities {
		ability.nextEnd = 0
		ability.running = 0
		ability.open = 0
		ability.armed = false
		ability.ends = ability.ends[:0]
		ability.applied = ability.applied[:0]
		ability.ticks.next = 0
		ability.ticks.times = ability.ticks.times[:0]
		ability.tickWindows = ability.tickWindows[:0]
		ability.cast = ability.cast[:0]
		if ability.striker != nil {
			ability.striker.uninstall()
		}
		if ability.skip {
			continue
		}

		config := ability.config
		occurrences := &ability.occurrences
		occurrences.roll(sim, plan, config.GetStart(), config.Repeat)
		if ability.isWindow() {
			end := plan.roll(sim, config.GetEnd().GetAt(), config.GetEnd().GetJitter())
			length := end - occurrences.fractions[0]
			if length <= 0 {
				if sim.Log != nil {
					sim.Log("Encounter plan: boss ability %d rolled a window that ends by its start; skipped this iteration.", ability.index+1)
				}
				continue
			}
			for _, fraction := range occurrences.fractions {
				if at := planTime(sim, fraction); at < sim.Duration {
					occurrences.times = append(occurrences.times, at)
					ability.ends = append(ability.ends, planTime(sim, fraction+length))
				}
			}
		} else {
			for _, fraction := range occurrences.fractions {
				if at := planTime(sim, fraction); at < sim.Duration {
					occurrences.times = append(occurrences.times, at)
				}
			}
		}
		occurrences.queueFirst(sim)
		if config.Kind == proto.PlanBossAbility_Pulse {
			ability.rollTicks(sim)
		}
	}
}

// Rolls the pulse's ticks window by window in occurrence order and queues the first: one at the window's
// start, then tick k at k intervals after it, moved by its own jitter from the plan rand. A Boss pulse's cast
// completing lands its first tick, so its rolled ticks start one interval after the cast's end, and one moved
// to the cast's end or before it is dropped. A tick moved out of its window is dropped.
func (ability *planBossAbility) rollTicks(sim *Simulation) {
	ticks := &ability.ticks
	interval := DurationFromSeconds(ability.config.TickInterval)
	jitter := ability.config.TickJitter
	castFirst := !ability.targetless()
	var castTime, first time.Duration
	if castFirst {
		castTime, first = ability.spell.DefaultCast.CastTime, 1
	}
	for i, start := range ability.occurrences.times {
		end := ability.ends[i]
		origin := start + castTime
		for k := first; origin+k*interval < end && len(ability.tickWindows) < cap(ability.tickWindows); k++ {
			at := origin + k*interval
			if k > 0 && jitter > 0 {
				at += DurationFromSeconds(jitter * (2*sim.planRand.NextFloat64() - 1))
			}
			if at < end && (at > origin || (at == origin && !castFirst)) {
				ability.tickWindows = append(ability.tickWindows, planPulseTick{at: at, window: i})
			}
		}
	}
	slices.SortFunc(ability.tickWindows, func(a, b planPulseTick) int {
		return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.window, b.window))
	})
	for _, tick := range ability.tickWindows {
		ticks.times = append(ticks.times, tick.at)
	}
	ticks.queueFirst(sim)
}

// Lands the pulse's next tick, which for a Boss pulse needs its window's cast to have completed and its target
// to be active.
func (ability *planBossAbility) tick(sim *Simulation) {
	window := ability.tickWindows[ability.ticks.next].window
	ability.ticks.advance(sim)
	if !ability.targetless() && (!ability.cast[window] || !ability.target.IsEnabled()) {
		return
	}
	ability.ticking = true
	ability.spell.SkipCastAndApplyEffects(sim, sim.Raid.AllPlayerUnits[0])
	ability.ticking = false
}

// Runs the ability's next occurrence, which does nothing while its target is not active, except for an
// Environment pulse's window and area hit, which come from no target.
func (ability *planBossAbility) start(sim *Simulation) {
	occurrence := ability.occurrences.next
	ability.occurrences.advance(sim)

	target := ability.target
	enabled := target.IsEnabled()
	if ability.isWindow() {
		ability.open++
		applied := enabled && ability.aura != nil
		ability.applied = append(ability.applied, applied)
		if end := ability.ends[occurrence]; end < sim.Duration && ability.nextEnd == occurrence {
			ability.endAction.NextActionAt = end
			sim.AddPendingAction(&ability.endAction)
		}
		if ability.config.Kind == proto.PlanBossAbility_Pulse && !ability.targetless() {
			ability.startPulseCast(sim, occurrence, enabled)
		}
		if !applied {
			return
		}
		ability.running++
		if ability.running == 1 {
			ability.aura.Activate(sim)
		}
		return
	}

	if ability.config.Kind == proto.PlanBossAbility_AreaHit && ability.targetless() {
		ability.spell.SkipCastAndApplyEffects(sim, sim.Raid.AllPlayerUnits[0])
		return
	}
	if !enabled {
		return
	}
	switch ability.config.Kind {
	case proto.PlanBossAbility_SpellHit:
		victim, swapped := sim.Encounter.plan.tankSwapVictim(&target.Unit)
		if !swapped {
			victim = target.CurrentTarget
			if victim == nil {
				// An individual sim without a tank: the boss casts at the sim's player.
				victim = sim.Raid.AllPlayerUnits[0]
			}
		} else if victim == nil {
			// A tank the sim does not model: a hardcast that holds the swing is cast at the boss itself, which deals
			// nothing. Any other is spent.
			if ability.spell.DefaultCast.CastTime <= 0 || ability.config.KeepsSwingTimer {
				return
			}
			victim = &target.Unit
		}
		ability.spell.Cast(sim, victim)
	case proto.PlanBossAbility_AreaHit:
		// The area damage hits every player and pet whatever unit the cast names.
		ability.spell.Cast(sim, sim.Raid.AllPlayerUnits[0])
	case proto.PlanBossAbility_Strike:
		if sim.Log != nil {
			target.Log(sim, "Encounter plan: boss ability %d replaces the next swing.", ability.index+1)
		}
		ability.striker.arm(ability)
	}
}

// Starts the cast of a Boss pulse's window, whose completion lands the window's first tick. The target casts only
// while active and when the cast ends inside the window. A cast that fails, as one does while the target is mid
// hardcast, or that a downtime or death stops, leaves the window with no tick.
func (ability *planBossAbility) startPulseCast(sim *Simulation, window int, enabled bool) {
	ability.cast = append(ability.cast, false)
	if !enabled || sim.CurrentTime+ability.spell.DefaultCast.CastTime >= ability.ends[window] {
		return
	}
	// A cast that fails leaves the window of a cast still running to the completion that marks it.
	previous := ability.casting
	ability.casting = window
	if !ability.spell.Cast(sim, sim.Raid.AllPlayerUnits[0]) {
		ability.casting = previous
	}
}

// Ends the ability's next window, the effect going once no other window of it runs.
func (ability *planBossAbility) end(sim *Simulation) {
	occurrence := ability.nextEnd
	ability.nextEnd++
	if ability.nextEnd < ability.occurrences.next && ability.ends[ability.nextEnd] < sim.Duration {
		ability.endAction.NextActionAt = ability.ends[ability.nextEnd]
		sim.AddPendingAction(&ability.endAction)
	}

	ability.open--
	if !ability.applied[occurrence] {
		return
	}
	ability.running--
	if ability.running == 0 {
		ability.aura.Deactivate(sim)
	}
}

// The current time while a window of the ability is open, else the start of its next window or occurrence, or
// NeverExpires.
func (ability *planBossAbility) nextAt(sim *Simulation) time.Duration {
	if ability.open > 0 {
		return sim.CurrentTime
	}
	return ability.occurrences.nextAt()
}
