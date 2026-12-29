//go:build with_db

package sim

import (
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A spell with Cooldown On Event starts its cooldowns when its buff ends and is refused until then (EV-0346).
func TestCooldownOnEventStartsWhenTheBuffEnds(t *testing.T) {
	// A talent string with one point in the talent at the place in each tree, 0 for none.
	talents := func(places ...int) string {
		trees := make([]string, len(places))
		for i, place := range places {
			if place > 0 {
				trees[i] = strings.Repeat("0", place-1) + "1"
			}
		}
		return strings.Join(trees, "-")
	}
	mage := &proto.Player{Class: proto.Class_ClassMage, Race: proto.Race_RaceTroll, TalentsString: talents(15, 17),
		Spec: &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{ClassOptions: &proto.MageOptions{}}}}}
	rogue := &proto.Player{Class: proto.Class_ClassRogue, Race: proto.Race_RaceHuman, TalentsString: talents(11),
		Spec: &proto.Player_Rogue{Rogue: &proto.Rogue{Options: &proto.Rogue_Options{ClassOptions: &proto.RogueOptions{}}}}}
	cat := &proto.Player{Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
		Spec: &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{Options: &proto.FeralCatDruid_Options{ClassOptions: &proto.DruidOptions{}}}}}
	moonkin := &proto.Player{Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf, TalentsString: talents(0, 0, 12),
		Spec: &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{ClassOptions: &proto.DruidOptions{}}}}}
	shaman := &proto.Player{Class: proto.Class_ClassShaman, Race: proto.Race_RaceOrc, TalentsString: talents(0, 0, 14),
		Spec: &proto.Player_ElementalShaman{ElementalShaman: &proto.ElementalShaman{Options: &proto.ElementalShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}}
	priest := &proto.Player{Class: proto.Class_ClassPriest, Race: proto.Race_RaceUndead, TalentsString: talents(9, 0, 17),
		Spec: &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}}}
	paladin := &proto.Player{Class: proto.Class_ClassPaladin, Race: proto.Race_RaceHuman, TalentsString: talents(7),
		Spec: &proto.Player_HolyPaladin{HolyPaladin: &proto.HolyPaladin{Options: &proto.HolyPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}}}
	warlock := &proto.Player{Class: proto.Class_ClassWarlock, Race: proto.Race_RaceOrc, TalentsString: talents(9),
		Spec: &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.Warlock_Options{ClassOptions: &proto.WarlockOptions{}}}}}

	for _, tc := range []struct {
		name   string
		player *proto.Player
		use    core.ActionID
		buff   int32
	}{
		{"Presence of Mind", mage, core.ActionID{SpellID: 12043}, 12043},
		{"Combustion", mage, core.ActionID{SpellID: 11129}, 11129},
		{"Cold Blood", rogue, core.ActionID{SpellID: 14177}, 14177},
		{"Stealth", rogue, core.ActionID{SpellID: 1787}, 1787},
		{"Prowl", cat, core.ActionID{SpellID: 9913}, 9913},
		{"the druid's Nature's Swiftness", moonkin, core.ActionID{SpellID: 17116}, 17116},
		{"the shaman's Nature's Swiftness", shaman, core.ActionID{SpellID: 16188}, 16188},
		{"Inner Focus", priest, core.ActionID{SpellID: 14751}, 14751},
		{"Shadowform", priest, core.ActionID{SpellID: 15473}, 15473},
		{"Divine Favor", paladin, core.ActionID{SpellID: 20216}, 20216},
		{"Amplify Curse", warlock, core.ActionID{SpellID: 18288}, 18288},
		{"Arcanite Dragonling", warrior(), core.ActionID{ItemID: 16022}, 19804},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.player.Equipment = &proto.EquipmentSpec{Items: trinketItems(tc.use.ItemID)}
			tc.player.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
			sim := core.NewTestSim(core.SinglePlayerRaidProto(tc.player, nil, nil, nil),
				&proto.Encounter{Duration: 300, Targets: []*proto.Target{core.NewDefaultTarget()}})
			character := sim.Raid.Parties[0].Players[0].GetCharacter()
			spell, buff := character.GetSpell(tc.use), character.GetAuraByID(core.ActionID{SpellID: tc.buff})
			if spell == nil || buff == nil {
				t.Fatal("the player lacks the spell or its buff")
			}
			row := spelldata.MustFind(tc.buff)
			sim.CurrentTime = -30 * time.Second
			target := character.CurrentTarget
			if !spell.Cast(sim, target) || !buff.IsActive() {
				t.Fatal("the cast failed or gave no buff")
			}

			sim.CurrentTime += 2 * time.Second
			for _, timer := range []*core.Timer{spell.CD.Timer, spell.SharedCD.Timer} {
				if timer != nil {
					timer.Reset()
				}
			}
			if spell.CanCast(sim, target) {
				t.Error("castable with its buff still up")
			}
			buff.Deactivate(sim)
			if got, want := spell.TimeToReady(sim), max(row.Cooldown(), row.CategoryCooldown()); got != want {
				t.Errorf("ready %v after its buff ended, want %v", got, want)
			}
			if spell.SharedCD.Timer != nil {
				if got := spell.SharedCD.TimeToReady(sim); got != row.CategoryCooldown() {
					t.Errorf("its category is ready %v after its buff ended, want %v", got, row.CategoryCooldown())
				}
			}
			sim.CurrentTime += spell.TimeToReady(sim)
			if !row.HasAttr(dbcenums.ATTR_INDEX_BASE, dbcenums.ATTR_NOT_IN_COMBAT) && !spell.CanCast(sim, target) {
				t.Error("not castable once its cooldown is over")
			}
		})
	}
}
