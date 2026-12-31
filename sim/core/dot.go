package core

import (
	"math"
	"slices"
	"strconv"
	"time"
)

type OnSnapshot func(sim *Simulation, target *Unit, dot *Dot)
type OnTick func(sim *Simulation, target *Unit, dot *Dot)

type DotConfig struct {
	// Optional, will default to the corresponding spell.
	Spell *Spell

	OnSnapshot OnSnapshot
	OnTick     OnTick

	Aura Aura

	TickLength    time.Duration // time between each tick
	NumberOfTicks int32         // number of ticks over the whole duration

	IsAOE                bool // Set to true for AOE dots (Blizzard, Hurricane, Consecrate, etc)
	SelfOnly             bool // Set to true to only create the self-hot.
	AffectedByCastSpeed  bool // tick length are shortened based on casting speed
	AffectedByRealHaste  bool // tick length are shortened based on real haste (melee/ranged but not spell)
	HasteReducesDuration bool // does not gain additional ticks after a certain haste threshold

	BonusCoefficient float64 // EffectBonusCoefficient in the game files' SpellEffect table, "SP mod" on Wowhead (not necessarily shown there even if > 0)

	PeriodicDamageMultiplier float64 // Multiplier for periodic damage on top of the spell's damage multiplier

	RankGroup string // Ranks of one periodic share it: a caster keeps one of them on a unit, channels excepted.
	Rank      int32  // With RankGroup: this rank's place in it, the higher number winning. A ground effect (IsAOE) of any rank replaces the one down.
}

// The dots of one rank group a caster registered, by the UnitIndex of the unit each lives on, and the
// highest rank among them.
type dotRankGroup struct {
	dots    [][]*Dot
	maxRank int32
}

type Dot struct {
	Spell *Spell

	*Aura // Embed Aura, so we can use IsActive/Refresh/etc directly.

	onSnapshot OnSnapshot
	onTick     OnTick
	tickAction *PendingAction
	tickFn     func(*Simulation) // periodicTick, bound once for every tick action.
	spareTick  *PendingAction    // A dropped tick action that nothing holds, for the next one.

	tickPeriod     time.Duration // hasted time between each tick, rounded to full ms
	BaseTickLength time.Duration // time between each tick

	SnapshotBaseDamage         float64
	SnapshotAttackerMultiplier float64

	BaseTickCount          int32 // base tick count without haste applied
	remainingTicks         int32
	ticksDone              int32         // The periodic ticks since the dot was applied.
	shortTickAt            time.Duration // Where ExtendExpiry left the end between two ticks, NeverExpires for an end on one.
	BaseDurationMultiplier float64       // Some effects extend the BaseDuration - i.E. 50% - the DoTs will be subject to normal DoT fitting for base duration extend
	BaseDurationFlat       time.Duration // Added to the BaseDuration; the DoT fits it into whole extra ticks

	BonusCoefficient float64 // EffectBonusCoefficient in the game files' SpellEffect table, "SP mod" on Wowhead (not necessarily shown there even if > 0)

	PeriodicDamageMultiplier float64 // Multiplier for periodic damage on top of the spell's damage multiplier

	affectedByCastSpeed  bool // tick length are shortened based on casting speed
	affectedByRealHaste  bool // tick length are shortened based on real haste
	hasteReducesDuration bool // does not gain additional ticks after a haste threshold, HasteAffectsDuration in dbc
	isChanneled          bool
	paidMana             bool          // The channel paid mana when it started.
	clipDelay            time.Duration // The channel's clip delay, drawn when it starts.

	rankGroup *dotRankGroup
	rank      int32
}

// Takes a new snapshot of this Dot's effects.
func (dot *Dot) TakeSnapshot(sim *Simulation) {
	if dot.onSnapshot != nil {
		dot.onSnapshot(sim, dot.Unit, dot)
	}
}

