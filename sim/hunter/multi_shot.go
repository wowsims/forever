package hunter

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var multiShotRank = spellData.MultiShot.Highest()
var multiShotTargets = int32(multiShotRank.DamageEffect().ChainTargets)

func (hunter *Hunter) registerMultiShot() {
	config := spelldata.SpellConfig(&hunter.Unit, multiShotRank, spelldata.Melee(core.ProcMaskRangedSpecial))
	// Cast time in EV-0069.
	config.Cast.DefaultCast.CastTime = 500 * time.Millisecond
	hunter.hasteRangedCast(&config)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := hunter.RangedNormalizedWeaponDamage(sim, spell.RangedAttackPower(target)) + normalizedShotBonus
		read := core.StatRead{Stat: stats.RangedAttackPower, PerPoint: hunter.RangedNormalizedWeaponDamagePerAttackPower()}
		for _, result := range spell.CalcCleaveDamageReading(sim, target, multiShotTargets, baseDamage, read, spell.OutcomeRangedHitAndCrit) {
			spell.DealCastResult(sim, result)
		}

		spell.WaitTravelTime(sim, target, func(sim *core.Simulation) {
			spell.DealBatchedAoeDamage(sim)
		})
	}

	hunter.RegisterSpell(config)
}
