package shared

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A bonus whose spells the parse states whole. A spell's modifiers name its class's spells by class
// flags, so on another class they reach nothing.
func ParsedSetBonus(rows ...*spelldata.Spell) core.ApplySetBonus {
	return func(agent core.Agent, setBonusAura *core.Aura) {
		character := agent.GetCharacter()
		for _, row := range rows {
			if IsSetBonusProc(row) {
				attachSetBonusProc(character, setBonusAura, row)
				continue
			}
			var opts []spelldata.ParseOpt
			amountBonus, _ := row.AreaBonus()
			// Count skips a multiplier effect, so it comes only with a factor.
			if area := character.RegisterArea(core.ActionID{SpellID: row.ID}, proto.VersusEffectKind_VersusEffectKindEffect, amountBonus); area != 1 {
				opts = append(opts, spelldata.Count(area))
			}
			spelldata.ParseEffects(character, setBonusAura, row, opts...)
		}
		setBonusAura.ExposeToAPL(rows[0].ID)
	}
}

// A bonus the parse cannot state whose effect the sim does not model, such as a totem's radius or a rule for
// a spell it never casts. Its aura has no effect, and the APL sees it under the spell's id. A bonus whose
// spell parses whole is a ParsedSetBonus, even when it reaches only spells the sim does not cast.
func InertSetBonus(row *spelldata.Spell) core.ApplySetBonus {
	return func(_ core.Agent, setBonusAura *core.Aura) {
		setBonusAura.ExposeToAPL(row.ID)
	}
}

// What a set bonus's or an imbue's proc fires, read off the spell it names.
type firedShape uint8

const (
	firedUnbuilt firedShape = iota
	firedDamage             // damage at once, a spell cast at the proc's target
	firedGain               // mana, rage or energy into the wearer's bar, or a change to one of its category cooldowns
	firedAuras              // auras on the wearer for the spell's duration
)

// A spell whose one effect triggers another spell off its own proc flags.
func IsSetBonusProc(row *spelldata.Spell) bool {
	return len(row.Effects) == 1 && row.Effects[0].Aura == dbcenums.A_PROC_TRIGGER_SPELL && row.FiredSpell() != spelldata.Nil
}

func shapeOfFired(row *spelldata.Spell) firedShape {
	fired := row.FiredSpell()
	switch {
	case fired.ProcDamageEffect() != spelldata.NilEffect && fired.PeriodicDamageEffect() == spelldata.NilEffect:
		return firedDamage
	case fired.EnergizeEffect() != spelldata.NilEffect || fired.CategoryCooldownEffect() != spelldata.NilEffect:
		return firedGain
	case !slices.ContainsFunc(fired.Effects, func(e spelldata.Effect) bool { return !spelldata.AppliesAura(e.Type) }):
		return firedAuras
	}
	return firedUnbuilt
}

// Why a generated set cannot register the spell, or nil where it can. A proc spell of a class family whose
// proc effect names none of the family's spells is refused: the spells its tooltip names are missing from
// that effect's class flags, so its listener would hear every spell (Symbols of Unending Life's 26107
// refunds on finishing moves that miss).
func SetBonusUnsupported(row *spelldata.Spell) []string {
	if !IsSetBonusProc(row) {
		return spelldata.SetBonusUnsupported(row)
	}

	unsupported := spelldata.ItemProcUnsupportedWithRate(row, false, 0, 0)
	if row.ClassFlags.Family != 0 && row.Effects[0].ClassFlags.IsZero() {
		unsupported = append(unsupported, fmt.Sprintf("names class family %d and none of its spells", row.ClassFlags.Family))
	}
	return append(unsupported, attachFiredUnsupported(row)...)
}

// Why attachFired cannot build the spell a proc fires, or nil where it can.
func attachFiredUnsupported(row *spelldata.Spell) []string {
	fired := row.FiredSpell()
	switch shapeOfFired(row) {
	case firedDamage:
		return effectsBesideProc(row)
	case firedGain:
		return FiredSpellUnsupported(row)
	case firedAuras:
		unsupported := append(effectsBesideProc(row), spelldata.ItemAuraUnsupported(fired, false)...)
		if len(spelldata.EffectsOn(fired, spelldata.AuraOnEnemy)) > 0 {
			unsupported = append(unsupported, fmt.Sprintf("%d puts auras on an enemy", fired.ID))
		}
		return unsupported
	}
	return []string{fmt.Sprintf("%d fires %d, which neither deals damage at once, fills a bar, changes a category's cooldown nor only applies auras", row.ID, fired.ID)}
}

// Swing and cast set procs a Windfury Totem hit never rolls (EV-0144).
var setBonusProcsDeafToCountedSwings = map[int32]bool{
	450625: true, // Crusader's Wrath
	450626: true, // The Furious Storm
}