// Snapshots and activates the Dot
func (dot *Dot) Apply(sim *Simulation) {
	if dot.Spell.Flags&SpellFlagSupressDoTApply > 0 || dot.isImmuneBleed() {
		return
	}
	if dot.rankGroup != nil && !dot.replaceOtherRanks(sim) {
		return
	}

	dot.Deactivate(sim)
	dot.TakeSnapshot(sim)
	dot.recomputeAuraDuration(sim)
	dot.Activate(sim)
}

func (dot *Dot) isImmuneBleed() bool {
	return dot.Unit.BleedImmune && dot.Spell.Flags.Matches(SpellFlagBleed)
}

// The tag every bleed Dot's aura carries (SpellFlagBleed), any caster's and an item proc's included, so
// HasActiveAuraWithTag says whether a unit is bleeding. A bleed's last tick, dealt at its expiry, does not
// find its own Dot up.
const BleedAuraTag = "Bleed"

// A rank does not land while a higher rank from the same caster is up on the unit. Otherwise it ends
// the other ranks there before it starts.
func (dot *Dot) replaceOtherRanks(sim *Simulation) bool {
	if dot.higherRankActive() {
		return false
	}
	for _, other := range dot.rankGroup.dots[dot.Unit.UnitIndex] {
		other.Deactivate(sim)
	}
	return true
}

func (dot *Dot) higherRankActive() bool {
	if dot.rank >= dot.rankGroup.maxRank {
		return false
	}
	for _, other := range dot.rankGroup.dots[dot.Unit.UnitIndex] {
		if other.IsActive() && other.rank > dot.rank {
			return true
		}
	}
	return false
}

// The dot the cast applies is the target's, or the caster's for a self periodic.
func (spell *Spell) higherRankBlocksCast(target *Unit) bool {
	dot := spell.Dot(spell.rotationTarget(target))
	if dot == nil {
		dot = spell.aoeDot
	}
	return dot != nil && dot.rankGroup != nil && dot.higherRankActive()
}

// Calculates the current tick period the dot would have based on the affects currently present
func (dot *Dot) CalcTickPeriod() time.Duration {
	if dot.affectedByCastSpeed {
		// round the tickPeriod to the nearest full ms, same as ingame.
		if dot.isChanneled {
			return dot.Spell.Unit.ApplyCastSpeedForSpell(dot.BaseTickLength, dot.Spell).Round(time.Millisecond)
		}

		return dot.Spell.Unit.ApplyCastSpeed(dot.BaseTickLength).Round(time.Millisecond)
	} else if dot.affectedByRealHaste {
		return dot.Spell.Unit.ApplyRealRangedHaste(dot.BaseTickLength).Round(time.Millisecond)
	} else {
		return dot.BaseTickLength
	}
}

func (dot *Dot) recomputeAuraDuration(_ *Simulation) {
	dot.tickPeriod = dot.CalcTickPeriod()
	dot.remainingTicks = dot.calculateTickCount(dot.BaseDuration(), dot.BaseTickLength)
	if (dot.affectedByCastSpeed || dot.affectedByRealHaste) && !dot.hasteReducesDuration {
		dot.remainingTicks = dot.HastedTickCount()
	}

	dot.ticksDone = 0
	dot.Duration = dot.tickPeriod * time.Duration(dot.remainingTicks)
}

// The duration an application now would give the dot.
func (dot *Dot) freshDuration() time.Duration {
	return dot.CalcTickPeriod() * time.Duration(dot.ExpectedTickCount())
}

// TickPeriod is how fast the snapshotted dot ticks.
func (dot *Dot) TickPeriod() time.Duration {
	return dot.tickPeriod
}

func (dot *Dot) NextTickAt() time.Duration {
	if !dot.IsActive() {
		return 0
	}
	return min(dot.tickAction.NextActionAt, dot.shortTickAt)
}

func (dot *Dot) TimeUntilNextTick(sim *Simulation) time.Duration {
	return dot.NextTickAt() - sim.CurrentTime
}

func (dot *Dot) calculateTickCount(baseDuration time.Duration, tickPeriod time.Duration) int32 {
	return int32(math.RoundToEven(float64(baseDuration) / float64(tickPeriod)))
}

