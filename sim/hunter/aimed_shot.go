package hunter

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking.
func (hunter *Hunter) registerAimedShot() {
	spellData.AimedShot.Each(func(_ int32, rank *spelldata.Spell) {
		hunter.registerAimedShotRank(rank)
	})
}

func (hunter *Hunter) registerAimedShotRank(rank *spelldata.Spell) {
	config := spelldata.SpellConfig(&hunter.Unit, rank, spelldata.Melee(core.ProcMaskRangedSpecial))
	hunter.hasteRangedCast(&config)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := rank.WeaponStrike(sim, spell, hunter.RangedNormalizedWeaponDamage(sim, spell.RangedAttackPower(target)), normalizedShotBonus)
		result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeRangedHitAndCrit)

		spell.DealDamageAfterTravel(sim, result)
	}

	hunter.RegisterSpell(config)
}
