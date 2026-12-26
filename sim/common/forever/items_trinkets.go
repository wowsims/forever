package forever

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var furbolgs = core.VersusTargets{Families: []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilyFurbolg}}
var demons = core.VersusTargets{MobTypes: []proto.MobType{proto.MobType_MobTypeDemon}}

// No radius in game files. TODO: In-game testing required. 8 yd is the radius of Consecration's ground and Seeping Willow's
// poison.
const eranikusCloudYards = 8

func init() {
	// Glimmering Mithril Insignia
	// https://www.wowhead.com/forever/item=10418
	// Fearless grants resistance for 30 seconds. Fear immunity is outside the combat model.
	shared.NewSimpleStatActive(10418)

	// Jom Gabbar
	// Use: Increases attack power by 65 and an additional 65 every 2 sec. Lasts 20 sec. (2 Min Cooldown)
	core.NewItemEffect(23570, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 29602}
		duration := time.Second * 20
		bonusPerStack := stats.Stats{
			stats.AttackPower:       65,
			stats.RangedAttackPower: 65,
		}

		jomGabbarAura := character.GetOrRegisterAura(core.Aura{
			Label:     "Jom Gabbar",
			ActionID:  actionID,
			Duration:  duration,
			MaxStacks: 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:          time.Second * 2,
					NumTicks:        10,
					Priority:        core.ActionPriorityAuto,
					TickImmediately: true,
					OnAction: func(sim *core.Simulation) {
						aura.AddStack(sim)
					},
				})
			},
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				character.AddStatsDynamic(sim, bonusPerStack.Multiply(float64(newStacks-oldStacks)))
			},
		})

		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 2,
				},
				SharedCD: core.Cooldown{
					Timer:    character.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				jomGabbarAura.Activate(sim)
			},
		})

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: spell,
			Type:  core.CooldownTypeDPS,
		})
	})

	// Lifegiving Gem: Gift of Life 23725 raises maximum health by 15% for 20 s (23782) and heals for as
	// much (23783). Both are scripted: the dummy states neither, and 23782 states 0 for its
	// A_MOD_INCREASE_HEALTH and is not in the spell store, so the 15% is the tooltip's and the 20 s is
	// 23782's duration.
	core.NewItemEffect(19341, func(agent core.Agent) {
		character := agent.GetCharacter()
		actionID := core.ActionID{SpellID: 23725}
		healthMetrics := character.NewHealthMetrics(core.ActionID{SpellID: 23783})

		var bonusHealth float64
		aura := character.RegisterAura(core.Aura{
			Label:    "Gift of Life",
			ActionID: actionID,
			Duration: time.Second * 20,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				bonusHealth = character.MaxHealth() * 0.15
				character.UpdateMaxHealth(sim, bonusHealth, healthMetrics)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				character.AddStatsDynamic(sim, stats.Stats{stats.Health: -bonusHealth})
			},
		})

		buff := &core.StatBuffAura{Aura: aura, BuffedStatTypes: []stats.Stat{stats.Health}}
		registerItemOnUse(character, 19341, core.CooldownTypeSurvival, buff, func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			aura.Activate(sim)
		})
	})

	// Each of the four buffs below takes its trigger and duration from the on-use spell. The stacks are a
	// second, scripted spell. Where the spell store lacks that row, the count and the amount a stack carries
	// are stated here with the spell they come from.

	// Zandalarian Hero Badge: 2000 armor and 30 defense, less 200 armor and 3 defense for each melee
	// or ranged hit taken.
	core.NewItemEffect(19948, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(24574)
		stack := spelldata.MustFind(24575)
		perStack := stats.Stats{
			stats.ArmorNoMods:   stack.FirstAura(dbcenums.A_MOD_ARMOR_NO_MODS).BasePoints,
			stats.DefenseRating: stack.FirstAura(dbcenums.A_MOD_SKILL).BasePoints * core.DefenseRatingPerDefenseLevel,
		}
		registerCountdownOnUse(character, 19948, row, int32(stack.MaxStack), perStack, core.CooldownTypeSurvival,
			spelldata.ProcTrigger(character, row, nil))
	})

	// Zandalarian Hero Medallion: 40 melee and ranged damage, less 2 for each hit dealt. Restless
	// Strength 24662: 2 physical damage a stack, 20 stacks.
	core.NewItemEffect(19949, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(24661)
		perStack := stats.Stats{stats.PhysicalDamage: 2}
		registerCountdownOnUse(character, 19949, row, 20, perStack, core.CooldownTypeDPS, spelldata.ProcTrigger(character, row, nil))
	})

	// Zandalarian Hero Charm: 204 spell damage and 408 healing, less 17 and 34 for each spell cast.
	// Unstable Power 24659: 17 spell damage and 34 healing a stack, 12 stacks. The on-use spell states
	// no trigger. The stacks' spell states its ProcTypeMask, whose melee and ranged bits the tooltip's
	// "every time you cast a spell" leaves out, so the trigger is a damage or healing spell's cast.
	core.NewItemEffect(19950, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(24658)
		perStack := stats.Stats{stats.SpellDamage: 17, stats.HealingPower: 34}
		trigger := core.ProcTrigger{
			Name:     row.Name,
			Callback: core.CallbackOnCastComplete,
			ProcMask: core.ProcMaskSpellDamage | core.ProcMaskSpellHealing,
		}
		registerCountdownOnUse(character, 19950, row, 12, perStack, core.CooldownTypeDPS, trigger)
	})

	// Petrified Scarab: 100 to every resistance, less 10 for each hostile spell that lands. Mercurial
	// Shield 26464: 10 to the five resistances a stack, 10 stacks.
	core.NewItemEffect(21685, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(26463)
		perStack := stats.Stats{
			stats.ArcaneResistance: 10,
			stats.FireResistance:   10,
			stats.FrostResistance:  10,
			stats.NatureResistance: 10,
			stats.ShadowResistance: 10,
		}
		registerCountdownOnUse(character, 21685, row, 10, perStack, core.CooldownTypeSurvival, spelldata.ProcTrigger(character, row, nil))
	})

	// Shard of the Scale
	// https://www.wowhead.com/forever/item=17064/shard-of-the-scale
	//
	// Restores 235 Mana when you kill a Dragonkin that gives experience. This effect cannot occur more than
	// once every 10 sec.
	//
	// Bark of the Scale
	// https://www.wowhead.com/forever/item=278476/bark-of-the-scale
	//
	// Restores 235 Health when you kill a Dragonkin that gives experience. This effect cannot occur more
	// than once every 10 sec.
	//
	// The game files' trigger hears every kill, so the creature type is the tooltip's.
	dragonkin := core.VersusTargets{MobTypes: []proto.MobType{proto.MobType_MobTypeDragonkin}}
	for _, itemID := range []int32{17064, 278476} {
		shared.ProcTriggerExtras[itemID] = func(character *core.Character, trigger *core.ProcTrigger) {
			character.RegisterVersusProc(core.ActionID{ItemID: itemID}, dragonkin)
			shared.OnlyAgainst(dragonkin)(character, trigger)
		}
	}
	shared.NewSpellDataEnergizeProc(shared.SpellDataProc{TriggerSpellID: 1305424},
		[]shared.ItemVariant{
			{ItemID: 17064, ItemName: "Shard of the Scale"},
		})

	// Everlook Delivery Bot: 1295271 marks the target, and once as many spells or attacks as its first
	// two effects bound have landed on it, 1295633 deals its Fire damage to it and the mark goes. The
	// tooltip halves both bounds in Snowy areas, which the game files name no area for.
	core.NewItemEffect(274760, func(agent core.Agent) {
		character := agent.GetCharacter()
		markRow := spelldata.MustFind(1295271)
		deliveryRow := spelldata.MustFind(1295633)
		// Each bound is halved and rounded down, which the sheet lists as half the hits a delivery needs.
		divisor := int32(character.RegisterArea(core.ActionID{ItemID: 274760}, proto.VersusEffectKind_VersusEffectKindHitsNeeded,
			core.AreaBonus{AreaTargets: core.AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeSnowy}}, Multiplier: 2}))
		fewest, most := int32(markRow.EffectN(1).BaseValue())/divisor, int32(markRow.EffectN(2).BaseValue())/divisor

		deliveryConfig := spelldata.SpellConfig(&character.Unit, deliveryRow, spelldata.Magic(core.ProcMaskEmpty), spelldata.Proc(), spelldata.Triggered())
		damage := deliveryRow.DamageEffect()
		cannotCrit := deliveryRow.CannotCrit()
		deliveryConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			outcome := spell.OutcomeMagicHitAndCrit
			if cannotCrit {
				outcome = spell.OutcomeMagicHit
			}
			result := spell.CalcDamage(sim, target, damage.Roll(sim), outcome)
			spell.DealDamageAfterTravel(sim, result)
		}
		delivery := character.RegisterSpell(deliveryConfig)

		marks := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			var needed int32
			mark := target.RegisterAura(core.Aura{
				Label:     fmt.Sprintf("%s %s", markRow.Name, character.Label),
				ActionID:  core.ActionID{SpellID: markRow.ID},
				Duration:  markRow.Duration(),
				MaxStacks: int32(markRow.MaxStack),
				OnGain: func(_ *core.Aura, sim *core.Simulation) {
					needed = fewest + int32(sim.RandomFloat("Everlook Delivery Bot")*float64(most-fewest+1))
				},
			})
			mark.AttachProcTriggerCallback(target, spelldata.ProcTrigger(character, markRow, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				if !mark.IsActive() {
					return
				}
				mark.AddStack(sim)
				if mark.GetStacks() >= needed {
					mark.Deactivate(sim)
					delivery.Cast(sim, target)
				}
			}))
			return mark
		})

		registerItemOnUse(character, 274760, core.CooldownTypeDPS, nil, func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			marks.Get(target).Activate(sim)
		})
	})

	// Darkmoon Card: Heroism
	// https://www.wowhead.com/forever/item=19287/darkmoon-card-heroism
	//
	// Sometimes heals bearer of 158 to 238 damage when damaging an enemy in melee. This effect occurs
	// twice as often in Strongholds and Cities.
	newEntryRateItemEffect(19287, 23682, func(character *core.Character, ppm float64) {
		ppm *= character.RegisterArea(core.ActionID{ItemID: 19287}, proto.VersusEffectKind_VersusEffectKindProcChance,
			core.AreaBonus{AreaTargets: core.AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeStrongholdsCities}}, Multiplier: 2})
		row := spelldata.MustFind(23682)
		heal := row.HealEffect()

		config := spelldata.SpellConfig(&character.Unit, row, spelldata.Magic(core.ProcMaskSpellHealing), spelldata.Proc(), spelldata.Triggered())
		// No defense type in game files. A heal crits for the magic multiplier.
		config.DefenseType = core.DefenseTypeMagic
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealHealing(sim, target, heal.Roll(sim), spell.OutcomeHealingCrit)
		}
		heroism := character.RegisterSpell(config)

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(23689), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			heroism.Cast(sim, &character.Unit)
		}, spelldata.PPM(ppm))
		// A landed hit that deals no damage rolls nothing, a DoT's application included (EV-0291).
		// TODO: Thunder Clap and Lacerate's direct hit roll nothing either (EV-0291).
		trigger.RequireDamageDealt = true
		trigger.Name = "Darkmoon Card: Heroism"
		trigger.ActionID = core.ActionID{ItemID: 19287}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(19287, character.MakeProcTriggerAura(trigger))
	})

	// Highborne Research Tablet
	// https://www.wowhead.com/forever/item=260205/highborne-research-tablet
	//
	// Chance on hit to deal 69 to 81 Arcane damage. Deals 2 times as much damage to Naga and Satyrs.
	//
	// The 2 times is the trigger 1318159's own value; 1265634 states only the damage.
	core.NewItemEffect(260205, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1265634)
		triggerRow := spelldata.MustFind(1318159)
		damage := row.DamageEffect()

		config := procSpellConfig(character, row)
		config.VersusBonus = shared.RegisterVersus(character, core.ActionID{ItemID: 260205}, proto.VersusEffectKind_VersusEffectKindDamage, triggerRow)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
		}
		ancientPower := character.RegisterSpell(config)

		// Which spells roll in EV-0131. Arcane Explosion rolls the proc once per target.
		trigger := spelldata.ProcTrigger(character, triggerRow, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			ancientPower.Cast(sim, result.Target)
		}, func(character *core.Character, trigger *core.ProcTrigger) {
			trigger.DPM = character.NewLegacyPPMManagerWithCastTimeSpells("Highborne Research Tablet", float64(triggerRow.RPPM), trigger.ProcMask)
		})
		thunderClap := spelldata.MustFind(6343).ClassFlags
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return !spell.MatchesFlags(thunderClap)
		}
		trigger.Name = "Highborne Research Tablet"
		trigger.ActionID = core.ActionID{ItemID: 260205}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(260205, character.MakeProcTriggerAura(trigger))
	})

	// Prism of Duality
	// https://www.wowhead.com/forever/item=278304/prism-of-duality
	//
	// Chance on harmful spellcast to deal 123 to 185 Nature or Arcane damage. Deals 3 times as much damage
	// to Elves.
	//
	// PPM measurement and the one in two of each school in EV-0297.
	// 1308128 states the 3 times as its own value. 1308131 and 1308132 state only their damage.
	// TODO: Bane of Doom rolls nothing as it lands (EV-0297), and rolls here for its tick a minute later.
	core.NewItemEffect(278304, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1308128)
		versus := shared.RegisterVersus(character, core.ActionID{ItemID: 278304}, proto.VersusEffectKind_VersusEffectKindDamage, row)

		var bolts [2]*core.Spell
		for i, id := range []int32{1308131, 1308132} {
			bolt := spelldata.MustFind(id)
			damage := bolt.DamageEffect()
			config := procSpellConfig(character, bolt)
			config.VersusBonus = versus
			config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.DealDamageAfterTravel(sim, spell.CalcDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit))
			}
			bolts[i] = character.RegisterSpell(config)
		}

		trigger := spelldata.ProcTrigger(character, row, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			bolt := bolts[0]
			if sim.Proc(0.5, "Prism of Duality") {
				bolt = bolts[1]
			}
			bolt.Cast(sim, result.Target)
		}, castTimePPM(row), noAreaChannelLandings, harmfulSpells)
		trigger.Name = "Prism of Duality"
		// A landing that deals no damage rolls only for a spell that deals damage over time. A curse's rolls
		// nothing (EV-0297).
		trigger.RequireDamageComponent = true
		trigger.ActionID = core.ActionID{ItemID: 278304}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(278304, character.MakeProcTriggerAura(trigger))
	})

	// Scented Runewood Brooch
	// https://www.wowhead.com/forever/item=269741/scented-runewood-brooch
	//
	// Harmful spell casts and attacks against Furbolg have a chance to deal 105 Nature damage.
	//
	// Observed PPM and its spell-hit pricing in EV-0136.
	// Its on-use, Irresistible Scent 1296664, charms the target, which the sim does not model.
	shared.NewSpellDataDamageProc(shared.SpellDataProc{TriggerSpellID: 1318323, BuffSpellID: 1318324,
		Rate: func(character *core.Character, trigger *core.ProcTrigger) {
			trigger.ProcChance = 0
			trigger.DPM = character.NewLegacyPPMManagerWithCastTimeSpells("Scented Runewood Brooch", float64(spelldata.MustFind(1318323).RPPM), trigger.ProcMask)
			shared.OnlyAgainst(furbolgs)(character, trigger)
		}},
		[]shared.ItemVariant{
			{ItemID: 269741, ItemName: "Scented Runewood Brooch"},
		})
	shared.DamageProcExtras[269741] = func(character *core.Character, config *core.SpellConfig) {
		config.VersusProc = character.RegisterVersusProc(core.ActionID{ItemID: 269741}, furbolgs)
	}

	// Right Tusk of Umbrinoth
	// https://www.wowhead.com/forever/item=280573/right-tusk-of-umbrinoth
	//
	// Melee and ranged attacks against Demons have a chance to deal 368 to 416 Shadowflame damage.
	//
	// The registration is generated. The game files' trigger hears a hit on any target, so the creature type is the
	// tooltip's. The tooltip reads its amount from Left Tusk of Umbrinoth's 1309321. The damage dealt is 1309323's own.
	// Observed PPM and zero-damage landings in EV-0337.
	shared.ProcTriggerExtras[280573] = func(character *core.Character, trigger *core.ProcTrigger) {
		spelldata.ZeroDamageLandings()(character, trigger)
		shared.OnlyAgainst(demons)(character, trigger)
	}
	shared.DamageProcExtras[280573] = func(character *core.Character, config *core.SpellConfig) {
		config.VersusProc = character.RegisterVersusProc(core.ActionID{ItemID: 280573}, demons)
	}

	// Blackhand's Breadth
	// https://www.wowhead.com/forever/item=13965/blackhands-breadth
	//
	// Use: Marks your target, increasing your Critical Strike chance against them by 5% for 20 sec. This
	// effect is doubled against Orcs and Ogres.
	//
	// The doubling is the tooltip's alone, so an override puts it on 1318944: the equip dummy 1318945
	// states no amount.
	core.NewItemEffect(13965, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1318944)
		crit := row.EffectN(1).BaseValue()
		versusSource := core.ActionID{ItemID: 13965}
		orcsAndOgres := shared.RegisterVersus(character, versusSource, proto.VersusEffectKind_VersusEffectKindCritChance, row)

		marks := character.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.RegisterAura(core.Aura{
				Label:    fmt.Sprintf("%s %s", row.Name, character.Label),
				ActionID: core.ActionID{SpellID: row.ID},
				Duration: row.Duration(),
				OnGain: func(aura *core.Aura, _ *core.Simulation) {
					character.AddCritChanceVersus(versusSource, aura.Unit, crit, orcsAndOgres)
				},
				OnExpire: func(aura *core.Aura, _ *core.Simulation) {
					character.AddCritChanceVersus(versusSource, aura.Unit, -crit, orcsAndOgres)
				},
			})
		})

		registerItemOnUse(character, 13965, core.CooldownTypeDPS, nil, func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			marks.Get(target).Activate(sim)
		})
	})

	// Chained Essence of Eranikus
	// https://www.wowhead.com/forever/item=10455/chained-essence-of-eranikus
	//
	// Use: Creates a cloud of poison around the caster. Enemies inside the cloud suffer 140 Nature damage
	// every 2 sec. Deals 2 times as much damage to Trolls. Lasts for 20 sec.
	//
	// The cloud stays where it was made and puts 1300240 on every enemy inside it, and on one an encounter plan brings in
	// later from that moment to the cloud's end. No tick at the cloud's end, hit roll and tick crits in EV-0191. 1300240
	// states no defense type. The spell keeps the magic defense type its school gives for the spell mods that filter on it.
	// TODO: An add of Umbrinoth's fight takes no 1300240 from a cloud made before it came.
	core.NewItemEffect(10455, func(agent core.Agent) {
		character := agent.GetCharacter()
		cloud := spelldata.MustFind(12766)
		row := spelldata.MustFind(1300240)
		tick := row.FirstAura(dbcenums.A_PERIODIC_DAMAGE)
		ticksIn := func(left time.Duration) int32 { return int32((left - 1) / tick.Period()) }

		config := procSpellConfig(character, row)
		config.DefenseType = core.DefenseTypeMagic
		config.Area = core.HitArea{Centre: core.HitAroundCaster, Radius: eranikusCloudYards}
		config.VersusBonus = shared.RegisterVersus(character, core.ActionID{ItemID: 10455}, proto.VersusEffectKind_VersusEffectKindDamage, row)
		config.Dot = core.DotConfig{
			Aura:             spelldata.AuraConfig(row),
			TickLength:       tick.Period(),
			NumberOfTicks:    ticksIn(cloud.Duration()),
			BonusCoefficient: tick.Coeff(),
			OnTick:           spelldata.PeriodicDamageTick(tick, shared.NoDefenseTypeTickOutcome(row)),
		}
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			spell.ApplyAllDots(sim)
		}
		poison := character.RegisterSpell(config)

		var cloudEnd time.Duration
		character.RegisterResetEffect(func(*core.Simulation) { cloudEnd = 0 })
		character.Env.Encounter.OnEnemyArrival(func(sim *core.Simulation, enemy *core.Unit) {
			ticks, dot := ticksIn(cloudEnd-sim.CurrentTime), poison.Dot(enemy)
			// A target back from a downtime that kept its debuffs still carries it.
			if ticks <= 0 || dot.IsActive() || !poison.Reaches(sim, enemy) {
				return
			}
			dot.BaseTickCount = ticks
			dot.Apply(sim)
			dot.BaseTickCount = config.Dot.NumberOfTicks
		})

		registerItemOnUse(character, 10455, core.CooldownTypeDPS, nil, func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			poison.LayArea()
			cloudEnd = sim.CurrentTime + cloud.Duration()
			poison.Cast(sim, target)
		})
	})

	// Bolt's Charged Eyeball
	// https://www.wowhead.com/forever/item=280032/bolts-charged-eyeball
	//
	// Equip: Dealing damage has a chance to deal 60 Nature damage to you or your current target. Deals 3
	// times as much damage to Dinosaurs.
	//
	// 1311505's second effect holds the 3. The game files state no split between the wearer and the
	// target. About a quarter of the shocks hit the wearer (EV-0202), and by the owner's ruling the sim
	// sends one in four there. A shock on the wearer deals nothing the sim counts.
	core.NewItemEffect(280032, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1315996)
		triggerRow := spelldata.MustFind(1311505)
		damage := row.DamageEffect()

		config := procSpellConfig(character, row)
		config.VersusBonus = shared.RegisterVersus(character, core.ActionID{ItemID: 280032}, proto.VersusEffectKind_VersusEffectKindDamage, triggerRow)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, damage.Roll(sim), spell.OutcomeMagicHitAndCrit)
		}
		shock := character.RegisterSpell(config)

		trigger := spelldata.ProcTrigger(character, triggerRow, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if sim.Proc(0.75, "Bolt's Charged Eyeball") {
				shock.Cast(sim, result.Target)
			}
		})
		trigger.Name = "Bolt's Charged Eyeball"
		trigger.ActionID = core.ActionID{ItemID: 280032}
		trigger.TriggerImmediately = true
		character.ItemSwap.RegisterProc(280032, character.MakeProcTriggerAura(trigger))
	})

	// Dormant Heart of the Mountain
	// https://www.wowhead.com/forever/item=249473/dormant-heart-of-the-mountain
	//
	// Your casts of Greater Heal in combat grant up to 40 increased healing and up to 13 increased
	// damage for 15s.
	//
	// The tooltip names the wearer's class's heal: Greater Heal, Healing Touch, Healing Wave or Holy
	// Light. 1249118 names none of them, so the heals are matched by their ranks.
	core.NewItemEffect(249473, func(agent core.Agent) {
		character := agent.GetCharacter()
		buffRow := spelldata.MustFind(1249119)
		buff := character.RegisterAura(spelldata.AuraConfig(buffRow, spelldata.Label("Dormant Heart of the Mountain Proc")))
		parsed := spelldata.ParseEffects(character, buff, buffRow)

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1249118), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.Activate(sim)
		})
		trigger.Name = "Dormant Heart of the Mountain"
		trigger.ActionID = core.ActionID{ItemID: 249473}
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return slices.ContainsFunc(eternalPowerHeals, func(heal spelldata.Ladder) bool { return heal.Contains(spell) })
		}
		character.ItemSwap.RegisterProc(249473, character.MakeProcTriggerAura(trigger))
		character.AddStatProcBuff(249473, &core.StatBuffAura{Aura: buff, BuffedStatTypes: parsed.Stats()}, false,
			character.ItemSwap.EligibleSlotsForItem(249473))
	})

	// Vigilance Charm
	// https://www.wowhead.com/forever/item=18370/vigilance-charm
	//
	// Use: Increases your chance to Dodge by 20% for 20s or until you Dodge 3 attacks.
	//
	// Vigilant 1302264's ProcTypeMask names the melee and ranged attacks taken and no outcome. The dodge
	// is the tooltip's.
	core.NewItemEffect(18370, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1302264)
		buff := character.RegisterAura(spelldata.AuraConfig(row))
		parsed := spelldata.ParseEffects(character, buff, row)
		spelldata.AttachChargeSpender(character, buff, row, buff.Label+" Charge", func(_ *core.Character, trigger *core.ProcTrigger) {
			trigger.Outcome = core.OutcomeDodge
			trigger.RequireDamageDealt = false
		})

		statBuff := &core.StatBuffAura{Aura: buff, BuffedStatTypes: parsed.Stats()}
		registerItemOnUse(character, 18370, statBuff.InferCDType(), statBuff, func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			buff.Activate(sim)
			buff.SetStacks(sim, buff.MaxStacks)
		})
	})

	// Hand of Justice
	// https://www.wowhead.com/forever/item=11815/hand-of-justice
	//
	// 1% chance on Melee hit to gain 1 extra attack. Attacks against Dwarves are 3 times as likely to
	// activate this effect.
	//
	// The tooltip states the chance as ${$h/3}%. The chance against a Dwarf holds whatever the wearer's
	// race (EV-0007).
	core.NewItemEffect(11815, func(agent core.Agent) {
		registerExtraAttackVersus(agent.GetCharacter(), 11815, "Hand of Justice", 15600)
	})

	// Mark of the Chosen
	// https://www.wowhead.com/forever/item=17774/mark-of-the-chosen
	//
	// Has a 2% chance when struck in combat of increasing all stats by 21 for 1min.
	//
	// 21969 hears the melee, ranged and harmful spell hits taken alone (EV-0036).
	shared.NewSpellDataProc(shared.SpellDataProc{TriggerSpellID: 21969, BuffSpellID: 21970},
		[]shared.ItemVariant{
			{ItemID: 17774, ItemName: "Mark of the Chosen"},
		})

	// The Lion Horn of Stormwind
	// https://www.wowhead.com/forever/item=14557/the-lion-horn-of-stormwind
	//
	// When struck in combat has a 5% chance of increasing all party member's armor by 725 for 30s. This
	// chance is doubled in Strongholds and Cities.
	//
	// The tooltip states the chance as ${$h/2}%: 20847's ProcChance is the chance doubled in Strongholds
	// and Cities, and any other encounter rolls half of it (R-0057).
	shared.NewSpellDataProc(shared.SpellDataProc{TriggerSpellID: 20847, BuffSpellID: 18946,
		Rate: halvedOutside(14557, proto.AreaType_AreaTypeStrongholdsCities)},
		[]shared.ItemVariant{
			{ItemID: 14557, ItemName: "The Lion Horn of Stormwind"},
		})

	// Uther's Strength
	// https://www.wowhead.com/forever/item=11302/uthers-strength
	//
	// 2% chance when struck in melee to gain a holy shield, absorbing 216 damage for 15s. This chance is
	// doubled in Wasteland and Haunted areas.
	//
	// 8397's ProcChance is the chance doubled in Wasteland and Haunted areas, its first effect the 2%, so
	// any other encounter rolls half of it (R-0057).
	shared.NewSpellDataAbsorbProc(shared.SpellDataProc{TriggerSpellID: 8397, BuffSpellID: 10368,
		Rate: halvedOutside(11302, proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted)},
		[]shared.ItemVariant{
			{ItemID: 11302, ItemName: "Uther's Strength"},
		})

	// Flamebreak Talisman
	// https://www.wowhead.com/forever/item=280071/flamebreak-talisman
	//
	// Use: Increase your agility by 33 for 30 sec. If there is an elemental nearby, gain an additional 33.
	//
	// 1315878's second effect is the additional Agility. By the owner's ruling an elemental is nearby
	// when any enemy in the encounter is an Elemental, an Earth or Fire Elemental among them.
	elementals := core.VersusTargets{MobTypes: []proto.MobType{proto.MobType_MobTypeElemental}}
	core.NewItemEffect(280071, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1315878)
		agility := row.EffectN(1).BaseValue()
		if elementals.AnyIn(character.Env.Encounter.AllTargetUnits) {
			agility += row.EffectN(2).BaseValue()
		}
		onUse := itemOnUseEffect(280071)
		core.RegisterTemporaryStatsOnUseCD(character, onUse.BuffName, stats.Stats{stats.Agility: agility}, row.Duration(),
			core.SpellConfig{ActionID: core.ActionID{ItemID: 280071}, Cast: shared.OnUseCast(character, onUse)})
	})

	// Draconic Infused Emblem
	// https://www.wowhead.com/forever/item=22268/draconic-infused-emblem
	//
	// Chance on harmful spellcast to increase your spell damage and healing by up to 35 for 10 sec.
	// This spell damage increase is doubled against Dragonkin.
	//
	// The tooltip's "harmful spellcast" keeps the lone harmful-spell bit on the cast, so the listener is moved to
	// landed spell hits by hand. Misses are undetermined, so only landed spells roll.
	// Proc chance measurement in EV-0115.
	shared.NewSpellDataProc(shared.SpellDataProc{TriggerSpellID: 1318931, BuffSpellID: 1318930,
		Rate: func(character *core.Character, trigger *core.ProcTrigger) {
			trigger.Callback = core.CallbackOnSpellHitDealt
			trigger.Outcome = core.OutcomeLanded
			trigger.RequireDamageDealt = false
			harmfulSpells(character, trigger)
		}},
		[]shared.ItemVariant{
			{ItemID: 22268, ItemName: "Draconic Infused Emblem"},
		})
}

