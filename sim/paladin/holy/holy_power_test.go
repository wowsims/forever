package holy

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/paladin"
)

// Holy Power 5/5 adds 50% to the crit bonus, not to the whole crit: a heal crit is
// 1 + 0.5 x 1.5 = 1.75x a normal heal. Forever combat logs put paladin heal crits at 1.75x.
func TestHolyPowerScalesOnlyTheHealCritBonus(t *testing.T) {
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet,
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

	for name, id := range map[string]int32{
		"Holy Light":     paladin.HolyLightRankMap.Highest().ID,
		"Flash of Light": paladin.FlashOfLightRankMap.Highest().ID,
		// The heal is its own spell, registered under the heal spell's id.
		"Holy Shock": paladin.HolyShockRankMap.Highest().Refs()[1].ID,
	} {
		heal := pally.GetSpell(core.ActionID{SpellID: id})
		if heal == nil {
			t.Fatalf("%s is not registered", name)
		}
		if got := heal.CritDamageMultiplier(nil); !core.WithinToleranceFloat64(1.75, got, 1e-9) {
			t.Errorf("%s crits for %vx, want 1.75x", name, got)
		}
	}
}
