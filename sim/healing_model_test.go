package sim

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

var healingModelInspiration = core.ActionID{SpellID: 14893}

// The player tanks the boss with the given healing model.
func tankWithModel(player *proto.Player, model *proto.HealingModel) *core.Character {
	player.HealingModel = model
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	return sim.Raid.Parties[0].Players[0].GetCharacter()
}

// The healing model's Inspiration reaches a spec that is no tank spec, which takes the model from the Sim settings,
// and only when the model states an uptime.
func TestHealingModelInspirationReachesAnySpec(t *testing.T) {
	for _, uptime := range []float64{0, 0.25} {
		char := tankWithModel(core.WithSpec(&proto.Player{
			Class:     proto.Class_ClassShaman,
			Race:      proto.Race_RaceOrc,
			Equipment: &proto.EquipmentSpec{},
		}, &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
			Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}},
		}}), &proto.HealingModel{Hps: 500, CadenceSeconds: 1, InspirationUptime: uptime})

		registered := char.GetAuraByID(healingModelInspiration) != nil
		if registered != (uptime > 0) {
			t.Errorf("Inspiration at %v uptime: registered %v, want %v", uptime, registered, uptime > 0)
		}
	}
}

// A priest with the Inspiration talent keeps the talent's proc aura, which stands the whole fight, beside the
// model's Inspiration.
func TestHealingModelInspirationLeavesThePriestTalentAlone(t *testing.T) {
	char := tankWithModel(core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPriest,
		Race:          proto.Race_RaceHuman,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: "-00000003",
	}, &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{
		Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
	}}), &proto.HealingModel{Hps: 500, CadenceSeconds: 1, InspirationUptime: 0.25})

	if char.GetAuraByID(healingModelInspiration) == nil {
		t.Fatal("the healing model's Inspiration is not registered")
	}
	if talent := char.GetAura("Inspiration"); talent == nil || talent.Duration != core.NeverExpires {
		t.Errorf("the Inspiration talent's proc aura is %v, want one that never expires", talent)
	}
}
