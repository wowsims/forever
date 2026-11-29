package holy

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/paladin"
)

// Enchant Weapon - Revelation 8217 gives a paladin buff 1323419, whose crit modifier and charge name
// Holy Light by its class flags and not Lay on Hands.
func TestRevelationReachesHolyLight(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Enchant = 8217
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     gear,
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, PlayerOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	pally := sim.Raid.Parties[0].Players[0].GetCharacter()

	buff := pally.GetAuraByID(core.ActionID{SpellID: 1323419})
	if buff == nil {
		t.Fatal("no Revelation buff 1323419 on the paladin")
	}
	holyLight := pally.GetSpell(core.ActionID{SpellID: paladin.HolyLightRankMap.Highest().ID})
	layOnHands := pally.GetSpell(core.ActionID{SpellID: paladin.LayOnHandsRankMap.Highest().ID})
	if holyLight == nil || layOnHands == nil {
		t.Fatal("Holy Light or Lay on Hands is not registered")
	}

	baseCrit := holyLight.HealingCritChance()
	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	if got := holyLight.HealingCritChance(); got <= baseCrit {
		t.Errorf("Holy Light's crit chance is %v with Revelation up and %v without", got, baseCrit)
	}

	// The charge goes as the cast completes, and a proc's handler runs one spell batch window after the
	// heal, so each cast is stepped through to its end and past that window.
	castAndStep := func(spell *core.Spell) {
		for !pally.GCD.IsReady(sim) {
			sim.Step()
		}
		if !spell.Cast(sim, &pally.Unit) {
			t.Fatalf("%s could not be cast", spell.ActionID)
		}
		for at := sim.CurrentTime + spell.CurCast.CastTime; sim.CurrentTime <= at+core.SpellBatchWindow; {
			sim.Step()
		}
	}

	castAndStep(holyLight)
	if buff.IsActive() {
		t.Error("Holy Light did not spend Revelation's charge")
	}

	// Lay on Hands takes all the paladin's mana, so it goes last.
	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	castAndStep(layOnHands)
	if !buff.IsActive() {
		t.Error("Lay on Hands, which the buff's mask does not name, spent its charge")
	}
}

// Heal rolls in EV-0149.
func TestRevelationHearsNeitherLightHeal(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Enchant = 8217
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     gear,
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, PlayerOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{JudgementOfLight: true}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	pally := sim.Raid.Parties[0].Players[0].GetCharacter()

	buff := pally.GetAuraByID(core.ActionID{SpellID: 1323419})
	judgementHeal := pally.GetSpell(core.ActionID{SpellID: buffs.JudgementOfLightMaxRank.HealID})
	sealHeal := pally.GetSpell(core.ActionID{SpellID: paladin.SealOfLightRankMap.Highest().Refs()[0].ID})
	if buff == nil || judgementHeal == nil || sealHeal == nil {
		t.Fatal("the Revelation buff, Judgement of Light's heal or Seal of Light's heal is not registered")
	}

	// A proc's handler runs one spell batch window after the heal.
	procs := func(heal *core.Spell) bool {
		for range 300 {
			heal.SkipCastAndApplyEffects(sim, &pally.Unit)
			for at := sim.CurrentTime; sim.CurrentTime <= at+core.SpellBatchWindow; {
				sim.Step()
			}
			if buff.IsActive() {
				return true
			}
		}
		return false
	}
	if procs(judgementHeal) {
		t.Error("Judgement of Light's heal procced Revelation")
	}
	if procs(sealHeal) {
		t.Error("Seal of Light's heal procced Revelation")
	}
	if !procs(pally.GetSpell(core.ActionID{SpellID: paladin.FlashOfLightRankMap.Highest().ID})) {
		t.Error("Flash of Light procced no Revelation in 300 heals")
	}
}

// Charge use in EV-0149.
func TestRevelationLeavesThePaladinsHealCrits(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Enchant = 8217
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     gear,
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, PlayerOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	pally := sim.Raid.Parties[0].Players[0].GetCharacter()

	buff := pally.GetAuraByID(core.ActionID{SpellID: 1323419})
	refs := paladin.HolyShockRankMap.Highest().Refs()
	damage := pally.GetSpell(core.ActionID{SpellID: refs[0].ID})
	heal := pally.GetSpell(core.ActionID{SpellID: refs[1].ID})
	if buff == nil || damage == nil || heal == nil {
		t.Fatal("the Revelation buff or Holy Shock's damage or heal is not registered")
	}
	target := sim.Encounter.AllTargetUnits[0]

	vigilHeal := pally.GetSpell(core.ActionID{SpellID: 1311596})
	if vigilHeal == nil {
		t.Fatal("Light's Vigil's heal is not registered")
	}

	baseHeal, baseDamage, baseVigil := heal.HealingCritChance(), damage.SpellCritChance(target), vigilHeal.HealingCritChance()
	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	if got := heal.HealingCritChance(); got != baseHeal {
		t.Errorf("Holy Shock's heal crits at %v with Revelation up and %v without", got, baseHeal)
	}
	if got := vigilHeal.HealingCritChance(); got != baseVigil {
		t.Errorf("Light's Vigil's heal crits at %v with Revelation up and %v without", got, baseVigil)
	}
	if got := damage.SpellCritChance(target); got <= baseDamage {
		t.Errorf("Holy Shock's damage crits at %v with Revelation up and %v without", got, baseDamage)
	}

	if !heal.Cast(sim, &pally.Unit) {
		t.Fatal("Holy Shock's heal could not be cast")
	}
	for at := sim.CurrentTime; sim.CurrentTime <= at+core.SpellBatchWindow; {
		sim.Step()
	}
	if buff.IsActive() {
		t.Error("Holy Shock's heal did not use Revelation's charge")
	}
}
