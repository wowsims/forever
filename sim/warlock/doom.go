package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// One tick at the end of its minute: the spell's period is its duration.
// TODO: Bane of Doom Effect (18662) summons a Doomguard (11859) for 15s. The tooltip has it come only when
// Doom's tick is the killing blow, at a chance the game files do not state, and a target dies when its encounter ends its
// life rather than from a damage event; the sim has no Doomguard either.
func (warlock *Warlock) registerBaneOfDoom() {
	rankedSpell := spellData.BaneOfDoom.ByID(603)
	doomTick := rankedSpell.PeriodicEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellBaneOfDoom

	// Tick the spell's average, rolling only the crit: the hit was rolled when the dot landed
	config.Dot = spelldata.DotConfig(rankedSpell, doomTick)

	// Roll to hit and apply as dot in place of any other Bane
	config.ApplyEffects = landMagic(func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		warlock.deactivateOtherBanes(sim, spell, target)
		spell.Dot(target).Apply(sim)
	})

	config.ExpectedTickDamage = spelldata.ExpectedTick(rankedSpell, doomTick)

	warlock.BaneOfDoom = warlock.RegisterSpell(config)
	warlock.Banes = append(warlock.Banes, warlock.BaneOfDoom)
}
