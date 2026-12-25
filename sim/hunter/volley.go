package hunter

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A ground channel: each tick of the cast spell's A_PERIODIC_DUMMY casts the wave spell at every enemy
// in the area, the first a tick after the cast. Cast speed shortens the ticks and ranged haste does not. A wave
// takes the ranged attack power share the cast spell's first effect states as a spell power
// coefficient. In game the missile's flight delays the channel's aura but not the waves (EV-0068),
// so the channel starts at the cast. Every rank, for downranking.
func (hunter *Hunter) registerVolley() {
	spellData.Volley.Each(func(_ int32, rank *spelldata.Spell) {
		hunter.registerVolleyRank(rank)
	})
}

// A wave's damage is its own spell, the one the cast spell's tooltip names.
func (hunter *Hunter) registerVolleyRank(volleyRank *spelldata.Spell) {
	volleyWaveRank := volleyRank.Refs()[0]
	waveBase := volleyWaveRank.DamageEffect().Average()
	apShare := volleyRank.EffectN(1).Coeff()

	waveConfig := spelldata.SpellConfig(&hunter.Unit, volleyWaveRank, spelldata.Melee(core.ProcMaskRangedSpecial), spelldata.Proc(), spelldata.Triggered())
	waveConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		targets := spell.ReachedTargets(sim)
		spell.CapAreaDamage(core.AOECapMultiplierOf(len(targets)))
		for _, target := range targets {
			spell.CalcAndDealDamage(sim, target, waveBase+apShare*spell.RangedAttackPower(target), spell.OutcomeRangedHitAndCrit)
		}
		spell.UncapAreaDamage()
	}
	wave := hunter.RegisterSpell(waveConfig)

	config := spelldata.SpellConfig(&hunter.Unit, volleyRank, spelldata.Melee(core.ProcMaskEmpty))
	config.Dot = spelldata.DotConfig(volleyRank, volleyRank.Effect(dbcenums.A_PERIODIC_DUMMY, 0))
	config.Dot.IsAOE = true
	// Cast speed shortens the ticks and the channel with them. The wave count stays the spell's.
	config.Dot.AffectedByCastSpeed = true
	config.Dot.HasteReducesDuration = true
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
		wave.Cast(sim, target)
	}
	// Auto Shot winds up no shot and the weapons swing no white attack while the channel runs
	// (EV-0265). Their swing timers keep running, so a shot or swing that came due goes off when the
	// channel ends, whether it runs out or is cut short.
	var mhAt, ohAt time.Duration
	config.Dot.Aura.OnExpire = func(_ *core.Aura, sim *core.Simulation) {
		hunter.AutoAttacks.ResumeRangedAt(sim, sim.CurrentTime)
		hunter.AutoAttacks.ResumeMeleeAt(sim, mhAt, ohAt)
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		channel := spell.AOEDot()
		channel.Apply(sim)
		wave.LayArea()
		hunter.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+channel.Duration)
		mhAt, ohAt = hunter.AutoAttacks.SwingAt()
		hunter.AutoAttacks.PauseMeleeBy(sim, channel.Duration)
	}

	hunter.RegisterSpell(config)
}
