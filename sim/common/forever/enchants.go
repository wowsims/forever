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
)

// Revelation's buff per class. No warrior or rogue gains one in the logs (EV-0149).
// TODO: Verify in game that warriors and rogues get no buff; EV-0149 has too few wearers to settle it.
var revelationBuffs = map[proto.Class]int32{
	proto.Class_ClassMage:    1248808,
	proto.Class_ClassPriest:  1323377,
	proto.Class_ClassWarlock: 1323392,
	proto.Class_ClassDruid:   1323400,
	proto.Class_ClassHunter:  1323410,
	proto.Class_ClassShaman:  1323418,
	proto.Class_ClassPaladin: 1323419,
}

// Charge spenders in EV-0149.
var revelationDirectHits = map[proto.Class]core.ClassFlags{
	proto.Class_ClassMage:    {Family: 3, Mask: [4]uint32{0x400001, 0x1000}}, // Fireball, Pyroblast, Frostfire Bolt
	proto.Class_ClassWarlock: {Family: 5, Mask: [4]uint32{0x4}},              // Immolate
	proto.Class_ClassDruid:   {Family: 7, Mask: [4]uint32{0x42}},             // Moonfire, Regrowth
	proto.Class_ClassShaman:  {Family: 11, Mask: [4]uint32{0x10000000}},      // Flame Shock
}

// Heals that never roll Revelation's chance: Judgement of Light's and Seal of Light's at each rank
// (EV-0149), and Vampiric Embrace's party heal 15290.
var revelationSkippedHeals = []int32{20267, 20341, 20342, 20343, 20167, 20333, 20334, 20340, 15290}

// Charge use in EV-0149.
var revelationPenanceHeal = core.ClassFlags{Family: 6, Mask: [4]uint32{0, 0x10000}}

// Heals the class's buff names that use the charge and take no crit from it (EV-0149).
var revelationUncrittedHeals = map[proto.Class]core.ClassFlags{
	proto.Class_ClassPaladin: {Family: 10, Mask: [4]uint32{0, 0x10000, 0, 0x4000000}}, // Holy Shock's and Light's Vigil's heals
}

// The buff spell with the given class flags added to the spells its crit modifier names, which are
// the spells its charge is used by.
func revelationSpentBy(row *spelldata.Spell, flags core.ClassFlags) *spelldata.Spell {
	widened := *row
	widened.Effects = slices.Clone(row.Effects)
	for i := range widened.Effects {
		if effect := &widened.Effects[i]; effect.Aura == dbcenums.A_ADD_FLAT_MODIFIER && !effect.ClassFlags.IsZero() {
			for word := range effect.ClassFlags.Mask {
				effect.ClassFlags.Mask[word] |= flags.Mask[word]
			}
		}
	}
	return &widened
}

