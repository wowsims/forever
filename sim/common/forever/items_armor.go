package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func init() {
	// Force Reactive Disk
	// https://www.wowhead.com/forever/item=18168/force-reactive-disk
	//
	// When the shield blocks, it releases an electrical charge that damages all nearby enemies.
	core.NewItemEffect(18168, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(22600)
		damage := row.DamageEffect()

		config := procSpellConfig(character, row)
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			for _, result := range spell.CalcAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, damage.RollPerTarget) {
				spell.DealCastResult(sim, result)
			}
			spell.WaitTravelTime(sim, func(sim *core.Simulation) {
				spell.DealBatchedAoeDamage(sim)
			})
		}
		charge := character.RegisterSpell(config)

		// The block is the tooltip's, and full blocks still fire it.
		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(22618), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			charge.Cast(sim, spell.Unit)
		})
		trigger.Name = "Force Reactive Disk"
		trigger.ActionID = core.ActionID{ItemID: 18168}
		trigger.Outcome = core.OutcomeBlock
		trigger.RequireDamageDealt = false
		character.ItemSwap.RegisterProc(18168, character.MakeProcTriggerAura(trigger))
	})

	// Bulwark of Lost Seasons
	// https://www.wowhead.com/forever/item=278216/bulwark-of-lost-seasons
	//
	// Deals 57 damage whenever you block. Damage range and school change with the Season.
	shared.NewSpellDataDamageProc(shared.SpellDataProc{TriggerSpellID: 1306676, BuffSpellFor: bulwarkSeasonSpell},
		[]shared.ItemVariant{
			{ItemID: 278216, ItemName: "Bulwark of Lost Seasons"},
		})

	// Black Grasp of the Destroyer
	// https://www.wowhead.com/forever/item=22194/black-grasp-of-the-destroyer
	//
	// On successful melee or ranged attack gain 8 mana and if possible drain 8 mana from the target.
	//
	// 27522 casts a scripted dummy, and the gain is 29471's. The drain (27526) takes mana from a target
	// the sim gives none, so it is not simulated.
	core.NewItemEffect(22194, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.HasManaBar() {
			return
		}
		gain := spelldata.MustFind(29471).EnergizeEffect()
		metrics := character.NewManaMetrics(core.ActionID{SpellID: 29471})

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(27522), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			character.AddMana(sim, gain.Average(), metrics)
		})
		trigger.Name = "Black Grasp of the Destroyer"
		trigger.ActionID = core.ActionID{ItemID: 22194}
		character.ItemSwap.RegisterProc(22194, character.MakeProcTriggerAura(trigger))
	})

	// Swine Fists
	// https://www.wowhead.com/forever/item=10760/swine-fists
	//
	// Spells and attacks against Swine deal 2 Nature damage.
	//
	// The spells deal the Nature damage to any target, though the tooltip limits it to Swine. The tooltip reads
	// its amount from Cursed Murloc Eye's 1292675. The damage dealt is 1293782's own.
	core.NewItemEffect(10760, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1293782)
		damage := row.DamageEffect()

		config := procSpellConfig(character, row)
		swine := core.VersusTargets{Families: []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilySwine}}
		config.VersusProc = character.RegisterVersusProc(core.ActionID{ItemID: 10760}, swine)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
		}
		swineFists := character.RegisterSpell(config)

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1293783), func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			swineFists.Cast(sim, result.Target)
		}, shared.OnlyAgainst(swine))
		trigger.Name = "Swine Fists"
		trigger.ActionID = core.ActionID{ItemID: 10760}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(10760, character.MakeProcTriggerAura(trigger))
	})

	// Gloves of Holy Might
	// https://www.wowhead.com/forever/item=867/gloves-of-holy-might
	//
	// Smite your target for 112 Holy damage. Damage is tripled against Undead.
	//
	// No power coefficient in game files, so tripling the amount triples the hit. Its defense type is
	// ranged, so it rolls on the ranged hit table.
	core.NewItemEffect(867, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1325229)
		damage := row.DamageEffect()

		config := procSpellConfig(character, row)
		// The tooltip's tripling, which the game files do not state, is an override on 1325229.
		config.VersusBonus = shared.RegisterVersus(character, core.ActionID{ItemID: 867}, proto.VersusEffectKind_VersusEffectKindDamage, row)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, damage.Roll(sim), spell.OutcomeRangedHitAndCrit)
		}
		smite := character.RegisterSpell(config)

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1330855), func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			smite.Cast(sim, result.Target)
		})
		trigger.Name = "Gloves of Holy Might"
		trigger.ActionID = core.ActionID{ItemID: 867}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(867, character.MakeProcTriggerAura(trigger))
	})

	// Thick Obsidian Breastplate
	// https://www.wowhead.com/forever/item=22196/thick-obsidian-breastplate
	//
	// When struck by a non-periodic damage spell you have a 30% chance of getting a 6s spell shield
	// that absorbs 400 of that school of damage.
	//
	// The shield is one row per school. Only the Fire one, 27533, is in the spell store, and the other
	// five state the same absorb, roll and duration on their own school.
	core.NewItemEffect(22196, func(agent core.Agent) {
		character := agent.GetCharacter()
		fire := spelldata.MustFind(27533)
		absorb := fire.AbsorbEffect()

		type schoolShield struct {
			school core.SpellSchool
			aura   *core.DamageAbsorptionAura
		}
		var amount float64
		var shields []schoolShield
		for _, row := range []struct {
			id     int32
			school core.SpellSchool
		}{
			{27533, core.SpellSchoolFire},
			{27534, core.SpellSchoolFrost},
			{27535, core.SpellSchoolShadow},
			{27536, core.SpellSchoolHoly},
			{27538, core.SpellSchoolNature},
			{27540, core.SpellSchoolArcane},
		} {
			school := row.school
			aura := character.NewDamageAbsorptionAura(core.AbsorptionAuraConfig{
				Aura: core.Aura{
					Label:    "Obsidian Armor " + school.String(),
					ActionID: core.ActionID{SpellID: row.id},
					Duration: fire.Duration(),
				},
				ShieldStrengthCalculator: func(_ *core.Unit) float64 {
					return amount
				},
				ShouldApplyToResult: func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult, _ bool) bool {
					return spell.SpellSchool.Matches(school)
				},
			})
			shields = append(shields, schoolShield{school, aura})
		}
		shieldFor := func(spell *core.Spell) *core.DamageAbsorptionAura {
			for _, shield := range shields {
				if spell.SpellSchool.Matches(shield.school) {
					return shield.aura
				}
			}
			return nil
		}

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(27539), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			amount = absorb.Roll(sim)
			shieldFor(spell).Activate(sim)
		})
		trigger.Name = "Thick Obsidian Breastplate"
		trigger.ActionID = core.ActionID{ItemID: 22196}
		// A Physical spell has no shield, and does not use the chance or the cooldown.
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return shieldFor(spell) != nil
		}
		character.ItemSwap.RegisterProc(22196, character.MakeProcTriggerAura(trigger))
	})

	// Depleted Eye of Influence
	// https://www.wowhead.com/forever/item=275630/depleted-eye-of-influence
	//
	// Chance on harmful spell cast to reduce target's attack power by 60 for 30s.
	//
	// TODO: waiting for PPM data
	// core.NewItemEffect(275630, func(agent core.Agent) {
	// 	character := agent.GetCharacter()
	// 	row := spelldata.MustFind(1297082)
	// 	debuffs := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
	// 		aura := target.RegisterAura(spelldata.AuraConfig(row, spelldata.Label("Depleted Eye of Influence")))
	// 		spelldata.ParseEffects(nil, aura, row)
	// 		return aura
	// 	})
	//
	// 	trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1297085), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
	// 		debuffs.Get(character.CurrentTarget).Activate(sim)
	// 	}, spelldata.Chance(depletedEyeOfInfluenceChance))
	// 	trigger.Name = "Depleted Eye of Influence"
	// 	trigger.ActionID = core.ActionID{ItemID: 275630}
	// 	trigger.TriggerImmediately = true
	// 	character.ItemSwap.RegisterProc(275630, character.MakeProcTriggerAura(trigger))
	// })

	// Demon Forged Breastplate
	// https://www.wowhead.com/forever/item=12628/demon-forged-breastplate
	//
	// When struck has a 3% chance of stealing 240 life from the attacker over 4s.
	core.NewItemEffect(12628, func(agent core.Agent) {
		character := agent.GetCharacter()
		drain := registerLeechDrain(character, spelldata.MustFind(16608), "Demon Forged Breastplate")

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(16611), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			drain.Cast(sim, spell.Unit)
		})
		trigger.Name = "Demon Forged Breastplate"
		trigger.ActionID = core.ActionID{ItemID: 12628}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(12628, character.MakeProcTriggerAura(trigger))
	})

	// Skullflame Shield
	// https://www.wowhead.com/forever/item=1168/skullflame-shield
	//
	// When struck in melee combat, has a 3% chance of stealing 270 life from target enemy.
	// When struck in combat has a 2% chance of dealing 115 Fire damage to all targets around you.
	//
	// Both roll on each landed melee hit taken. The sim has no attacker facing, so Drain Life takes the
	// attacker's life only while the wearer is In Front of Target, an owner ruling. Flamestrike hits every
	// enemy around the wearer (EV-0227).
	core.NewItemEffect(1168, func(agent core.Agent) {
		character := agent.GetCharacter()

		drainRow := spelldata.MustFind(18817)
		leech := drainRow.DamageEffect()
		drainConfig := procSpellConfig(character, drainRow)
		heal := shared.LeechHeal(character, drainConfig, leech)
		drainConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcAndDealDamage(sim, target, leech.Roll(sim), spell.OutcomeMagicHitAndCrit)
			heal(sim, result.Damage)
		}
		drainLife := character.RegisterSpell(drainConfig)

		drainTrigger := spelldata.ProcTrigger(character, spelldata.MustFind(18815), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			drainLife.Cast(sim, spell.Unit)
		})
		drainTrigger.Name = "Skullflame Shield - Drain Life"
		drainTrigger.ActionID = core.ActionID{ItemID: 1168}
		drainTrigger.TriggerImmediately = true
		drainTrigger.ExtraCondition = func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) bool {
			return character.PseudoStats.InFrontOfTarget
		}
		character.ItemSwap.RegisterProc(1168, character.MakeProcTriggerAura(drainTrigger))

		flameRow := spelldata.MustFind(18818)
		flame := flameRow.DamageEffect()
		flameConfig := procSpellConfig(character, flameRow)
		flameConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			spell.CalcAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, flame.RollPerTarget)
			spell.DealBatchedAoeDamage(sim)
		}
		flamestrike := character.RegisterSpell(flameConfig)

		flameTrigger := spelldata.ProcTrigger(character, spelldata.MustFind(18816), func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			flamestrike.Cast(sim, spell.Unit)
		})
		flameTrigger.Name = "Skullflame Shield - Flamestrike"
		flameTrigger.ActionID = core.ActionID{ItemID: 1168}
		flameTrigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(1168, character.MakeProcTriggerAura(flameTrigger))
	})

	// Stoneform Shoulders
	// https://www.wowhead.com/forever/item=13955/stoneform-shoulders
	//
	// After entering combat, reduce the next instance of Physical damage taken within 20s by 60.
	//
	// 1298230 applies 1298231 on entering combat, which is the encounter start in the sim. 1298231
	// states no charges: the first Physical hit taken that deals damage takes the 60 off, half of the hit
	// at most, and removes it.
	core.NewItemEffect(13955, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1298231)
		buff := character.RegisterAura(spelldata.AuraConfig(row))
		spelldata.ParseEffects(character, buff, row)

		spend := spelldata.ProcTrigger(character, row, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.Deactivate(sim)
		})
		spend.Name = "Stoneform Shoulders - Spend"
		spend.TriggerImmediately = true
		spend.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return spell.SpellSchool.Matches(core.SpellSchoolPhysical)
		}
		buff.AttachProcTriggerCallback(&character.Unit, spend)

		equip := core.MakePermanent(character.RegisterAura(core.Aura{
			Label:    "Stoneform Shoulders - Enter Combat",
			ActionID: core.ActionID{ItemID: 13955},
			OnEncounterStart: func(_ *core.Aura, sim *core.Simulation) {
				buff.Activate(sim)
			},
		}))
		character.ItemSwap.RegisterProc(13955, equip)
	})

	// Legwraps of Gathering Flame
	// https://www.wowhead.com/forever/item=278970/legwraps-of-gathering-flame
	//
	// Increases healing done by up to 44 and damage done by up to 15 for all magical spells and effects.
	// When you have not moved for 5 sec, this effect is doubled.
	//
	// The item's stats carry the first half. The doubled half is a second copy of 1309241's two
	// bonuses, up from the reset since the player stands still before the pull. A walk, prepull ones
	// included, takes it off until the third effect's 5 sec have passed without one. The game checks
	// once every 1 sec, and the sim brings it back at the 5 sec mark.
	core.NewItemEffect(278970, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1309241)
		stillFor := time.Duration(row.EffectN(3).BasePoints) * time.Second

		doubled := character.RegisterAura(core.Aura{
			Label:    "Legwraps of Gathering Flame - Doubled",
			ActionID: core.ActionID{SpellID: 1309241},
			Duration: core.NeverExpires,
		})
		spelldata.ParseEffects(character, doubled, row)

		var lastStop time.Duration
		var gather *core.PendingAction
		var equip *core.Aura
		stopGathering := func(sim *core.Simulation) {
			if gather != nil {
				gather.Cancel(sim)
				gather = nil
			}
			doubled.Deactivate(sim)
		}
		gatherAt := func(sim *core.Simulation, doAt time.Duration) {
			if doAt <= sim.CurrentTime {
				doubled.Activate(sim)
				return
			}
			gather = core.NewDelayedAction(core.DelayedActionOptions{
				DoAt: doAt,
				OnAction: func(sim *core.Simulation) {
					gather = nil
					if equip.IsActive() && !character.Moving {
						doubled.Activate(sim)
					}
				},
			})
			sim.AddPendingAction(gather)
		}

		equip = core.MakePermanent(character.RegisterAura(core.Aura{
			Label:    "Legwraps of Gathering Flame",
			ActionID: core.ActionID{ItemID: 278970},
			OnReset: func(_ *core.Aura, sim *core.Simulation) {
				lastStop = -core.NeverExpires
				gather = nil
			},
			OnGain: func(_ *core.Aura, sim *core.Simulation) {
				if !character.Moving {
					gatherAt(sim, lastStop+stillFor)
				}
			},
			OnExpire: func(_ *core.Aura, sim *core.Simulation) {
				stopGathering(sim)
			},
		}))
		character.RegisterMovementCallback(func(sim *core.Simulation, _ float64, kind core.MovementUpdateType) {
			switch kind {
			case core.MovementStart:
				stopGathering(sim)
			case core.MovementEnd:
				lastStop = sim.CurrentTime
				if equip.IsActive() {
					gatherAt(sim, lastStop+stillFor)
				}
			}
		})
		character.ItemSwap.RegisterProc(278970, equip)
	})

	// Blackthorne Boots
	// https://www.wowhead.com/forever/item=278501/blackthorne-boots
	//
	// Improves your chance to get a critical strike or heal by 6.0% against targets below 25% Health.
	core.NewItemEffect(278501, func(agent core.Agent) {
		character := agent.GetCharacter()
		effect := spelldata.MustFind(1306900).FirstAura(dbcenums.A_MOD_CRIT_CHANCE_VERSUS_TARGET_HEALTH)
		crit := effect.Average()

		equip := core.MakePermanent(character.RegisterAura(core.Aura{
			Label:    "Blackthorne Boots",
			ActionID: core.ActionID{ItemID: 278501},
		})).AttachStatsBelowHealth(effect.Misc2, stats.Stats{stats.PhysicalCritPercent: crit, stats.SpellCritPercent: crit})
		character.ItemSwap.RegisterProc(278501, equip)
	})

	// Zealot Plate
	// https://www.wowhead.com/forever/item=274651/zealot-plate
	//
	// When struck in combat, has a chance to energize you for 88 mana. This effect cannot occur more
	// than once every 15 sec.
	//
	// The item's effect names Zealotry 1294666, the mana gain, so the stat-bonus route cannot build it.
	// Proc chance measurement in EV-0115.
	shared.NewSpellDataEnergizeProc(shared.SpellDataProc{TriggerSpellID: 1294668},
		[]shared.ItemVariant{
			{ItemID: 274651, ItemName: "Zealot Plate"},
		})

	// Argent Defender
	// https://www.wowhead.com/forever/item=13243/argent-defender
	//
	// Has a chance when struck in combat to increase your chance to block by 18% for 10s. Undead that
	// strike you are 2 times as likely to activate this effect.
	//
	// Rate and versus bonus in EV-0126.
	shared.NewSpellDataAuraProc(shared.SpellDataProc{TriggerSpellID: 17350, BuffSpellID: 17351,
		Rate: func(character *core.Character, trigger *core.ProcTrigger) {
			row := spelldata.MustFind(17350)
			undead := shared.RegisterVersus(character, core.ActionID{ItemID: 13243}, proto.VersusEffectKind_VersusEffectKindProcChance, row)
			trigger.ProcChance = 0
			trigger.DPM = character.NewAttackerSwingPPMManager(float64(row.RPPM), trigger.ProcMask, undead.Against)
		}},
		[]shared.ItemVariant{
			{ItemID: 13243, ItemName: "Argent Defender"},
		})
}

