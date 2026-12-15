package hunter

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with one queue: the next swing casts the rank queued last.
func (hunter *Hunter) registerRaptorStrike() {
	// Raptor Strike goes off on the next main-hand swing, as Heroic Strike does.
	hunter.raptorStrikeQueue = hunter.RegisterAura(core.Aura{
		Label:    "Raptor Strike Queue",
		ActionID: core.ActionID{SpellID: spellData.RaptorStrike.Highest().ID, Tag: 1},
		Duration: core.NeverExpires,
	})
	hunter.AutoAttacks.SetQueuedSwingCanceler(hunter.raptorStrikeQueue.Deactivate)

	spellData.RaptorStrike.Each(func(_ int32, rank *spelldata.Spell) {
		hunter.RaptorStrike = hunter.registerRaptorStrikeRank(rank)
	})
}

func (hunter *Hunter) registerRaptorStrikeRank(rank *spelldata.Spell) *core.Spell {
	config := spelldata.SpellConfig(&hunter.Unit, rank,
		spelldata.Melee(core.ProcMaskMeleeMHSpecial), spelldata.Flags(core.SpellFlagNoOnCastComplete))
	// The APL queues it through the tag 1 spell below. The next swing casts it.
	config.Flags &^= core.SpellFlagAPL

	// Crit damage in EV-0134. Predator's Edge's spell mod adds the share once. This adds the rest.
	if points := hunter.Talents.PredatorsEdge; points > 0 {
		share := spellData.PredatorsEdge.Rank(points).EffectN(1).Percent()
		config.CritMultiplierAdditive += share * (1 + share)
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := rank.WeaponStrike(sim, spell, hunter.MHWeaponDamage(sim, spell.MeleeAttackPower(target)), 0)
		spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
	}

	strike := hunter.RegisterSpell(config)

	hunter.RegisterSpell(core.SpellConfig{
		ActionID:    strike.ActionID.WithTag(1),
		Rank:        strike.Rank,
		SpellSchool: strike.SpellSchool,
		DefenseType: strike.DefenseType,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagAPL | core.SpellFlagNoMetrics,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				NonEmpty: true,
			},
		},

		// Queuing has no range: it can be set walking in, so the first swing on arrival takes it.
		ExtraCastCondition: func(sim *core.Simulation, _ *core.Unit) bool {
			return !hunter.raptorStrikeQueue.IsActive() && strike.IsReady(sim) &&
				hunter.CurrentMana() >= strike.Cost.GetCurrentCost()
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			strike.CountManualCast(target)
			hunter.RaptorStrike = strike
			hunter.raptorStrikeQueue.Activate(sim)
		},
	})
	return strike
}

// The swing a main-hand auto becomes: the queued Raptor Strike when it can still be cast, the plain
// swing otherwise.
func (hunter *Hunter) TryRaptorStrike(sim *core.Simulation, mhSwingSpell *core.Spell) *core.Spell {
	if mhSwingSpell.ActionID.Tag != int32(proto.ItemSlot_ItemSlotMainHand) || !hunter.raptorStrikeQueue.IsActive() {
		return mhSwingSpell
	}

	hunter.raptorStrikeQueue.Deactivate(sim)
	if !hunter.RaptorStrike.CanCast(sim, hunter.CurrentTarget) {
		return mhSwingSpell
	}

	return hunter.RaptorStrike
}
