package holy

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/paladin"
)

// A Holy paladin with the standard talents in the gear.
func holyPaladin(gear *proto.EquipmentSpec, debuffs *proto.Debuffs) (*core.Simulation, *core.Character) {
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     gear,
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, PlayerOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// The same wearing Enchant Weapon - Revelation 8217, with its class's buff 1323419.
func revelationPaladin(t *testing.T, debuffs *proto.Debuffs) (*core.Simulation, *core.Character, *core.Aura) {
	t.Helper()
	gear := core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Enchant = 8217
	sim, pally := holyPaladin(gear, debuffs)
	buff := pally.GetAuraByID(core.ActionID{SpellID: 1323419})
	if buff == nil {
		t.Fatal("no Revelation buff 1323419 on the paladin")
	}
	return sim, pally, buff
}

// A proc's handler runs one spell batch window after the hit. The step queues a wake of its own just past
// that window, since nothing else may keep the clock moving.
func stepPastBatch(sim *core.Simulation, from time.Duration) {
	end := from + core.SpellBatchWindow
	sim.AddPendingAction(&core.PendingAction{NextActionAt: end + 1, OnAction: func(*core.Simulation) {}})
	for sim.CurrentTime <= end && !sim.Step() {
	}
}

// The buff's crit modifier and charge name Holy Light by its class flags and not Lay on Hands.
func TestRevelationReachesHolyLight(t *testing.T) {
	sim, pally, buff := revelationPaladin(t, &proto.Debuffs{})
	holyLight := pally.GetSpell(core.ActionID{SpellID: paladin.HolyLightRankMap.Highest().ID})
	layOnHands := pally.GetSpell(core.ActionID{SpellID: paladin.LayOnHandsRankMap.Highest().ID})
	if holyLight == nil || layOnHands == nil {
		t.Fatal("Holy Light or Lay on Hands is not registered")
	}

	baseCrit := holyLight.HealingCritChance(&pally.Unit)
	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	if got := holyLight.HealingCritChance(&pally.Unit); got <= baseCrit {
		t.Errorf("Holy Light's crit chance is %v with Revelation up and %v without", got, baseCrit)
	}

	// The charge goes as the cast completes, so each cast is stepped through to its end.
	castAndStep := func(spell *core.Spell) {
		for !pally.GCD.IsReady(sim) {
			sim.Step()
		}
		if !spell.Cast(sim, &pally.Unit) {
			t.Fatalf("%s could not be cast", spell.ActionID)
		}
		stepPastBatch(sim, sim.CurrentTime+spell.CurCast.CastTime)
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
	sim, pally, buff := revelationPaladin(t, &proto.Debuffs{JudgementOfLight: true})
	judgementHeal := pally.GetSpell(core.ActionID{SpellID: buffs.JudgementOfLightMaxRank.HealID})
	sealHeal := pally.GetSpell(core.ActionID{SpellID: paladin.SealOfLightRankMap.Highest().Refs()[0].ID})
	flashOfLight := pally.GetSpell(core.ActionID{SpellID: paladin.FlashOfLightRankMap.Highest().ID})
	if judgementHeal == nil || sealHeal == nil || flashOfLight == nil {
		t.Fatal("Judgement of Light's heal, Seal of Light's heal or Flash of Light is not registered")
	}

	procs := func(heal *core.Spell) bool {
		for range 300 {
			heal.SkipCastAndApplyEffects(sim, &pally.Unit)
			stepPastBatch(sim, sim.CurrentTime)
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
	if !procs(flashOfLight) {
		t.Error("Flash of Light procced no Revelation in 300 heals")
	}
}

// Charge use in EV-0149.
func TestRevelationLeavesThePaladinsHealCrits(t *testing.T) {
	sim, pally, buff := revelationPaladin(t, &proto.Debuffs{})
	refs := paladin.HolyShockRankMap.Highest().Refs()
	damage := pally.GetSpell(core.ActionID{SpellID: refs[0].ID})
	heal := pally.GetSpell(core.ActionID{SpellID: refs[1].ID})
	vigilHeal := pally.GetSpell(core.ActionID{SpellID: 1311596})
	if damage == nil || heal == nil || vigilHeal == nil {
		t.Fatal("Holy Shock's damage or heal or Light's Vigil's heal is not registered")
	}
	target, self := sim.Encounter.AllTargetUnits[0], &pally.Unit

	baseHeal, baseDamage, baseVigil := heal.HealingCritChance(self), damage.SpellCritChance(target), vigilHeal.HealingCritChance(self)
	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	if got := heal.HealingCritChance(self); got != baseHeal {
		t.Errorf("Holy Shock's heal crits at %v with Revelation up and %v without", got, baseHeal)
	}
	if got := vigilHeal.HealingCritChance(self); got != baseVigil {
		t.Errorf("Light's Vigil's heal crits at %v with Revelation up and %v without", got, baseVigil)
	}
	if got := damage.SpellCritChance(target); got <= baseDamage {
		t.Errorf("Holy Shock's damage crits at %v with Revelation up and %v without", got, baseDamage)
	}

	if !heal.Cast(sim, &pally.Unit) {
		t.Fatal("Holy Shock's heal could not be cast")
	}
	stepPastBatch(sim, sim.CurrentTime)
	if buff.IsActive() {
		t.Error("Holy Shock's heal did not use Revelation's charge")
	}
}
