package warrior

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func (warrior *Warrior) registerProtectionTalents() {
	// Tier 1
	// Improved Bloodrage: bloodrage.go
	warrior.registerShieldSpecialization()
	warrior.registerIronWill()

	// Tier 2
	warrior.registerAnticipation()
	warrior.registerImprovedRevenge()
	warrior.registerImprovedThunderClap()

	// Tier 3
	warrior.registerLastStand()
	warrior.registerMasterOfDefense()
	warrior.registerImprovedDisarm()
	// Defiance: stances.go

	// Tier 4
	warrior.registerImprovedSunderArmor()
	// Vanguard: charge.go
	warrior.registerImprovedShieldBash()

	// Tier 5
	warrior.registerImprovedShieldWall()
	warrior.registerConcussionBlow()
	warrior.registerFocusedRage()

	// Tier 6
	warrior.registerBastion()

	// Tier 7
	warrior.registerShieldSlam()
}

func (warrior *Warrior) registerIronWill() {
	if warrior.Talents.IronWill == 0 {
		return
	}
	// The talent curve lengthens Stun and Fear by 3-15%, where the tooltip says it reduces them.
	spelldata.ParseStatic(&warrior.Character, spellData.IronWill.Rank(warrior.Talents.IronWill))
}

func (warrior *Warrior) registerAnticipation() {
	if warrior.Talents.Anticipation == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.Anticipation.Rank(warrior.Talents.Anticipation))
}

func (warrior *Warrior) registerShieldSpecialization() {
	if warrior.Talents.ShieldSpecialization == 0 {
		return
	}

	talent := spellData.ShieldSpecialization.Rank(warrior.Talents.ShieldSpecialization)

	// Effect 1 is the block bonus; effect 2 is the proc trigger, which the parse skips.
	spelldata.ParseStatic(&warrior.Character, talent)

	warrior.registerRageOnAvoid(talent, talent.EffectN(2).Trigger(), core.OutcomeBlock, nil)
}

// A chance to gain rage when an incoming attack is blocked, dodged or parried. No proc mask states
// an outcome, so the caller names it.
func (warrior *Warrior) registerRageOnAvoid(driver *spelldata.Spell, energize *spelldata.Spell, outcome core.HitOutcome, extra core.ProcExtraCondition) {
	rage := energize.EnergizeEffect().Tenths()
	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: energize.ID})
	// Threat per rage in EV-0045.
	// TODO: Ingame test needed -- whether a threat buff scales it.
	rageMetrics.UnscaledThreat = true

	trigger := spelldata.ProcTrigger(&warrior.Character, driver,
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			warrior.AddRage(sim, rage, rageMetrics)
		})
	trigger.Outcome = outcome
	trigger.TriggerImmediately = true
	trigger.ExtraCondition = extra

	warrior.MakeProcTriggerAura(trigger)
}

var lastStandRank = spellData.LastStand.Highest()
var lastStandBuff = spellData.LastStandTriggered.Highest()

func (warrior *Warrior) registerLastStand() {
	if !warrior.Talents.LastStand {
		return
	}

	actionID := core.ActionID{SpellID: lastStandRank.ID}
	healthMetrics := warrior.NewHealthMetrics(actionID)

	var bonusHealth float64
	aura := warrior.RegisterAura(core.Aura{
		Label:    "Last Stand",
		ActionID: actionID,
		Duration: lastStandBuff.Duration(),
		// The raise is 30% of maximum health at the cast, and Endurance scales it like any flat health (EV-0254).
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			bonusHealth = warrior.MaxHealth() * lastStandBuff.Effect(dbcenums.A_MOD_INCREASE_HEALTH, 0).Percent()
			warrior.UpdateMaxHealth(sim, bonusHealth, healthMetrics)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.UpdateMaxHealth(sim, -bonusHealth, healthMetrics)
		},
	})

	config := spelldata.SpellConfig(&warrior.Unit, lastStandRank)

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		aura.Activate(sim)
	}

	config.RelatedSelfBuff = aura

	spell := warrior.RegisterSpell(config)

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: spell,
		Type:  core.CooldownTypeSurvival,
		BuffAura: &core.StatBuffAura{
			Aura:            aura,
			BuffedStatTypes: []stats.Stat{stats.Health},
		},
	})
}

func (warrior *Warrior) registerImprovedSunderArmor() {
	if warrior.Talents.ImprovedSunderArmor == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedSunderArmor.Rank(warrior.Talents.ImprovedSunderArmor))
}

