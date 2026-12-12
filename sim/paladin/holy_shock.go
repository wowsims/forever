package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var HolyShockRankMap = spellData.HolyShock

// Holy Shock (talent)
// https://www.wowhead.com/forever/spell=20930
//
// Blasts the target with Holy energy, causing 334 to 362 Holy damage to an enemy, or 369 to 399
// healing to an ally.
func (paladin *Paladin) registerHolyShock() {
	// TODO: Forever's class tuning for 16 December announces +100% base healing on every rank of the
	// Holy Shock heal. The hand factor in registerHolyShockRank goes once the game files carry it.
	topHeal := HolyShockRankMap.Highest().Refs()[1]
	spelldata.Announced(topHeal.ID, topHeal.HealEffect().BaseValue(), 384)

	HolyShockRankMap.Each(paladin.registerHolyShockRank)
}

// One of the rank's two spells off the cast spell, with the effect spell's id, defense type, class
// flags, spell power coefficient and roll.
func (paladin *Paladin) holyShockConfig(rank *spelldata.Spell, id int32, row *spelldata.Spell, effect *spelldata.Effect, mask core.ProcMask) core.SpellConfig {
	config := spelldata.SpellConfig(&paladin.Unit, rank, spelldata.Magic(mask))
	config.ActionID = core.ActionID{SpellID: id}
	config.DefenseType = row.DefenseTypeCore()
	config.ClassFlags = row.ClassFlags
	// Magic reads the coefficient and the roll off the cast spell, which states neither.
	config.BonusCoefficient = effect.Coeff()
	config.BonusVariance = effect.BonusVariance()
	return config
}

func (paladin *Paladin) registerHolyShockRank(_ int32, rank *spelldata.Spell) {
	refs := rank.Refs()
	damageRow, healRow := refs[0], refs[1]
	damage, heal := damageRow.DamageEffect(), healRow.HealEffect()
	// TODO: Measure Oath of Light's share on Holy Shock's lower ranks. The formula is Flash of Light's and Holy Light's
	// (EV-0267).
	oathShare := core.SpellLevelShare(paladin.Level, int32(rank.SpellLevel))

	damageConfig := paladin.holyShockConfig(rank, damageRow.ID, damageRow, damage, core.ProcMaskSpellDamage)
	damageConfig.ClassSpellMask = SpellMaskHolyShock
	damageConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
	}
	paladin.RegisterSpell(damageConfig)

	healConfig := paladin.holyShockConfig(rank, healRow.ID, healRow, heal, core.ProcMaskSpellHealing)
	healConfig.Flags |= core.SpellFlagHelpful
	healConfig.ClassSpellMask = SpellMaskHolyShockHeal
	// Healing threat in EV-0058.
	healConfig.ThreatMultiplier = 0.5
	// Boundless Light: more crit on an ally without the paladin's Oath of Light.
	boundlessLight := 0.0
	if paladin.Talents.BoundlessLight > 0 {
		boundlessLight = spellData.BoundlessLight.ValueAt(paladin.Talents.BoundlessLight)
	}
	healConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if paladin.consumeLightsVigil(sim, target) {
			spell.CD.Reset()
		}
		// TODO: The announced +100% base healing, guarded in registerHolyShock.
		amount := 2 * heal.Roll(sim)
		crit := boundlessLight
		if paladin.hasOathOfLight(target) {
			amount += paladin.oathOfLight.holyShock * oathShare
			crit = 0
		}
		spell.BonusCritPercent += crit
		spell.CalcAndDealHealing(sim, target, amount, spell.OutcomeHealingCrit)
		spell.BonusCritPercent -= crit
	}
	paladin.RegisterSpell(healConfig)
}