// Returns the total amount of ticks with the snapshotted haste
func (dot *Dot) HastedTickCount() int32 {
	return dot.calculateTickCount(dot.BaseDuration(), dot.tickPeriod)
}

func (dot *Dot) ExpectedTickCount() int32 {
	tickCount := dot.calculateTickCount(dot.BaseDuration(), dot.BaseTickLength)
	if (dot.affectedByCastSpeed || dot.affectedByRealHaste) && !dot.hasteReducesDuration {
		tickCount = dot.calculateTickCount(dot.BaseDuration(), dot.CalcTickPeriod())
	}
	return tickCount
}

func (dot *Dot) RemainingTicks() int32 {
	return dot.remainingTicks
}

// The ticks done since the dot was applied. A tick length or duration mod that changes while the dot
// runs, an extension or an added tick does not move it.
func (dot *Dot) TickCount() int32 {
	return dot.ticksDone
}

func (dot *Dot) OutstandingDmg() float64 {
	return TernaryFloat64(dot.IsActive(), dot.SnapshotBaseDamage*float64(dot.remainingTicks), 0)
}

func (dot *Dot) BaseDuration() time.Duration {
	return time.Duration(float64(dot.BaseTickCount)*float64(dot.BaseTickLength)*dot.BaseDurationMultiplier) + dot.BaseDurationFlat
}

// Adds a tick to the current active dot and extends it's duration
func (dot *Dot) AddTick() {
	if !dot.active {
		return
	}

	dot.remainingTicks++
	dot.UpdateExpires(dot.expires + dot.TickPeriod())
}

// Copy's the original DoT's period and duration to the current DoT.
func (dot *Dot) CopyDotAndApply(sim *Simulation, originaldot *Dot) {
	if dot.isImmuneBleed() {
		return
	}
	dot.TakeSnapshot(sim)
	dot.SnapshotBaseDamage = originaldot.SnapshotBaseDamage

	dot.tickPeriod = originaldot.tickPeriod
	dot.remainingTicks = originaldot.remainingTicks
	dot.ticksDone = originaldot.ticksDone

	// must be set before Activate
	dot.Duration = originaldot.ExpiresAt() - sim.CurrentTime // originaldot.Duration
	dot.UpdateExpires(originaldot.ExpiresAt())

	dot.Activate(sim)

	// recreate with new period, resetting the next tick.
	nextTick := originaldot.tickAction.NextActionAt
	if dot.tickAction != nil {
		dot.cancelTick(sim)
	}
	dot.scheduleTick(sim, nextTick)
}

// Lets a running dot last extendBy longer and leaves its tick timer alone. At most longest is left after it, even
// on a dot with more than that left. An end between two ticks deals a whole tick (EV-0306). An ended dot stays down.
func (dot *Dot) ExtendExpiry(sim *Simulation, extendBy time.Duration, longest time.Duration) {
	if !dot.IsActive() {
		return
	}

	end := sim.CurrentTime + min(dot.RemainingDuration(sim)+extendBy, longest)
	afterNext := end - dot.tickAction.NextActionAt
	// The tick at the end counts as one more when it is short.
	dot.remainingTicks = int32((afterNext + 2*dot.tickPeriod - 1) / dot.tickPeriod)
	dot.shortTickAt = TernaryDuration(afterNext%dot.tickPeriod == 0, NeverExpires, end)
	dot.moveEnd(sim, end)
}

// Moves a running dot's end, to an earlier time too.
func (dot *Dot) moveEnd(sim *Simulation, end time.Duration) {
	dot.UpdateExpires(end)
	// An aura's end is checked at its unit's earliest one, which a shorter end has to move.
	if end < dot.Aura.Unit.minExpires {
		dot.Aura.Unit.minExpires = end
		sim.rescheduleTracker(end)
	}
}

