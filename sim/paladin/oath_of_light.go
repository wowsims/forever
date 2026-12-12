package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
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

	// TODO: Forever's class tuning for 16 December announces a Flash of Light bonus of 350, a Holy Shock
	// bonus of 600 and no mana cost. The hand values go once the game files carry them.
	spelldata.Announced(rank.ID, rank.EffectN(2).Average(), 175)
	spelldata.Announced(rank.ID, rank.EffectN(3).Average(), 345)
	spelldata.Announced(rank.ID, float64(rank.Power(dbcenums.POWER_MANA).CostPct), 8)

	oath := &oathOfLight{
		holyLight:    rank.EffectN(1).Average(),
		flashOfLight: 350,
		holyShock:    600,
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
	// TODO: The announced free cast, guarded at the top of registerOathOfLight.
	config.ManaCost = core.ManaCostOptions{}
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
