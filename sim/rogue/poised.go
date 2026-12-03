package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var poisedPassive = spelldata.MustFind(1328825)
var poisedBuff = poisedPassive.Refs()[0]

// "While at maximum Energy, and out of combat, reduce the Energy cost of your next ability." Not in game
// files; the passive only procs a marker aura on entering combat. Every fight starts out of combat at full
// energy, so the buff is up from the start, and it comes back whenever energy refills before the pull.
func (rogue *Rogue) registerPoised() {
	aura := rogue.RegisterAura(spelldata.AuraConfig(poisedBuff))
	spelldata.ParseEffects(&rogue.Character, aura, poisedBuff)
	// Before the pull, rechecks when energy should be full, since a cast in between can take more of it.
	var regainAtFullEnergy func(sim *core.Simulation)
	regainAtFullEnergy = func(sim *core.Simulation) {
		at := sim.CurrentTime + rogue.TimeToTargetEnergy(sim, rogue.MaximumEnergy())
		if aura.IsActive() || at >= 0 {
			return
		}
		if at > sim.CurrentTime {
			sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: at, OnAction: regainAtFullEnergy}))
			return
		}
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
	}
	// The discount reaches finishers that hit nothing, Slice and Dice and Blade Flurry among them, so the
	// charge goes when a cast of the abilities the buff names completes, not when one lands.
	aura.AttachProcTriggerCallback(&rogue.Unit, core.ProcTrigger{
		Name:               "Poised - Spend",
		Callback:           core.CallbackOnCastComplete,
		ClassFlags:         poisedBuff.EffectN(1).ClassFlags,
		TriggerImmediately: true,
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			aura.Deactivate(sim)
			regainAtFullEnergy(sim)
		},
	})

	// Composure raises the buff's own cost reduction, which no spell the sim registers carries, so its
	// value joins the buff's modifier on the abilities the buff names.
	if rogue.Talents.Composure > 0 {
		aura.AttachSpellMod(core.SpellModConfig{
			Kind:       core.SpellMod_PowerCost_Flat,
			ClassFlags: poisedBuff.EffectN(1).ClassFlags,
			IntValue:   int32(spellData.Composure.ValueAt(rogue.Talents.Composure)),
		})
	}

	aura.ApplyOnReset(func(aura *core.Aura, sim *core.Simulation) {
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
	})
}