// The proc of a spell IsSetBonusProc names, kept to the set bonus aura. A spell whose tooltip names the cast
// as a trigger and that hears melee swings and spells at procs per minute gets a listener for each. The
// pair shares no cooldown, and no such spell states one.
func attachSetBonusProc(character *core.Character, setBonusAura *core.Aura, row *spelldata.Spell) {
	castsRollTheRate := false
	trigger := spelldata.ProcTrigger(character, row, nil, spelldata.ItemProcChance(row),
		func(_ *core.Character, trigger *core.ProcTrigger) {
			if row.RPPM > 0 && row.ProcHint.Matches(core.ProcHintCastTrigger) &&
				trigger.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) && trigger.ProcMask.Matches(core.ProcMaskSpellDamage) {
				castsRollTheRate = true
				// A spell's cast rolls the rate, so the swing listener hears neither its hit nor a heal's landing.
				trigger.ProcMask &^= core.ProcMaskSpellDamage | core.ProcMaskSpellHealing
			}
			if setBonusProcsDeafToCountedSwings[row.ID] {
				trigger.HearsCountedSwings = false
			}
		})
	if !attachFired(character, &trigger, row) {
		return
	}
	setBonusAura.AttachProcTrigger(trigger)
	if castsRollTheRate {
		setBonusAura.AttachProcTrigger(SpellCastPPMTrigger(character, row, trigger.Handler))
	}
}

// Gives the trigger the handler that runs the spell its row fires. False where the wearer has no bar
// the gain fills.
func attachFired(character *core.Character, trigger *core.ProcTrigger, row *spelldata.Spell) bool {
	fired := row.FiredSpell()
	switch shapeOfFired(row) {
	case firedDamage:
		missile := attachProcDamage(character, trigger, spellDataProcDamageSpell(character, fired, true))
		if channels := channelsFiringLike(fired); len(channels) != 0 {
			aimAtChannelEnemy(character, trigger, missile, channels)
		}
	case firedGain:
		trigger.Handler = FiredSpellHandler(character, trigger.ActionID, row)
	case firedAuras:
		auras := newSpellDataAuras(character, fired, spelldata.AuraConfig(fired), 0)
		callback := trigger.Callback
		trigger.Handler = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			auras.activate(sim, procDamageTarget(character, callback, spell, result))
		}
	default:
		panic(fmt.Sprintf("%d fires %d, which attachFired does not build", row.ID, fired.ID))
	}
	return trigger.Handler != nil
}

// The ids of the channels whose missile shares the spell's class flags: Arcane Missiles for Imbue Striking's.
func channelsFiringLike(fired *spelldata.Spell) []int32 {
	if fired.ClassFlags.IsZero() {
		return nil
	}
	var ids []int32
	for _, row := range spelldata.All() {
		periodic := row.PeriodicEffect()
		if periodic.Aura == dbcenums.A_PERIODIC_TRIGGER_SPELL && periodic.Trigger().ClassFlags.Matches(fired.ClassFlags) {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

// The proc's missile flies at the enemy of the character's last cast of one of the channels, whichever enemy the
// proc rolled on. It casts nothing before the first channel or once that enemy is gone (EV-0356).
func aimAtChannelEnemy(character *core.Character, trigger *core.ProcTrigger, missile *core.Spell, channels []int32) {
	var enemy *core.Unit
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: trigger.Name + " - Channel Enemy",
		OnReset: func(*core.Aura, *core.Simulation) {
			enemy = nil
		},
		// Runs before the channel's own landing, so a proc off the channel's start flies at the new enemy.
		OnApplyEffects: func(_ *core.Aura, _ *core.Simulation, target *core.Unit, spell *core.Spell) {
			if slices.Contains(channels, spell.SpellID) {
				enemy = target
			}
		},
		OnTargetDies: func(_ *core.Aura, _ *core.Simulation, target *core.Unit) {
			if target == enemy {
				enemy = nil
			}
		},
	}))
	// The ICD runs by now. A condition on the trigger would keep a proc with no enemy from starting it (EV-0356).
	trigger.Handler = func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		if enemy != nil && enemy.IsEnabled() {
			missile.Cast(sim, enemy)
		}
	}
}

