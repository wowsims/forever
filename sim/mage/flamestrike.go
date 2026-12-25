package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerFlamestrikeSpells() {
	spellData.Flamestrike.Each(mage.registerFlamestrikeSpell)
}

// The cast names no tick spell, only an area trigger, so the cast and
// spellData.FlamestrikeTriggered pair by rank. The burn (MageSpellFlamestrikeDot) is the ground effect
// on the cast. The tick spell keeps its class flags, rank and coefficient but reports under
// the cast's id with tag 1, so its damage is the DoT line under Flamestrike's header. The burn carries
// the same id and registers first, so a lookup of that id finds the spell that holds the area dot.
//
// Tick partial resists in EV-0028. Spell Piercing in EV-0142.
func (mage *Mage) registerFlamestrikeSpell(rank int32, castRank *spelldata.Spell) {
	tickRank := spellData.FlamestrikeTriggered.Rank(rank)
	cannotCrit := tickRank.CannotCrit()
	tickDamage := tickRank.DamageEffect().RollPerTarget
	var tickSpell *core.Spell

	dotConfig := spelldata.SpellConfig(&mage.Unit, castRank, spelldata.Proc(), spelldata.Tag(1),
		spelldata.Flags(core.SpellFlagNoMetrics|core.SpellFlagNoLogs))
	dotConfig.ClassSpellMask = MageSpellFlamestrikeDot
	dotConfig.Dot = spelldata.DotConfig(castRank, castRank.Effect(dbcenums.A_PERIODIC_DUMMY, 0),
		spelldata.RankLabel(castRank, &mage.Unit))
	dotConfig.Dot.IsAOE = true
	dotConfig.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
		tickSpell.Cast(sim, target)
	}
	dotConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.AOEDot().Apply(sim)
		tickSpell.LayArea() // After Apply, which can deal a tick of the old burn that is due now, at the yards it was laid at.
	}
	dotSpell := mage.RegisterSpell(dotConfig)

	tickConfig := spelldata.SpellConfig(&mage.Unit, tickRank, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(),
		spelldata.Flags(core.SpellFlagTenthResistance))
	tickConfig.ActionID = dotSpell.ActionID
	tickConfig.ClassSpellMask = MageSpellFlamestrikeDot
	tickConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		outcome := spell.OutcomeMagicHitAndCrit
		if cannotCrit {
			outcome = spell.OutcomeMagicHit
		}
		spell.CalcAndDealAoeDamageWithVariance(sim, outcome, tickDamage)
	}
	tickSpell = mage.RegisterSpell(tickConfig)

	config := spelldata.SpellConfig(&mage.Unit, castRank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellFlamestrike
	config.RelatedDotSpell = dotSpell

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, castRank.DamageEffect().RollPerTarget)
		dotSpell.Cast(sim, target)
	}

	mage.RegisterSpell(config)
}
