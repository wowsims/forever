package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A channel over an area: its periodic dummy (effect 3) fires its rank's wave at every enemy in it.
// Both spells carry Rain of Fire's class flags, so the talents naming it reach the waves.
func (warlock *Warlock) registerRainOfFireRank(rankedSpell *spelldata.Spell) *core.Spell {
	waveRow := rankedSpell.Refs()[0]

	// Fired by the channel, hits every enemy in the area. A wave meets a tenth of the target's average
	// resist and takes no Spell Piercing bonus (EV-0142).
	waveConfig := spelldata.SpellConfig(&warlock.Unit, waveRow, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered(),
		spelldata.Flags(core.SpellFlagTenthResistance))
	waveConfig.ClassSpellMask = WarlockSpellRainOfFire
	waveConfig.ApplyEffects = spelldata.DealAreaDamage(waveRow)
	wave := warlock.RegisterSpell(waveConfig)

	// Judgement of Wisdom on each enemy the cast lands on rolls once (EV-0116).
	config := spelldata.AreaChannelConfig(&warlock.Unit, rankedSpell, wave)
	config.ClassSpellMask = WarlockSpellRainOfFire

	return warlock.RegisterSpell(config)
}
