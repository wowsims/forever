package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// What Blood Fury (20572) multiplies attack, spell and healing power by, ranged and single-school power included.
const BloodFuryMultiplier = 1.1

func applyRaceEffects(agent Agent) {
	character := agent.GetCharacter()

	switch character.Race {
	case proto.Race_RaceDwarf:
		character.AddStats(stats.Stats{stats.PhysicalHitPercent: 1, stats.SpellHitPercent: 1}) // Artisan's Precision
		applyDamageVersus(character, 1259721, proto.MobType_MobTypeBeast)                      // Big Game Hunter

		actionID := ActionID{SpellID: 20594}

		stoneFormAura := character.RegisterAura(Aura{
			Label:    "Stoneform",
			ActionID: actionID,
			Duration: time.Second * 8,
		}).AttachMultiplicativePseudoStatBuff(&character.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical], 0.9)

		spell := character.RegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				DefaultCast: Cast{
					GCD: GCDDefault,
				},
				CD: Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				stoneFormAura.Activate(sim)
			},

			RelatedSelfBuff: stoneFormAura,
		})

		character.AddMajorCooldown(MajorCooldown{
			Spell: spell,
			Type:  CooldownTypeSurvival,
		})
	case proto.Race_RaceGnome:
		applyExpansiveMind(character)
		applyEureka(character)
	case proto.Race_RaceHuman:
		character.MultiplyStat(stats.Spirit, 1.1)
		character.AddStats(stats.Stats{stats.PhysicalCritPercent: 1, stats.SpellCritPercent: 1})
	case proto.Race_RaceNightElf:
		character.PseudoStats.BaseDodgeChance += 0.01
		character.PseudoStats.MovementSpeedMultiplier *= 1.02

		RegisterTemporaryStatsOnUseCD(character,
			"Elune's Light",
			stats.Stats{
				stats.PhysicalCritPercent: 10,
				stats.SpellCritPercent:    10,
			},
			time.Second*15,
			SpellConfig{
				ActionID: ActionID{SpellID: 1259799},
				Cast: CastConfig{
					CD: Cooldown{
						Timer:    character.NewTimer(),
						Duration: time.Minute * 3,
					},
				},
			})
	case proto.Race_RaceOrc:
		applyCommand(character)

		bloodFuryID := ActionID{SpellID: 20572}

		// Blood Fury's spell power part raises each school's spell damage too (EV-0238).
		bloodFuryAura := character.NewTemporaryStatMultiplierAura(Aura{
			Label:    "Blood Fury",
			ActionID: bloodFuryID,
			Duration: time.Second * 15,
		}, []StatMultiplier{
			{Stat: stats.AttackPower, Multiplier: BloodFuryMultiplier},
			{Stat: stats.RangedAttackPower, Multiplier: BloodFuryMultiplier},
			{Stat: stats.SpellDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.ArcaneDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.FireDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.FrostDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.HolyDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.NatureDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.ShadowDamage, Multiplier: BloodFuryMultiplier},
			{Stat: stats.HealingPower, Multiplier: BloodFuryMultiplier},
		})

		bloodFuryCD := Cooldown{
			Timer:    character.NewTimer(),
			Duration: time.Minute * 2,
		}
		bloodFuryAura.Icd = &bloodFuryCD

		bloodFury := character.RegisterSpell(SpellConfig{
			ActionID: bloodFuryID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: bloodFuryCD,
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				bloodFuryAura.Activate(sim)
			},

			RelatedSelfBuff: bloodFuryAura.Aura,
		})

		character.AddMajorCooldown(MajorCooldown{
			Spell:    bloodFury,
			Type:     CooldownTypeDPS,
			BuffAura: bloodFuryAura,
		})

		shatterCurseID := ActionID{SpellID: 1299026}

		shatterCurseAura := character.RegisterAura(Aura{
			Label:    "Shatter Curse",
			ActionID: shatterCurseID,
			Duration: time.Second * 8,
		})
		for _, school := range []stats.SchoolIndex{
			stats.SchoolIndexArcane,
			stats.SchoolIndexFire,
			stats.SchoolIndexFrost,
			stats.SchoolIndexHoly,
			stats.SchoolIndexNature,
			stats.SchoolIndexShadow,
		} {
			shatterCurseAura.AttachMultiplicativePseudoStatBuff(&character.PseudoStats.SchoolDamageTakenMultiplier[school], 0.95)
		}

		shatterCurse := character.RegisterSpell(SpellConfig{
			ActionID: shatterCurseID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				DefaultCast: Cast{
					GCD: GCDDefault,
				},
				CD: Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				shatterCurseAura.Activate(sim)
			},

			RelatedSelfBuff: shatterCurseAura,
		})

		character.AddMajorCooldown(MajorCooldown{
			Spell: shatterCurse,
			Type:  CooldownTypeSurvival,
		})
	case proto.Race_RaceTauren:
		// Endurance 20550 scales all health, flat health added later included (EV-0037).
		character.MultiplyStat(stats.Health, 1.05)
	case proto.Race_RaceTroll:
		applyDamageVersus(character, 20557, proto.MobType_MobTypeBeast) // Beast Slaying

		// Regeneration 20555: "Health regeneration rate increased by 20%. In addition, 20% of total Health regeneration
		// will continue during combat." The game files' values, typed in here. The logs read 0.20 of the Troll's own
		// out-of-combat tick in combat (EV-0158).
		character.PseudoStats.HealthRegenInCombatShare += 0.2
		character.PseudoStats.HealthRegenMultiplier *= 1.2

		actionID := ActionID{SpellID: 20554}

		berserkingAura := character.RegisterAura(Aura{
			Label:    "Berserking",
			ActionID: actionID,
			Duration: time.Second * 15,
		}).
			AttachMultiplyAttackSpeed(1.1).
			AttachMultiplyCastSpeed(1.1)

		berserking := character.RegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute * 3,
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				berserkingAura.Activate(sim)
			},

			RelatedSelfBuff: berserkingAura,
		})

		character.AddMajorCooldown(MajorCooldown{
			Spell: berserking,
			Type:  CooldownTypeDPS,
		})
	case proto.Race_RaceUndead:
		applyTouchOfTheGrave(character)
	case proto.Race_RaceHighOrderSkyborne:
		applySkyborneSharedRacials(character)

		// Energized raises mana and health regen. Its health part scales only the Spirit regen that goes on in
		// combat, which a Skyborne has only under an effect such as Eluvi'tor's Shen'dorei Spirit.
		// Innervate takes its place: Read Leyline cannot be cast under it, and an Innervate that lands ends Energized.
		energizedAura := registerSkyborneCasts(character, 1259705, time.Millisecond*500, Aura{Label: "Energized", ActionID: ActionID{SpellID: 1270842}}, 1.5, 2, func(sim *Simulation, multiplier float64) {
			if character.HasManaBar() {
				character.MultiplyManaRegenSpeed(sim, multiplier)
			}
			character.PseudoStats.HealthRegenMultiplier *= multiplier
			character.WakeHealthRegen(sim)
		}, func(_ *Simulation, _ *Unit) bool {
			return !character.HasActiveAuraWithTag(innervateTag)
		})
		character.Env.RegisterPostFinalizeEffect(func() {
			for _, innervate := range character.GetAurasWithTag(innervateTag) {
				innervate.ApplyOnGain(func(_ *Aura, sim *Simulation) {
					energizedAura.Deactivate(sim)
				})
			}
		})
	case proto.Race_RaceWindshaperSkyborne:
		applySkyborneSharedRacials(character)

		// TODO: the 15 s is from the 26 October development notes; the game build states 30 s for 1259688.
		registerSkyborneCasts(character, 1259686, time.Millisecond*500, Aura{Label: "Elemental Blessing", ActionID: ActionID{SpellID: 1259688}}, 1.15, 1.3, character.MultiplyMovementSpeed, nil)
	}
}

