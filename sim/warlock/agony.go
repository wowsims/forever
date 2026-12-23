package warlock

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// Every trainer rank, for downranking, with rank 6 last.
func (warlock *Warlock) registerBaneOfAgony() {
	spellData.BaneOfAgony.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.BaneOfAgony = warlock.registerBaneOfAgonyRank(rankedSpell)
	})
}

// Bane of Agony's base ramps in thirds of its duration by the time since it landed, also under Wrack's added
// ticks. The spell power share and the damage multipliers are read as each tick lands, and the share does not
// ramp. Only Blood Fury's part of the share stays as the Bane landed with it (EV-0333). Amplify Curse, which a
// landed cast uses, raises the whole tick, base and share, for the whole of the Bane it landed with.
func (warlock *Warlock) registerBaneOfAgonyRank(rankedSpell *spelldata.Spell) *core.Spell {
	agonyTick := rankedSpell.PeriodicEffect()

	// The Amplify Curse bonus and the Blood Fury multiplier each target's Bane of this rank landed with.
	type landedMultipliers struct{ amplifyCurse, bloodFury float64 }
	landedByTarget := map[int32]landedMultipliers{}
	bloodFuryAura := warlock.GetAuraByID(core.ActionID{SpellID: 20572})

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellBaneOfAgony

	config.Dot = spelldata.DotConfig(rankedSpell, agonyTick)

	// The multipliers of a Bane landing now.
	multipliersNow := func() landedMultipliers {
		return landedMultipliers{
			amplifyCurse: core.TernaryFloat64(warlock.AmplifyCurseAura.IsActive(), warlock.AmplifyCurseMultiplier, 1),
			bloodFury:    core.TernaryFloat64(bloodFuryAura.IsActive(), core.BloodFuryMultiplier, 1),
		}
	}

	// Dot.Apply snapshots on every application, whatever applied the Bane, and runs inside the cast's
	// effects, before the landed cast uses Amplify Curse.
	config.Dot.OnSnapshot = func(_ *core.Simulation, target *core.Unit, _ *core.Dot) {
		landedByTarget[target.UnitIndex] = multipliersNow()
	}

	// Sets the dot's snapshot to a tick at the ramp, with the spell power and damage multipliers of now, and the
	// spell power stats under the Blood Fury multiplier the Bane landed with.
	setTick := func(target *core.Unit, dot *core.Dot, landed landedMultipliers, ramp float64) {
		attackTable := warlock.AttackTables[target.UnitIndex]
		statSpellPower := warlock.GetStat(stats.SpellDamage) + dot.Spell.SpellSchoolBonusDamage()
		spellPower := dot.Spell.BonusDamage(attackTable) + statSpellPower*(landed.bloodFury/multipliersNow().bloodFury-1)
		spellPowerShare := dot.BonusCoefficient * spellPower
		dot.SnapshotBaseDamage = (agonyTick.Average()*ramp + spellPowerShare) * landed.amplifyCurse
		dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(attackTable, true) * dot.PeriodicDamageMultiplier
	}

	// A dot activated without Apply has no entry, and ticks as if cast now. The duration is the one the Bane landed
	// with: the expiry reads 0 by the time a tick dealt as the Bane ends (a recast at an instant its tick is due).
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		landed, ok := landedByTarget[target.UnitIndex]
		if !ok {
			landed = multipliersNow()
		}
		setTick(target, dot, landed, baneOfAgonyRamp(sim.CurrentTime-dot.StartedAt(), dot.Duration))
		dot.CalcAndDealPeriodicSnapshotDamage(sim, target, rankedSpell.TickOutcome(dot))
	}

	// Roll to hit and apply as dot in place of any other Bane
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
		if result.Landed() {
			warlock.deactivateOtherBanes(sim, spell, target)
			spell.Dot(target).Apply(sim)
		}
		spell.DealOutcome(sim, result)
	}

	// Calculate expected damage from the average tick, the base at a ramp of one, which is what a tick is worth
	// over the whole duration. Each tick sets the snapshot again, so setting it here costs a running dot
	// nothing.
	config.ExpectedTickDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, useSnapshot bool) *core.SpellResult {
		dot := spell.Dot(target)
		landed, ok := landedByTarget[target.UnitIndex]
		if !useSnapshot || !ok {
			landed = multipliersNow()
		}
		setTick(target, dot, landed, 1)
		return dot.CalcSnapshotDamage(sim, target, rankedSpell.ExpectedMagicTickOutcome(spell))
	}

	spell := warlock.RegisterSpell(config)
	warlock.Banes = append(warlock.Banes, spell)
	warlock.afflictionDots = append(warlock.afflictionDots, spell)
	return spell
}

// The share of the base a tick deals, by the third of the duration its time since the Bane landed falls in. A
// tick on a third's end deals that third's share.
func baneOfAgonyRamp(elapsed time.Duration, duration time.Duration) float64 {
	switch {
	case 3*elapsed <= duration:
		return 0.5
	case 3*elapsed <= 2*duration:
		return 1
	default:
		return 1.5
	}
}