// A listener for the spell's procs per minute on spell casts. A cast of a damaging or healing spell rolls
// once, and so does any other cast whose spell costs mana. Any other cast never rolls (EV-0144). The
// chance depends on the cast, so Chance(1) leaves core no roll of its own and the condition draws it.
func SpellCastPPMTrigger(character *core.Character, row *spelldata.Spell, handler core.ProcHandler) core.ProcTrigger {
	trigger := spelldata.ProcTrigger(character, row, handler, spelldata.Chance(1))
	trigger.Name = row.Name + " - Cast"
	trigger.Callback = core.CallbackOnCastComplete
	trigger.ProcMask = core.ProcMaskUnknown
	trigger.ProcMaskExclude = core.ProcMaskMeleeOrRanged
	trigger.Outcome = core.OutcomeEmpty
	trigger.RequireDamageDealt = false
	flags := trigger.ProcSpellClassFlags
	trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
		if !spell.ProcMask.Matches(core.ProcMaskSpellDamage|core.ProcMaskSpellHealing) && !costsMana(spell) {
			return false
		}
		return RollCastTimePPM(sim, character, row, flags, spell.CurCast.CastTime)
	}
	return trigger
}

// Whether the spell costs its caster mana before cost modifiers.
func costsMana(spell *core.Spell) bool {
	if spell.Cost == nil || spell.Cost.BaseCost <= 0 {
		return false
	}
	_, ok := spell.Cost.ResourceCostImpl.(*core.ManaCost)
	return ok
}

// Whether a cast that took castTime procs the spell's procs per minute: the rate on that time, at least
// the global cooldown's 1.5 s. The character's proc chance mods for flags raise it.
func RollCastTimePPM(sim *core.Simulation, character *core.Character, row *spelldata.Spell, flags core.ClassFlags, castTime time.Duration) bool {
	chance := core.CastTimePPMChance(float64(row.RPPM), castTime)
	return sim.Proc(character.ModifiedProcChance(flags, chance), row.Name)
}

// A set gen_db registers from the game files, each piece count's bonus parsed from its spells. A set
// written by hand under the same id keeps it off.
func NewParsedItemSet(id int32, name string, slots []proto.ItemSlot, bonuses map[int32][]int32) {
	NewParsedProfessionItemSet(id, name, proto.Profession_ProfessionUnknown, slots, bonuses)
}

// A generated set whose ItemSet row gates the bonuses on a profession (RequiredSkill).
func NewParsedProfessionItemSet(id int32, name string, profession proto.Profession, slots []proto.ItemSlot, bonuses map[int32][]int32) {
	if slices.ContainsFunc(core.ItemSets(), func(set *core.ItemSet) bool { return set.ID == id }) {
		return
	}

	set := core.ItemSet{ID: id, Name: name, Slots: slots, RequiredProfession: profession, Bonuses: map[int32]core.ApplySetBonus{}}
	for pieces, spellIDs := range bonuses {
		set.Bonuses[pieces] = ParsedSetBonus(core.MapSlice(spellIDs, spelldata.MustFind)...)
	}
	core.NewItemSet(set)
}

// The eight armor slots of a crafted or dungeon set.
var EightPieceSlots = []proto.ItemSlot{
	proto.ItemSlot_ItemSlotHead,
	proto.ItemSlot_ItemSlotShoulder,
	proto.ItemSlot_ItemSlotChest,
	proto.ItemSlot_ItemSlotWrist,
	proto.ItemSlot_ItemSlotHands,
	proto.ItemSlot_ItemSlotWaist,
	proto.ItemSlot_ItemSlotLegs,
	proto.ItemSlot_ItemSlotFeet,
}

// Head, shoulder, chest, hands, legs and feet.
var SixPieceSlots = []proto.ItemSlot{
	proto.ItemSlot_ItemSlotHead,
	proto.ItemSlot_ItemSlotShoulder,
	proto.ItemSlot_ItemSlotChest,
	proto.ItemSlot_ItemSlotHands,
	proto.ItemSlot_ItemSlotLegs,
	proto.ItemSlot_ItemSlotFeet,
}

// Head, shoulder, chest, legs and feet.
var FivePieceSlots = []proto.ItemSlot{
	proto.ItemSlot_ItemSlotHead,
	proto.ItemSlot_ItemSlotShoulder,
	proto.ItemSlot_ItemSlotChest,
	proto.ItemSlot_ItemSlotLegs,
	proto.ItemSlot_ItemSlotFeet,
}

// An Ahn'Qiraj class set of a cloak, a ring and a weapon.
var CloakRingWeaponSlots = []proto.ItemSlot{
	proto.ItemSlot_ItemSlotBack,
	proto.ItemSlot_ItemSlotFinger1,
	proto.ItemSlot_ItemSlotFinger2,
	proto.ItemSlot_ItemSlotMainHand,
}

// A Naxxramas tier 3 set: the eight armor pieces and the ring, all worn only by the set's class.
var TierThreeSlots = slices.Concat(EightPieceSlots, []proto.ItemSlot{proto.ItemSlot_ItemSlotFinger1, proto.ItemSlot_ItemSlotFinger2})
