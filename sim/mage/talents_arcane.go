package mage

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerArcaneTalents() {
	// Tier 1
	mage.registerWandSpecialization()
	mage.registerImprovedChanneling()
	mage.registerMissileBarrage()

	// Tier 2
	mage.registerArcaneSubtlety()
	mage.registerMagicAbsorption()
	mage.registerArcaneConcentration()
	mage.registerArcaneResilience()

	// Tier 3
	mage.registerArcaneGeometry()
	mage.registerArcaneImpact()
	mage.registerArcaneBlastTalent()

	// Tier 4
	mage.registerArcaneShielding()
	mage.registerImprovedCounterspell()
	mage.registerArcaneMeditation()
	mage.registerArcaneWrathTalent()

	// Tier 5
	mage.registerPresenceOfMindTalent()
	mage.registerArcaneMind()

	// Tier 6
	mage.registerArcaneInstability()

	// Tier 7
	mage.registerArcanePowerTalent()
}

// Wand damage, +13% / +25%: the wand's shots are the mage's only ranged autos. The talent's school mask
// (126) leaves out physical wands.
func (mage *Mage) registerWandSpecialization() {
	if mage.Talents.WandSpecialization == 0 {
		return
	}

	const schools = 126
	mage.AddStaticMod(core.SpellModConfig{
		Kind:       core.SpellMod_DamageDone_Pct,
		ProcMask:   core.ProcMaskRangedAuto,
		School:     core.SpellSchool(schools),
		FloatValue: spellData.WandSpecialization.Effect(dbcenums.A_MOD_DAMAGE_PERCENT_DONE, schools).FractionAt(mage.Talents.WandSpecialization),
	})
}

// A chance not to lose casting time to damage while channeling Arcane Missiles or casting Arcane Blast or
// Arcane Wrath. A channel runs as a dot and no hit shortens it, so only the hardcasts it names gain from it.
func (mage *Mage) registerImprovedChanneling() {
	if mage.Talents.ImprovedChanneling == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ImprovedChanneling.Rank(mage.Talents.ImprovedChanneling))
}

// "Reduces your target's resistance to all your spells by 15 and reduces the threat caused by your
// Arcane spells by 30%."
func (mage *Mage) registerArcaneSubtlety() {
	if mage.Talents.ArcaneSubtlety == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneSubtlety.Rank(mage.Talents.ArcaneSubtlety))
}

// "Increases all your resistances by 10 and causes all spells you fully resist to restore 2% of your
// total mana." The mana half needs spells cast at the mage, which the sim does not model.
func (mage *Mage) registerMagicAbsorption() {
	if mage.Talents.MagicAbsorption == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.MagicAbsorption.Rank(mage.Talents.MagicAbsorption), spelldata.Effects(2))
}