// This is the incredibly cursed way of extending DoT durations.
// Don't use unless you know what you're doing
// It extends the duration, immediately recalculates the next tick and then fits as many ticks into the rest of
// the aura duration as it can. This will cause aura duration and dot ticks to desync ingame, so the aura will fall off
// prematurely to what is shown.
//
// Sometimes the game also decides to tick one last time anyway, even though the time since the last tick is absurdly
// low, though this isn't implemented until someone figures out the conditions.
func (dot *Dot) DurationExtend(sim *Simulation, extendBy time.Duration) {
	dot.durationExtendInternal(sim, extendBy, false)
}
func (dot *Dot) DurationExtendSnapshot(sim *Simulation, extendBy time.Duration) {
	dot.durationExtendInternal(sim, extendBy, true)
}

func (dot *Dot) durationExtendInternal(sim *Simulation, extendBy time.Duration, useSnapshot bool) {
	if !dot.IsActive() {
		panic("Can't extend a non-active dot")
	}
	if useSnapshot {
		dot.TakeSnapshot(sim)
	}

	previousTick := dot.tickAction.NextActionAt - dot.tickPeriod
	dot.tickPeriod = dot.CalcTickPeriod()

	// ensure the tick is at least scheduled for the future ..
	nextTick := max(previousTick+dot.tickPeriod, sim.CurrentTime+1*time.Millisecond)

	dot.cancelTick(sim)

	// cap the total duration to the amount of hasted ticks a new dot would have
	extendDuration := min(dot.RemainingDuration(sim)+extendBy,
		dot.tickPeriod*time.Duration(dot.HastedTickCount()-1)+(nextTick-sim.CurrentTime))
	dot.remainingTicks = dot.calculateTickCount(extendDuration-(nextTick-sim.CurrentTime), dot.tickPeriod) + 1

	dot.Duration = nextTick - sim.CurrentTime + time.Duration(dot.remainingTicks-1)*dot.tickPeriod
	dot.scheduleTick(sim, nextTick)
	dot.Refresh(sim)
}

// Forces an instant tick. Does not reset the tick timer or aura duration,
// the tick is simply an extra tick.
func (dot *Dot) TickOnce(sim *Simulation) {
	if dot.onTick != nil {
		dot.Spell.versusRead = 0 // A tick names the versus stats it reads itself.
		dot.onTick(sim, dot.Unit, dot)
	}
}

// Stops the dot ticking: the aura's expiry then applies no last tick.
func (dot *Dot) stopTicking(sim *Simulation) {
	dot.tickAction.Cancel(sim)
	dot.tickAction.NextActionAt = NeverExpires
}

// Ends the channel when the rotation's interrupt condition holds, read with variables evaluated afresh, and
// reports whether it did. A cut with the GCD inside the queue window but not ready waits for the look at the
// GCD's end.
func (dot *Dot) interruptChannelIfAsked(sim *Simulation) bool {
	unit := dot.Spell.Unit
	unit.Rotation.evalGeneration++
	if !unit.Rotation.shouldInterruptChannel(sim) || (!unit.GCD.IsReady(sim) && unit.GCD.TimeToReady(sim) <= MaxSpellQueueWindow) {
		return false
	}
	clipDelay := dot.getChannelClipDelay()
	dot.stopTicking(sim)
	dot.Deactivate(sim)
	if unit.GCD.IsReady(sim) {
		unit.WaitUntil(sim, sim.CurrentTime+clipDelay)
	}
	return true
}

// Reads the channel's interrupt condition between its ticks, for an event the condition may read that a tick
// does not follow. Does nothing with no channel running or its ticks all done.
func (unit *Unit) CheckChannelInterrupt(sim *Simulation) {
	if dot := unit.ChanneledDot; dot != nil && dot.remainingTicks > 0 {
		dot.interruptChannelIfAsked(sim)
	}
}

// Cuts a quarter of the channel's full duration off its end, with the ticks past the new end, and ends
// it at once when no tick is left before the new end (EV-0240). Returns how much it cut.
func (dot *Dot) pushBackChannel(sim *Simulation) time.Duration {
	cut := min(dot.Duration/4, dot.ExpiresAt()-sim.CurrentTime)
	end := dot.ExpiresAt() - cut
	next := dot.tickAction.NextActionAt
	if dot.remainingTicks == 0 || next > end {
		dot.stopTicking(sim)
		dot.Deactivate(sim)
		return cut
	}
	dot.remainingTicks = int32((end-next)/dot.tickPeriod) + 1
	dot.moveEnd(sim, end)
	return cut
}

