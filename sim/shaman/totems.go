package shaman

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var windfuryTotemRank = spellData.WindfuryTotem.Highest()

// Strength of Earth's rank 4 and Grace of Air's rank 2 are the last ranks the trainer teaches. The Tablet of
// Strength of Earth Totem V and Tablet of Grace of Air Totem III books teach the ranks above them.
var strengthOfEarthTotemRanks = []*spelldata.Spell{spellData.StrengthOfEarthTotem.Trained().Highest(), spellData.StrengthOfEarthTotem.BookRank()}
var graceOfAirTotemRanks = []*spelldata.Spell{spellData.GraceOfAirTotem.Trained().Highest(), spellData.GraceOfAirTotem.BookRank()}

var manaSpringTotemRank = spellData.ManaSpringTotem.Highest()
var flametongueTotemRank = spellData.FlametongueTotem.Highest()
var frostResistanceTotemRank = spellData.FrostResistanceTotem.Highest()
var stoneskinTotemRank = spellData.StoneskinTotem.Highest()
var windwallTotemRank = spellData.WindwallTotem.Highest()
var groundingTotemRank = spellData.GroundingTotem.Highest()

// A totem's cast: the spell's cost, GCD and cooldown, and nothing it hits.
func (shaman *Shaman) newTotemSpellConfig(rank *spelldata.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&shaman.Unit, rank, spelldata.Flags(core.SpellFlagAPL|SpellFlagShamanSpell|SpellFlagInstant))
	config.ProcMask = core.ProcMaskEmpty
	return config
}

// Stands a totem in its element's slot for the totem spell's duration, taking down the one there.
func (shaman *Shaman) dropTotem(sim *core.Simulation, slot int, totem *core.Spell, duration time.Duration) {
	aura := totem.RelatedSelfBuff
	if current := shaman.TotemSpells[slot]; current != nil && current.RelatedSelfBuff != aura {
		current.RelatedSelfBuff.Deactivate(sim)
	}
	shaman.TotemSpells[slot] = totem
	shaman.TotemExpirations[slot] = sim.CurrentTime + duration
	aura.Activate(sim)
}

var totemicRecallRank = spellData.TotemicRecall.Highest()

// Takes down every totem the shaman has standing and returns the spell's share of their base mana
// costs, the costs before any talent lowers them.
func (shaman *Shaman) registerTotemicRecallSpell() {
	share := totemicRecallRank.EffectN(1).Percent()
	manaMetrics := shaman.NewManaMetrics(core.ActionID{SpellID: totemicRecallRank.ID})

	config := shaman.newTotemSpellConfig(totemicRecallRank)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		var baseCosts int32
		for slot, totem := range shaman.TotemSpells {
			if totem == nil || !totem.RelatedSelfBuff.IsActive() {
				continue
			}
			aura := totem.RelatedSelfBuff
			baseCosts += totem.Cost.BaseCost
			aura.Deactivate(sim)
			shaman.TotemExpirations[slot] = sim.CurrentTime
		}
		shaman.AddMana(sim, float64(baseCosts)*share, manaMetrics)
	}

	shaman.RegisterSpell(config)
}

// A totem the sim models as the buff it gives its caster, lasting as long as the totem stands.
func (shaman *Shaman) registerBuffTotem(rank *spelldata.Spell, slot int, buff *core.Aura) *core.Spell {
	duration := rank.Duration()
	buff.Duration = duration

	config := shaman.newTotemSpellConfig(rank)
	config.ClassSpellMask = SpellMaskBasicTotem
	config.RelatedSelfBuff = buff
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.dropTotem(sim, slot, spell, duration)
	}

	return shaman.RegisterSpell(config)
}

// The proc is core/buffs', shared with the raid buff of the same totem.
func (shaman *Shaman) registerWeaponTotem(rank *spelldata.Spell, slot int, category string, priority float64, procTrigger *core.Aura) *core.Spell {
	duration := rank.Duration()

	totemAura := shaman.RegisterAura(core.Aura{
		Label:    rank.Name + " (Self)",
		ActionID: core.ActionID{SpellID: rank.ID},
		Duration: duration,
	})
	totemAura.NewExclusiveEffect(category, false, core.ExclusiveEffect{
		Priority: priority,
		OnGain: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Activate(sim)
		},
		OnExpire: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Deactivate(sim)
		},
	})

	config := shaman.newTotemSpellConfig(rank)
	config.ClassSpellMask = SpellMaskBasicTotem
	config.RelatedSelfBuff = totemAura
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.dropTotem(sim, slot, spell, duration)
	}
	return shaman.RegisterSpell(config)
}

// The totem spells already carry Improved Weapon Totems, so nothing applies the talent.
func (shaman *Shaman) registerWindfuryTotemSpell() {
	shaman.WindfuryTotem = shaman.registerWeaponTotem(windfuryTotemRank, AirTotem, buffs.WindfuryTotemCategory,
		buffs.WindfuryTotemPriority(), buffs.NewWindfuryTotemProcTrigger(&shaman.Character))
	buffs.HoldOverWindfuryTotemRivals(shaman.WindfuryTotem.RelatedSelfBuff)
}

// Under a standing Windfury Totem, Flametongue Totem's proc does nothing.
func (shaman *Shaman) registerFlametongueTotemSpell() {
	shaman.FlametongueTotem = shaman.registerWeaponTotem(flametongueTotemRank, FireTotem, buffs.FlametongueTotemCategory,
		buffs.FlametongueTotemPriority(), buffs.NewFlametongueTotemProcTrigger(&shaman.Character))
}

