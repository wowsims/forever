package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking. Rank 6 is the last rank the trainer teaches; rank 7 comes from the
// Grimoire of Corruption VII book.
func (warlock *Warlock) registerCorruption() {
	spellData.Corruption.Each(func(_ int32, rankedSpell *spelldata.Spell) {
		spell := warlock.registerCorruptionRank(rankedSpell)
		if rankedSpell.ID == 11672 {
			warlock.Corruption = spell
		}
	})
}

func (warlock *Warlock) registerCorruptionRank(rankedSpell *spelldata.Spell) *core.Spell {
	corruptionTick := rankedSpell.PeriodicEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellCorruption

	// Tick the spell's average, rolling only the crit: the hit was rolled when the dot landed
	config.Dot = spelldata.DotConfig(rankedSpell, corruptionTick)
	config.Dot.OnTick = spelldata.PeriodicDamageTick(corruptionTick, rankedSpell.TickOutcome)

	// Roll to hit and apply as dot
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
		spell.DealOutcome(sim, result)
	}

	// Calculate expected damage from the spell's average tick
	config.ExpectedTickDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcPeriodicDamage(sim, target, corruptionTick.Average(), rankedSpell.ExpectedMagicTickOutcome(spell))
	}

	spell := warlock.RegisterSpell(config)
	warlock.afflictionDots = append(warlock.afflictionDots, spell)
	return spell
}
