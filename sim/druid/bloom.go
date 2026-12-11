package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/stats"
)

// Bloom (talent)
// https://www.wowhead.com/forever/spell=1328621
//
// When the druid's Rejuvenation or Regrowth expires, it heals the target for 100% of the druid's spirit
// at the expiry. A refresh or an early removal heals nothing, and no talent multiplies the heal. It
// crits as the druid's other heals do (EV-0274).
func (druid *Druid) registerBloom() {
	if !druid.Talents.Bloom {
		return
	}
	share := spellData.Bloom.Rank(1).EffectN(1).Percent()

	// The heal is its own spell, which the game files do not hold.
	bloom := druid.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1328622},
		SpellSchool:      core.SpellSchoolNature,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellHealing,
		Flags:            core.SpellFlagHelpful | core.SpellFlagPassiveSpell | core.SpellFlagNoOnCastComplete,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealHealing(sim, target, share*druid.GetStat(stats.Spirit), spell.OutcomeHealingCrit)
		},
	})

	for _, hot := range druid.hots {
		for _, unit := range druid.Env.AllUnits {
			if dot := hot.spell.Hot(unit); dot != nil {
				dot.ApplyOnExpire(func(aura *core.Aura, sim *core.Simulation) {
					// A refresh or an early removal ends the aura before its expiry.
					if aura.ExpiresAt() <= sim.CurrentTime {
						bloom.Cast(sim, aura.Unit)
					}
				})
			}
		}
	}
}