// "Gives you a 10% chance of entering a Clearcasting state after any damage spell hits a target. The
// Clearcasting state reduces the mana cost of your next damage spell by 100%."
// Chance split in EV-0098. An Arcane Missiles missile carries Not a Proc, so the listener hears it.
func (mage *Mage) registerArcaneConcentration() {
	if mage.Talents.ArcaneConcentration == 0 {
		return
	}

	clearcastingRank := spellData.Clearcasting.Highest()
	costEffect := clearcastingRank.EffectN(1)

	config := spelldata.AuraConfig(clearcastingRank)
	// An Arcane Missiles that Missile Barrage pays for keeps Clearcasting up. This runs before the
	// cast completes, while Missile Barrage is still up, and before the channel's own roll.
	config.OnApplyEffects = func(aura *core.Aura, sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		if !spell.MatchesFlags(costEffect.ClassFlags) || spell.Cost == nil || spell.Cost.BaseCost == 0 {
			return
		}
		if spell.Matches(MageSpellArcaneMissilesCast) && mage.MissileBarrageAura.IsActive() {
			return
		}
		aura.Deactivate(sim)
	}
	mage.ClearCasting = mage.RegisterAura(config)
	// The buff's -1000% cost makes the cost 0 whatever other cost mods are up.
	spelldata.ParseEffects(&mage.Character, mage.ClearCasting, clearcastingRank)

	trigger := spelldata.ProcTrigger(&mage.Character, spellData.ArcaneConcentration.Rank(mage.Talents.ArcaneConcentration),
		func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			mage.ClearCasting.Activate(sim)
		})
	trigger.Name = "Arcane Concentration - Trigger"
	trigger.ProcMask = core.ProcMaskSpellDamage
	// An area spell, or one Flamestrike tick, rolls once however many targets it lands on. A Blizzard
	// tick is a proc the talent cannot proc from, so it never rolls.
	// The condition runs just before the roll, so the first target to reach it takes the roll.
	var rolledSpell *core.Spell
	var rolledAt time.Duration
	mage.RegisterResetEffect(func(_ *core.Simulation) {
		rolledSpell = nil
	})
	// The share of the talent's chance each roll of an Arcane Missiles channel takes: its start and each missile.
	missilesShare := 1 / float64(arcaneMissilesBookRank.Duration()/arcaneMissilesBookRank.PeriodicEffect().Period()+1)
	trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		if spell == rolledSpell && sim.CurrentTime == rolledAt {
			return false
		}
		rolledSpell, rolledAt = spell, sim.CurrentTime
		if spell.Matches(MageSpellArcaneMissilesCast | MageSpellArcaneMissilesTick) {
			return sim.Proc(missilesShare, "Arcane Concentration - Arcane Missiles")
		}
		return true
	}

	talentAura := mage.MakeProcTriggerAura(trigger)

	// A Blizzard cast rolls once as the channel starts, however many enemies stand in the area, at the
	// share of the talent's chance its rank keeps for its level (EV-0116).
	// Its landing deals no damage, which the hit trigger does not hear, so this trigger rolls at the
	// cast. The buff comes a spell batch later, after the cast has used Clearcasting.
	// TODO: Between 12 and 32 levels under the mage the share is the line Revelation's logs fit (EV-0149);
	// Blizzard's logs settle only its two ends (EV-0116).
	// TODO: In game a cast at the full share gains less often than one roll at the talent's chance gives
	// (EV-0116).
	icd := talentAura.Icd
	talentAura.AttachProcTrigger(core.ProcTrigger{
		Name:     "Arcane Concentration - Cast Trigger",
		Callback: core.CallbackOnCastComplete,
		Handler:  trigger.Handler,
		ExtraCondition: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			if !spellData.Blizzard.Contains(spell) || !icd.IsReady(sim) {
				return false
			}
			share := core.SpellLevelShare(mage.Level, int32(spelldata.Find(spell.SpellID).SpellLevel))
			if !sim.Proc(mage.ModifiedProcChance(trigger.ProcSpellClassFlags, trigger.ProcChance)*share, trigger.Name) {
				return false
			}
			icd.Set(sim.CurrentTime + mage.ModifiedProcCooldown(trigger.ProcSpellClassFlags, trigger.ICD))
			return true
		},
	})
}

// "Increases your Armor by an amount equal to 25/50/75% of your Intellect."
func (mage *Mage) registerArcaneResilience() {
	if mage.Talents.ArcaneResilience == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneResilience.Rank(mage.Talents.ArcaneResilience))
}

// "Increases the range of your Arcane spells by 3/6 yards."
func (mage *Mage) registerArcaneGeometry() {
	if mage.Talents.ArcaneGeometry == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneGeometry.Rank(mage.Talents.ArcaneGeometry))
}

// "Increases the critical strike chance of your Arcane spells by 6%."
func (mage *Mage) registerArcaneImpact() {
	if mage.Talents.ArcaneImpact == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneImpact.Rank(mage.Talents.ArcaneImpact))
}

func (mage *Mage) registerArcaneBlastTalent() {
	if !mage.Talents.ArcaneBlast {
		return
	}

	mage.registerArcaneBlastSpell()
}

func (mage *Mage) registerPresenceOfMindTalent() {
	if !mage.Talents.PresenceOfMind {
		return
	}

	mage.registerPresenceOfMindSpell()
}

func (mage *Mage) registerArcanePowerTalent() {
	if !mage.Talents.ArcanePower {
		return
	}

	mage.registerArcanePowerSpell()
}

// Mana Shield drains less mana and Mage Armor grants more resistance, both applied where the spells
// are registered, in defensives.go and armors.go.
func (mage *Mage) registerArcaneShielding() {
	if mage.Talents.ArcaneShielding == 0 {
		return
	}
}

// "Your Counterspell also Silences the target for 4 sec." Nothing for a damage sim to apply.
func (mage *Mage) registerImprovedCounterspell() {
	if mage.Talents.ImprovedCounterspell == 0 {
		return
	}
}

