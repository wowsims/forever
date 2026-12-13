package core

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

const ThreatPerManaGained = 0.5

// Spirit restores Spirit/4 mana per second up to 50 Spirit and 6.25 + Spirit/8 above (EV-0253).
const (
	baseManaPerSpirit  = 1.0 / 4
	bonusManaPerSpirit = 1.0 / 8
)

// Mana regenerates in 100 ms ticks (R-0036), on a grid from the start of the prepull. The ticks are not
// events: a read or a change of the mana credits the regen up to the last tick at or before it, and a
// change of max mana or of the rate the bar regenerates at credits it up to the moment itself.
const manaTickDuration = time.Second / 10

// The tail of a regen gain's log line, which the timeline reads (ui/sim/proto/combat_log/parse.ts).
const regenStretchFormat = "regenerating from %0.6fs to %0.6fs in %d ticks from %0.6fs"

type manaBar struct {
	unit     *Unit
	BaseMana float64

	currentMana float64

	manaRegenMultiplier          float64
	innervateManaRegenMultiplier float64

	manaCastingMetrics    *ResourceMetrics
	manaNotCastingMetrics *ResourceMetrics

	manaRegenBoosts       map[*Aura]*ManaRegenBoost
	activeManaRegenBoosts []*ManaRegenBoost // In the order they were gained.
	// The regen per second without the active boosts, as of the last rate change.
	unboostedRegenWhileCasting    float64
	unboostedRegenWhileNotCasting float64

	manaEnergizes []*manaEnergize

	JowManaMetrics    *ResourceMetrics
	VtManaMetrics     *ResourceMetrics
	JowiseManaMetrics *ResourceMetrics
	manaGainSpell     *Spell // Holds the threat mana gains make.

	ReplenishmentAura *Aura

	sim          *Simulation   // The sim whose ticks the regen follows; nil until the regen first starts.
	lastManaTick time.Duration // The regen is credited up to here.
	paidBy       *Spell        // The spell that last paid mana, until a channel it starts claims the payment.

	// OOM while the rotation skips a spell it wants for its mana cost, whatever it casts instead. A pass
	// the unit starts free to act updates it.
	oom          bool
	oomStartedAt time.Duration
	costBlocked  bool // The current rotation pass skipped a spell for its mana cost.
}

func (character *Character) EnableManaBar() {
	character.EnableManaBarWithModifier()
	character.Unit.SetCurrentPowerBar(ManaBar)
}

func (character *Character) EnableManaBarWithModifier() {

	if character.Unit.Type == PlayerUnit {
		// Pets might have different scaling so let them handle their scaling
		character.AddStatDependency(stats.Intellect, stats.SpellCritPercent, CritPerIntMaxLevel[character.Class])

		// Assumes all units have >= 20 intellect.
		// See https://wowwiki-archive.fandom.com/wiki/Base_mana.
		// Subtract out the non-linear part of the formula separately, so that weird
		// mana values are not included when using the stat dependency manager.
		character.AddStat(stats.Mana, 20-15*20)
		character.AddStatDependency(stats.Intellect, stats.Mana, 15)
	}

	character.manaGainSpell = character.RegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionManaGain},
	})

	character.BaseMana = character.GetBaseStats()[stats.Mana]
	character.Unit.manaBar.unit = &character.Unit
	character.manaCastingMetrics = character.NewManaMetrics(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 1})
	character.manaNotCastingMetrics = character.NewManaMetrics(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 2})
}

func (unit *Unit) HasManaBar() bool {
	return unit.manaBar.unit != nil
}

// Gets the Maxiumum mana including bonus and temporary affects that would increase your mana pool.
func (unit *Unit) MaxMana() float64 {
	return unit.stats[stats.Mana]
}

// The mana with the regen up to the last tick.
func (unit *Unit) CurrentMana() float64 {
	unit.creditManaTicks()
	return unit.currentMana
}
func (unit *Unit) CurrentManaPercent() float64 {
	return unit.CurrentMana() / unit.MaxMana()
}

