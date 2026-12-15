package warrior

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func (warrior *Warrior) registerFuryTalents() {
	// Tier 1
	warrior.registerBoomingVoice()
	warrior.registerCruelty()

	// Tier 2
	// Lingering Rage (1323964) delays the rage decay after leaving combat, which the sim does not model.
	warrior.registerUnbridledWrath()

	// Tier 3
	warrior.registerFuriousPrecision()
	warrior.registerPiercingHowl()
	warrior.registerBloodCraze()
	warrior.registerEnrage()

	// Tier 4
	warrior.registerDualWieldSpecialization()
	warrior.registerRecklessSwings()
	warrior.registerImprovedExecute()

	// Tier 5
	// Improved Berserker Rage: berserker_rage.go
	warrior.registerDeathWish()
	warrior.registerGoreDrinker()
	warrior.registerImprovedIntercept()

	// Tier 6
	warrior.registerImprovedWhirlwind()
	warrior.registerFlurry()

	// Tier 7
	warrior.registerBloodthirst()
}

func (warrior *Warrior) registerBoomingVoice() {
	if warrior.Talents.BoomingVoice == 0 {
		return
	}

	// The shout radius has no sim kind, so only the rage cost comes off the talent.
	spelldata.ParseStatic(&warrior.Character, spellData.BoomingVoice.Rank(warrior.Talents.BoomingVoice))
}

func (warrior *Warrior) registerCruelty() {
	if warrior.Talents.Cruelty == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.Cruelty.Rank(warrior.Talents.Cruelty))
}

var unbridledWrathRank = spellData.UnbridledWrathTriggered.Highest()
var unbridledWrathRage = unbridledWrathRank.EnergizeEffect().Tenths()

func (warrior *Warrior) registerUnbridledWrath() {
	if warrior.Talents.UnbridledWrath == 0 {
		return
	}

	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: unbridledWrathRank.ID})
	// Threat per rage in EV-0174.
	// TODO: Ingame test needed -- Battle and Berserker Stance, and whether a threat buff scales it.
	rageMetrics.UnscaledThreat = true

	// Hits that roll in EV-0136, EV-0138, EV-0148.
	trigger := spelldata.ProcTrigger(&warrior.Character,
		spellData.UnbridledWrath.Rank(warrior.Talents.UnbridledWrath),
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			warrior.AddRage(sim, unbridledWrathRage, rageMetrics)
		})
	trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		return !spell.ProcMask.Matches(core.ProcMaskMeleeSpecial) || spell.Flags.Matches(core.SpellFlagCountsAsSwing) ||
			spellData.HeroicStrike.Contains(spell) || spellData.Cleave.Contains(spell)
	}
	warrior.MakeProcTriggerAura(trigger)
}

func (warrior *Warrior) registerFuriousPrecision() {
	if warrior.Talents.FuriousPrecision == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.FuriousPrecision.Rank(warrior.Talents.FuriousPrecision))
}

func (warrior *Warrior) registerDualWieldSpecialization() {
	if warrior.Talents.DualWieldSpecialization == 0 {
		return
	}

	rank := spellData.DualWieldSpecialization.Rank(warrior.Talents.DualWieldSpecialization)

	spelldata.ParseStatic(&warrior.Character, rank)

	// The off-hand rage the tooltip's $m2 states is the dummy at index 2, which the parse skips.
	warrior.SetOffHandRageMultiplier(core.MultiplierFromPercent(rank.EffectN(2).BaseValue()))
}

func (warrior *Warrior) registerImprovedExecute() {
	if warrior.Talents.ImprovedExecute == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedExecute.Rank(warrior.Talents.ImprovedExecute))
}

var enrageBuff = spellData.EnrageTriggered.Highest()