// Cancels and clears the dot's tick action, and keeps it for the next one only when nothing can reach it
// again. A Step that popped it (consumed) still reads its cancelled flag after this, and a tick that
// reapplies its own dot queues the new action twice, which Cancel takes out once.
func (dot *Dot) cancelTick(sim *Simulation) {
	pa := dot.tickAction
	pa.Cancel(sim)
	dot.tickAction = nil
	if !pa.consumed && !slices.Contains(sim.pendingActions, pa) {
		dot.spareTick = pa
	}
}

func (dot *Dot) scheduleTick(sim *Simulation, at time.Duration) {
	pa := dot.spareTick
	dot.spareTick = nil
	if pa == nil {
		pa = &PendingAction{OnAction: dot.tickFn}
	}
	pa.NextActionAt = at
	dot.tickAction = pa
	sim.AddPendingAction(pa)
}

func (dot *Dot) periodicTick(sim *Simulation) {
	dot.remainingTicks--
	dot.ticksDone++
	dot.TickOnce(sim)
	if dot.isChanneled {
		channelDelay := dot.getChannelClipDelay()
		// Note: even if the clip delay is 0ms, need a WaitUntil so that APL is called after the channel aura fades.
		if dot.remainingTicks == 0 && dot.Spell.Unit.GCD.IsReady(sim) {
			dot.Spell.Unit.WaitUntil(sim, sim.CurrentTime+channelDelay)
		} else {
			if dot.interruptChannelIfAsked(sim) {
				return // don't schedule another tick
			}
		}
	}

	// Dot might have been disabled in tick. For channeled spells, don't reschedule
	// once all ticks are consumed. The aura may still be alive filling the GCD.
	if dot.IsActive() && (!dot.isChanneled || dot.remainingTicks > 0) {
		dot.tickAction.NextActionAt = sim.CurrentTime + dot.tickPeriod
		sim.AddPendingAction(dot.tickAction)
	}
}

func (dot *Dot) getChannelClipDelay() time.Duration {
	return dot.clipDelay
}

// A person moves on after a channel a little sooner or later each time, so with a range set each channel draws its
// clip delay from it when it starts, and every clip check of that channel reads the draw.
func (dot *Dot) drawChannelClipDelay(sim *Simulation) {
	unit := dot.Spell.Unit
	dot.clipDelay = unit.ChannelClipDelay
	if unit.channelClipDelayMax > unit.ChannelClipDelay {
		dot.clipDelay = time.Duration(sim.RollWithLabel(float64(unit.ChannelClipDelay), float64(unit.channelClipDelayMax), "Channel Clip Delay"))
	}
}
func (dot *Dot) ChannelCanBeInterrupted(sim *Simulation) bool {
	if !dot.isChanneled {
		return false
	}

	// Channel has ended, but dot.Spell.Unit.ChanneledDot hasn't been cleared yet, meaning the Aura is still active.
	if dot.remainingTicks == 0 {
		return false
	}

	// APL specifies that the channel should be continued.
	apl := dot.Spell.Unit.Rotation
	if (apl.interruptChannelIf == nil) || !apl.interruptChannelIf.GetBool(sim) {
		return false
	}

	return true
}

