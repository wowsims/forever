package encounters

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleproto "google.golang.org/protobuf/proto"
)

// A 145 s fight against Onyxia with the warrior tanking her, ready to step from the pull.
func newOnyxiaSim() (*core.Simulation, *OnyxiaAI, *core.Unit) {
	boss := googleproto.Clone(core.GetPresetTargetWithID(onyxiaID).Config).(*proto.Target)
	player := &proto.Player{
		Name:            "Warrior",
		Race:            proto.Race_RaceOrc,
		Class:           proto.Class_ClassWarrior,
		Equipment:       &proto.EquipmentSpec{},
		InFrontOfTarget: true,
		Spec:            &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}},
		Rotation:        &proto.APLRotation{},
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
	sim, ai, tank := newOnyxiaSim()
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

func TestOnyxiaHoldsHerSwingWhileCasting(t *testing.T) {
	sim, ai, tank := newOnyxiaSim()
	boss := &ai.Target.Unit
	swings := func() int32 {
		return boss.AutoAttacks.MHAuto().SpellMetrics[tank.UnitIndex].Casts + ai.Cleave.SpellMetrics[tank.UnitIndex].Casts
	}
	casts := int32(0)
	for done := false; !done; {
		castEnd, before := boss.Hardcast.Expires, swings()
		done = sim.Step()
		if swings() > before && sim.CurrentTime < castEnd {
			t.Errorf("a swing landed at %s, before her cast ends at %s", sim.CurrentTime, castEnd)
		}
	}
	for _, cast := range ai.Casts {
		casts += cast.spell.SpellMetrics[tank.UnitIndex].Casts
	}
	if casts == 0 {
		t.Fatal("Onyxia cast no hardcast")
	}
}