func (warrior *Warrior) registerEnrage() {
	if warrior.Talents.Enrage == 0 {
		return
	}

	row := spellData.Enrage.Rank(warrior.Talents.Enrage)

	// A critical strike taken always Enrages, for the physical damage the tooltip reads as $m3%. The talent
	// tree states no rank value for the third effect, so it holds 0 at every rank.
	// TODO: Validate against combat logs: which Enrage replaces which, and whether Gore Drinker
	// refreshes on a proc the crit Enrage blocks.
	critEnrage := spellData.Enrage.EffectAt(3).MultiplierAt(warrior.Talents.Enrage)

	// The buff spell states a flat 10. The percentage per rank is the talent's own ladder, which is what
	// 12317's tooltip reads as $m1%.
	ladder := spellData.Enrage.EffectAt(1)
	enrage := ladder.MultiplierAt(warrior.Talents.Enrage)

	physical := &warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	active, fromCrit := enrage, false
	warrior.EnrageAura = warrior.GetOrRegisterAura(spelldata.AuraConfig(enrageBuff))
	warrior.EnrageAura.ApplyOnGain(func(_ *core.Aura, _ *core.Simulation) {
		*physical *= active
	})
	warrior.EnrageAura.ApplyOnExpire(func(_ *core.Aura, _ *core.Simulation) {
		*physical /= active
	})

	warrior.EnrageAura.NewExclusiveEffect("Enrage", true, core.ExclusiveEffect{Priority: ladder.ValueAt(warrior.Talents.Enrage)})

	// One Enrage is up at a time. A crit taken always gives the crit Enrage. Any other Enrage replaces a
	// crit Enrage only when that has less than 3 s left. Gore Drinker refreshes only with an Enrage applied.
	apply := func(sim *core.Simulation, crit bool) {
		multiplier := core.Ternary(crit, critEnrage, enrage)
		if active != multiplier {
			warrior.EnrageAura.Deactivate(sim)
		}
		active, fromCrit = multiplier, crit
		warrior.EnrageAura.Activate(sim)
		warrior.activateGoreDrinker(sim)
	}

	// The talent's proc chance is the crit's, the tooltip's $h. The chance for any other damaging hit is its second
	// effect.
	critChance, hitChance := row.StatedChance(), row.EffectN(2).Percent()

	// Proc chance measurement in EV-0050. A landed spell hit of any school but physical rolls 25%, though the
	// game files state 30% for it too. A swing rolls the talent's rate whatever its school. A crit taken rolls
	// the talent's own chance. Chance(1) leaves core no roll of its own, so the one draw is made here. Damaging hits
	// in EV-0123.
	trigger := spelldata.ProcTrigger(&warrior.Character, row,
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.DidCrit() {
				apply(sim, true)
			} else if !fromCrit || warrior.EnrageAura.RemainingDuration(sim) < 3*time.Second {
				apply(sim, false)
			}
		}, spelldata.Chance(1))
	trigger.Name = "Enrage - Trigger"
	trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
		chance := hitChance
		if result.DidCrit() {
			chance = critChance
		} else if spell.SpellSchool != core.SpellSchoolPhysical && !spell.ProcMask.Matches(core.ProcMaskWhiteHit) {
			chance = 0.25
		}
		return sim.Proc(warrior.ModifiedProcChance(trigger.ProcSpellClassFlags, chance), trigger.Name)
	}

	warrior.MakeProcTriggerAura(trigger)
}

var flurryBuff = spellData.FlurryTriggered.Highest()

func (warrior *Warrior) registerFlurry() {
	if warrior.Talents.Flurry == 0 {
		return
	}

	// The haste is the talent's 10% per point. The buff's flat 30% does not apply.
	flurryAura := warrior.RegisterAura(spelldata.AuraConfig(flurryBuff)).
		AttachMultiplyMeleeSpeed(spellData.Flurry.MultiplierAt(warrior.Talents.Flurry))

	// Charge use in EV-0054, EV-0138, EV-0140. The talent's proc flags reach ranged and spell hits too. The
	// tooltip says a melee critical strike, so the mask stays ProcMaskMelee. firstHit runs before the crit
	// branch: a Heroic Strike or Cleave uses its one charge on its first hit, so a cast whose first hit crits
	// ends with every charge.
	firstHit, resetFirstHit := core.OncePerCast()
	warrior.RegisterResetEffect(func(_ *core.Simulation) {
		resetFirstHit()
	})
	trigger := spelldata.ProcTrigger(&warrior.Character, spellData.Flurry.Rank(warrior.Talents.Flurry),
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Sweeping Strikes' normalized strike (26654) never starts Flurry, an owner ruling: no log
			// shows Flurry from its crit (EV-0213).
			if spell == warrior.SweepingStrikesNormalizedAttack {
				return
			}

			spendsForCast := (spellData.HeroicStrike.Contains(spell) || spellData.Cleave.Contains(spell)) &&
				firstHit(sim, spell)

			if result.Outcome.Matches(core.OutcomeCrit) {
				flurryAura.Activate(sim)
				flurryAura.SetStacks(sim, int32(flurryBuff.ProcCharges))
				return
			}

			if !flurryAura.IsActive() {
				return
			}

			if spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) || spendsForCast {
				flurryAura.RemoveStack(sim)
			}
		})
	trigger.Name = "Flurry - Trigger"
	trigger.ProcMask = core.ProcMaskMelee
	trigger.Outcome = core.OutcomeEmpty
	trigger.RequireDamageDealt = false
	trigger.TriggerImmediately = true

	warrior.MakeProcTriggerAura(trigger)
}

var goreDrinkerBuff = spellData.GoreDrinkerTriggered.Highest()
var goreDrinkerHeal = goreDrinkerBuff.EffectN(1).Trigger()