// "Allows 50% of your Mana regeneration to continue while casting."
func (mage *Mage) registerArcaneMeditation() {
	if mage.Talents.ArcaneMeditation == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneMeditation.Rank(mage.Talents.ArcaneMeditation))
}

func (mage *Mage) registerArcaneWrathTalent() {
	if !mage.Talents.ArcaneWrath {
		return
	}

	mage.registerArcaneWrathSpell()
}

// "Gives your Arcane Blast spell a 20/40% chance, and your Arcane Wrath, Fireball, Frostbolt, and
// Frostfire Bolt spells a 10/20% chance to reduce the channeled duration of your next Arcane Missiles
// spell by 50%, reduce the Mana cost by 100%, and missiles fire every 0.5 sec."
func (mage *Mage) registerMissileBarrage() {
	if mage.Talents.MissileBarrage == 0 {
		return
	}

	talentRank := spellData.MissileBarrage.Rank(mage.Talents.MissileBarrage)
	buffRank := spellData.MissileBarrageTriggered.Highest()
	arcaneBlastChance := talentRank.EffectN(1).Percent()

	config := spelldata.AuraConfig(buffRank)
	// The channel took the tick length and the cost when it was applied, before this runs.
	config.OnCastComplete = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
		if spell.Matches(MageSpellArcaneMissilesCast) {
			aura.Deactivate(sim)
		}
	}
	buffAura := mage.RegisterAura(config)
	mage.MissileBarrageAura = buffAura

	// Missiles every 0.5 sec (effect 2) and the mana cost (effect 3). The sim counts a DoT's
	// duration as its ticks times their length, so the halved tick alone halves the channel and the
	// buff's -50% duration (effect 1) is not applied again. Effect 2 is an A_DUMMY the server scripts,
	// so it applies here under effect 1's flags.
	buffAura.AttachSpellMod(core.SpellModConfig{
		Kind:       core.SpellMod_DotTickLength_Flat,
		ClassFlags: buffRank.EffectN(1).ClassFlags,
		TimeValue:  buffRank.EffectN(2).TimeValue(),
	})
	spelldata.ParseEffects(&mage.Character, buffAura, buffRank, spelldata.Effects(3))

	frostfireBonus := manaflareFrostfireBolt.EffectN(1).Percent()

	trigger := spelldata.ProcTrigger(&mage.Character, talentRank,
		func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			chance := arcaneBlastChance / 2
			if spellData.ArcaneBlast.Contains(spell) {
				chance = arcaneBlastChance
			}
			// Manaflare Regalia's 5pc adds effect 1's points to Frostfire Bolt's chance while it is up.
			if mage.manaflareAura.IsActive() && spell.Matches(MageSpellFrostfireBolt) {
				chance += frostfireBonus
			}
			if sim.Proc(chance, "Missile Barrage") {
				buffAura.Activate(sim)
			}
		}, spelldata.Chance(1))
	trigger.Name = "Missile Barrage - Trigger"
	// The buff goes up on the hit that procs it, with no spell batch window delay, so the next Arcane
	// Missiles consumes it with nothing landing after.
	trigger.TriggerImmediately = true
	trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		return spellData.ArcaneBlast.Contains(spell) || spellData.ArcaneWrath.Contains(spell) || spellData.Fireball.Contains(spell) ||
			spellData.Frostbolt.Contains(spell) || spellData.FrostfireBolt.Contains(spell)
	}

	mage.MakeProcTriggerAura(trigger)
}

// "Increases your Intellect by 10% and increases the critical strike damage bonus of your Arcane
// spells by 100%."
func (mage *Mage) registerArcaneMind() {
	if mage.Talents.ArcaneMind == 0 {
		return
	}

	spelldata.ParseStatic(&mage.Character, spellData.ArcaneMind.Rank(mage.Talents.ArcaneMind))
}

// "Increases the damage done by your spells by 3% and your critical strike chance by 3%."
func (mage *Mage) registerArcaneInstability() {
	if mage.Talents.ArcaneInstability == 0 {
		return
	}

	// Effect 1's SPELLMOD_DAMAGE raises the direct hits and effect 2's SPELLMOD_DOT the ticks.
	spelldata.ParseStatic(&mage.Character, spellData.ArcaneInstability.Rank(mage.Talents.ArcaneInstability))
}
