package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var shankRank = spellData.Shank.Highest()
var venomBuff = spellData.VenomTriggered.Highest()
var bootKnifePoints = spellData.BootKnifeTriggered.Highest()

// Shank adds no combo point, so it is no builder and Seal Fate does not hear it. Venom timing in EV-0222.
func (rogue *Rogue) registerShank() {
	config := spelldata.SpellConfig(&rogue.Unit, shankRank, spelldata.Melee(core.ProcMaskMeleeOHSpecial))
	config.DamageMultiplier = shankRank.DamageEffect().Percent()

	// Flash of Steel's SPELLMOD_EFFECT2 raises the energy of the second effect; the parse would read it as
	// damage, so it is added here.
	energy := shankRank.EffectN(2).Average() + spellData.FlashOfSteel.EffectAt(1).ValueAt(rogue.Talents.FlashOfSteel)

	var venomAura *core.Aura
	if rogue.Talents.Venom {
		venomAura = rogue.RegisterAura(spelldata.AuraConfig(venomBuff))
		spelldata.ParseEffects(&rogue.Character, venomAura, venomBuff)
	}

	// Boot Knife's proc names no class flags, so a trigger built from it would hear every melee special, while its
	// tooltip gives the points to Shank alone.
	bootKnifeChance := spellData.BootKnife.EffectAt(1).FractionAt(rogue.Talents.BootKnife)
	var bootKnifeMetrics *core.ResourceMetrics
	var bootKnifeAura *core.Aura
	if rogue.Talents.BootKnife > 0 {
		bootKnifeMetrics = rogue.NewComboPointMetrics(core.ActionID{SpellID: bootKnifePoints.ID})
		bootKnifeAura = rogue.RegisterAura(spelldata.AuraConfig(bootKnifePoints))
		spelldata.ParseEffects(&rogue.Character, bootKnifeAura, bootKnifePoints)
		bootKnifeAura.ApplyOnGain(func(aura *core.Aura, sim *core.Simulation) {
			aura.SetStacks(sim, aura.MaxStacks)
		})
		// The discount reaches Slice and Dice, which hits nothing, so the charge goes as a finisher's cast
		// completes, not when it lands; a finisher that misses uses it too (EV-0263).
		spelldata.AttachChargeSpender(&rogue.Character, bootKnifeAura, bootKnifePoints, "Boot Knife - Spend",
			func(_ *core.Character, trigger *core.ProcTrigger) {
				trigger.Callback = core.CallbackOnCastComplete
				trigger.ProcMask = core.ProcMaskUnknown
			})
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim)
		if venomAura != nil {
			venomAura.Activate(sim)
		}
		baseDamage := rogue.OHWeaponDamage(sim, spell.MeleeAttackPower(target))
		result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialCritOnly)
		rogue.AddEnergy(sim, energy, spell.EnergyMetrics())
		if !result.Landed() {
			return
		}

		if bootKnifeMetrics != nil && sim.Proc(bootKnifeChance, "Boot Knife") {
			rogue.AddComboPoints(sim, target, int32(bootKnifePoints.ProcEnergizeEffect().Average()), bootKnifeMetrics)
			bootKnifeAura.Activate(sim)
		}
	}

	rogue.Shank = rogue.RegisterSpell(config)
}
