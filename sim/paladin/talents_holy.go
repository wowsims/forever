package paladin

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (paladin *Paladin) registerHolyTalents() {
	// Tier 1
	// Spiritual Focus - Gives your Flash of Light, Holy Light, and Light's Vigil spells a 14/28/42/56/70% chance
	// to not lose casting time when you take damage.
	spelldata.ParseStatic(&paladin.Character, spellData.SpiritualFocus.Rank(paladin.Talents.SpiritualFocus))
	// Divine Strength - Increases your Strength by 2/4/6/8/10%.
	spelldata.ParseStatic(&paladin.Character, spellData.DivineStrength.Rank(paladin.Talents.DivineStrength))

	// Tier 2
	// Healing Light - Increases the amount healed by your Holy Light, Flash of Light, and Holy Shock
	// spells by 4/8/12%.
	spelldata.ParseStatic(&paladin.Character, spellData.HealingLight.Rank(paladin.Talents.HealingLight))
	// Reverence - Allows 15/30% of your Mana regeneration to continue while casting.
	spelldata.ParseStatic(&paladin.Character, spellData.Reverence.Rank(paladin.Talents.Reverence))
	paladin.applyImprovedSeals()
	// Purifying Power - Reduces the mana cost of your Cleanse and Purify spells by 10/20% and reduces
	// the cooldown of your Exorcism and Holy Wrath spells by 17/33%.
	spelldata.ParseStatic(&paladin.Character, spellData.PurifyingPower.Rank(paladin.Talents.PurifyingPower))

	// Tier 3
	// Divine Favor registered in registerTalentSpells
	paladin.applyIllumination()
	// Holy Conduit - Reduces the mana cost of your Consecration, Holy Wrath, Exorcism, and Hammer of
	// Wrath spells by 20/40%.
	spelldata.ParseStatic(&paladin.Character, spellData.HolyConduit.Rank(paladin.Talents.HolyConduit))

	// Tier 4
	// Divine Precision - Improves your chance to hit with Holy spells by 4/8%, and reduces the duration of
	// Silence effects on you by 10/20%. The sim never silences the paladin, so only the hit is read.
	spelldata.ParseStatic(&paladin.Character, spellData.DivinePrecision.Rank(paladin.Talents.DivinePrecision),
		spelldata.Effects(1), spelldata.ShowAsSchoolHit(core.SpellSchoolHoly))
	paladin.applyInfusionOfLight()
	// Oath of Light registered in registerTalentSpells

	// Tier 5
	paladin.applyConsecratedGround()
	// Holy Shock registered in registerTalentSpells
	// Boundless Light is read by the Holy Shock heal, see registerHolyShockRank.

	// Tier 6
	// Holy Power - Increases the critical strike healing bonus of your Holy spells by 10/20/30/40/50%.
	spelldata.ParseStatic(&paladin.Character, spellData.HolyPower.Rank(paladin.Talents.HolyPower))

	// Tier 7
	// Light's Vigil registered in registerTalentSpells
}

// Improved Seals - Increases the damage done by your Seals and Judgements by 3/6/9/12/15%.
func (paladin *Paladin) applyImprovedSeals() {
	if paladin.Talents.ImprovedSeals == 0 {
		return
	}

	// The talent names the Righteousness and Fury hits and the damaging Judgements only. The Seal of Command
	// proc takes the talent through its weapon percent, see registerSealOfCommand.
	paladin.AddStaticMod(core.SpellModConfig{
		ClassMask: SpellMaskSealOfRighteousnessProc | SpellMaskSealOfFuryProc |
			SpellMaskJudgementOfRighteousness | SpellMaskJudgementOfCommand | SpellMaskJudgementOfFury,
		Kind:       core.SpellMod_DirectDamageDone_Pct,
		FloatValue: spellData.ImprovedSeals.FractionAt(paladin.Talents.ImprovedSeals),
	})
}

// Infusion of Light - Your Holy Shock and Flash of Light critical hits reduce the cast time of your
// Holy Light by 0.5/1.0 sec for 15 sec.
func (paladin *Paladin) applyInfusionOfLight() {
	if paladin.Talents.InfusionOfLight == 0 {
		return
	}

	rank := spellData.InfusionOfLightTriggered.Highest()

	infusion := paladin.RegisterAura(core.Aura{
		Label:     "Infusion of Light" + paladin.Label,
		ActionID:  core.ActionID{SpellID: rank.ID},
		Duration:  rank.Duration(),
		MenuGroup: menuPaladinHeals,
	}).AttachSpellMod(core.SpellModConfig{
		ClassMask: SpellMaskHolyLight,
		Kind:      core.SpellMod_CastTime_Flat,
		TimeValue: time.Duration(spellData.InfusionOfLight.ValueAt(paladin.Talents.InfusionOfLight)) * time.Millisecond,
	})

	// The talent hears every spell crit and states no class flags. The tooltip names Holy Shock and
	// Flash of Light.
	trigger := spelldata.ProcTrigger(&paladin.Character, spellData.InfusionOfLight.Rank(paladin.Talents.InfusionOfLight), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		infusion.Activate(sim)
	})
	trigger.Name = "Infusion of Light - Trigger" + paladin.Label
	trigger.ClassSpellMask = SpellMaskHolyShock | SpellMaskHolyShockHeal | SpellMaskFlashOfLight
	paladin.MakeProcTriggerAura(trigger)
}

// Illumination - After getting a critical effect from your Flash of Light, Holy Light, Light's
// Vigil, or Holy Shock heal spell you have a 20/40/60/80/100% chance to gain Mana equal to 70% of
// the base cost of the spell.
func (paladin *Paladin) applyIllumination() {
	if paladin.Talents.Illumination == 0 {
		return
	}

	manaMetrics := paladin.NewManaMetrics(core.ActionID{SpellID: spellData.Illumination.Highest().ID})
	refund := spellData.Illumination.EffectAt(3).FractionAt(paladin.Talents.Illumination)

	// The talent hears every heal crit and states no class flags. The tooltip names the healing spells.
	trigger := spelldata.ProcTrigger(&paladin.Character, spellData.Illumination.Rank(paladin.Talents.Illumination), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
		paladin.AddMana(sim, float64(spell.Cost.BaseCost)*refund, manaMetrics)
	})
	trigger.Name = "Illumination" + paladin.Label
	trigger.ClassSpellMask = SpellMaskHealingSpells
	trigger.Outcome = core.OutcomeCrit
	paladin.MakeProcTriggerAura(trigger)
}

// Consecrated Ground - Gives your Holy spells 5/10% increased damage against the first 4 enemies
// that enter your Consecration.
//
// The bonus is the Holy damage from caster mod on the mark Consecration lays on those enemies, which
// states 0 points: the server sets them from the talent's rank. A flat multiplier on every Holy hit,
// after the crit.
func (paladin *Paladin) applyConsecratedGround() {
	if paladin.Talents.ConsecratedGround == 0 {
		return
	}

	paladin.consecratedGroundPoints = spellData.ConsecratedGround.Rank(paladin.Talents.ConsecratedGround).EffectN(1)
}
