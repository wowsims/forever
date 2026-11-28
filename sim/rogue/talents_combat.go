package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func (rogue *Rogue) registerCombatTalents() {
	// Tier 1
	rogue.registerCoupDeGrace()
	rogue.registerEfficientStrikes()
	rogue.registerLightningReflexes()

	// Tier 2
	rogue.registerPuncturingWounds()
	rogue.registerDeflection()
	rogue.registerPrecision()

	// Tier 3
	rogue.registerRiposte()
	// Composure modeled in poised.go

	// Tier 4
	// Improved Kick NYI
	rogue.registerFlawlessExecution()
	rogue.registerWeaponExpertise()
	rogue.registerAggression()

	// Tier 5
	rogue.registerDualWieldSpecialization()
	rogue.registerBladeFlurry()
	rogue.registerHackAndSlash()

	// Tier 6
	rogue.registerFlashOfSteel()

	// Tier 7
	rogue.registerAdrenalineRush()
}

func (rogue *Rogue) registerEfficientStrikes() {
	if rogue.Talents.EfficientStrikes == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.EfficientStrikes.Rank(rogue.Talents.EfficientStrikes))
}

func (rogue *Rogue) registerLightningReflexes() {
	if rogue.Talents.LightningReflexes == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.LightningReflexes.Rank(rogue.Talents.LightningReflexes))
}

func (rogue *Rogue) registerPuncturingWounds() {
	if rogue.Talents.PuncturingWounds == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.PuncturingWounds.Rank(rogue.Talents.PuncturingWounds))

	rogue.puncturingWoundsComboPointMetrics = rogue.NewComboPointMetrics(core.ActionID{SpellID: spellData.PuncturingWounds.Rank(rogue.Talents.PuncturingWounds).ID})
}

func (rogue *Rogue) registerDeflection() {
	if rogue.Talents.Deflection == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.Deflection.Rank(rogue.Talents.Deflection))
}

func (rogue *Rogue) registerPrecision() {
	if rogue.Talents.Precision == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.Precision.Rank(rogue.Talents.Precision))
}

var riposteRank = spellData.Riposte.Highest()

// The window a parry opens. Riposte requires caster aura state 1 and names no aura, so this is the aura the
// rogue's own passive (16092) fires, and Riposte's tooltip narrows it to a parry.
var riposteWindow = spellData.DefensiveStateTriggered.Highest()

func (rogue *Rogue) registerRiposte() {
	if !rogue.Talents.Riposte {
		return
	}

	// Window use in EV-0099.
	window := rogue.RegisterAura(spelldata.AuraConfig(riposteWindow))

	trigger := spelldata.ProcTrigger(&rogue.Character, spellData.DefensiveState.Highest(),
		func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			window.Activate(sim)
		})
	trigger.Name = "Riposte - Trigger"
	trigger.Outcome = core.OutcomeParry
	trigger.RequireDamageDealt = false
	rogue.MakeProcTriggerAura(trigger)

	// Off the GCD: the spell's 1 s recovery on category 133 is a category cooldown, not a global one, and Riposte
	// fires in the same instant as Sinister Strike.
	config := spelldata.SpellConfig(&rogue.Unit, riposteRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.ClassSpellMask = RogueSpellRiposte

	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return window.IsActive()
	}

	// The disarm (A_MOD_DISARM) is not modelled: the target's swings are not cancelled.
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim)
		baseDamage := riposteRank.WeaponStrike(sim, spell, spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target)), 0)
		spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		window.Deactivate(sim)
	}

	rogue.Riposte = rogue.RegisterSpell(config)
}

func (rogue *Rogue) registerFlawlessExecution() {
	if !rogue.Talents.FlawlessExecution {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.FlawlessExecution.Rank(1))
}

// The cooldown only: the energy is Shank's second effect, which shank.go raises.
func (rogue *Rogue) registerFlashOfSteel() {
	if rogue.Talents.FlashOfSteel == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.FlashOfSteel.Rank(rogue.Talents.FlashOfSteel), spelldata.Effects(2))
}

func (rogue *Rogue) registerDualWieldSpecialization() {
	if rogue.Talents.DualWieldSpecialization == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.DualWieldSpecialization.Rank(rogue.Talents.DualWieldSpecialization))
}

var bladeFlurryRank = spellData.BladeFlurry.Highest()