// The ranks of the four heals Dormant Heart of the Mountain answers.
var eternalPowerHeals = []spelldata.Ladder{
	spelldata.Ranked(2060, 10963, 10964, 10965, 25314),                                  // Greater Heal
	spelldata.Ranked(5185, 5186, 5187, 5188, 5189, 6778, 8903, 9758, 9888, 9889, 25297), // Healing Touch
	spelldata.Ranked(331, 332, 547, 913, 939, 959, 8005, 10395, 10396, 25357),           // Healing Wave
	spelldata.Ranked(635, 639, 647, 1026, 1042, 3472, 10328, 10329, 25292),              // Holy Light
}

// A buff that goes on with all its stacks, each worth perStack, for the spell's duration, and loses one
// each time the trigger fires while it is up.
func registerCountdownOnUse(character *core.Character, itemID int32, row *spelldata.Spell, stacks int32, perStack stats.Stats,
	cdType core.CooldownType, trigger core.ProcTrigger) {
	buff := core.MakeStackingAura(character, core.StackingStatAura{
		Aura: core.Aura{
			Label:     row.Name,
			ActionID:  core.ActionID{SpellID: row.ID},
			Duration:  row.Duration(),
			MaxStacks: stacks,
		},
		BonusPerStack: perStack,
	})

	trigger.Handler = func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		buff.RemoveStack(sim)
	}
	buff.AttachProcTriggerCallback(&character.Unit, trigger)

	registerItemOnUse(character, itemID, cdType, buff, func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		buff.Activate(sim)
		buff.SetStacks(sim, stacks)
	})
}

