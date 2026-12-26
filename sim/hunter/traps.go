package hunter

import (
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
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
var explosiveTrapRank = spellData.ExplosiveTrap.Highest()

// Every rank, for downranking. A trap's effect comes from its tooltip, which names it first: Explosive Trap's
// triggered ladder holds each rank's ground effect beside it.
func (hunter *Hunter) registerTraps() {
	spellData.ImmolationTrap.Each(func(_ int32, rank *spelldata.Spell) {
		hunter.registerImmolationTrap(rank, rank.Refs()[0])
	})
	spellData.ExplosiveTrap.Each(func(_ int32, rank *spelldata.Spell) {
		hunter.registerExplosiveTrap(rank, rank.Refs()[0])
	})
}

// The placement spell. The trap lies at the hunter's distance from the target when placed, so moving
// away afterwards does not stop it. It springs on the target or, with that one out of its reach, still walking in or down,
// on the first enemy within it. An add walking in springs it on arrival, and with no enemy there it never springs.
func (hunter *Hunter) trapConfig(rank *spelldata.Spell, trigger *core.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&hunter.Unit, rank, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty
	config.CastRequirement.NotInCombat = false
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		// A trap placed mid-walk lies where the hunter is now, not where the walk started.
		hunter.UpdatePosition(sim, false)
		trigger.LayArea()
		// Those the trap can spring on, the target first.
		var near []*core.Unit
		for _, enemy := range append([]*core.Unit{target}, sim.Encounter.ActiveTargetUnits...) {
			if hunter.DistanceTo(enemy) <= trapTriggerRadius+1e-6 && !slices.Contains(near, enemy) {
				near = append(near, enemy)
			}
		}
		if len(near) == 0 {
			return
		}
		gone := sim.CurrentTime + rank.Duration()
		delay := trapArmingDelay + time.Duration(sim.RandomFloat("Trap Check")*float64(trapCheckInterval))
		if sim.Proc(trapLateCheckChance, "Trap Check") {
			delay += trapCheckInterval
		}
		check := &core.PendingAction{NextActionAt: sim.CurrentTime + delay}
		check.OnAction = func(sim *core.Simulation) {
			walkingIn := false
			for _, enemy := range near {
				if !enemy.IsEnabled() {
					continue
				}
				// The trigger radius is within melee range, so an enemy out of melee reach is one still walking in.
				if enemy.InMeleeReach(sim, &hunter.Unit) {
					trigger.Cast(sim, enemy)
					return
				}
				walkingIn = true
			}
			if next := sim.CurrentTime + trapCheckInterval; walkingIn && next < gone {
				check.NextActionAt = next
				sim.AddPendingAction(check)
			}
		}
		sim.AddPendingAction(check)
	}
	return config
}

func (hunter *Hunter) registerImmolationTrap(trapRank *spelldata.Spell, effectRank *spelldata.Spell) {
	tick := effectRank.PeriodicEffect()

	config := spelldata.SpellConfig(&hunter.Unit, effectRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.RemoveFlags(core.SpellFlagAPL),
		spelldata.Flags(core.SpellFlagNoOnCastComplete|core.SpellFlagPassiveSpell), spelldata.Triggered())
	// Reports as the placement tagged 1, so the results show the trap and its burn in one row.
	config.ActionID = core.ActionID{SpellID: trapRank.ID, Tag: 1}
	config.DamageMultiplier = 1
	config.ThreatMultiplier = 1

	// The trap casts the debuff where it lies, so the spell's 10 yd range from the hunter does not
	// limit it.
	config.MaxRange = 0

	config.Dot = spelldata.DotConfig(effectRank, tick)
	config.Dot.Aura.ActionID = config.ActionID
	tickAPShare := trapTotalAPShare / float64(config.Dot.NumberOfTicks)
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		baseDamage := tick.Average() + tickAPShare*dot.Spell.RangedAttackPower(target)
		dot.Spell.CalcAndDealPeriodicDamage(sim, target, baseDamage, effectRank.TickOutcome(dot))
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
	}

	hunter.RegisterSpell(hunter.trapConfig(trapRank, hunter.RegisterSpell(config)))
}

func (hunter *Hunter) registerExplosiveTrap(trapRank *spelldata.Spell, effectRank *spelldata.Spell) {
	hit := effectRank.EffectN(1)
	// Effect 2 casts the ground effect, whose ticks hit every enemy in it.
	areaRank := effectRank.EffectN(2).Trigger()
	area := areaRank.EffectN(1)
	tickDamage := area.Average()

	config := spelldata.SpellConfig(&hunter.Unit, effectRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.RemoveFlags(core.SpellFlagAPL),
		spelldata.Flags(core.SpellFlagNoOnCastComplete|core.SpellFlagPassiveSpell))
	// Reports as the placement tagged 1, so the results show the trap, its hit and its ground effect in one row.
	config.ActionID = core.ActionID{SpellID: trapRank.ID, Tag: 1}
	config.DamageMultiplier = 1
	config.ThreatMultiplier = 1

	// The hit names its targets by an entry list the game files do not carry, so the area is set here.
	config.Area = core.HitArea{Centre: core.HitAroundCaster, Radius: float64(hit.RadiusMax)}

	config.Dot = spelldata.DotConfig(areaRank, area, spelldata.RankLabel(areaRank, &hunter.Unit))
	config.Dot.Aura.ActionID = config.ActionID
	config.Dot.IsAOE = true
	config.Dot.OnTick = func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicAoeDamage(sim, tickDamage, areaRank.TickOutcome(dot))
	}

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		targets := spell.ReachedTargets(sim)
		spell.CapAreaDamage(core.AOECapMultiplierOf(len(targets)))
		for _, target := range targets {
			// The hit rolls its base once and the attack power share not at all (EV-0134).
			spell.CalcAndDealDamage(sim, target, hit.Roll(sim)+trapTotalAPShare*spell.RangedAttackPower(target), spell.OutcomeMagicHitAndCrit)
		}
		spell.UncapAreaDamage()
		spell.AOEDot().Apply(sim)
	}

	hunter.RegisterSpell(hunter.trapConfig(trapRank, hunter.RegisterSpell(config)))
}