func newDot(config Dot) *Dot {
	dot := &config

	dot.tickPeriod = dot.BaseTickLength
	dot.Duration = dot.tickPeriod * time.Duration(dot.BaseTickCount)
	dot.tickFn = dot.periodicTick

	dot.ApplyOnGain(func(aura *Aura, sim *Simulation) {
		dot.shortTickAt = NeverExpires
		dot.scheduleTick(sim, sim.CurrentTime+dot.tickPeriod)
		if dot.isChanneled {
			// Starting a channel ends the unit's running one with no further tick. That end clears the
			// channel state and the rotation's interrupt condition, so it runs before this channel takes them.
			if running := dot.Spell.Unit.ChanneledDot; running != nil {
				running.stopTicking(sim)
				running.Deactivate(sim)
			}
			// The claim credits the regen up to the channel, so it runs before the channel counts as up.
			dot.paidMana = dot.Spell.Unit.claimChannelPayment(dot)
			dot.drawChannelClipDelay(sim)
			dot.Spell.Unit.ChanneledDot = dot
			if rotation := dot.Spell.Unit.Rotation; rotation != nil {
				rotation.adoptChannelAction(dot)
			}
		}
	})
	dot.ApplyOnExpire(func(aura *Aura, sim *Simulation) {
		// the core scheduling fails to process ticks first so we need to apply the last tick
		// A channel whose last tick has run keeps its tick action at that time, as one cut short does.
		if (dot.tickAction.NextActionAt == sim.CurrentTime || dot.shortTickAt == sim.CurrentTime) && !(dot.isChanneled && dot.remainingTicks == 0) {
			dot.remainingTicks--
			dot.ticksDone++
			dot.TickOnce(sim)
		}

		dot.cancelTick(sim)
		if dot.isChanneled {
			channelDelay := dot.getChannelClipDelay()
			if dot.Spell.Unit.channelPaidMana() {
				dot.Spell.Unit.creditManaRegen(sim)
			}
			dot.Spell.Unit.ChanneledDot = nil
			if rotation := dot.Spell.Unit.Rotation; rotation != nil {
				rotation.interruptChannelIf = nil
				rotation.allowChannelRecastOnInterrupt = false
			}
			// Note: even if clip delay is 0ms, always schedule rotation here so APL fires
			// after ChanneledDot is cleared.
			if dot.Spell.Unit.GCD.IsReady(sim) {
				dot.Spell.Unit.WaitUntil(sim, sim.CurrentTime+channelDelay)
			}
			for _, handler := range dot.Spell.Unit.channelEndHandlers {
				handler(sim, dot)
			}
			// track time metrics for channels
			dot.Spell.SpellMetrics[aura.Unit.UnitIndex].TotalCastTime += dot.fadeTime - dot.StartedAt()
		}

		dot.SnapshotAttackerMultiplier = 0
		dot.SnapshotBaseDamage = 0
	})

	return dot
}

type DotArray []*Dot

func (dots DotArray) Get(target *Unit) *Dot {
	return dots[target.UnitIndex]
}

// Calls do for each target's dot in unit order, then for the area's.
func (spell *Spell) eachDot(do func(dot *Dot)) {
	for _, dot := range spell.dots {
		if dot != nil {
			do(dot)
		}
	}
	if spell.aoeDot != nil {
		do(spell.aoeDot)
	}
}