// Half the spell's chance in an encounter in none of the areas (R-0057).
func halvedOutside(itemID int32, areas ...proto.AreaType) spelldata.ProcOpt {
	return func(character *core.Character, trigger *core.ProcTrigger) {
		trigger.ProcChance *= character.RegisterArea(core.ActionID{ItemID: itemID}, proto.VersusEffectKind_VersusEffectKindProcChance,
			core.AreaBonus{AreaTargets: core.AreaTargets{Areas: areas}, Multiplier: 2}) / 2
	}
}

// The item's on-use effect. An item with none panics.
func itemOnUseEffect(itemID int32) *proto.ItemEffect {
	effects := core.GetItemByID(itemID).ItemEffects
	i := slices.IndexFunc(effects, func(effect *proto.ItemEffect) bool { return effect.GetOnUse() != nil })
	if i < 0 {
		panic(fmt.Sprintf("item %d has no on-use effect", itemID))
	}
	return effects[i]
}

// The item's use as a major cooldown, on the cooldowns its on-use effect states. The use completes no
// cast, so a buff that counts casts does not count the use that applied it.
func registerItemOnUse(character *core.Character, itemID int32, cdType core.CooldownType, buff *core.StatBuffAura, apply core.ApplySpellResults) {
	config := core.SpellConfig{
		ActionID:     core.ActionID{ItemID: itemID},
		Flags:        core.SpellFlagNoOnCastComplete,
		Cast:         shared.OnUseCast(character, itemOnUseEffect(itemID)),
		ApplyEffects: apply,
	}
	if buff != nil {
		config.RelatedSelfBuff = buff.Aura
	}

	character.AddMajorCooldown(core.MajorCooldown{
		Spell:    character.RegisterSpell(config),
		Type:     cdType,
		BuffAura: buff,
	})
}