func (unit *Unit) AddMana(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to add negative mana!")
	}

	oldMana := unit.CurrentMana()
	newMana := min(oldMana+amount, unit.MaxMana())

	metrics.AddEvent(amount, newMana-oldMana)

	if sim.Log != nil {
		unit.Log(sim, "Gained %0.3f mana from %s (%0.3f --> %0.3f) of %0.0f total.", amount, metrics.ActionID, oldMana, newMana, unit.MaxMana())
	}

	unit.currentMana = newMana
	unit.Metrics.ManaGained += newMana - oldMana
	unit.addManaGainThreat(sim, newMana-oldMana, metrics)
}

// Each mana gained is ThreatPerManaGained threat, split between the targets in combat at the time.
// Regen makes none, and neither does a source marked NoThreat. Vampiric Touch's mana is the priest's
// threat, which the priest code adds.
func (mb *manaBar) addManaGainThreat(sim *Simulation, gain float64, metrics *ResourceMetrics) {
	if gain <= 0 || mb.manaGainSpell == nil || metrics.NoThreat ||
		metrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}) ||
		metrics.ActionID.SameActionIgnoreTag(ActionID{SpellID: 34917}) {
		return
	}
	mb.manaGainSpell.SpellMetrics[0].Casts++
	mb.manaGainSpell.ApplySplitThreat(sim, gain*ThreatPerManaGained)
}

func (unit *Unit) SpendMana(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to spend negative mana!")
	}

	newMana := unit.CurrentMana() - amount
	metrics.AddEvent(-amount, -amount)

	if sim.Log != nil {
		unit.Log(sim, "Spent %0.3f mana from %s (%0.3f --> %0.3f) of %0.0f total.", amount, metrics.ActionID, unit.CurrentMana(), newMana, unit.MaxMana())
	}

	unit.currentMana = newMana
	unit.Metrics.ManaSpent += amount
}

func (mb *manaBar) doneIteration(sim *Simulation) {
	if mb.unit == nil {
		return
	}

	mb.creditManaTicks()
	mb.EndOOMEvent(sim)
}

// Returns the rate of mana regen per second from mp5.
func (unit *Unit) MP5ManaRegenPerSecond() float64 {
	return unit.stats[stats.MP5] / 5.0
}

// Returns the rate of mana regen per second from spirit.
func (unit *Unit) SpiritManaRegenPerSecond() float64 {
	return regenFromSpirit(unit.stats[stats.Spirit], baseManaPerSpirit, bonusManaPerSpirit)
}

// Spirit's mana and health regen: basePerSpirit for each of the first 50 Spirit, bonusPerSpirit for each above.
func regenFromSpirit(spirit float64, basePerSpirit float64, bonusPerSpirit float64) float64 {
	return basePerSpirit*min(spirit, 50) + bonusPerSpirit*max(spirit-50, 0)
}

// Innervate multiplies Spirit regen and MP5, but a periodic energize aura ticks its own amount under
// it (EV-0114). Taking Innervate's surplus on that share back off keeps a factor of 1 bit-exact.
// Skyborne Energized's multiplier scales all of it.
func (unit *Unit) multipliedManaRegen(spiritRegen float64, innervate float64) float64 {
	return ((unit.MP5ManaRegenPerSecond()+spiritRegen)*innervate - unit.PseudoStats.EnergizeMP5/5.0*(innervate-1)) * unit.manaRegenMultiplier
}

// Returns the rate of mana regen per second, assuming this unit is
// considered to be casting.
func (unit *Unit) ManaRegenPerSecondWhileCasting() float64 {
	// The shares of spirit regen that continue while casting add up to at most all of it.
	return unit.multipliedManaRegen(unit.SpiritManaRegenPerSecond()*unit.PseudoStats.SpiritRegenMultiplier*min(unit.PseudoStats.SpiritRegenRateCasting, 1),
		unit.innervateManaRegenMultiplier)
}

// Returns the rate of mana regen per second, assuming this unit is
// considered to be not casting.
func (unit *Unit) ManaRegenPerSecondWhileNotCasting() float64 {
	return unit.multipliedManaRegen(unit.SpiritManaRegenPerSecond()*unit.PseudoStats.SpiritRegenMultiplier, unit.innervateManaRegenMultiplier)
}

