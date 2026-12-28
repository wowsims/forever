package spelldata

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
)

// Attaches to a charged buff the listener that uses its charges, as the buff spell states it, and
// returns that listener. A cast uses one charge however many targets it hits. The spells that
// use one are the ones the buff's proc effect names. A buff whose proc effect names none states them
// on its spell modifiers instead, and the charge goes to the spells the buff modifies. An option that
// sets the trigger to CallbackOnCastComplete uses the charge as the cast completes, once its hits
// have rolled, so no spell landing after it takes the charge.
// A condition an option sets narrows the spells that use it, and a hit it turns away marks no
// channel. A charge gained while a channel the class flags name is running is still kept for that
// channel's end.
//
// A channel is one cast for a buff that names its spells by class flags: the charge stays up for
// every tick and every target, and is used when the channel ends. A channel the buff's class flags
// name uses it once the channel has started, even when its cast lands nothing itself. A listener on
// the cast counts a channeled cast as the channel only while the channel runs, so one that starts none
// uses the charge like any other cast. A tick that is a proc the buff cannot proc from is not heard,
// so a channel of such ticks the class flags do not name leaves the charge up. Wand Shoot is no such
// channel: each shot uses a charge like any hit, and so do other hits while wanding. A buff that names
// no spells keeps nothing for a channel: the first hit it hears uses the charge as it lands, a
// channel's missile included (EV-0162).
// TODO: For a buff that names its spells, a tick that lands after its channel ends, a missile still in
// flight, misses the charge. For one that names none, a missile in flight when a crit uses the charge
// keeps the crit it rolled with the buff up.
func AttachChargeSpender(character *core.Character, buff *core.Aura, s *Spell, name string, opts ...ProcOpt) core.ProcTrigger {
	classFlags := chargeClassFlags(character, s)
	keepsForChannel := !classFlags.IsZero()
	firstHit, resetFirstHit := core.OncePerCast()
	channelHit := false
	buff.ApplyOnGain(func(_ *core.Aura, _ *core.Simulation) {
		resetFirstHit()
		channel := character.ChanneledDot
		// A channel with no ticks left only waits out the GCD.
		channelHit = channel != nil && channel.RemainingTicks() > 0 && channel.Spell.MatchesFlags(classFlags)
	})

	character.OnChannelEnd(func(sim *core.Simulation, _ *core.Dot) {
		if channelHit && buff.IsActive() {
			channelHit = false
			buff.RemoveStack(sim)
		}
	})

	spender := ProcTrigger(character, s, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		buff.RemoveStack(sim)
	}, opts...)
	spender.Name = name
	spender.ClassFlags = classFlags
	onCast := spender.Callback.Matches(core.CallbackOnCastComplete)
	if onCast {
		spender.TriggerImmediately = true
	}
	narrows := spender.ExtraCondition
	spender.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
		if narrows != nil && !narrows(sim, spell, result) {
			return false
		}
		// The channel's own hit lands before its dot starts, its ticks while it runs, and its cast
		// completes once it runs. A hit the wearer takes is not part of the channel.
		channel := character.ChanneledDot
		inChannel := channel != nil && !character.Wand.IsShoot(channel.Spell)
		channelsOwnHit := !onCast && spell.Flags.Matches(core.SpellFlagChanneled)
		if keepsForChannel && spell.Unit == &character.Unit && !character.Wand.IsShoot(spell) && (inChannel || channelsOwnHit) {
			channelHit = true
			return false
		}
		// A cast completes once, so a listener on the cast needs no first-hit check.
		return onCast || firstHit(sim, spell)
	}

	buff.AttachProcTriggerCallback(&character.Unit, spender)

	// A buff holds one cast listener. A spender that hears casts reserves the charge for a channel's
	// cast in its own condition.
	if keepsForChannel && !onCast {
		buff.AttachProcTriggerCallback(&character.Unit, core.ProcTrigger{
			Name:               name + " - Channel",
			Callback:           core.CallbackOnCastComplete,
			SpellFlags:         core.SpellFlagChanneled,
			ClassFlags:         spender.ClassFlags,
			TriggerImmediately: true,
			ExtraCondition: func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) bool {
				return character.IsChanneling()
			},
			Handler: func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				channelHit = true
			},
		})
	}
	return spender
}

// The charge goes to the first cast result, a miss, dodge or parry included, for AttachChargeSpender.
func SpentByAnyResult() ProcOpt {
	return func(_ *core.Character, trigger *core.ProcTrigger) {
		trigger.Callback = core.CallbackOnCastResult
		trigger.Outcome = core.OutcomeEmpty
		trigger.RequireDamageDealt = false
		trigger.RequireDamageComponent = false
		trigger.TriggerImmediately = true
	}
}

func chargeClassFlags(character *core.Character, s *Spell) core.ClassFlags {
	flags := rowClassFlags(s)
	if flags.IsZero() {
		flags = spellModClassFlags(s)
	}
	if othersFamily(character, flags) {
		return core.ClassFlags{}
	}
	return flags
}

func spellModClassFlags(s *Spell) core.ClassFlags {
	for i := range s.Effects {
		e := &s.Effects[i]
		if (e.Aura == dbcenums.A_ADD_FLAT_MODIFIER || e.Aura == dbcenums.A_ADD_PCT_MODIFIER) && !e.ClassFlags.IsZero() {
			return e.ClassFlags
		}
	}
	return core.ClassFlags{}
}
