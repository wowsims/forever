package sim

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

func presimTankRequest() *proto.RaidSimRequest {
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassWarrior,
		Race:          proto.Race_RaceOrc,
		Equipment:     core.GetGearSet("../ui/specs/warrior/protection/gear_sets", "prebis_balanced").GearSet,
		Rotation:      core.GetAplRotation("../ui/specs/warrior/protection/apls", "default").Rotation,
		TalentsString: "05-05050005-150531120300001351",
		Profession1:   proto.Profession_Engineering,
		Buffs:         core.FullTankIndividualBuffs,
		HealingModel: &proto.HealingModel{
			Hps:               0,
			CadenceSeconds:    0.3,
			CadenceVariation:  0.64,
			AbsorbFrac:        0.015,
			BurstWindow:       6,
			InspirationUptime: 0.25,
		},

		InFrontOfTarget: true,
		ReactionTimeMs:  100,
	}, &proto.Player_ProtectionWarrior{ProtectionWarrior: &proto.ProtectionWarrior{
		Options: &proto.ProtectionWarrior_Options{ClassOptions: &proto.WarriorOptions{
			UseBattleShout: true,
			DefaultStance:  proto.WarriorStance_WarriorStanceDefensive,
			QueueDelay:     250,
			StanceSnapshot: true,
		}},
	}})
	raid := core.SinglePlayerRaidProto(player, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs)
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	return &proto.RaidSimRequest{
		Raid: raid,
		Encounter: &proto.Encounter{Duration: 180, Targets: []*proto.Target{{
			Stats:         StandardTarget.Stats,
			MobType:       StandardTarget.MobType,
			Level:         63,
			MinBaseDamage: 4000,
			SwingSpeed:    2,
			TankIndex:     0,
		}}},
		SimOptions: &proto.SimOptions{Iterations: 500, RandomSeed: 101, IsTest: true},
	}
}

// Resolving a request's presims once gives the same sim as running them in the sim itself.
func TestResolvedPresimMatchesPresim(t *testing.T) {
	request := presimTankRequest()
	original := googleProto.Clone(request).(*proto.RaidSimRequest)

	resolved, failed := core.ResolvePresims(request, simsignals.CreateSignals())
	if failed != nil {
		t.Fatalf("presim failed: %v", failed.Error)
	}
	if !googleProto.Equal(request, original) {
		t.Fatal("ResolvePresims changed the request it was given")
	}
	hps := resolved.Raid.Parties[0].Players[0].HealingModel.Hps
	if hps <= 0 {
		t.Fatalf("resolved Hps = %v, want > 0", hps)
	}
	if got := resolved.Raid.Parties[0].Players[0].HealingModel.CadenceSeconds; got != 0.3 {
		t.Fatalf("resolved CadenceSeconds = %v, want 0.3", got)
	}

	want := core.RunRaidSim(request)
	got := core.RunRaidSim(resolved)
	if want.Error != nil || got.Error != nil {
		t.Fatalf("sim errors: %v, %v", want.Error, got.Error)
	}
	wantMetrics := want.RaidMetrics.Parties[0].Players[0]
	gotMetrics := got.RaidMetrics.Parties[0].Players[0]
	if wantMetrics.Dtps.Avg != gotMetrics.Dtps.Avg {
		t.Errorf("DTPS avg = %v, want %v", gotMetrics.Dtps.Avg, wantMetrics.Dtps.Avg)
	}
	if wantMetrics.Tmi.Avg != gotMetrics.Tmi.Avg {
		t.Errorf("TMI avg = %v, want %v", gotMetrics.Tmi.Avg, wantMetrics.Tmi.Avg)
	}
	if wantMetrics.ChanceOfDeath != gotMetrics.ChanceOfDeath {
		t.Errorf("chance of death = %v, want %v", gotMetrics.ChanceOfDeath, wantMetrics.ChanceOfDeath)
	}
	if wantMetrics.Dps.Avg != gotMetrics.Dps.Avg {
		t.Errorf("DPS avg = %v, want %v", gotMetrics.Dps.Avg, wantMetrics.Dps.Avg)
	}
}

// A request with nothing to presim comes back unchanged.
func TestResolvePresimsNothingToPresim(t *testing.T) {
	request := presimTankRequest()
	request.Raid.Parties[0].Players[0].HealingModel.Hps = 1000
	resolved, failed := core.ResolvePresims(request, simsignals.CreateSignals())
	if failed != nil || !googleProto.Equal(resolved, request) {
		t.Fatal("a request with nothing to presim should come back unchanged")
	}
}

// A tank that takes no damage presims to Hps 0, which leaves the config unresolved.
func TestResolvePresimsLeavesZeroDamageUnresolved(t *testing.T) {
	request := presimTankRequest()
	request.Encounter.Targets[0].SwingSpeed = 0
	request.Encounter.Targets[0].MinBaseDamage = 0
	original := googleProto.Clone(request).(*proto.RaidSimRequest)

	resolved, failed := core.ResolvePresims(request, simsignals.CreateSignals())
	if failed != nil {
		t.Fatalf("presim failed: %v", failed.Error)
	}
	if !googleProto.Equal(resolved.Raid.Parties[0].Players[0].HealingModel, original.Raid.Parties[0].Players[0].HealingModel) {
		t.Fatalf("resolved model = %v, want the original %v", resolved.Raid.Parties[0].Players[0].HealingModel, original.Raid.Parties[0].Players[0].HealingModel)
	}
	want := core.RunRaidSim(original).RaidMetrics.Parties[0].Players[0]
	got := core.RunRaidSim(resolved).RaidMetrics.Parties[0].Players[0]
	if want.Dps.Avg != got.Dps.Avg {
		t.Errorf("DPS avg = %v, want %v", got.Dps.Avg, want.Dps.Avg)
	}
}
