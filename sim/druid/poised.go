package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Poised 1328829, the Feral Combat passive. Its subtext reads Passive, not Rank N, so the store
// carries it as an extra spell.
const poisedSpellID = 1328829

// "While at maximum Energy, and out of combat, reduce the Energy cost of your next ability." The
// passive's effect only procs a marker aura 1330763 on entering combat, which the sim has no use for.
// The druid starts each iteration out of combat at full energy, and nothing takes it out of combat
// again, so the discount buff the tooltip refers to is up from the start until the first cast that uses it.
func (druid *Druid) registerPoised() {
	buffRow := spelldata.MustFind(poisedSpellID).Refs()[0]
	config := spelldata.AuraConfig(buffRow)
	config.OnReset = func(aura *core.Aura, sim *core.Simulation) {
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
	}
	buff := druid.RegisterAura(config)
	spelldata.ParseEffects(&druid.Character, buff, buffRow)
	clearcasting := spellData.OmenOfClarityTriggered.Highest().EffectN(1).ClassFlags
	// Cower carries no proc mask in the sim, so the decoded melee mask would never hear it and the
	// discount would carry over to the next ability. Avoided casts in EV-0035.
	spelldata.AttachChargeSpender(&druid.Character, buff, buffRow, "Poised - Spend",
		func(_ *core.Character, trigger *core.ProcTrigger) {
			trigger.ProcMask = core.ProcMaskUnknown
			trigger.Outcome = core.OutcomeLanded | core.OutcomeMiss | core.OutcomeDodge | core.OutcomeParry
			// A cast Clearcasting makes free keeps Poised (EV-0252).
			// Clearcasting goes as the cast completes, so it is still up at the cast's hits.
			trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
				return !druid.ClearcastingAura.IsActive() || !clearcasting.Matches(spell.ClassFlags)
			}
		})
}
