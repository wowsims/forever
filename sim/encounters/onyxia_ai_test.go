package encounters

import (
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/warrior/dps"
)

func init() {
	dps.RegisterDpsWarrior()
	common.RegisterAllEffects()
}

// A 145 s fight against Onyxia with the warrior tanking her at the fire resistance, ready to step from the pull.
func newOnyxiaSim(fireResistance float64) (*core.Simulation, *OnyxiaAI, *core.Unit) {
	boss := core.GetPresetTargetWithID(onyxiaID).TunedConfig()
	player := &proto.Player{
		Name:            "Warrior",
		Race:            proto.Race_RaceOrc,
		Class:           proto.Class_ClassWarrior,
		Equipment:       &proto.EquipmentSpec{},
		InFrontOfTarget: true,
		Spec:            &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}},
		Rotation:        &proto.APLRotation{},
		BonusStats:      &proto.UnitStats{Stats: stats.Stats{stats.FireResistance: fireResistance}.ToProtoArray()},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 145, Targets: []*proto.Target{boss}},
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Encounter.AllTargets[0].AI.(*OnyxiaAI), &sim.Raid.Parties[0].Players[0].GetCharacter().Unit
}

func TestOnyxiaCleaveNeverCritsOrCrushes(t *testing.T) {
	sim, ai, tank := newOnyxiaSim(0)
	for !sim.Step() {
	}
	metrics := ai.Cleave.SpellMetrics[tank.UnitIndex]
	if metrics.Casts == 0 {
		t.Fatal("Onyxia cast no Cleave")
	}
	if metrics.Crits+metrics.Crushes > 0 {
		t.Errorf("of %d Cleaves, %d crit and %d crushed", metrics.Casts, metrics.Crits, metrics.Crushes)
	}
}

func TestOnyxiaFlameBreathIsResistedInFullOrNotAtAll(t *testing.T) {
	sim, ai, tank := newOnyxiaSim(200)
	for !sim.Step() {
	}
	metrics := ai.Casts[0].spell.SpellMetrics[tank.UnitIndex]
	if metrics.Misses == 0 || metrics.Hits == 0 {
		t.Fatalf("of %d Flame Breaths, %d landed and %d were resisted in full; want both", metrics.Casts, metrics.Hits, metrics.Misses)
	}
	if metrics.ResistedHits > 0 {
		t.Errorf("%d Flame Breaths were resisted in part", metrics.ResistedHits)
	}
}
