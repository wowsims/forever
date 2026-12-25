package shaman

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var searingTotemRank = spellData.SearingTotem.Highest()
var searingAttackRank = spellData.SearingTotemTriggered.Highest()

// A fire totem's own attack: the totem's, not the caster's, so it lands no proc of the caster's.
// It reports as the totem's spell tagged 1, so the results show the totem and its hits as one row.
// A Dwarf's or Troll's beast bonus does not reach it. Spell Piercing in EV-0142.
func (shaman *Shaman) newTotemAttackConfig(totem *spelldata.Spell, rank *spelldata.Spell) core.SpellConfig {
	// TODO: In-game testing required: the logs measured totems only on mobs with no resistance in the
	// school, so whether the shaman's Spell Piercing still lowers a positive resistance for a totem's
	// attack is not measured; the sim lets the totem meet the full resistance.
	config := spelldata.SpellConfig(&shaman.Unit, rank,
		spelldata.Magic(core.ProcMaskEmpty),
		spelldata.Proc(),
		spelldata.Flags(SpellFlagShamanSpell|core.SpellFlagNoDamageVersus|core.SpellFlagNoSpellPiercing))
	config.ActionID = core.ActionID{SpellID: totem.ID, Tag: 1}
	return config
}

// A fire totem that acts every period while it stands. Nothing it does lands before the pull. The
// totem stands as long as its aura lasts, which a duration mod on the cast reaches (Trial by Fire's
// on Magma Totem).
func (shaman *Shaman) registerFireTotem(rank *spelldata.Spell, mask int64, period core.PeriodicActionOptions) *core.Spell {
	onAction := period.OnAction
	period.OnAction = func(sim *core.Simulation) {
		if sim.CurrentTime >= 0 {
			onAction(sim)
		}
	}

	totemAura := shaman.RegisterAura(spelldata.AuraConfig(rank, spelldata.RankLabel(rank, &shaman.Unit))).AttachPeriodicAction(period)

	config := shaman.newTotemSpellConfig(rank)
	config.ClassSpellMask = mask
	config.RelatedSelfBuff = totemAura
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		for _, area := range shaman.fireTotemAreas {
			area.LayArea()
		}
		shaman.dropTotem(sim, FireTotem, spell, totemAura.Duration)
	}

	return shaman.RegisterSpell(config)
}

// Attack period in EV-0011.
var searingTotemPeriod = searingAttackRank.CastTime() + 225*time.Millisecond

func (shaman *Shaman) registerSearingTotemSpell() {
	damage := searingAttackRank.DamageEffect()

	attackConfig := shaman.newTotemAttackConfig(searingTotemRank, searingAttackRank)
	attackConfig.ClassSpellMask = SpellMaskSearingTotem
	attackConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealDamageAfterTravel(sim, result)
	}
	attack := shaman.RegisterSpell(attackConfig)

	shaman.SearingTotem = shaman.registerFireTotem(searingTotemRank, SpellMaskSearingTotem, core.PeriodicActionOptions{
		Period:         searingTotemPeriod,
		FirstTickAfter: searingAttackRank.CastTime(),
		OnAction: func(sim *core.Simulation) {
			attack.Cast(sim, shaman.CurrentTarget)
		},
	})
}

// Every rank, for downranking, with rank 4 last.
func (shaman *Shaman) registerMagmaTotemSpell() {
	spellData.MagmaTotem.Each(func(_ int32, rank *spelldata.Spell) {
		shaman.MagmaTotem = shaman.registerMagmaTotemRank(rank)
	})
}