func (warrior *Warrior) registerGoreDrinker() {
	if warrior.Talents.GoreDrinker == 0 {
		return
	}

	charges := int32(spellData.GoreDrinker.EffectAt(1).ValueAt(warrior.Talents.GoreDrinker))
	healthFraction := spellData.GoreDrinker.EffectAt(2).FractionAt(warrior.Talents.GoreDrinker)

	// The heal spell states no amount: the buff's trigger carries it as a value, which is the talent's
	// share of maximum health.
	healConfig := spelldata.SpellConfig(&warrior.Unit, goreDrinkerHeal, spelldata.Proc())
	healConfig.ProcMask = core.ProcMaskSpellHealing
	healConfig.DamageMultiplier = 1
	healConfig.ThreatMultiplier = 1
	healConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealHealing(sim, target, warrior.MaxHealth()*healthFraction, spell.OutcomeAlwaysHit)
	}
	heal := warrior.RegisterSpell(healConfig)

	buffConfig := spelldata.AuraConfig(goreDrinkerBuff)
	buffConfig.MaxStacks = charges
	warrior.GoreDrinkerAura = warrior.RegisterAura(buffConfig)

	// Charge use in EV-0054. spelldata.AttachChargeSpender
	// uses one charge a cast, so the buff builds its own spender.
	//
	// TODO: Ingame test needed: a melee hit that deals no damage uses no charge.
	consume := spelldata.ProcTrigger(&warrior.Character, goreDrinkerBuff,
		func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			// The hits of one spell batch each queue a handler, which can outnumber the charges left.
			if !warrior.GoreDrinkerAura.IsActive() {
				return
			}
			heal.Cast(sim, &warrior.Unit)
			warrior.GoreDrinkerAura.RemoveStack(sim)
		})
	consume.Name = "Gore Drinker - Heal"
	consume.Outcome = core.OutcomeLanded
	warrior.GoreDrinkerAura.AttachProcTrigger(consume)

	// The talent's effects name no spells, so the abilities are the tooltip's, and Enrage starts it from
	// its own trigger.
	warrior.MakeProcTriggerAura(core.ProcTrigger{
		Name:     "Gore Drinker - Trigger",
		Callback: core.CallbackOnCastComplete | core.CallbackOnSpellHitDealt,
		Outcome:  core.OutcomeLanded,
		ExtraCondition: func(_ *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
			if result == nil {
				return spellData.BerserkerRage.Contains(spell) || spellData.Bloodrage.Contains(spell) ||
					spellData.DeathWish.Contains(spell) || spellData.RecklessSwings.Contains(spell)
			}
			return spell.ProcMask.Matches(core.ProcMaskMeleeMHSpecial) && spellData.Bloodthirst.Contains(spell)
		},
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			warrior.activateGoreDrinker(sim)
		},
	})
}

func (warrior *Warrior) activateGoreDrinker(sim *core.Simulation) {
	if warrior.GoreDrinkerAura == nil {
		return
	}

	warrior.GoreDrinkerAura.Activate(sim)
	warrior.GoreDrinkerAura.SetStacks(sim, warrior.GoreDrinkerAura.MaxStacks)
}

var bloodthirstRank = spellData.Bloodthirst.ByID(23894)

func (warrior *Warrior) registerBloodthirst() {
	if !warrior.Talents.Bloodthirst {
		return
	}

	apShare := bloodthirstRank.EffectN(2).Percent()

	config := spelldata.SpellConfig(&warrior.Unit, bloodthirstRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := spell.MeleeAttackPower(target)*apShare + bloodthirstRank.DamageEffect().Roll(sim)
		result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)
		if !result.Landed() {
			spell.IssueRefund(sim)
		}
	}

	warrior.RegisterSpell(config)
}

var piercingHowlRank = spellData.PiercingHowl.Highest()