// TODO: The game files state no rate for Depleted Eye of Influence's 1297085, and none is measured on
// Forever.
// const depletedEyeOfInfluenceChance = 0 // TODO: waiting for PPM data

// Bulwark of Lost Seasons' damage spell in each season, assumed from the school its tooltip names, which the
// table notes. Not in game files.
// TODO: Ingame test needed -- which spells spring, summer and autumn cast.
var bulwarkSeasons = []struct {
	season  proto.AreaType
	spellID int32
}{
	{proto.AreaType_AreaTypeSpring, 1306677}, // Nature
	{proto.AreaType_AreaTypeSummer, 1306675}, // Fire
	{proto.AreaType_AreaTypeAutumn, 1306678}, // Shadow
	{proto.AreaType_AreaTypeWinter, 1306679}, // Frost
}

// The damage spell of the encounter's season, winter's where none is set. Every season's damage is listed on
// the stats sheet.
func bulwarkSeasonSpell(character *core.Character) *spelldata.Spell {
	cast := spelldata.MustFind(1306679)
	for _, entry := range bulwarkSeasons {
		row := spelldata.MustFind(entry.spellID)
		damage := row.DamageEffect()
		character.RegisterAreaDamage(core.ActionID{ItemID: 278216}, entry.season, row.SpellSchool(), damage.Min(), damage.Max())
		if character.Env.Encounter.InArea(entry.season) {
			cast = row
		}
	}
	return cast
}

// The spell an item proc casts, as the spell states it.
func procSpellConfig(character *core.Character, row *spelldata.Spell) core.SpellConfig {
	return procSpellConfigAs(character, row, spelldata.Magic(core.ProcMaskEmpty))
}

// The same for a spell of the kind given, such as spelldata.Melee.
func procSpellConfigAs(character *core.Character, row *spelldata.Spell, kind spelldata.SpellOpt) core.SpellConfig {
	config := spelldata.SpellConfig(&character.Unit, row, kind, spelldata.Proc(), spelldata.Triggered())
	return config
}

// A proc's A_PERIODIC_LEECH drain.
func registerLeechDrain(character *core.Character, row *spelldata.Spell, label string) *core.Spell {
	leech := row.FirstAura(dbcenums.A_PERIODIC_LEECH)
	config := procSpellConfig(character, row)
	heal := shared.LeechHeal(character, config, leech)
	config.Dot = spelldata.DotConfig(row, leech, spelldata.Label(label))
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		result := dot.Spell.CalcAndDealPeriodicDamage(sim, target, leech.Average(), row.TickOutcome(dot))
		heal(sim, result.Damage)
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
		spell.DealOutcome(sim, result)
	}
	return character.RegisterSpell(config)
}
