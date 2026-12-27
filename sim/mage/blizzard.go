package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerBlizzardSpell() {
	spellData.Blizzard.Each(mage.registerBlizzardRank)
}

// Each tick casts the same rank of spellData.BlizzardTriggered. The cast names no tick spell,
// only an area trigger, so the two pair by rank.
func (mage *Mage) registerBlizzardRank(rank int32, castRank *spelldata.Spell) {
	tickRank := spellData.BlizzardTriggered.Rank(rank)

	tickConfig := spelldata.SpellConfig(&mage.Unit, tickRank, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	tickConfig.ClassSpellMask = MageSpellBlizzard
	tickConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, tickRank.MagicHitOutcome(spell), tickRank.DamageEffect().RollPerTarget)
	}
	tickSpell := mage.RegisterSpell(tickConfig)

	// Arcane Concentration's roll at the cast in EV-0116.
	config := spelldata.AreaChannelConfig(&mage.Unit, castRank, tickSpell)
	config.ClassSpellMask = MageSpellBlizzard
	mage.RegisterSpell(config)
}
