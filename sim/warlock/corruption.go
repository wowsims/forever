package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (warlock *Warlock) registerCorruptionRank(rankedSpell *spelldata.Spell) *core.Spell {
	corruptionTick := rankedSpell.PeriodicEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellCorruption

	// Tick the spell's average, rolling only the crit: the hit was rolled when the dot landed
	config.Dot = spelldata.DotConfig(rankedSpell, corruptionTick)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndApplyDot(sim, target, spell.OutcomeMagicHitNoHitCounter)
	}

	config.ExpectedTickDamage = spelldata.ExpectedTick(rankedSpell, corruptionTick)

	spell := warlock.RegisterSpell(config)
	warlock.afflictionDots = append(warlock.afflictionDots, spell)
	return spell
}
