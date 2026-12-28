package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var arcanePowerRank = spellData.ArcanePower.Highest()

// Arcane Power
// https://www.wowhead.com/forever/spell=12042
//
// "For the next 15 sec, your spells deal 30% more damage while costing 30% more mana to cast."
func (mage *Mage) registerArcanePowerSpell() {
	// Effect 1's SPELLMOD_DAMAGE raises the direct hits and effect 3's SPELLMOD_DOT the ticks.
	mage.ArcanePowerAura = spelldata.RegisterBuff(&mage.Character, arcanePowerRank)

	config := spelldata.SpellConfig(&mage.Unit, arcanePowerRank,
		spelldata.Flags(core.SpellFlagAPL|core.SpellFlagNoOnCastComplete), spelldata.SelfBuff(mage.ArcanePowerAura))
	config.ClassSpellMask = MageSpellArcanePower

	spell := mage.RegisterSpell(config)

	mage.AddMajorCooldown(core.MajorCooldown{
		Spell: spell,
		Type:  core.CooldownTypeDPS,
	})
}