// A rank's tooltip names its pulse and then its passive, 10581 and 10584 at rank 4. The passive casts the pulse on
// every enemy around the totem each of its periods.
func (shaman *Shaman) registerMagmaTotemRank(rank *spelldata.Spell) *core.Spell {
	tick := rank.Refs()[1].PeriodicEffect()
	pulseRank := tick.Trigger()
	damage := pulseRank.DamageEffect()

	pulseConfig := shaman.newTotemAttackConfig(rank, pulseRank)
	pulseConfig.ClassSpellMask = SpellMaskMagmaTotem
	pulseConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, damage.RollPerTarget)
	}
	pulse := shaman.RegisterSpell(pulseConfig)
	shaman.fireTotemAreas = append(shaman.fireTotemAreas, pulse)

	period := tick.Period()
	totem := shaman.registerFireTotem(rank, SpellMaskMagmaTotem, core.PeriodicActionOptions{
		Period: period,
		OnAction: func(sim *core.Simulation) {
			pulse.Cast(sim, shaman.CurrentTarget)
		},
	})

	// Pulse at the end in EV-0181. The aura's expiry cancels the pulse that falls due at the same time,
	// so that last pulse is cast here.
	totem.RelatedSelfBuff.ApplyOnExpire(func(aura *core.Aura, sim *core.Simulation) {
		if sim.CurrentTime == shaman.TotemExpirations[FireTotem] && (sim.CurrentTime-aura.StartedAt())%period == 0 {
			pulse.Cast(sim, shaman.CurrentTarget)
		}
	})
	return totem
}

// "Instantly inflicts $408428s1 fire damage to enemies within $408428a1 yd of your active Fire totem."
// The cast deals nothing itself: it casts the Fire Nova spell of its own rank, 408428 at rank 5, which hits.
// The hit lacks Not a Proc, so only listeners that can proc from procs hear it. It reports as the
// cast's spell tagged 1, so the results show the cast and its hits as one row. The cast deals no
// damage and the damage table leaves it out, so the hit holds the casts and the cast time: it is not
// passive, so it counts a cast of its own for each Fire Nova, and the cast hands it its GCD and drops
// its own count. The hit has no reach, which the cast's own settles.
func (shaman *Shaman) registerFireNovaRank(rank *spelldata.Spell, damageRank *spelldata.Spell) *core.Spell {
	damage := damageRank.DamageEffect()

	novaConfig := spelldata.SpellConfig(&shaman.Unit, damageRank,
		spelldata.Magic(core.ProcMaskSpellDamage),
		spelldata.Proc(),
		spelldata.RemoveFlags(core.SpellFlagPassiveSpell),
		spelldata.Flags(SpellFlagShamanSpell|core.SpellFlagProc))
	novaConfig.MaxRange = 0
	novaConfig.Area.Centre = core.HitAroundCaster // The hit states the point its cast chose, which is the totem's.
	novaConfig.ActionID = core.ActionID{SpellID: rank.ID, Tag: 1}
	novaConfig.ClassSpellMask = SpellMaskFireNova
	novaConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, damage.RollPerTarget)
	}
	nova := shaman.RegisterSpell(novaConfig)
	shaman.fireTotemAreas = append(shaman.fireTotemAreas, nova)

	config := spelldata.SpellConfig(&shaman.Unit, rank,
		spelldata.Magic(core.ProcMaskSpellDamage),
		spelldata.Flags(SpellFlagShamanSpell|SpellFlagInstant))
	config.ClassSpellMask = SpellMaskFireNova
	config.ExtraCastCondition = func(_ *core.Simulation, _ *core.Unit) bool {
		totem := shaman.TotemSpells[FireTotem]
		return totem != nil && totem.RelatedSelfBuff.IsActive()
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		nova.Cast(sim, target)

		castMetrics, novaMetrics := &spell.SpellMetrics[target.UnitIndex], &nova.SpellMetrics[target.UnitIndex]
		novaMetrics.TotalCastTime += castMetrics.TotalCastTime
		castMetrics.TotalCastTime = 0
		castMetrics.Casts--
	}

	return shaman.RegisterSpell(config)
}

// Every rank, for downranking, with rank 5 last.
func (shaman *Shaman) registerFireNovaSpell() {
	spellData.FireNova.Each(func(_ int32, rank *spelldata.Spell) {
		shaman.FireNova = shaman.registerFireNovaRank(rank, spellData.FireNovaTriggered.Rank(rank.RankNumber()))
	})
}