func (spell *Spell) createDots(config DotConfig, isHot bool) {
	if config.NumberOfTicks == 0 && config.TickLength == 0 {
		return
	}

	if config.PeriodicDamageMultiplier == 0 {
		config.PeriodicDamageMultiplier = 1
	}

	if config.Spell == nil {
		config.Spell = spell
	}
	dot := Dot{
		Spell: config.Spell,

		remainingTicks:       config.NumberOfTicks,
		BaseTickCount:        config.NumberOfTicks,
		BaseTickLength:       config.TickLength,
		onSnapshot:           config.OnSnapshot,
		onTick:               config.OnTick,
		affectedByCastSpeed:  config.AffectedByCastSpeed,
		affectedByRealHaste:  config.AffectedByRealHaste,
		hasteReducesDuration: config.HasteReducesDuration,
		isChanneled:          config.Spell.Flags.Matches(SpellFlagChanneled),

		BonusCoefficient:         config.BonusCoefficient,
		BaseDurationMultiplier:   1,
		PeriodicDamageMultiplier: config.PeriodicDamageMultiplier,
	}

	auraConfig := config.Aura
	if auraConfig.ActionID.IsEmptyAction() {
		auraConfig.ActionID = dot.Spell.ActionID
	}
	if dot.Spell.Flags.Matches(SpellFlagBleed) {
		if auraConfig.Tag != "" {
			panic("bleed dot " + auraConfig.Label + " carries the tag " + auraConfig.Tag + ", so it cannot carry " + BleedAuraTag)
		}
		auraConfig.Tag = BleedAuraTag
	}

	caster := dot.Spell.Unit
	if config.RankGroup != "" && !dot.isChanneled {
		if config.Rank <= 0 {
			panic("dot " + auraConfig.Label + " joins rank group " + config.RankGroup + " without a Rank")
		}
		dot.rankGroup = caster.dotRankGroup(config.RankGroup)
		if !config.IsAOE {
			dot.rank = config.Rank
		}
	}

	if config.IsAOE || config.SelfOnly {
		dot.Aura = caster.GetOrRegisterAura(auraConfig)
		spell.aoeDot = newDot(dot)
		spell.aoeDot.joinRankGroup()
	} else {
		auraConfig.Label += "-" + strconv.Itoa(int(caster.UnitIndex))
		if spell.dots == nil {
			spell.dots = make([]*Dot, len(caster.Env.AllUnits))
		}
		for _, target := range caster.Env.AllUnits {
			if isHot != caster.IsOpponent(target) {
				dot.Aura = target.GetOrRegisterAura(auraConfig)
				spell.dots[target.UnitIndex] = newDot(dot)
				spell.dots[target.UnitIndex].joinRankGroup()
			}
		}
	}
}

func (unit *Unit) dotRankGroup(key string) *dotRankGroup {
	if unit.dotRankGroups == nil {
		unit.dotRankGroups = make(map[string]*dotRankGroup)
	}
	group := unit.dotRankGroups[key]
	if group == nil {
		group = &dotRankGroup{dots: make([][]*Dot, len(unit.Env.AllUnits))}
		unit.dotRankGroups[key] = group
	}
	return group
}

// Ranks sharing one aura would read each other as up and run each other's callbacks.
func (dot *Dot) joinRankGroup() {
	if dot.rankGroup == nil {
		return
	}
	members := &dot.rankGroup.dots[dot.Unit.UnitIndex]
	for _, other := range *members {
		if other.Aura == dot.Aura {
			panic("ranks " + other.Spell.ActionID.String() + " and " + dot.Spell.ActionID.String() +
				" share the aura " + dot.Label + ": each rank needs a label of its own")
		}
	}
	*members = append(*members, dot)
	dot.rankGroup.maxRank = max(dot.rankGroup.maxRank, dot.rank)
}

type DotState struct {
	AuraState

	SnapshotBaseDamage         float64
	SnapshotAttackerMultiplier float64
	TicksRemaining             int32
	TicksDone                  int32
	TickPeriod                 time.Duration
	NextTickIn                 time.Duration
}

func (dot *Dot) SaveState(sim *Simulation) DotState {
	aura := dot.Aura.SaveState(sim)
	return DotState{
		AuraState:                  aura,
		SnapshotBaseDamage:         dot.SnapshotBaseDamage,
		SnapshotAttackerMultiplier: dot.SnapshotAttackerMultiplier,
		TicksRemaining:             dot.remainingTicks,
		TicksDone:                  dot.ticksDone,
		TickPeriod:                 dot.tickPeriod,
		NextTickIn:                 dot.NextTickAt() - sim.CurrentTime,
	}
}

func (dot *Dot) RestoreState(state DotState, sim *Simulation) {
	dot.tickPeriod = state.TickPeriod
	dot.remainingTicks = state.TicksRemaining
	dot.ticksDone = state.TicksDone
	dot.SnapshotBaseDamage = state.SnapshotBaseDamage
	dot.SnapshotAttackerMultiplier = state.SnapshotAttackerMultiplier
	dot.Aura.RestoreState(state.AuraState, sim)

	// recreate with new period, resetting the next tick.
	if dot.tickAction != nil {
		dot.cancelTick(sim)
	}
	dot.scheduleTick(sim, sim.CurrentTime+state.NextTickIn)
}
