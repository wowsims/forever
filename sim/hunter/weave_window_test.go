package hunter

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleproto "google.golang.org/protobuf/proto"
)

// A hunter shooting from 20 yd with no rotation, missing the given share of its weave windows. Steps the sim until the
// given number of Auto Shots have gone off and asks for the weave window twice after each one.
func weaveWindows(t *testing.T, missed float64, shots int) (taken int, held bool) {
	t.Helper()
	options := googleproto.Clone(DefaultOptions.Hunter.Options.ClassOptions).(*proto.HunterOptions)
	options.MissedWeaves = missed
	spec := &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{ClassOptions: options}}}
	player := &proto.Player{
		Name:               "Weaver",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
		TalentsString:      DefaultSVTalents,
		Spec:               spec,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: 20,
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = float64(shots) * 10 // long enough for every Auto Shot
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	hunter.AutoAttacks.EnableRangedSwing(sim)

	held = true
	last := hunter.AutoAttacks.PreviousRangedAttack()
	for seen, steps := 0, 0; seen < shots; {
		at := sim.CurrentTime + 100*time.Millisecond
		if at > time.Duration(shots)*10*time.Second {
			t.Fatalf("only %d of %d Auto Shots went off by %v", seen, shots, sim.CurrentTime)
		}
		sim.AddPendingAction(&core.PendingAction{NextActionAt: at, OnAction: func(*core.Simulation) {}})
		for sim.CurrentTime < at {
			if steps++; steps > 10*shots*1000 {
				t.Fatalf("the sim did not reach %v", at)
			}
			sim.Step()
		}
		if prev := hunter.AutoAttacks.PreviousRangedAttack(); prev != last {
			last = prev
			seen++
			first := hunter.weaveWindowTaken(sim)
			if first {
				taken++
			}
			if hunter.weaveWindowTaken(sim) != first {
				held = false
			}
		}
	}
	return taken, held
}

// With no missed weaves, the hunter takes every window.
func TestWeaveWindowTakesEveryWindowWithNoMissedWeaves(t *testing.T) {
	if taken, _ := weaveWindows(t, 0, 50); taken != 50 {
		t.Errorf("took %d of 50 windows, want all", taken)
	}
}

// Missing a quarter of the windows takes about three in four, rolled once per Auto Shot.
func TestWeaveWindowMissesItsShareOncePerAutoShot(t *testing.T) {
	const shots = 400
	taken, held := weaveWindows(t, 0.25, shots)
	if !held {
		t.Error("a second ask after the same Auto Shot rolled again")
	}
	// Three standard deviations of a binomial at p = 0.75 over 400 windows is about 0.065.
	if got := float64(taken) / shots; math.Abs(got-0.75) > 0.065 {
		t.Errorf("took %.3f of the windows, want about 0.75", got)
	}
}
