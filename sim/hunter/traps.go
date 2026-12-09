package hunter

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// No attack power share in game files. In game Explosive Trap's initial hit takes 10% of ranged
// attack power and its ticks take none (EV-0068). TODO: In-game testing required for Immolation Trap,
// which the Forever notes give the same 10% over its whole duration, split evenly over the ticks and read at
// each tick.
const trapTotalAPShare = 0.10

// TODO: In-game testing required. The game files carry no trap object, so its trigger radius is not
// in the store. Forever lets traps be placed in combat; a trap lies where the hunter stood and springs
// on a target within this radius once armed.
const trapTriggerRadius = 5

// The game files carry no arming delay either. Arming and target checks in EV-0218.
const trapArmingDelay = 800 * time.Millisecond
const trapCheckInterval = 400 * time.Millisecond
const trapLateCheckChance = 0.24

var immolationTrapRank = spellData.ImmolationTrap.Highest()
var immolationTrapEffectRank = spellData.ImmolationTrapTriggered.Highest()
var explosiveTrapRank = spellData.ExplosiveTrap.Highest()
var explosiveTrapEffectRank = explosiveTrapHitRank()

// The triggered ladder also holds the ground effects, since each rank's tooltip names its trap and the
// trap's ground effect, so the rank's trap is the one ref that deals damage on its own.
func explosiveTrapHitRank() *spelldata.Spell {
	for _, ref := range explosiveTrapRank.Refs() {
		if ref.DamageEffect().Type == dbcenums.E_SCHOOL_DAMAGE {
			return ref
		}
	}
	panic("Explosive Trap's highest rank names no trap that deals damage")
}

func (hunter *Hunter) registerTraps() {
	hunter.registerImmolationTrap()
	hunter.registerExplosiveTrap()
}

// The placement spell. The trap lies at the hunter's distance from the target when placed, so moving
// away afterwards does not stop it. A trap placed out of reach of the standing target never springs.
func (hunter *Hunter) trapConfig(rank *spelldata.Spell, trigger *core.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&hunter.Unit, rank, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty
	config.CastRequirement.NotInCombat = false
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		// A trap placed mid-walk lies where the hunter is now, not where the walk started.
		hunter.UpdatePosition(sim, false)
		if hunter.DistanceFromTarget > trapTriggerRadius+1e-6 {
			return
		}
		delay := trapArmingDelay + time.Duration(sim.RandomFloat("Trap Check")*float64(trapCheckInterval))
		if sim.Proc(trapLateCheckChance, "Trap Check") {
			delay += trapCheckInterval
		}
		sim.AddPendingAction(&core.PendingAction{
			NextActionAt: sim.CurrentTime + delay,
			OnAction: func(sim *core.Simulation) {
				trigger.Cast(sim, target)
			},
		})
	}
	return config
}

func (hunter *Hunter) registerImmolationTrap() {
	tick := immolationTrapEffectRank.PeriodicEffect()

	config := spelldata.SpellConfig(&hunter.Unit, immolationTrapEffectRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.RemoveFlags(core.SpellFlagAPL),
		spelldata.Flags(core.SpellFlagNoOnCastComplete|core.SpellFlagPassiveSpell), spelldata.Triggered())
	config.DamageMultiplier = 1
	config.ThreatMultiplier = 1

	// The trap casts the debuff where it lies, so the spell's 10 yd range from the hunter does not
	// limit it.
	config.MaxRange = 0

	config.Dot = spelldata.DotConfig(immolationTrapEffectRank, tick)
	tickAPShare := trapTotalAPShare / float64(config.Dot.NumberOfTicks)
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		baseDamage := tick.Average() + tickAPShare*dot.Spell.RangedAttackPower(target)
		dot.Spell.CalcAndDealPeriodicDamage(sim, target, baseDamage, immolationTrapEffectRank.TickOutcome(dot))
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
	}

	hunter.RegisterSpell(hunter.trapConfig(immolationTrapRank, hunter.RegisterSpell(config)))
}

func (hunter *Hunter) registerExplosiveTrap() {
	hit := explosiveTrapEffectRank.EffectN(1)
	// Effect 2 casts the ground effect, a persistent area aura the resolvers do not read, so its dot is
	// built here.
	areaRank := explosiveTrapEffectRank.EffectN(2).Trigger()
	area := areaRank.EffectN(1)
	tickDamage := area.Average()

	config := spelldata.SpellConfig(&hunter.Unit, explosiveTrapEffectRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.RemoveFlags(core.SpellFlagAPL),
		spelldata.Flags(core.SpellFlagNoOnCastComplete|core.SpellFlagPassiveSpell))
	config.DamageMultiplier = 1
	config.ThreatMultiplier = 1
	// The hit rolls its base once, below, and the attack power share not at all (EV-0134).
	config.DirectVariance = 0

	config.Dot = core.DotConfig{
		IsAOE: true,
		Aura: core.Aura{
			ActionID: core.ActionID{SpellID: areaRank.ID},
			Label:    areaRank.RankedLabel(&hunter.Unit),
		},
		NumberOfTicks: int32(areaRank.Duration() / area.Period()),
		TickLength:    area.Period(),
		OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
			outcome := areaRank.TickOutcome(dot)
			dot.Spell.CalcAndDealPeriodicAoeDamage(sim, tickDamage, outcome)
		},
	}

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CapAreaDamage(sim.Encounter.AOECapMultiplier())
		for _, target := range sim.Encounter.ActiveTargetUnits {
			spell.CalcAndDealDamage(sim, target, hit.Roll(sim)+trapTotalAPShare*spell.RangedAttackPower(target), spell.OutcomeMagicHitAndCrit)
		}
		spell.UncapAreaDamage()
		spell.AOEDot().Apply(sim)
	}

	hunter.RegisterSpell(hunter.trapConfig(explosiveTrapRank, hunter.RegisterSpell(config)))
}