func init() {

	// Enchant Weapon - Fiery Weapon
	// EffectID: 803, Proc SpellID: 13897
	// Permanently enchant a melee weapon to often strike for 40 additional fire damage.
	// https://www.wowhead.com/forever/spell=13898
	// PPM measurement in EV-0130.
	shared.NewSpellDataDamageProc(shared.SpellDataProc{
		Name:           "Enchant Weapon - Fiery Weapon",
		EnchantID:      803,
		TriggerSpellID: 13897,
		BuffSpellID:    13897,
		IsWeaponProc:   true,
	}, nil)

	// Enchant Weapon - Lifestealing
	// EffectID: 1898, Proc SpellID: 20004
	// Permanently enchant a melee weapon to often steal life from the enemy and give it to the wielder.
	// https://www.wowhead.com/forever/spell=20032
	// Observed PPM in EV-0228.
	shared.NewSpellDataDamageProc(shared.SpellDataProc{
		Name:           "Enchant Weapon - Lifestealing",
		EnchantID:      1898,
		TriggerSpellID: 20004,
		BuffSpellID:    20004,
		IsWeaponProc:   true,
	}, nil)

	// Enchant Weapon - Demonslaying
	// EffectID: 912, Proc SpellID: 13907
	// Permanently enchant a melee weapon to have a chance of stunning and doing heavy damage to demons.
	// https://www.wowhead.com/forever/spell=13915
	// Observed PPM in EV-0277.
	shared.NewSpellDataDamageProc(shared.SpellDataProc{
		Name:           "Enchant Weapon - Demonslaying",
		EnchantID:      912,
		TriggerSpellID: 13907,
		BuffSpellID:    13907,
		IsWeaponProc:   true,
	}, nil)

	// Enchant Weapon - Icy Chill
	// EffectID: 1894, Proc SpellID: 20005
	// Permanently enchant a melee weapon to often chill the target reducing their movement and attack speed.
	// https://www.wowhead.com/forever/spell=20029
	// Observed PPM in EV-0250.
	shared.NewSpellDataDebuffProc(shared.SpellDataProc{
		Name:           "Enchant Weapon - Icy Chill",
		EnchantID:      1894,
		TriggerSpellID: 20005,
		IsWeaponProc:   true,
	}, nil)

	// Enchant Weapon - Insight
	// https://www.wowhead.com/forever/spell=1248757
	// A chance to grant Insight when you cast a spell, increasing Spirit by 100% for 10s.
	// What rolls it in R-0051. Each spell rolls once a moment, however many targets it reaches, and two
	// spells in one moment roll once each (EV-0229).
	shared.EnchantProcTriggerExtras[8216] = func(character *core.Character, trigger *core.ProcTrigger) {
		trigger.Callback |= core.CallbackOnCastComplete
		trigger.ProcMask = core.ProcMaskUnknown // a buff's cast carries no mask; the condition picks
		trigger.SpellFlagsExclude |= core.SpellFlagNotCastByWearer
		castShares, hitShares := map[*core.Spell]float64{}, map[*core.Spell]float64{} // each depends on the spell alone
		rolledAt := map[*core.Spell]time.Duration{}
		character.RegisterResetEffect(func(_ *core.Simulation) { clear(rolledAt) })
		trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
			if at, rolled := rolledAt[spell]; rolled && at == sim.CurrentTime || result != nil && !result.Landed() {
				return false
			}
			shares, share := castShares, insightCastShare
			if result != nil {
				shares, share = hitShares, insightHitShare
			}
			chance, known := shares[spell]
			if !known {
				chance = share(character, spell)
				shares[spell] = chance
			}
			if chance <= 0 {
				return false
			}
			rolledAt[spell] = sim.CurrentTime
			return chance >= 1 || sim.Proc(chance, "Insight Level Share")
		}
	}

	// Enchant Weapon - Revelation
	// EffectID: 8217, Proc SpellID: 1248806
	// The proc spell names no buff: each class with spells to crit has a Revelation of its own, and the
	// wearer gets its class's, with that spell's class flags and charge. No rate in game files. The
	// enchant's effect entry carries the chance.
	core.NewEnchantEffect(8217, func(agent core.Agent) {
		character := agent.GetCharacter()
		buffID, ok := revelationBuffs[character.Class]
		if !ok {
			return
		}

		row := spelldata.MustFind(buffID)
		buff := spelldata.RegisterBuff(character, row)
		character.ItemSwap.RegisterWeaponEnchantBuff(buff, 8217)
		crit := row.Effect(dbcenums.A_ADD_FLAT_MODIFIER, int32(dbcenums.SPELLMOD_CRITICAL_CHANCE)).BaseValue()
		if heals, ok := revelationUncrittedHeals[character.Class]; ok {
			buff.AttachSpellMod(core.SpellModConfig{Kind: core.SpellMod_BonusCrit_Percent, FloatValue: -crit, ClassFlags: heals})
		}

		// Charge use in EV-0028, EV-0149.
		// TODO: A charge gained during Volley or Penance's heal is used as the channel ends (R-0048).
		isAttack := func(spell *core.Spell) bool {
			return spell.DefenseType == core.DefenseTypeMelee || spell.DefenseType == core.DefenseTypeRanged
		}
		spends := row
		direct, critsDirectHits := revelationDirectHits[character.Class]
		if critsDirectHits {
			spends = revelationSpentBy(row, direct)
		}
		spender := spelldata.AttachChargeSpender(character, buff, spends, "Revelation Charge",
			func(_ *core.Character, trigger *core.ProcTrigger) {
				trigger.ProcMask = core.ProcMaskUnknown
				trigger.Callback = core.CallbackOnCastComplete
				trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
					return !isAttack(spell) && !(spell.Flags.Matches(core.SpellFlagChanneled) && character.IsChanneling())
				}
			})

		spendCharge := func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.RemoveStack(sim)
		}

		// Channel crit ticks in EV-0149.
		firstTickHit, resetFirstTickHit := core.OncePerCast()
		character.RegisterResetEffect(func(_ *core.Simulation) { resetFirstTickHit() })
		buff.AttachProcTriggerCallback(&character.Unit, core.ProcTrigger{
			Name:               "Revelation Charge - Channel Tick",
			Callback:           core.CallbackOnSpellHitDealt | core.CallbackOnHealDealt,
			ClassFlags:         spender.ClassFlags,
			CanProcFromProcs:   true,
			Outcome:            core.OutcomeCrit,
			RequireDamageDealt: true,
			ExtraCondition: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
				channel := character.ChanneledDot
				return channel != nil && channel.Spell.MatchesFlags(spender.ClassFlags) &&
					!spell.Flags.Matches(core.SpellFlagChanneled) && !isAttack(spell) &&
					!spell.MatchesFlags(revelationPenanceHeal) && firstTickHit(sim, spell)
			},
			Handler: spendCharge,
		})

		// Periodic channel ticks in EV-0149.
		buff.AttachProcTriggerCallback(&character.Unit, core.ProcTrigger{
			Name:       "Revelation Charge - Periodic Channel Tick",
			Callback:   core.CallbackOnPeriodicDamageDealt | core.CallbackOnPeriodicHealDealt,
			ClassFlags: spender.ClassFlags,
			Outcome:    core.OutcomeCrit,
			ExtraCondition: func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
				channel := character.ChanneledDot
				return channel != nil && channel.Spell == spell
			},
			Handler: spendCharge,
		})

		// The direct hit of a spell in revelationDirectHits crits for the one cast that uses the charge.
		if critsDirectHits {
			var critting *core.Spell
			stopCritting := func() {
				if critting != nil {
					critting.BonusCritPercent -= crit
					critting = nil
				}
			}
			buff.OnApplyEffects = func(_ *core.Aura, _ *core.Simulation, _ *core.Unit, spell *core.Spell) {
				if spell.Unit != &character.Unit || !spell.MatchesFlags(direct) || spell.Flags.Matches(core.SpellFlagProc) {
					return
				}
				stopCritting()
				if buff.GetStacks() > 0 {
					critting = spell
					spell.BonusCritPercent += crit
				}
			}
			buff.ApplyOnExpire(func(_ *core.Aura, _ *core.Simulation) { stopCritting() })
		}

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1248806), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.Activate(sim)
			buff.SetStacks(sim, buff.MaxStacks)
		}, spelldata.Chance(enchantProcChance(8217, 1248806))) // TODO: Model how the chance falls with the wearer's crit from gear and intellect (EV-0149).
		trigger.Name = "Enchant Weapon - Revelation"
		trigger.Outcome = core.OutcomeLanded
		trigger.RequireDamageDealt = true
		// Level share in EV-0149.
		// A spell the store has no row for, such as an item's spell registered under its item id, reads
		// level 0 and keeps no share of the chance.
		// TODO: Read an item spell's own row, so one near the wearer's level rolls.
		// TODO: A hunter's trap rolls nothing in the logs and rolls here (EV-0149).
		// Hit event rolls in EV-0149. The roll is keyed by spell, not by spell id, because the sim registers
		// Lightning Overload's copy under its bolt's id.
		shares := map[*core.Spell]float64{}
		var lastSpell *core.Spell
		var lastAt time.Duration
		character.RegisterResetEffect(func(_ *core.Simulation) { lastSpell = nil })
		trigger.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
			if isAttack(spell) {
				return false
			}
			first := spell != lastSpell || sim.CurrentTime != lastAt
			lastSpell, lastAt = spell, sim.CurrentTime
			// A landing while the buff is up rolls too and refreshes it.
			if !first || result.DidCrit() {
				return false
			}
			share, ok := shares[spell]
			if !ok {
				if row := spelldata.Find(spell.SpellID); !row.NoSpellLevels && !slices.Contains(revelationSkippedHeals, spell.SpellID) {
					share = core.SpellLevelShare(character.Level, int32(row.SpellLevel))
				}
				shares[spell] = share
			}
			return share >= 1 || (share > 0 && sim.Proc(share, "Revelation Level Share"))
		}
		character.ItemSwap.RegisterEnchantProc(8217, character.MakeProcTriggerAura(trigger))
	})

	// Each run speed enchant and the spell that states its speed.
	movementSpeedEnchants := []struct{ enchantID, spellID int32 }{
		{911, 13889},    // Enchant Boots - Minor Speed
		{8737, 1328947}, // Enchant Boots - Speed
	}

	for _, e := range movementSpeedEnchants {
		core.NewEnchantEffect(e.enchantID, func(agent core.Agent) {
			character := agent.GetCharacter()
			// The game files state the run speed as A_MOD_INCREASE_SPEED, and only the highest of those
			// counts, so it bids in the active category.
			aura := core.MakePermanent(character.GetOrRegisterAura(core.Aura{
				Label:    core.GetEnchantByEffectID(e.enchantID).Name,
				ActionID: core.ActionID{SpellID: e.spellID},
			}))
			aura.NewActiveMovementSpeedEffect(spelldata.MustFind(e.spellID).EffectN(1).Percent())

			character.ItemSwap.RegisterEnchantProc(e.enchantID, aura)
		})
	}
}

