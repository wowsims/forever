package warrior

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var executeRank = spellData.Execute.Highest()

// TODO: The dummy effect carries the base damage, and no finder picks it out: the game files state no
// damage effect, and both of its effects share the aura and misc values Effect() selects on.
var executeBaseDamage = executeRank.EffectN(1).Average()

// The tooltip's $*10;F1: the dummy's chain amplitude, times 10, per extra point of rage.
var executeDamagePerRage = float64(executeRank.EffectN(1).ChainAmp) * 10

// Execute's threat is 1.25 times its damage, times the stance, which the game files do not state.
// In Battle Stance that is the damage itself, which the logs read (EV-0220).
const executeThreatMultiplier = 1.25

func (warrior *Warrior) registerExecute() {

	var rageMetrics *core.ResourceMetrics

	config := spelldata.SpellConfig(&warrior.Unit, executeRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.ThreatMultiplier = executeThreatMultiplier

	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return target.IsExecutePhase20()
	}

	// The cast makes an attack of its own that always lands and deals no damage, then the damage (20647, Not a
	// Proc) rolls the table. The cast rows carry Suppress Weapon Procs, so only the damage casts weapon procs.
	// Totem rolls in EV-0002, weapon and equip procs in EV-0155, the cast attack in EV-0272.
	castAttack := warrior.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: executeRank.ID, Tag: 1},
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		DefenseType: core.DefenseTypeMelee,
		Flags: core.SpellFlagNoMetrics | core.SpellFlagPassiveSpell |
			core.Ternary(executeRank.SuppressesWeaponProcs(), core.SpellFlagSuppressWeaponProcs, core.SpellFlagNone),
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		castAttack.CalcAndDealOutcome(sim, target, castAttack.OutcomeAlwaysHit)

		extraRage := spell.Unit.CurrentRage()
		maxRage := warrior.MaximumRage() - spell.Cost.GetCurrentCost()
		if extraRage > maxRage {
			extraRage = maxRage
		}

		baseDamage := executeBaseDamage + executeDamagePerRage*extraRage
		result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

		// A miss, dodge or parry costs the base rage alone: the extra rage stays, and none of the base
		// cost comes back.
		if result.Landed() {
			warrior.SpendRage(sim, extraRage, rageMetrics)
			rageMetrics.Events--
		}
		spell.DealDamage(sim, result)
	}

	spell := warrior.RegisterSpell(config)

	rageMetrics = spell.Cost.ResourceCostImpl.(*core.RageCost).ResourceMetrics

}
