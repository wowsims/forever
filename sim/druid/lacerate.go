package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The weapon hit every Lacerate rank casts by script; the store carries it as an extra spell.
const lacerateHitSpellID = 414647

// The tooltip's "Causes a high amount of threat", which the game files state no effect for. The hit and Rank 5's
// ticks threaten for these multiples of their damage (EV-0034); the lower ranks' ticks take the same.
const (
	lacerateHitThreatMultiplier  = 1.5
	lacerateTickThreatMultiplier = 2.3
)

func (druid *Druid) registerLacerateSpell() {
	if !druid.Talents.Lacerate {
		return
	}
	rank := spellData.Lacerate.Highest()
	tick := rank.PeriodicDamageEffect()
	perStack := rank.EffectN(2).Percent()
	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.ThreatMultiplier = lacerateTickThreatMultiplier
	config.Dot = spelldata.DotConfig(rank, tick)
	// Each application stacks the bleed, so a tick is the spell's amount per stack.
	// The bleed gains no attack power (EV-0040).
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicDamage(sim, target, tick.AverageAt(druid.level())*float64(dot.GetStacks())*druid.rendAndTearMultiplier(target), rank.TickOutcome(dot))
	}
	// The hit is its own spell. Natural Instinct's mask covers its class flags as well as the rank's, so
	// the hit's crits and the ticks' crits both take the talent's crit damage (EV-0033). Its weapon
	// percent is not what lands; the rank's $s2 is.
	hitConfig := spelldata.SpellConfig(&druid.Unit, spelldata.MustFind(lacerateHitSpellID),
		spelldata.Melee(core.ProcMaskMeleeMHSpecial), spelldata.Proc())
	hitConfig.ThreatMultiplier = lacerateHitThreatMultiplier
	hit := druid.RegisterSpell(hitConfig)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		// The rank's cast is what misses, is dodged, parried or immune (EV-0033). The hit rolls block and
		// crit, and its No Active Defense takes block out, so it only rolls crit.
		result := spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialHitNoHitCounter)
		if !result.Landed() {
			spell.DealOutcome(sim, result)
			druid.refundOnMiss(sim, spell, result)
			return
		}
		dot := spell.Dot(target)
		stacks := int32(1)
		if dot.IsActive() {
			stacks = min(dot.GetStacks()+1, dot.MaxStacks)
		}
		// The tooltip's "$s2% weapon damage per existing application" counts the application this cast adds
		// (EV-0040).
		weapon := druid.MHWeaponDamage(sim, hit.MeleeAttackPower(target))
		damage := weapon * perStack * float64(stacks) * druid.rendAndTearMultiplier(target)
		hit.CalcAndDealDamage(sim, target, damage, hit.OutcomeMeleeSpecialBlockAndCrit)
		// A dose or refresh keeps the tick grid of the first application, and the bleed ends its duration
		// after the latest dose.
		if dot.IsActive() {
			dot.Refresh(sim)
		} else {
			dot.Apply(sim)
		}
		dot.SetStacks(sim, stacks)
	}
	druid.Lacerate = druid.RegisterSpell(config)
}
