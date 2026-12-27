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

// The placement spell. The trap lies where the hunter placed it, so moving away afterwards does not stop it. It springs on
// an enemy within its radius: the target if it is, else the first other one that is. While an encounter plan can bring one
// in, it waits for one to come near. A trap placed later takes the place of one that waits, as the tooltip allows only one.
func (hunter *Hunter) trapConfig(rank *spelldata.Spell, trigger *core.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&hunter.Unit, rank, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty
	config.CastRequirement.NotInCombat = false
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		// A trap placed mid-walk lies where the hunter is now, not where the walk started.
		hunter.UpdatePosition(sim, false)
		spot := hunter.StandsOn()
		springsOn := func(enemy *core.Unit) bool { return enemy.IsEnabled() && enemy.IsNear(spot, trapTriggerRadius) }
		if hunter.trap != nil {
			hunter.trap.Cancel(sim)
		}
		waits := sim.Encounter.HasPlan()
		if !waits && !springsOn(target) && !slices.ContainsFunc(sim.Encounter.ActiveTargetUnits, springsOn) {
			return
		}
		gone := sim.CurrentTime + rank.Duration()
		delay := trapArmingDelay + time.Duration(sim.RandomFloat("Trap Check")*float64(trapCheckInterval))
		if sim.Proc(trapLateCheckChance, "Trap Check") {
			delay += trapCheckInterval
		}
		check := &core.PendingAction{NextActionAt: sim.CurrentTime + delay}
		check.OnAction = func(sim *core.Simulation) {
			enemy := target
			if !springsOn(enemy) {
				i := slices.IndexFunc(sim.Encounter.ActiveTargetUnits, springsOn)
				if i < 0 {
					if next := sim.CurrentTime + trapCheckInterval; waits && next < gone {
						check.NextActionAt = next
						sim.AddPendingAction(check)
					}
					return
				}
				enemy = sim.Encounter.ActiveTargetUnits[i]
			}
			trigger.LayAreaOn(spot)
			trigger.Cast(sim, enemy)
		}
		sim.AddPendingAction(check)
		hunter.trap = check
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