func (rogue *Rogue) registerBladeFlurry() {
	if !rogue.Talents.BladeFlurry {
		return
	}

	// The copy is the hit it copies with the first target's armor taken out, priced again on the second
	// target's armor (EV-0233). Its row (1230700) deals school damage at a bonus coefficient of 0, so the flat
	// physical damage bonus the hit already holds is not added again (EV-0196).
	// TODO: Ingame test needed: the logged copies land about 10% below that on targets of the same armor, which no
	// target, debuff, buff, weapon, level, trigger ability or date in the logs explains, and the sim does not model.
	var curDmg float64
	bfHit := rogue.GetOrRegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 22482},
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskEmpty, // No proc mask, so it won't proc itself.
		Flags:       core.SpellFlagIgnoreModifiers | core.SpellFlagPhysicalSchoolDamage | core.SpellFlagMeleeMetrics | core.SpellFlagPassiveSpell | core.SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, curDmg, spell.OutcomeAlwaysHit)
		},
	})

	rogue.BladeFlurryAura = rogue.RegisterAura(spelldata.AuraConfig(bladeFlurryRank))
	spelldata.ParseEffects(&rogue.Character, rogue.BladeFlurryAura, bladeFlurryRank)
	rogue.BladeFlurryAura.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if sim.ActiveTargetCount() < 2 {
			return
		}
		if result.Damage == 0 || !spell.ProcMask.Matches(core.ProcMaskMelee) || spell.Flags.Matches(core.SpellFlagSuppressCasterProcs) {
			return
		}
		curDmg = result.Damage / result.ArmorAndResistanceMultiplier
		next := rogue.Env.NextActiveTargetUnit(result.Target)
		bfHit.Cast(sim, next)
		bfHit.SpellMetrics[next.UnitIndex].Casts--
	}

	config := spelldata.SpellConfig(&rogue.Unit, bladeFlurryRank, spelldata.Flags(core.SpellFlagAPL|core.SpellFlagMCD))
	config.ClassSpellMask = RogueSpellBladeFlurry
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BladeFlurryAura.Activate(sim)
	}
	rogue.BladeFlurry = rogue.RegisterSpell(config)

	rogue.AddMajorCooldown(core.MajorCooldown{
		Spell: rogue.BladeFlurry,
		Type:  core.CooldownTypeDPS,
	})
}