// Recomputes the regen rates the mana bar ticks at, after crediting the regen so far at the old ones.
// Without a Simulation there is no regen to credit yet.
func (unit *Unit) UpdateManaRegenRates(sim *Simulation) {
	if sim != nil {
		unit.creditManaRegen(sim)
	}
	unit.manaRegenWhileCasting = unit.ManaRegenPerSecondWhileCasting()
	unit.manaRegenWhileNotCasting = unit.ManaRegenPerSecondWhileNotCasting()
	unit.updateUnboostedManaRegen()
	for _, energize := range unit.manaEnergizes {
		energize.ticking = energize.mp5
	}
}

// A buff that raises the mana regen for a while, such as Innervate or Evocation. The regen it adds
// goes to the buff's own metrics, so the regen rows show the unit's own regen and the buff's row shows
// what it added. The mana the unit gains is the same either way.
type ManaRegenBoost struct {
	metrics *ResourceMetrics

	SpiritMult   float64 // Its factor on PseudoStats.SpiritRegenMultiplier.
	Innervate    float64 // Its factor on the Innervate multiplier.
	CastingShare float64 // What it adds to PseudoStats.SpiritRegenRateCasting.

	// The regen per second it adds, as of the last rate change.
	addedWhileCasting    float64
	addedWhileNotCasting float64
}

// The tag on the metrics of a buff's share of the regen, a boost's or an energize buff's. The aura
// often shares its spell's action ID, whose mana cost has metrics of its own (a druid's own
// Innervate), and two metrics under one ID do not combine.
const manaRegenBoostTag = 99997

// The metrics for a buff's share of the regen, tagged manaRegenBoostTag. Every buff of one spell (the
// player's copy, the external one) shares them.
func (unit *Unit) regenBuffMetrics(actionID ActionID) *ResourceMetrics {
	id := actionID.WithTag(manaRegenBoostTag)
	for _, metrics := range unit.Metrics.resources {
		if metrics.ActionID == id && metrics.Type == proto.ResourceType_ResourceTypeMana {
			return metrics
		}
	}
	return unit.NewManaMetrics(id)
}

// The MP5 of the buffs of one spell that restore mana on a period, such as Mana Spring or Blessing of
// Wisdom. It is part of the unit's MP5 and EnergizeMP5. The regen credits its share to the spell's own
// metrics, so the results list it the way the combat log does.
type manaEnergize struct {
	mp5     float64
	ticking float64 // The MP5 the regen rates hold, as of the last rate change.
	metrics *ResourceMetrics
}

// The MP5 field of the spell's energize buffs on this unit, which the buffs add their MP5 to as they
// come and go.
func (unit *Unit) ManaEnergizeMP5(spellID int32) *float64 {
	metrics := unit.regenBuffMetrics(ActionID{SpellID: spellID})
	for _, energize := range unit.manaEnergizes {
		if energize.metrics == metrics {
			return &energize.mp5
		}
	}
	energize := &manaEnergize{metrics: metrics}
	unit.manaEnergizes = append(unit.manaEnergizes, energize)
	return &energize.mp5
}

// The boost the aura gives, made on the first call. A caller that changes a regen field while the
// aura is up tells the boost the same change.
func (unit *Unit) ManaRegenBoost(aura *Aura) *ManaRegenBoost {
	if boost := unit.manaRegenBoosts[aura]; boost != nil {
		return boost
	}
	boost := &ManaRegenBoost{metrics: unit.regenBuffMetrics(aura.ActionID), SpiritMult: 1, Innervate: 1}
	if unit.manaRegenBoosts == nil {
		unit.manaRegenBoosts = make(map[*Aura]*ManaRegenBoost)
	}
	unit.manaRegenBoosts[aura] = boost

	// The fields may change before the aura counts as up (an exclusive category applies them first) or
	// after, so listing and unlisting the boost credits the regen so far under the old split and then
	// recomputes it.
	aura.ApplyOnGain(func(_ *Aura, sim *Simulation) {
		unit.creditManaRegen(sim)
		unit.activeManaRegenBoosts = append(unit.activeManaRegenBoosts, boost)
		unit.UpdateManaRegenRates(sim)
	}).ApplyOnExpire(func(_ *Aura, sim *Simulation) {
		unit.creditManaRegen(sim)
		unit.activeManaRegenBoosts = slices.DeleteFunc(unit.activeManaRegenBoosts, func(b *ManaRegenBoost) bool { return b == boost })
		unit.UpdateManaRegenRates(sim)
	})
	return boost
}