// A Piercing Howl makes no threat (EV-0204).
func (warrior *Warrior) registerPiercingHowl() {
	if !warrior.Talents.PiercingHowl {
		return
	}

	config := spelldata.SpellConfig(&warrior.Unit, piercingHowlRank, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty

	warrior.RegisterSpell(config)
}

var bloodCrazeHot = spellData.BloodCrazeTriggered.Highest()

func (warrior *Warrior) registerBloodCraze() {
	if warrior.Talents.BloodCraze == 0 {
		return
	}

	healthFraction := spellData.BloodCraze.EffectAt(1).FractionAt(warrior.Talents.BloodCraze)
	hitThreshold := spellData.BloodCraze.EffectAt(2).FractionAt(warrior.Talents.BloodCraze)
	tick := bloodCrazeHot.PeriodicEffect()

	config := spelldata.SpellConfig(&warrior.Unit, bloodCrazeHot, spelldata.Proc())
	config.ProcMask = core.ProcMaskSpellHealing
	config.DamageMultiplier = 1
	config.ThreatMultiplier = 1

	config.Hot = spelldata.DotConfig(bloodCrazeHot, tick)
	config.Hot.SelfOnly = true
	config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		healPerTick := warrior.MaxHealth() * healthFraction / float64(dot.ExpectedTickCount())
		dot.Spell.CalcAndDealPeriodicHealing(sim, target, healPerTick, dot.OutcomeTick)
	}

	bloodCraze := warrior.RegisterSpell(config)

	// 16487's crit hint covers only half of the tooltip's condition, so the trigger takes the landed
	// outcome and the condition by hand.
	taken := spelldata.ProcTrigger(&warrior.Character, spellData.BloodCraze.Rank(warrior.Talents.BloodCraze),
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			bloodCraze.SelfHot().Apply(sim)
		})
	taken.Name = "Blood Craze - Damage Taken"
	taken.Outcome = core.OutcomeLanded
	taken.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
		return result.Outcome.Matches(core.OutcomeCrit) || result.Damage > warrior.MaxHealth()*hitThreshold
	}
	warrior.MakeProcTriggerAura(taken)
}

var recklessSwingsRank = spellData.RecklessSwings.Highest()
var recklessSwingsEnergize = recklessSwingsRank.EffectN(1).Trigger()

func (warrior *Warrior) registerRecklessSwings() {
	if !warrior.Talents.RecklessSwings {
		return
	}

	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: recklessSwingsEnergize.ID})
	rage := recklessSwingsEnergize.EnergizeEffect().Tenths()
	// The spell's cost is a share of base health, which applyCost leaves to the caller, as on Bloodrage.
	healthCost := warrior.BaseHealth() * float64(recklessSwingsRank.Power(dbcenums.POWER_HEALTH).CostPct) / 100

	aura := warrior.RegisterAura(spelldata.AuraConfig(recklessSwingsRank))

	// Charge use in EV-0136, EV-0138.
	firstAbilityHit, resetFirstAbilityHit := core.OncePerCast()
	aura.ApplyOnGain(func(_ *core.Aura, _ *core.Simulation) {
		resetFirstAbilityHit()
	})
	trigger := spelldata.ProcTrigger(&warrior.Character, recklessSwingsRank,
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// The hits of one spell batch each queue a handler, which can outnumber the charges left.
			if !aura.IsActive() {
				return
			}
			warrior.AddRage(sim, rage, rageMetrics)
			aura.RemoveStack(sim)
		})
	trigger.Name = "Reckless Swings - Trigger"
	trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		if !spell.ProcMask.Matches(core.ProcMaskMeleeSpecial) || spell.Flags.Matches(core.SpellFlagCountsAsSwing) {
			return true
		}
		return (spellData.HeroicStrike.Contains(spell) || spellData.Cleave.Contains(spell)) && firstAbilityHit(sim, spell)
	}
	aura.AttachProcTriggerCallback(&warrior.Unit, trigger)

	config := spelldata.SpellConfig(&warrior.Unit, recklessSwingsRank, spelldata.Flags(core.SpellFlagAPL))

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		warrior.SpendHealth(sim, healthCost, spell.HealthMetrics(&warrior.Unit))
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
	}

	config.RelatedSelfBuff = aura

	warrior.RegisterSpell(config)
}

func (warrior *Warrior) registerImprovedWhirlwind() {
	if warrior.Talents.ImprovedWhirlwind == 0 {
		return
	}

	// The cooldown comes off the talent. The damage to the closest enemy is the dummy whirlwind.go reads.
	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedWhirlwind.Rank(warrior.Talents.ImprovedWhirlwind))
}

var deathWishRank = spellData.DeathWish.Highest()

func (warrior *Warrior) registerDeathWish() {
	if !warrior.Talents.DeathWish {
		return
	}

	deathWishAura := warrior.RegisterAura(spelldata.AuraConfig(deathWishRank))
	spelldata.ParseEffects(&warrior.Character, deathWishAura, deathWishRank)

	// Grants immunity to Fear effects, which the spell states as A_MECHANIC_IMMUNITY and the parse
	// skips.
	deathWishAura.AttachFearImmunity()

	config := spelldata.SpellConfig(&warrior.Unit, deathWishRank,
		spelldata.Flags(core.SpellFlagCastWhileIncapacitated))

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		deathWishAura.Activate(sim)
	}

	config.RelatedSelfBuff = deathWishAura

	deathWishSpell := warrior.RegisterSpell(config)

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: deathWishSpell,
		Type:  core.CooldownTypeDPS,
	})
}

func (warrior *Warrior) registerImprovedIntercept() {
	if warrior.Talents.ImprovedIntercept == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedIntercept.Rank(warrior.Talents.ImprovedIntercept))
}
