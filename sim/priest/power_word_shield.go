package priest

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (priest *Priest) registerPowerWordShield() {
	weakenedSoul := spellData.PowerWordShieldTriggered.ByID(6788)
	priest.weakenedSoulAuras = priest.NewAllyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(spelldata.AuraConfig(weakenedSoul))
	})

	// Every rank puts up the same shield on a target, so a cast of any rank replaces the one up. The
	// rank receives credit for added capacity after subtracting the unused shield it replaces.
	highest := spellData.PowerWordShield.Highest()
	schools := core.SpellSchool(highest.AbsorbEffect().Misc)
	absorbLabel := spelldata.Label(highest.Name + " - " + priest.Label)
	var strength float64
	castBy := make([]*core.Spell, len(priest.Env.AllUnits))
	absorbs := priest.NewAllyDamageAbsorptionAuraArray(func(target *core.Unit) *core.DamageAbsorptionAura {
		absorb := target.NewDamageAbsorptionAura(core.AbsorptionAuraConfig{
			Aura: spelldata.AuraConfig(highest, absorbLabel),
			ShieldStrengthCalculator: func(_ *core.Unit) float64 {
				return strength
			},
			ShouldApplyToResult: func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult, _ bool) bool {
				return spell.SpellSchool.Matches(schools)
			},
		})
		// The APL's Multishield reads the spell's Shield, which ends with the absorb.
		absorb.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			castBy[target.UnitIndex].Shield(target).Deactivate(sim)
		})
		return absorb
	})
	shieldAura := spelldata.AuraConfig(highest)
	shieldAura.ActionID = shieldAura.ActionID.WithTag(1)
	// TODO: the shield taking Power Infusion is announced for 16 December. Should the game files give
	// Power Infusion a third effect for it, the hand multiplier below goes.
	powerInfusion := spellData.PowerInfusion.Highest()
	spelldata.Announced(powerInfusion.ID, float64(len(powerInfusion.Effects)), 2)
	powerInfusionHealing := core.MultiplierFromPercent(powerInfusion.FirstAura(dbcenums.A_MOD_HEALING_DONE_PERCENT).BaseValue())

	spellData.PowerWordShield.Each(func(_ int32, rank *spelldata.Spell) {
		baseAbsorb := rank.AbsorbEffect()

		config := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
		config.ClassSpellMask = PriestSpellPowerWordShield
		config.BonusCoefficient = baseAbsorb.Coeff()
		config.RelatedAuraArrays = priest.weakenedSoulAuras.ToMap()
		config.Shield = core.ShieldConfig{Aura: shieldAura}
		config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
			target = priest.healTarget(target)
			return !priest.weakenedSoulAuras.Get(target).IsActive()
		}
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			target = priest.healTarget(target)
			priest.weakenedSoulAuras.Get(target).Activate(sim)
			// A shield takes the spell's own modifiers (Improved Power Word: Shield), not healing done
			// or healing taken. Power Infusion's healing done is the one exception: Forever's class
			// tuning for 16 December announces that the shield takes it.
			multiplier := spell.DamageMultiplier * spell.DamageMultiplierAdditive
			strength = (baseAbsorb.Average() + spell.BonusCoefficient*spell.HealingPower(target)) * multiplier
			if priest.HasActiveAuraWithTag(buffs.PowerInfusionsCategory) {
				strength *= powerInfusionHealing
			}
			absorb := absorbs.Get(target)
			gained := max(0, strength-absorb.ShieldStrength)
			castBy[target.UnitIndex] = spell
			absorb.Activate(sim)
			spell.Shield(target).Activate(sim)
			spell.RecordShielding(target, gained)
			spell.SpellMetrics[target.UnitIndex].Hits++
			// The cast makes a heal's threat for the rank's base absorb, and an absorb makes none (EV-0244).
			threat := baseAbsorb.BasePoints * core.ThreatPerHealingDone * multiplier
			spell.ApplySplitThreat(sim, spell.ThreatFromDamage(sim, core.OutcomeHit, threat, priest.AttackTables[target.UnitIndex]))
		}

		priest.RegisterSpell(config)
	})
}
