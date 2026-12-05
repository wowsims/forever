package warlock

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 6 last; rank 1 is the Shadowburn talent's own spell. A hit of any rank that
// lands leaves effect 1 (A_CHANNEL_DEATH_ITEM) on the target, and the target dying under it returns a Soul Shard,
// whoever lands the killing blow. The effect is kept as the time its window ends on each target, not as an aura: an
// aura's expiry on the target would add a step to every fight and shift the order of the events at that time.
func (warlock *Warlock) registerShadowBurn() {
	deathItemEnds := make([]time.Duration, len(warlock.Env.AllUnits))
	warlock.RegisterResetEffect(func(_ *core.Simulation) {
		clear(deathItemEnds)
	})
	// The window goes with the target that dies, so the same target enabled again starts without it.
	core.MakePermanent(warlock.RegisterAura(core.Aura{
		Label: "Shadowburn - Soul Shard",
		OnTargetDies: func(_ *core.Aura, sim *core.Simulation, target *core.Unit) {
			if sim.CurrentTime < deathItemEnds[target.UnitIndex] {
				warlock.gainSoulShard(sim)
			}
			deathItemEnds[target.UnitIndex] = 0
		},
	}))

	spellData.Shadowburn.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.Shadowburn = warlock.registerShadowburnRank(rankedSpell, deathItemEnds)
	})
}

func (warlock *Warlock) registerShadowburnRank(rankedSpell *spelldata.Spell, deathItemEnds []time.Duration) *core.Spell {
	shadowburnHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellShadowBurn

	// Roll the damage and to hit
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, shadowburnHit.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		if result.Landed() {
			deathItemEnds[target.UnitIndex] = sim.CurrentTime + rankedSpell.Duration()
		}
	}

	// Calculate expected damage from the spell's average hit
	config.ExpectedInitialDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcDamage(sim, target, shadowburnHit.Average(), spell.OutcomeExpectedMagicCrit)
	}

	warlock.useReagents(&config, rankedSpell)
	return warlock.RegisterSpell(config)
}
