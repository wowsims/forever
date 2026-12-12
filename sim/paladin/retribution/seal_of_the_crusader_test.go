//go:build with_db

package retribution

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/paladin"
)

// Seal of the Crusader moves the weapon speed a rate on the weapon's speed reads by the factor its
// swings speed up, and gives it back when the seal drops.
func TestSealOfTheCrusaderMovesTheWeaponSpeed(t *testing.T) {
	player := &proto.Player{
		Name:          "Seal of the Crusader",
		Race:          proto.Race_RaceHuman,
		Class:         proto.Class_ClassPaladin,
		Equipment:     core.GetGearSet("../../../ui/specs/paladin/retribution/gear_sets", "default").GearSet,
		TalentsString: UnsealedWrathTalents,
		Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
			Options: &proto.RetributionPaladin_Options{ClassOptions: &proto.PaladinOptions{}},
		}},
		Rotation: core.GetAplRotation("../../../ui/specs/paladin/retribution/apls", "default").Rotation,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	pal := sim.Raid.Parties[0].Players[0].(paladin.PaladinAgent).GetPaladin()

	seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfTheCrusaderRankMap.Highest().ID})
	if seal == nil {
		t.Fatal("Seal of the Crusader is not registered")
	}
	speed := spelldata.MustFind(seal.ActionID.SpellID).EffectN(2)
	if speed.Aura != dbcenums.A_MOD_ATTACKSPEED {
		t.Fatalf("effect 2 of the seal is %v, want A_MOD_ATTACKSPEED", speed.Aura)
	}
	want := 1 + speed.Percent()

	meleeBefore := pal.PseudoStats.MeleeSpeedMultiplier
	if !seal.Cast(sim, pal.CurrentTarget) {
		t.Fatal("Seal of the Crusader did not cast")
	}
	if got := pal.PseudoStats.WeaponSpeedMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("under the seal the weapon speed multiplier is %v, want the row's %v", got, want)
	}
	if got := pal.PseudoStats.MeleeSpeedMultiplier / meleeBefore; math.Abs(got-want) > 1e-9 {
		t.Errorf("under the seal the swings speed up by %v, want the row's %v", got, want)
	}

	pal.GetAuraByID(seal.ActionID).Deactivate(sim)
	if got := pal.PseudoStats.WeaponSpeedMultiplier; math.Abs(got-1) > 1e-9 {
		t.Errorf("after the seal drops the weapon speed multiplier is %v, want 1", got)
	}
}

// Under Seal of the Crusader, Holy Strike's weapon damage falls by the seal's speed factor, the
// weapon's own damage and its attack power share alike, and the flat part stays whole.
func TestHolyStrikeUnderSealOfTheCrusaderCutsTheWeaponDamage(t *testing.T) {
	sealID := core.ActionID{SpellID: paladin.SealOfTheCrusaderRankMap.Highest().ID}
	speed := 1 + spelldata.MustFind(sealID.SpellID).Effect(dbcenums.A_MOD_ATTACKSPEED, 0).Percent()

	// The seal's own attack power is added by hand without the seal, so both runs strike with the same.
	var sealAttackPower float64
	run := func(sealed bool, extraAttackPower, extraWeaponDamage float64) (damage, landed float64) {
		return twentyCasts(t, spellWithMask(paladin.SpellMaskHolyStrike), func(sim *core.Simulation, character *core.Character, _ *core.Spell) {
			if sealed {
				before := character.GetStat(stats.AttackPower)
				character.GetAuraByID(sealID).Activate(sim)
				sealAttackPower = character.GetStat(stats.AttackPower) - before
			} else {
				character.AddStatDynamic(sim, stats.AttackPower, sealAttackPower)
			}
			character.AddStatDynamic(sim, stats.AttackPower, extraAttackPower)
			mainHand := character.AutoAttacks.MH()
			mainHand.BaseDamageMin += extraWeaponDamage
			mainHand.BaseDamageMax += extraWeaponDamage
		})
	}

	sealed, landed := run(true, 0, 0)
	unsealed, landedUnsealed := run(false, 0, 0)
	if sealAttackPower == 0 {
		t.Fatal("the seal added no attack power")
	}
	if landed == 0 || landed != landedUnsealed {
		t.Fatalf("the casts landed %v and %v, want the same on the same seed", landedUnsealed, landed)
	}

	slope := func(attackPower, weaponDamage float64) float64 {
		sealedRaised, _ := run(true, attackPower, weaponDamage)
		unsealedRaised, _ := run(false, attackPower, weaponDamage)
		return (sealedRaised - sealed) / (unsealedRaised - unsealed)
	}
	if got, want := slope(1400, 0), 1/speed; math.Abs(got-want) > 1e-6 {
		t.Errorf("under the seal attack power adds %v of its damage without, want %v", got, want)
	}
	if got, want := slope(0, 100), 1/speed; math.Abs(got-want) > 1e-6 {
		t.Errorf("under the seal the weapon's damage adds %v of its damage without, want %v", got, want)
	}
	if ratio := sealed / unsealed; ratio <= 1/speed+0.01 || ratio >= 1 {
		t.Errorf("under the seal the strike deals %v of its damage without, want above %v and below 1", ratio, 1/speed+0.01)
	}
}
