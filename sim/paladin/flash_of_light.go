package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var FlashOfLightRankMap = spellData.FlashOfLight

// Flash of Light
// https://www.wowhead.com/forever/spell=19943
//
// Heals a friendly target for 299 to 333.
func (paladin *Paladin) registerFlashOfLight(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()
	// A lower rank takes Oath of Light's add at its level share (EV-0267).
	oathShare := core.SpellLevelShare(paladin.Level, int32(rank.SpellLevel))

	config := spelldata.SpellConfig(&paladin.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ClassSpellMask = SpellMaskFlashOfLight
	// In game Flash of Light makes 0.25 threat a point healed, half of what other heals make (EV-0057).
	config.ThreatMultiplier = 0.5

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		amount := heal.Roll(sim) + paladin.flashOfLightBonusHealing
		if paladin.hasOathOfLight(target) {
			amount += paladin.oathOfLight.flashOfLight * oathShare
		}
		spell.CalcAndDealHealing(sim, target, amount, spell.OutcomeHealingCrit)
	}

	paladin.RegisterSpell(config)
}
