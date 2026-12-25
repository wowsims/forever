package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerBlizzardSpell() {
	spellData.Blizzard.Each(mage.registerBlizzardRank)
}

// Each tick casts the same rank of spellData.BlizzardTriggered. The cast names no tick spell,
// only an area trigger, so the two pair by rank.
func (mage *Mage) registerBlizzardRank(rank int32, castRank *spelldata.Spell) {
	tickRank := spellData.BlizzardTriggered.Rank(rank)
	cannotCrit := tickRank.CannotCrit()

	tickConfig := spelldata.SpellConfig(&mage.Unit, tickRank, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	tickConfig.ClassSpellMask = MageSpellBlizzard
	tickConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		outcome := spell.OutcomeMagicHitAndCrit
		if cannotCrit {
			outcome = spell.OutcomeMagicHit
		}
		spell.CalcAndDealAoeDamageWithVariance(sim, outcome, tickRank.DamageEffect().RollPerTarget)
	}
	tickSpell := mage.RegisterSpell(tickConfig)

	// The cast lands on every enemy in the area as the channel starts. Arcane Concentration's roll at
	// the cast in EV-0116.
	land := spelldata.RegisterAreaCastLanding(&mage.Unit, castRank)

	config := spelldata.SpellConfig(&mage.Unit, castRank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellBlizzard
	config.Dot = spelldata.DotConfig(castRank, castRank.Effect(dbcenums.A_PERIODIC_DUMMY, 0))
	config.Dot.IsAOE = true
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
		tickSpell.Cast(sim, target)
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		land(sim, target)
		spell.AOEDot().Apply(sim)
		tickSpell.LayArea()
	}

	mage.RegisterSpell(config)
}
