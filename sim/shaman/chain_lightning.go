package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) registerChainLightningSpell() {
	shaman.registerWithOverloads(spellData.ChainLightning, chainLightningOverloadRanks, shaman.newChainLightningSpellConfig)
}

// Builds the cast, with the overload it may trigger. If overload is nil, it builds the overload itself from its own
// spell. Both jump alike, so an overload reaches as many targets as the cast, starting on the target that
// triggered it.
func (shaman *Shaman) newChainLightningSpellConfig(row *spelldata.Spell, overload *core.Spell) core.SpellConfig {
	config, damage := shaman.newElectricSpellConfig(row, overload == nil)
	config.ClassSpellMask = SpellMaskChainLightning
	if overload == nil {
		config.ClassSpellMask = SpellMaskChainLightningOverload
	}

	// The effect states the targets the bolt reaches and what each jump keeps.
	effect := row.DamageEffect()
	maxHits := int(effect.ChainTargets)
	chainAmp := float64(effect.ChainAmp)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		bounce := chainAmp * shaman.chainLightningJumpMultiplier
		results := make([]*core.SpellResult, 0, maxHits)

		// Every hit is rolled before any lands, so a proc off the first target cannot raise the
		// damage of the next.
		curTarget := target
		for range shaman.Env.ActiveTargetCount() {
			if len(results) == maxHits {
				break
			}
			if spell.Reaches(sim, curTarget) {
				results = append(results, spell.CalcDamage(sim, curTarget, damage.Roll(sim), spell.OutcomeMagicHitAndCrit))
				spell.DamageMultiplier *= bounce
			}
			curTarget = sim.Environment.NextActiveTargetUnit(curTarget)
		}

		// Overload rolls in EV-0137. The tooltip of 408438 states one chance for both spells. An
		// overload rolls no overload of its own. DealDamage disposes the result, so Landed is read first.
		var overloadTargets []*core.Unit
		for _, result := range results {
			landed, hitTarget := result.Landed(), result.Target
			spell.DealDamage(sim, result)
			spell.DamageMultiplier /= bounce
			if overload != nil && landed && sim.Proc(shaman.GetOverloadChance()/3, "Lightning Overload") {
				overloadTargets = append(overloadTargets, hitTarget)
			}
		}

		// The overloads are priced once every hit of the cast has landed, so a debuff charge one of
		// those hits uses, such as Stormstrike's, does not also raise an overload that jumps there.
		for _, overloadTarget := range overloadTargets {
			overload.Cast(sim, overloadTarget)
		}
	}

	return config
}