// Takes the active boosts' factors back out of the regen rates, the most recently gained first: each
// boost adds the difference its own factors make on top of the boosts gained before it, and what is
// left is the unit's own regen. A boost whose factors are at 1 adds nothing, and so does one that lowers
// the regen: what it takes comes off the boosts gained before it and then off the unit's own regen, so
// the rows still add up to the regen.
func (unit *Unit) updateUnboostedManaRegen() {
	casting, notCasting := unit.manaRegenWhileCasting, unit.manaRegenWhileNotCasting
	spiritMult, share, innervate := unit.PseudoStats.SpiritRegenMultiplier, unit.PseudoStats.SpiritRegenRateCasting, unit.innervateManaRegenMultiplier
	spiritRegenBase := unit.SpiritManaRegenPerSecond()
	lostCasting, lostNotCasting := 0.0, 0.0
	for i := len(unit.activeManaRegenBoosts) - 1; i >= 0; i-- {
		boost := unit.activeManaRegenBoosts[i]
		spiritMult /= boost.SpiritMult
		share -= boost.CastingShare
		innervate /= boost.Innervate
		spiritRegen := spiritRegenBase * spiritMult
		withoutCasting := unit.multipliedManaRegen(spiritRegen*min(max(share, 0), 1), innervate)
		withoutNotCasting := unit.multipliedManaRegen(spiritRegen, innervate)
		addedCasting, addedNotCasting := casting-withoutCasting+lostCasting, notCasting-withoutNotCasting+lostNotCasting
		boost.addedWhileCasting, boost.addedWhileNotCasting = max(addedCasting, 0), max(addedNotCasting, 0)
		lostCasting, lostNotCasting = min(addedCasting, 0), min(addedNotCasting, 0)
		casting, notCasting = withoutCasting, withoutNotCasting
	}
	unit.unboostedRegenWhileCasting, unit.unboostedRegenWhileNotCasting = casting+lostCasting, notCasting+lostNotCasting
}

// The regen so far is credited first: addRegen reads the multiplier to size the energize buffs' ticks.
func (unit *Unit) MultiplyManaRegenSpeed(sim *Simulation, multiplier float64) {
	if sim != nil {
		unit.creditManaRegen(sim)
	}
	unit.manaRegenMultiplier *= multiplier
	unit.UpdateManaRegenRates(sim)
}

func (unit *Unit) MultiplyInnervateManaRegenSpeed(sim *Simulation, multiplier float64) {
	unit.innervateManaRegenMultiplier *= multiplier
	unit.UpdateManaRegenRates(sim)
}

// Credits the regen up to the current time, for a change of the rate it comes at or of max mana.
func (mb *manaBar) creditManaRegen(sim *Simulation) {
	if mb.sim != nil {
		mb.creditRegenUntil(sim, sim.CurrentTime)
	}
}

// Credits the regen before a stat change, up to now when the change moves max mana, so the regen before it
// counts under the old max.
func (unit *Unit) creditManaBeforeStatChange(sim *Simulation, newMaxMana float64) {
	if newMaxMana != unit.MaxMana() {
		unit.creditManaRegen(sim)
	} else {
		unit.creditManaTicks()
	}
}

// Credits the regen up to the last tick at or before now. A change of what the regen reads (the mana,
// a channel) credits it first, so the regen before the change counts as it stood.
func (mb *manaBar) creditManaTicks() {
	if mb.sim == nil {
		return
	}
	if tick := mb.sim.manaTicks.last(mb.sim.CurrentTime); tick > mb.lastManaTick {
		mb.creditRegenUntil(mb.sim, tick)
	}
}