func (rogue *Rogue) registerHackAndSlash() {
	if rogue.Talents.HackAndSlash == 0 {
		return
	}

	rank := rogue.Talents.HackAndSlash
	actionID := core.ActionID{SpellID: spellData.HackAndSlash.Rank(rogue.Talents.HackAndSlash).ID}

	// The three branches share A_DUMMY and misc 0, so each is named by its effect index.
	mainHandIs := func(weaponTypes ...proto.WeaponType) bool {
		return rogue.GetProcMaskForTypes(weaponTypes...).Matches(core.ProcMaskMeleeMH)
	}
	offHandIs := func(weaponTypes ...proto.WeaponType) bool {
		return rogue.GetProcMaskForTypes(weaponTypes...).Matches(core.ProcMaskMeleeOH)
	}
	var armorIgnoreOn bool
	var critMask core.ProcMask
	var swordMask core.ProcMask
	readWeapons := func() {
		armorIgnoreOn = mainHandIs(proto.WeaponType_WeaponTypeMace) || offHandIs(proto.WeaponType_WeaponTypeMace)
		swordMask = rogue.GetProcMaskForTypes(proto.WeaponType_WeaponTypeSword, proto.WeaponType_WeaponTypeAxe)
		critMask = rogue.GetProcMaskForTypes(proto.WeaponType_WeaponTypeFist, proto.WeaponType_WeaponTypeDagger)
	}
	readWeapons()

	critAura := rogue.RegisterAura(core.Aura{
		Label:      "Hack and Slash (Fist/Dagger)",
		ActionID:   actionID.WithTag(2),
		Duration:   core.NeverExpires,
		BuildPhase: core.Ternary(critMask != core.ProcMaskUnknown, core.CharacterBuildPhaseBase, core.CharacterBuildPhaseNone),
	}).AttachSpellMod(core.SpellModConfig{
		Kind:       core.SpellMod_BonusCrit_Percent,
		FloatValue: spellData.HackAndSlash.EffectAt(1).ValueAt(rank),
		ProcMask:   critMask,
	})
	if critMask != core.ProcMaskUnknown {
		core.MakePermanent(critAura)
	}

	armorIgnore := spellData.HackAndSlash.EffectAt(2).FractionAt(rank)
	armorIgnoreAura := rogue.RegisterAura(core.Aura{
		Label:    "Hack and Slash (Mace)",
		ActionID: actionID.WithTag(3),
		Duration: core.NeverExpires,
		OnGain: func(_ *core.Aura, _ *core.Simulation) {
			rogue.AddArmorIgnoreFactor(armorIgnore)
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			rogue.AddArmorIgnoreFactor(-armorIgnore)
		},
	})
	if armorIgnoreOn {
		core.MakePermanent(armorIgnoreAura)
	}

	setActive := func(sim *core.Simulation, aura *core.Aura, on bool) {
		if on {
			aura.Activate(sim)
		} else {
			aura.Deactivate(sim)
		}
	}

	// Totem hit rolls in EV-0002, EV-0128.
	var extraAttack *core.Spell
	swordAura := rogue.MakeProcTriggerAura(core.ProcTrigger{
		Name:               "Hack and Slash (Axe/Sword)",
		ActionID:           actionID.WithTag(1),
		MetricsActionID:    actionID.WithTag(1),
		Callback:           core.CallbackOnSpellHitDealt,
		ProcMask:           core.ProcMaskMelee,
		Outcome:            core.OutcomeLanded,
		ProcChance:         spellData.HackAndSlash.EffectAt(3).FractionAt(rank),
		ICD:                spellData.HackAndSlash.Rank(rank).ICD(),
		TriggerImmediately: true,
		Duration:           core.NeverExpires,
		ExtraCondition: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return spell.ProcMask.Matches(swordMask)
		},
		Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// We were told these don't reset swings anymore, don't need to use MaybeReplaceSwing
			extraAttack.Cast(sim, result.Target)
		},
	}).ApplyOnInit(func(aura *core.Aura, sim *core.Simulation) {
		config := *rogue.AutoAttacks.MHConfig()
		config.ActionID = config.ActionID.WithTag(actionID.SpellID)
		extraAttack = rogue.GetOrRegisterSpell(config)
		aura.OnReset = func(aura *core.Aura, sim *core.Simulation) {
			if swordMask == core.ProcMaskUnknown {
				aura.Deactivate(sim)
			} else {
				aura.Activate(sim)
			}
		}
	})

	rogue.RegisterItemSwapCallback(core.AllMeleeWeaponSlots(), func(sim *core.Simulation, slot proto.ItemSlot) {
		readWeapons()
		setActive(sim, critAura, critMask != core.ProcMaskUnknown)
		setActive(sim, armorIgnoreAura, armorIgnoreOn)
		setActive(sim, swordAura, swordMask != core.ProcMaskUnknown)
	})
}

// "Reduces the chance for your attacks to be Dodged or Parried by 1%/2%." A_MOD_EXPERTISE
// carries the percent directly.
func (rogue *Rogue) registerWeaponExpertise() {
	if rogue.Talents.WeaponExpertise == 0 {
		return
	}

	rogue.AddStat(stats.ExpertisePercent, spellData.WeaponExpertise.ValueAt(rogue.Talents.WeaponExpertise))
}

func (rogue *Rogue) registerAggression() {
	if rogue.Talents.Aggression == 0 {
		return
	}

	spelldata.ParseStatic(&rogue.Character,
		spellData.Aggression.Rank(rogue.Talents.Aggression))
}

var adrenalineRushRank = spellData.AdrenalineRush.Highest()

func (rogue *Rogue) registerAdrenalineRush() {
	if !rogue.Talents.AdrenalineRush {
		return
	}

	config := spelldata.SpellConfig(&rogue.Unit, adrenalineRushRank, spelldata.Flags(core.SpellFlagAPL|core.SpellFlagMCD))
	adrenalineRushAura := rogue.RegisterAura(spelldata.AuraConfig(adrenalineRushRank))
	spelldata.ParseEffects(&rogue.Character, adrenalineRushAura, adrenalineRushRank)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		adrenalineRushAura.Activate(sim)
	}

	rogue.AdrenalineRush = rogue.RegisterSpell(config)

	rogue.AddMajorCooldown(core.MajorCooldown{
		Spell: rogue.AdrenalineRush,
		Type:  core.CooldownTypeDPS,
	})
}