func (shaman *Shaman) registerStrengthOfEarthTotemSpell() {
	// The totem spells already carry Enhancing Totems, so nothing applies the talent.
	for _, rank := range strengthOfEarthTotemRanks {
		shaman.registerBuffTotem(rank, EarthTotem,
			buffs.NewSpellDataStrengthOfEarthTotemRankAura(&shaman.Unit, spellData.StrengthOfEarthTotemTriggered.Rank(rank.RankNumber())))
	}
}

func (shaman *Shaman) registerGraceOfAirTotemSpell() {
	for _, rank := range graceOfAirTotemRanks {
		shaman.registerBuffTotem(rank, AirTotem,
			buffs.NewSpellDataGraceOfAirTotemRankAura(&shaman.Unit, spellData.GraceOfAirTotemTriggered.Rank(rank.RankNumber())))
	}
}

// The aura reads Restorative Totems' first effect, the Mana Spring share, from the talent points.
func (shaman *Shaman) registerManaSpringTotemSpell() {
	shaman.registerBuffTotem(manaSpringTotemRank, WaterTotem,
		buffs.NewSpellDataManaSpringTotemAura(&shaman.Unit, true, shaman.Talents.RestorativeTotems))
}

// A fire totem, so it stands in the slot Fire Nova radiates from.
func (shaman *Shaman) registerFrostResistanceTotemSpell() {
	shaman.registerBuffTotem(frostResistanceTotemRank, FireTotem,
		buffs.NewSpellDataFrostResistanceTotemAura(&shaman.Unit, true, 0))
}

// The aura reads Guardian Totems' first effect, the raise to the damage taken off, from the talent points.
func (shaman *Shaman) registerStoneskinTotemSpell() {
	shaman.registerBuffTotem(stoneskinTotemRank, EarthTotem,
		buffs.NewSpellDataStoneskinTotemAura(&shaman.Unit, true, shaman.Talents.GuardianTotems))
}

// No raid buff carries Windwall, so the aura is the rank's own: the flat ranged damage it takes off, which
// Guardian Totems' first effect raises. The game files state no amount for its second effect, a percentage of
// damage taken, so that effect is left out as Stoneskin's is.
func (shaman *Shaman) registerWindwallTotemSpell() {
	windwall := spellData.WindwallTotemTriggered.Rank(windwallTotemRank.RankNumber())
	aura := shaman.RegisterAura(spelldata.AuraConfig(windwall))
	spelldata.ParseEffects(&shaman.Character, aura, windwall,
		spelldata.SkipAuras(dbcenums.A_MOD_DAMAGE_PERCENT_TAKEN),
		spelldata.ScaledBy(spellData.GuardianTotems.Rank(shaman.Talents.GuardianTotems).EffectN(1)))

	shaman.registerBuffTotem(windwallTotemRank, AirTotem, aura)
}

// While the totem stands, the next harmful spell an enemy casts on the shaman alone lands on the totem, whose
// health does not outlast a spell that deals damage. A melee or ranged attack and a tick are not redirected. An
// area spell would not be either, and no enemy in the sim casts one.
//
// TODO: Verify in game that the totem redirects from the moment it is summoned. Its passive's first pulse comes
// a period later.
func (shaman *Shaman) registerGroundingTotemSpell() {
	totem := shaman.RegisterAura(core.Aura{
		Label:    groundingTotemRank.Name,
		ActionID: core.ActionID{SpellID: groundingTotemRank.ID},
	})

	shaman.AddDynamicDamageTakenModifier(func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, isPeriodic bool) {
		if !totem.IsActive() || isPeriodic || spell.DefenseType != core.DefenseTypeMagic || !spell.Unit.IsOpponent(&shaman.Unit) {
			return
		}
		result.Damage = 0
		totem.Deactivate(sim)
		shaman.TotemExpirations[AirTotem] = sim.CurrentTime
	})

	shaman.registerBuffTotem(groundingTotemRank, AirTotem, totem)
}

// The body is the only record of how the totem was modelled, and shaman.HealingStreamTotem stays nil
// until someone revisits totem slots.
/* func (shaman *Shaman) registerHealingStreamTotemSpell() {
	config := shaman.newTotemSpellConfig(3, 5394, SpellMaskBasicTotem, time.Second)
	hsHeal := shaman.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 5394},
		SpellSchool:      core.SpellSchoolNature,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagHelpful | core.SpellFlagNoOnCastComplete | SpellFlagInstant,
		DamageMultiplier: 1,
		CritMultiplier:   1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			healing := 28 + spell.HealingPower(target)*0.08272
			spell.CalcAndDealHealing(sim, target, healing, spell.OutcomeHealing)
		},
	})
	config.Hot = core.DotConfig{
		Aura: core.Aura{
			Label: "HealingStreamHot",
		},
		NumberOfTicks: 150,
		TickLength:    time.Second * 2,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			hsHeal.Cast(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.TotemExpirations[WaterTotem] = sim.CurrentTime + time.Second*300
		for _, agent := range shaman.Party.Players {
			spell.Hot(&agent.GetCharacter().Unit).Activate(sim)
		}
	}
	shaman.HealingStreamTotem = shaman.RegisterSpell(config)
} */