// Credits the regen from the last credit up to until. Up to the end of the five-second rule window, or
// all of it while a paid channel runs, it comes at the casting rate, and after that at the full rate.
func (mb *manaBar) creditRegenUntil(sim *Simulation, until time.Duration) {
	if until <= mb.lastManaTick {
		return
	}
	unit := mb.unit
	from := mb.lastManaTick
	mb.lastManaTick = until
	if !unit.IsEnabled() {
		return
	}

	castingUntil := until
	if !unit.channelPaidMana() {
		castingUntil = max(from, min(unit.PseudoStats.FiveSecondRuleRefreshTime, until))
	}
	if castingUntil > from {
		mb.addRegen(sim, from, castingUntil, true)
	}
	if until > castingUntil {
		mb.addRegen(sim, castingUntil, until, false)
	}
}

// Adds the regen between from and until as one gain, capped at max mana once, and splits what it records:
// each active boost's addition and each energize buff's ticks to their own metrics and the rest to the
// regen row, each with its share of what the cap let through. Each row counts the ticks the stretch shows
// as its events. Regen makes no threat.
func (mb *manaBar) addRegen(sim *Simulation, from, until time.Duration, casting bool) {
	unit := mb.unit
	seconds := (until - from).Seconds()
	ticks := int32((sim.manaTicks.last(until) - sim.manaTicks.last(from)) / manaTickDuration)
	amount, own, metrics := unit.manaRegenWhileNotCasting*seconds, unit.unboostedRegenWhileNotCasting*seconds, unit.manaNotCastingMetrics
	if casting {
		amount, own, metrics = unit.manaRegenWhileCasting*seconds, unit.unboostedRegenWhileCasting*seconds, unit.manaCastingMetrics
	}
	if amount <= 0 {
		return
	}
	boosted := own < amount
	own = min(max(own, 0), amount)

	energizedMP5 := 0.0
	for _, energize := range mb.manaEnergizes {
		energizedMP5 += energize.ticking
	}

	oldMana := mb.currentMana
	newMana := min(oldMana+amount, unit.MaxMana())
	if !boosted && energizedMP5 == 0 {
		metrics.addEvents(ticks, amount, newMana-oldMana)
	} else {
		// The ticks Innervate leaves unscaled (multipliedManaRegen) are the ones manaRegenMultiplier scales. They
		// come out of the unit's own regen, at most all of it.
		perMP5 := unit.manaRegenMultiplier * seconds / 5
		if energizedMP5 > 0 {
			perMP5 = min(perMP5, own/energizedMP5)
		}

		share := (newMana - oldMana) / amount
		for _, energize := range mb.manaEnergizes {
			if ticked := energize.ticking * perMP5; ticked > 0 {
				energize.metrics.addEvents(ticks, ticked, ticked*share)
				own -= ticked
			}
		}
		if own > 0 {
			metrics.addEvents(ticks, own, own*share)
		}
		for _, boost := range mb.activeManaRegenBoosts {
			added := boost.addedWhileNotCasting * seconds
			if casting {
				added = boost.addedWhileCasting * seconds
			}
			if boosted && added > 0 {
				boost.metrics.addEvents(ticks, added, added*share)
			}
		}
	}

	if sim.Log != nil {
		mb.logRegen(sim, from, until, amount, amount-own, oldMana, newMana, metrics)
	}

	mb.currentMana = newMana
	unit.Metrics.ManaGained += newMana - oldMana
}

// Logs a regen gain with the stretch it covers, so the timeline can show the mana at every tick in it.
// The last tick, at the end of the stretch or at the log time if that comes first, shows the mana after
// the gain.
func (mb *manaBar) logRegen(sim *Simulation, from, until time.Duration, amount, buffed, oldMana, newMana float64, metrics *ResourceMetrics) {
	first, last := sim.manaTicks.after(from), until
	if (until-sim.manaTicks.first)%manaTickDuration != 0 {
		last = sim.manaTicks.after(until)
	}
	buffs := ""
	if buffed > 0 {
		buffs = fmt.Sprintf(", %0.3f of it from regen buffs", buffed)
	}
	mb.unit.Log(sim, "Gained %0.3f mana from %s%s (%0.3f --> %0.3f) of %0.0f total, "+regenStretchFormat+".",
		amount, metrics.ActionID, buffs, oldMana, newMana, mb.unit.MaxMana(),
		from.Seconds(), until.Seconds(), (last-first)/manaTickDuration+1, first.Seconds())
}