// The chance per hit the enchant's effect entry carries for the spell.
func enchantProcChance(effectID int32, spellID int32) float64 {
	for _, effect := range core.GetEnchantByEffectID(effectID).EnchantEffects {
		if effect.BuffId == spellID && effect.GetProc().GetProcChance() > 0 {
			return effect.GetProc().GetProcChance()
		}
	}
	panic(fmt.Sprintf("enchant %d states no proc chance for spell %d", effectID, spellID))
}

// The share of Insight's chance the wearer's cast of the spell rolls. Cast rule in EV-0161.
func insightCastShare(character *core.Character, spell *core.Spell) float64 {
	if spell.ActionID.ItemID != 0 {
		return insightLevelShare(character, insightUseRow(spell.ActionID.ItemID))
	}
	if spell.Flags.Matches(core.SpellFlagProc) || spell.DefenseType == core.DefenseTypeMelee ||
		spell.DefenseType == core.DefenseTypeRanged || spell.ProcMask.Matches(core.ProcMaskWhiteHit) ||
		spell.SpellSchool == core.SpellSchoolPhysical {
		return 0
	}
	return insightLevelShare(character, spelldata.Find(spell.ActionID.SpellID))
}

// The spell an item's or a consumable's use casts, whatever its school: the use rolls at that spell's
// level share (EV-0161).
func insightUseRow(itemID int32) *spelldata.Spell {
	effects := core.GetConsumableByID(itemID).ItemEffects
	if item := core.GetItemByID(itemID); item != nil {
		effects = item.ItemEffects
	}
	for _, effect := range effects {
		if effect.GetOnUse() != nil {
			return spelldata.Find(effect.BuffId)
		}
	}
	return spelldata.Nil
}

