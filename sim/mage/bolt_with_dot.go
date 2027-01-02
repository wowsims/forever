package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A bolt whose landed hit applies its burn, a separate spell so class-mask mods can tell the two apart.
func (mage *Mage) registerBoltWithDot(rank *spelldata.Spell, boltMask, dotMask int64, dotFlags core.SpellFlag) {
	damage := rank.DamageEffect()

	dotConfig := spelldata.SpellConfig(&mage.Unit, rank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Tag(1), spelldata.Flags(dotFlags))
	dotConfig.ClassSpellMask = dotMask
	dotConfig.Dot = spelldata.DotConfig(rank, rank.PeriodicEffect())
	dotConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Dot(target).Apply(sim)
	}
	dot := mage.RegisterSpell(dotConfig)

	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = boltMask
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealCastResult(sim, result)
		spell.WaitTravelTime(sim, target, func(sim *core.Simulation) {
			spell.DealDamage(sim, result)
			if result.Landed() {
				dot.Cast(sim, target)
			}
		})
	}

	mage.RegisterSpell(config).RelatedDotSpell = dot
}
