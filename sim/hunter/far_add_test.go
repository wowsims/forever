package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

// The hunter stands in melee of the boss and switches to a far add after each main-hand swing, and back once the next one
// is ready.
func TestHunterShootsAFarAddBetweenSwingsAtTheBoss(t *testing.T) {
	target := func(index int32) *proto.UnitReference {
		return &proto.UnitReference{Type: proto.UnitReference_Target, Index: index}
	}
	ready := &proto.APLValue{Value: &proto.APLValue_AutoTimeToNext{AutoTimeToNext: &proto.APLValueAutoTimeToNext{AutoType: proto.APLValueAutoAttackType_MainHandAuto}}}
	switchTo := func(index int32, op proto.APLValueCompare_ComparisonOperator) *proto.APLListItem {
		return &proto.APLListItem{Action: &proto.APLAction{
			Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{NewTarget: target(index)}},
			Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
				Op: op, Lhs: ready, Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "0s"}}},
			}}},
		}}
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
		Name: "far", Adds: []*proto.Target{{Name: "add", Level: 63}}, Spawn: &proto.PlanTime{}, Lifetime: 1, StandsAt: 30,
	}}}
	player := &proto.Player{
		Name:               "Weaver",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_melee").GearSet,
		TalentsString:      DefaultSVTalents,
		Spec:               DefaultOptions,
		DistanceFromTarget: core.MaxMeleeRange,
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{
			switchTo(1, proto.APLValueCompare_OpGt),
			switchTo(0, proto.APLValueCompare_OpLe),
		}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < 30*time.Second && i < 100000; i++ {
		sim.Step()
	}

	boss, add := sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[1]
	aa := &hunter.AutoAttacks
	casts := func(spell *core.Spell, target *core.Unit) int32 { return spell.SpellMetrics[target.UnitIndex].Casts }
	if got, want := casts(aa.MHAuto(), boss), int32(sim.CurrentTime/aa.MainhandSwingSpeed()); got < want {
		t.Errorf("%d main-hand swings at the boss in %v at one per %v, want at least %d", got, sim.CurrentTime, aa.MainhandSwingSpeed(), want)
	}
	if casts(aa.RangedAuto(), add) == 0 {
		t.Error("no Auto Shot went off at the add 30 yd away")
	}
	if mh, oh := casts(aa.MHAuto(), add), casts(aa.OHAuto(), add); mh != 0 || oh != 0 {
		t.Errorf("%d main-hand and %d off-hand swings at the add 30 yd away, want none", mh, oh)
	}
	if got := casts(aa.RangedAuto(), boss); got != 0 {
		t.Errorf("%d Auto Shots at the boss from melee range, want none", got)
	}
}
