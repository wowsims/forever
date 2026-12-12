package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The Oath on one ally, and what it adds to each heal the paladin casts on that ally.
type oathOfLight struct {
	auras        core.AuraArray
	holyLight    float64
	flashOfLight float64
	holyShock    float64
}

// Oath of Light (talent)
// https://www.wowhead.com/forever/spell=1328548
//
// Swear an Oath to protect target ally for 1 hour, increasing the healing of your Holy Light on them
// by up to 600, your Flash of Light by up to 175, and your Holy Shock by up to 345. Only one Oath of
// Light may be sworn by the Paladin at any one time.
//
// The three effects state the bonuses, which grow with the paladin's level.
func (paladin *Paladin) registerOathOfLight() {
	rank := spellData.OathOfLight.Highest()

	oath := &oathOfLight{
		holyLight:    rank.EffectN(1).Average(),
		flashOfLight: rank.EffectN(2).Average(),
		holyShock:    rank.EffectN(3).Average(),
	}
	oath.auras = paladin.NewAllyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Oath of Light" + paladin.Label,
			ActionID: core.ActionID{SpellID: rank.ID},
			Duration: rank.Duration(),
		})
	})
	paladin.oathOfLight = oath

	config := spelldata.SpellConfig(&paladin.Unit, rank, spelldata.Flags(core.SpellFlagAPL|core.SpellFlagHelpful))
	config.ProcMask = core.ProcMaskEmpty
	config.ClassSpellMask = SpellMaskOathOfLight
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		// One Oath per paladin: a new one replaces whatever was up.
		oath.auras.DeactivateAll(sim)
		oath.auras.Get(target).Activate(sim)
	}
	config.RelatedAuraArrays = oath.auras.ToMap()
	paladin.RegisterSpell(config)
}

// Whether the paladin's Oath of Light is on the target.
func (paladin *Paladin) hasOathOfLight(target *core.Unit) bool {
	return paladin.oathOfLight != nil && paladin.oathOfLight.auras.Get(target).IsActive()
}

// A lower rank of a heal gets the share clamp((spell level + 32 - caster level) / 20, 0, 1) of its
// bonus (EV-0267).
func (paladin *Paladin) oathOfLightShare(rank *spelldata.Spell) float64 {
	return min(max(float64(int32(rank.SpellLevel)+32-paladin.Level)/20, 0), 1)
}
