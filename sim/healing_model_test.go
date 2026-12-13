package sim

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

// The healing model's Inspiration reaches a spec that is no tank spec, which takes the model from the Sim settings,
// and only when the model states an uptime.
func TestHealingModelInspirationReachesAnySpec(t *testing.T) {
	inspiration := core.ActionID{SpellID: 14893}
	for _, uptime := range []float64{0, 0.25} {
		player := core.WithSpec(&proto.Player{
			Class:        proto.Class_ClassShaman,
			Race:         proto.Race_RaceOrc,
			Equipment:    &proto.EquipmentSpec{},
			HealingModel: &proto.HealingModel{Hps: 500, CadenceSeconds: 1, InspirationUptime: uptime},
		}, &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
			Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}},
		}})
		raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
		raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       raid,
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())

		registered := sim.Raid.Parties[0].Players[0].GetCharacter().GetAuraByID(inspiration) != nil
		if registered != (uptime > 0) {
			t.Errorf("Inspiration at %v uptime: registered %v, want %v", uptime, registered, uptime > 0)
		}
	}
}