// The share of Insight's chance a hit or heal of the spell rolls. Hit rule in EV-0161.
func insightHitShare(character *core.Character, spell *core.Spell) float64 {
	proc := spell.Flags.Matches(core.SpellFlagProc)
	setOff := proc && spell.ProcMask.Matches(core.ProcMaskSpellDamage|core.ProcMaskSpellHealing)
	strike := !proc && spell.DefenseType == core.DefenseTypeMelee
	if !setOff && !strike || spell.SpellSchool == core.SpellSchoolPhysical {
		return 0
	}
	return insightLevelShare(character, spelldata.Find(spell.ActionID.SpellID))
}

// The spell level's share of Insight's chance: level ramp in EV-0149. A spell with no level, a buff of ten
// minutes or more and the spells named below roll none (EV-0161).
func insightLevelShare(character *core.Character, row *spelldata.Spell) float64 {
	if row.NoSpellLevels || insightRollsNone[row.Name] || row.Duration() >= 10*time.Minute {
		return 0
	}
	return core.SpellLevelShare(character.Level, int32(row.SpellLevel))
}

// Spells the rule gives a roll that roll none or next to none: Life Tap reads 9% where a damage spell reads about
// 35% (EV-0229), the others none (EV-0161).
var insightRollsNone = map[string]bool{"Life Tap": true, "Shadowguard": true, "Prayer Beads Blessing": true}
