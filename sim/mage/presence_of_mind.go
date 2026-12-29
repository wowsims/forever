package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var presenceOfMindRank = spellData.PresenceOfMind.Highest()

// Presence of Mind
// https://www.wowhead.com/forever/spell=12043
//
// "When activated, your next Mage spell with a casting time less than 10 sec becomes an instant
// cast spell."
func (mage *Mage) registerPresenceOfMindSpell() {
	castTimeEffect := presenceOfMindRank.EffectN(1)

	config := spelldata.AuraConfig(presenceOfMindRank)

	config.OnCastComplete = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
		if spell.MatchesFlags(castTimeEffect.ClassFlags) && spell.DefaultCast.CastTime > 0 {
			aura.Deactivate(sim)
		}
	}

	mage.PresenceOfMindAura = mage.RegisterAura(config)
	spelldata.ParseEffects(&mage.Character, mage.PresenceOfMindAura, presenceOfMindRank, spelldata.IgnoreStacks())

	spellConfig := spelldata.SpellConfig(&mage.Unit, presenceOfMindRank,
		spelldata.Flags(core.SpellFlagAPL|core.SpellFlagNoOnCastComplete), spelldata.SelfBuff(mage.PresenceOfMindAura))
	spellConfig.ClassSpellMask = MageSpellPresenceOfMind

	pomSpell := mage.RegisterSpell(spellConfig)

	mage.AddMajorCooldown(core.MajorCooldown{
		Spell: pomSpell,
		Type:  core.CooldownTypeDPS,
	})
}