// Starts the regen over at the current time, as a summoned pet's bar does; the regen before it is lost.
func (mb *manaBar) restartRegen(sim *Simulation) {
	mb.lastManaTick = sim.CurrentTime
}

// Whether the unit is channeling a spell it paid mana for. The five seconds count from the channel's
// start, but regen stays at the casting rate until the channel ends, however it ends.
func (unit *Unit) channelPaidMana() bool {
	return unit.ChanneledDot != nil && unit.ChanneledDot.paidMana
}

// Whether the starting channel's cast paid mana: its own spell's, or the spell whose RelatedDotSpell it is.
// The regen up to the channel counts as it stood before the channel.
func (mb *manaBar) claimChannelPayment(dot *Dot) bool {
	mb.creditManaTicks()
	paidBy := mb.paidBy
	mb.paidBy = nil
	return paidBy != nil && (paidBy == dot.Spell || paidBy.RelatedDotSpell == dot.Spell)
}

// Returns how long the unit waits for its regen to reach desiredMana, up to the tick that shows it,
// assuming it uses no mana in the meantime. The regen counts from the last credit, which the mana read
// shows. It runs at the casting rate for the rest of the five-second rule window or of a paid channel,
// whichever ends later, and at the full rate after it.
func (unit *Unit) TimeUntilManaRegen(sim *Simulation, desiredMana float64) time.Duration {
	manaNeeded := desiredMana - unit.CurrentMana()
	if manaNeeded <= 0 {
		return 0
	}

	from := unit.lastManaTick
	window := max(unit.PseudoStats.FiveSecondRuleRefreshTime-from, 0)
	if unit.channelPaidMana() {
		window = max(window, sim.CurrentTime+unit.ChanneledDot.RemainingDuration(sim)-from)
	}

	var regenTime time.Duration
	if castingMana := unit.manaRegenWhileCasting * window.Seconds(); manaNeeded <= castingMana {
		regenTime = DurationFromSeconds(manaNeeded / unit.manaRegenWhileCasting)
	} else if unit.manaRegenWhileNotCasting > 0 {
		regenTime = window + DurationFromSeconds((manaNeeded-castingMana)/unit.manaRegenWhileNotCasting)
	} else {
		return NeverExpires
	}

	reachedAt, nextTick := from+regenTime, sim.manaTicks.after(sim.CurrentTime)
	if reachedAt <= nextTick {
		return nextTick - sim.CurrentTime
	}
	ticks := (reachedAt - nextTick + manaTickDuration - 1) / manaTickDuration
	return nextTick + ticks*manaTickDuration - sim.CurrentTime
}

// The grid the mana bars show their regen on.
type manaTicks struct {
	first time.Duration // The start of the prepull, where the grid starts.
}

func (mt *manaTicks) reset(sim *Simulation) {
	mt.first = sim.Environment.PrepullStartTime()
}

// The last tick at or before t.
func (mt *manaTicks) last(t time.Duration) time.Duration {
	return mt.first + (t-mt.first)/manaTickDuration*manaTickDuration
}

// The first tick after t.
func (mt *manaTicks) after(t time.Duration) time.Duration {
	return mt.first + ((t-mt.first)/manaTickDuration+1)*manaTickDuration
}

// Starts the regen of every mana bar, counting from the start of the prepull.
func (sim *Simulation) enableManaTicks() {
	enable := func(mb *manaBar) {
		mb.sim = sim
		mb.lastManaTick = sim.manaTicks.first
	}
	for _, party := range sim.Raid.Parties {
		for _, player := range party.Players {
			character := player.GetCharacter()
			if character.HasManaBar() {
				enable(&character.manaBar)
			}

			for _, petAgent := range character.PetAgents {
				if pet := petAgent.GetPet(); pet.HasManaBar() {
					enable(&pet.manaBar)
				}
			}
		}
	}
}