// The tag every Innervate aura carries, the buffs package's InnervatesCategory.
const innervateTag = "Innervate"

func applySkyborneSharedRacials(character *Character) {
	applyDamageVersus(character, 1259707, proto.MobType_MobTypeElemental) // Elemental Insight

	character.PseudoStats.AttackSpeedMultiplier *= 1.02
	character.PseudoStats.CastSpeedMultiplier *= 1.02
}

// Read Leyline and Skysight each register twice on one cooldown: the plain cast, and tag 1 for a
// character under the hour-long buff a cast at a Ley Line (Attuned) or at an elemental convergence
// (Charged) grants, which doubles the effect. The buff lasts through death, so the APL picks the cast
// the player holds for the whole fight. The aura lasts 15 s at the cast's multiplier, and an activation
// with no cast takes the plain one.
func registerSkyborneCasts(character *Character, spellID int32, castTime time.Duration, config Aura, plain, buffed float64, multiply func(sim *Simulation, multiplier float64), castCondition CanCastCondition) *Aura {
	value, applied := plain, plain
	config.Duration = time.Second * 15
	config.OnGain = func(_ *Aura, sim *Simulation) {
		applied = value
		multiply(sim, applied)
	}
	config.OnExpire = func(_ *Aura, sim *Simulation) {
		multiply(sim, 1/applied)
		value = plain
	}
	aura := character.RegisterAura(config)

	timer := character.NewTimer()
	for tag, multiplier := range []float64{plain, buffed} {
		character.RegisterSpell(SpellConfig{
			ActionID: ActionID{SpellID: spellID, Tag: int32(tag)},
			Flags:    SpellFlagAPL | SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				DefaultCast: Cast{
					GCD:      GCDDefault,
					CastTime: castTime,
				},
				CD: Cooldown{
					Timer:    timer,
					Duration: time.Minute * 2,
				},
			},
			ExtraCastCondition: castCondition,
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				value = multiplier
				aura.Activate(sim)
			},

			RelatedSelfBuff: aura,
		})
	}
	return aura
}

