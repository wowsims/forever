package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// Converts the spell's amount + Spirit of health into as much mana, 1:1. Improved Life Tap and Demonheart Raiment's
// 5pc raise the mana alone, and the two multiply (EV-0349). Improved Life Tap's effect is a dummy only this formula
// reads, so the talent is read here.
func (warlock *Warlock) registerLifeTap() {
	rankedSpell := spellData.LifeTap.ByID(11689)
	baseAmount := rankedSpell.EffectN(1).Average()
	improvedLifeTap := spellData.ImprovedLifeTap.FractionAt(warlock.Talents.ImprovedLifeTap)

	manaMetrics := warlock.NewManaMetrics(core.ActionID{SpellID: rankedSpell.ID})

	// Demonic Energies: the demon out gains a share of the mana
	petManaMetrics := map[*WarlockPet]*core.ResourceMetrics{}
	if warlock.lifeTapPetShare > 0 {
		for _, pet := range warlock.demons() {
			petManaMetrics[pet] = pet.NewManaMetrics(core.ActionID{SpellID: rankedSpell.ID})
		}
	}

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Flags(core.SpellFlagAPL))
	config.ClassSpellMask = WarlockSpellLifeTap

	// Pay the health and gain the mana, both base + Spirit read at the cast
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		amount := baseAmount + warlock.GetStat(stats.Spirit)
		warlock.SpendHealth(sim, amount, spell.HealthMetrics(&warlock.Unit))
		mana := amount * (1 + improvedLifeTap) * (1 + warlock.lifeTapManaBonus)
		warlock.AddMana(sim, mana, manaMetrics)

		if pet := warlock.ActivePet; pet != nil && petManaMetrics[pet] != nil && pet.IsEnabled() {
			pet.AddMana(sim, mana*warlock.lifeTapPetShare, petManaMetrics[pet])
		}
	}

	warlock.LifeTap = warlock.RegisterSpell(config)
}