func (mb *manaBar) reset() {
	if mb.unit == nil {
		return
	}

	mb.currentMana = mb.unit.MaxMana()

	mb.manaRegenMultiplier = 1.0
	mb.innervateManaRegenMultiplier = 1.0

	mb.oom = false
	mb.paidBy = nil
}

func (mb *manaBar) IsOOM() bool {
	return mb.oom
}

// Pets keep no OOM metrics, so they never go OOM.
func (mb *manaBar) StartOOMEvent(sim *Simulation) {
	if mb.oom || mb.unit.Type == PetUnit {
		return
	}
	mb.oom = true
	mb.oomStartedAt = sim.CurrentTime
	mb.unit.Metrics.MarkOOM(sim)
}
func (mb *manaBar) EndOOMEvent(sim *Simulation) {
	if !mb.oom {
		return
	}
	mb.oom = false
	mb.unit.Metrics.AddOOMTime(sim, sim.CurrentTime-mb.oomStartedAt)
}

type ManaCostOptions struct {
	BaseCostPercent float64 // The cost of the spell as a percentage (0-100) of the unit's base mana, rounded to the nearest whole mana.
	FlatCost        int32   // Alternative to BaseCostPercent for giving a flat value.
	PercentModifier float64 // Will default to 1. PercentModifier stored as a float i.e. 40% reduction is (0.6 multiplier) to the base cost
}
type ManaCost struct {
	ResourceMetrics *ResourceMetrics
}

func newManaCost(spell *Spell, options ManaCostOptions) *SpellCost {
	return &SpellCost{
		spell:                   spell,
		BaseCost:                TernaryInt32(options.FlatCost > 0, options.FlatCost, int32(math.Round(options.BaseCostPercent*spell.Unit.BaseMana/100))),
		PercentModifier:         TernaryFloat64(options.PercentModifier == 0, 1, options.PercentModifier),
		AdditivePercentModifier: 1,
		ResourceCostImpl: &ManaCost{
			ResourceMetrics: spell.Unit.NewManaMetrics(spell.ActionID),
		},
	}
}

// A running hardcast pays its cost when it completes. The mana left after that is what counts.
func (unit *Unit) manaAfterHardcast(sim *Simulation) float64 {
	mana := unit.CurrentMana()
	if unit.hardcastRuns(sim) {
		mana -= unit.Hardcast.Cost
	}
	return mana
}

// For a rotation that checks a mana cost itself: the current pass skips a spell it wants for its cost.
func (mb *manaBar) SkipForMana() {
	mb.costBlocked = true
}

func (mc *ManaCost) MeetsRequirement(sim *Simulation, spell *Spell) bool {
	spell.CurCast.Cost = spell.Cost.GetCurrentCost()
	return spell.CurCast.Cost <= 0 || spell.Unit.manaAfterHardcast(sim) >= spell.CurCast.Cost
}
func (mc *ManaCost) CostFailureReason(sim *Simulation, spell *Spell) string {
	return fmt.Sprintf("not enough mana (Mana After Cast = %0.03f, Mana Cost = %0.03f)", spell.Unit.manaAfterHardcast(sim), spell.CurCast.Cost)
}
func (mc *ManaCost) SpendCost(sim *Simulation, spell *Spell) {
	spell.Unit.paidBy = nil
	if spell.CurCast.Cost > 0 {
		if spell.Unit.PseudoStats.FiveSecondRuleRefreshTime < sim.CurrentTime {
			spell.Unit.creditManaRegen(sim)
		}
		spell.Unit.SpendMana(sim, spell.CurCast.Cost, mc.ResourceMetrics)
		spell.Unit.paidBy = spell
		spell.Unit.PseudoStats.FiveSecondRuleRefreshTime = max(sim.CurrentTime+time.Second*5, spell.Unit.Hardcast.Expires)
	}
}
func (mc *ManaCost) IssueRefund(_ *Simulation, _ *Spell) {}