// Command's rows, 20576 for the hunter and 20575 for the warlock, add a flat 5 to every effect of Tamed
// Pet Passive (8875 hunter, 18727 to 18730 warlock), whose one effect is A_MOD_DAMAGE_PERCENT_DONE 0 on
// every school. The spell store carries neither the rows nor the passives, so the 5% is applied here.
// A guardian carries no Tamed Pet Passive: an item's creature and the hunter's hawks deal no more for an orc
// (EV-0270).
// The pets exist from construction, and a pet's PseudoStats set after finalize do not survive a reset.
func applyCommand(character *Character) {
	if character.Class != proto.Class_ClassHunter && character.Class != proto.Class_ClassWarlock {
		return
	}
	for _, pet := range character.Pets {
		if pet.IsGuardian() {
			continue
		}
		pet.PseudoStats.DamageDealtMultiplier *= 1.05
	}
}

// Beast Slaying 20557, Big Game Hunter 1259721 and Elemental Insight 1259707 state one effect, aura 168:
// 5% damage against the creature type. They state no aura 547, the critical damage half that
// Humanoid Slaying 19151 states.
func applyDamageVersus(character *Character, spellID int32, mobType proto.MobType) {
	character.Env.RegisterPostFinalizeEffect(func() {
		character.MultiplyDamageVersus(ActionID{SpellID: spellID}, 1.05, mobType)
	})
}

func applyExpansiveMind(character *Character) {
	switch character.Class {
	case proto.Class_ClassWarrior:
		character.rageBar.maxRage *= 1.05
	case proto.Class_ClassRogue:
		character.energyBar.maxEnergy *= 1.05
	case proto.Class_ClassPriest, proto.Class_ClassMage, proto.Class_ClassWarlock:
		character.MultiplyStat(stats.Mana, 1.05)
	}
}

// One class's Eureka! spell: the class mask and the fraction of its idx0 SPELLMOD_COST, idx1
// SPELLMOD_DAMAGE and idx2 SPELLMOD_DOT, zero where the spell states no SPELLMOD_DOT, and its
// duration and cooldown.
type EurekaMods struct {
	CostFlags, DamageFlags, ChannelFlags ClassFlags
	Cost, Damage, Channel                float64
	Duration, Cooldown                   time.Duration
}

var eurekaMods func(spellID int32) EurekaMods

// The rows sit in the spell store, which imports core, so sim/core/buffs registers their reader from
// its init.
func RegisterEurekaMods(read func(spellID int32) EurekaMods) {
	eurekaMods = read
}