func (warrior *Warrior) registerImprovedShieldWall() {
	if warrior.Talents.ImprovedShieldWall == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedShieldWall.Rank(warrior.Talents.ImprovedShieldWall))
}

var concussionBlowRank = spellData.ConcussionBlow.Highest()

// Concussion Blow generates no threat (EV-0048).
func (warrior *Warrior) registerConcussionBlow() {
	if !warrior.Talents.ConcussionBlow {
		return
	}

	config := spelldata.SpellConfig(&warrior.Unit, concussionBlowRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit)

		if !result.Landed() {
			spell.IssueRefund(sim)
		}
	}

	warrior.RegisterSpell(config)
}

var shieldSlamRank = spellData.ShieldSlam.Highest()

func (warrior *Warrior) registerShieldSlam() {
	if !warrior.Talents.ShieldSlam {
		return
	}

	// A main-hand special, though the spell requires the shield: the main-hand weapon skill sets its miss
	// and parry.
	config := spelldata.SpellConfig(&warrior.Unit, shieldSlamRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))

	// The hit adds twice the block value to the roll, and the target's armor applies to the whole of it.
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		baseDamage := shieldSlamRank.DamageEffect().Roll(sim) + 2*warrior.BlockDamageReduction()
		result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

		if !result.Landed() {
			spell.IssueRefund(sim)
		}
	}

	warrior.RegisterSpell(config)
}

func (warrior *Warrior) registerFocusedRage() {
	if warrior.Talents.FocusedRage == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.FocusedRage.Rank(warrior.Talents.FocusedRage))
}

func (warrior *Warrior) registerMasterOfDefense() {
	if warrior.Talents.MasterOfDefense == 0 {
		return
	}

	talent := spellData.MasterOfDefense.Rank(warrior.Talents.MasterOfDefense)

	// A shield has to be equipped, which the game files do not state.
	warrior.registerRageOnAvoid(talent, talent.EffectN(1).Trigger(), core.OutcomeDodge|core.OutcomeParry,
		func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) bool {
			return warrior.PseudoStats.CanBlock
		})
}

func (warrior *Warrior) registerImprovedRevenge() {
	if warrior.Talents.ImprovedRevenge == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedRevenge.Rank(warrior.Talents.ImprovedRevenge))
}

func (warrior *Warrior) registerImprovedDisarm() {
	if warrior.Talents.ImprovedDisarm == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedDisarm.Rank(warrior.Talents.ImprovedDisarm))
}

func (warrior *Warrior) registerImprovedShieldBash() {
	if warrior.Talents.ImprovedShieldBash == 0 {
		return
	}

	talent := spellData.ImprovedShieldBash.Rank(warrior.Talents.ImprovedShieldBash)
	silence := talent.EffectN(1).Trigger()

	// TODO: nothing in the sim reads a silence on an enemy, so the aura only shows up in metrics.
	silenceAuras := warrior.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(spelldata.AuraConfig(silence, spelldata.Label("Shield Bash - Silence")))
	})

	trigger := spelldata.ProcTrigger(&warrior.Character, talent,
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			silenceAuras.Get(result.Target).Activate(sim)
		})
	trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		return spellData.ShieldBash.Contains(spell)
	}
	trigger.TriggerImmediately = true

	warrior.MakeProcTriggerAura(trigger)
}

func (warrior *Warrior) registerBastion() {
	if warrior.Talents.Bastion == 0 {
		return
	}

	// The parse never scopes to the shield the talent states, so it is the caller's condition, re-read on
	// an off-hand swap.
	parsed := spelldata.ParseStatic(&warrior.Character, spellData.Bastion.Rank(warrior.Talents.Bastion),
		spelldata.Conditional(func() bool { return warrior.PseudoStats.CanBlock }))

	warrior.RegisterItemSwapCallback([]proto.ItemSlot{proto.ItemSlot_ItemSlotOffHand}, func(sim *core.Simulation, slot proto.ItemSlot) {
		parsed.Refresh(sim)
	})
}

func (warrior *Warrior) registerImprovedThunderClap() {
	if warrior.Talents.ImprovedThunderClap == 0 {
		return
	}

	spelldata.ParseStatic(&warrior.Character, spellData.ImprovedThunderClap.Rank(warrior.Talents.ImprovedThunderClap))
}