// Eureka! scopes its mods to each class's abilities by the game files' class masks, for as long as
// the buff is up: idx0 of each spell names the spells whose cost it lowers, idx1 the ones whose direct
// damage it raises, and idx2, on the warlock and priest spells only, the channels whose ticks it raises.
// Other periodic damage takes no bonus. A tick takes the bonus when Eureka! is up as it lands, so a
// channel started before the buff gains it and one running past its end loses it.
// TODO: Ingame test needed: whether a channel still running when the buff runs out keeps the bonus to
// its end.
func applyEureka(character *Character) {
	var spellID int32
	var resourceType proto.ResourceType
	procMask := ProcMaskSpecial

	switch character.Class {
	case proto.Class_ClassRogue:
		spellID, resourceType = 1259812, proto.ResourceType_ResourceTypeEnergy
	case proto.Class_ClassWarrior:
		spellID, resourceType = 1259813, proto.ResourceType_ResourceTypeRage
	case proto.Class_ClassMage:
		spellID, resourceType = 1259817, proto.ResourceType_ResourceTypeMana
	case proto.Class_ClassWarlock:
		spellID, resourceType = 1259821, proto.ResourceType_ResourceTypeMana
	case proto.Class_ClassPriest:
		spellID, resourceType = 1259823, proto.ResourceType_ResourceTypeMana
		procMask |= ProcMaskSpellHealing
	default:
		return
	}

	if eurekaMods == nil {
		panic(`no Eureka! rows are registered: import _ "github.com/wowsims/forever/sim/core/buffs"`)
	}
	mods := eurekaMods(spellID)
	actionID := ActionID{SpellID: spellID}

	aura := character.RegisterAura(Aura{
		Label:    "Eureka!",
		ActionID: actionID,
		Duration: mods.Duration,
	}).AttachSpellMod(SpellModConfig{
		Kind:         SpellMod_PowerCost_Pct,
		ClassFlags:   mods.CostFlags,
		ProcMask:     procMask,
		ResourceType: resourceType,
		FloatValue:   mods.Cost,
	}).AttachSpellMod(SpellModConfig{
		Kind:       SpellMod_DirectDamageDone_Pct,
		ClassFlags: mods.DamageFlags,
		ProcMask:   procMask,
		FloatValue: mods.Damage,
	})
	// A SPELLMOD_DOT row that names no spells reaches none, where a mod with no class flags reaches all.
	if !mods.ChannelFlags.IsZero() {
		aura.AttachSpellMod(SpellModConfig{
			Kind:       SpellMod_DotDamageDone_Pct,
			ClassFlags: mods.ChannelFlags,
			ProcMask:   procMask,
			SpellFlag:  SpellFlagChanneled,
			FloatValue: mods.Channel,
		})
	}

	spell := character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: mods.Cooldown,
			},
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			aura.Activate(sim)
		},

		RelatedSelfBuff: aura,
	})

	character.AddMajorCooldown(MajorCooldown{
		Spell: spell,
		Type:  CooldownTypeDPS,
	})
}

type TouchOfTheGrave struct {
	ProcChance  float64
	ICD         time.Duration
	HealthShare float64 // The drain's share of the undead's max health.
	HealShare   float64 // The heal's share of the damage the drain dealt.
}

var touchOfTheGrave func(auraID int32) TouchOfTheGrave

// The rows sit in the spell store, which imports core, so sim/core/buffs registers their reader from
// its init.
func RegisterTouchOfTheGrave(read func(auraID int32) TouchOfTheGrave) {
	touchOfTheGrave = read
}

// The drain takes no downrank scaling from a low-level trigger and no Shadow modifiers. Cooldown
// check in EV-0022.
func applyTouchOfTheGrave(character *Character) {
	auraID := int32(1260201)
	switch character.Class {
	case proto.Class_ClassWarrior, proto.Class_ClassPaladin, proto.Class_ClassRogue:
		auraID = 1260189
	}

	if touchOfTheGrave == nil {
		panic(`no Touch of the Grave rows are registered: import _ "github.com/wowsims/forever/sim/core/buffs"`)
	}
	rows := touchOfTheGrave(auraID)

	config := SpellConfig{
		ActionID:    ActionID{SpellID: 1260198},
		SpellSchool: SpellSchoolShadow,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagProc | SpellFlagPassiveSpell | SpellFlagIgnoreModifiers | SpellFlagNoSpellMods,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	}
	heal := character.RegisterLeechHeal(config)
	config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
		result := spell.CalcAndDealDamage(sim, target, rows.HealthShare*spell.Unit.MaxHealth(), spell.OutcomeMagicHit)
		heal(sim, rows.HealShare*result.Damage)
	}
	drain := character.RegisterSpell(config)

	character.MakeProcTriggerAura(ProcTrigger{
		Name:       "Touch of the Grave",
		ActionID:   ActionID{SpellID: auraID},
		Callback:   CallbackOnSpellHitDealt,
		ProcMask:   ProcMaskMelee | ProcMaskRanged | ProcMaskSpellDamage,
		Outcome:    OutcomeLanded,
		ProcChance: rows.ProcChance,
		ICD:        rows.ICD,

		RequireDamageComponent: true,

		Handler: func(sim *Simulation, spell *Spell, result *SpellResult) {
			drain.Cast(sim, result.Target)
		},
	})
}
