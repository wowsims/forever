package core_test

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// Three blocks at consecutive seeds and unequal counts of a hunter with pets tanking three targets until it dies.
func combinerBlocks(t *testing.T, debug bool) []*proto.RaidSimResult {
	t.Helper()
	var blocks []*proto.RaidSimResult
	seed := int64(100)
	for _, iterations := range []int32{7, 13, 5} {
		target := &proto.Target{Name: "target", Level: 60, MinBaseDamage: 300, SwingSpeed: 2, Stats: stats.Stats{stats.Health: 1e6}.ToProtoArray()}
		block := core.RunRaidSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: seed, Iterations: iterations, Debug: debug, SaveAllValues: true},
			Raid: &proto.Raid{
				Parties: []*proto.Party{{Players: []*proto.Player{{
					Name:       "Tank",
					Race:       proto.Race_RaceHuman,
					Class:      proto.Class_ClassHunter,
					Spec:       &proto.Player_Hunter{},
					Equipment:  &proto.EquipmentSpec{},
					BonusStats: &proto.UnitStats{Stats: stats.Stats{stats.Health: 20000}.ToProtoArray()},
				}}}},
				Tanks: []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}},
			},
			Encounter: &proto.Encounter{Duration: 60, Targets: []*proto.Target{target, googleProto.Clone(target).(*proto.Target), googleProto.Clone(target).(*proto.Target)}},
		})
		if block.Error != nil {
			t.Fatal(block.Error.Message)
		}
		blocks = append(blocks, block)
		seed += int64(iterations)
	}
	return blocks
}

func marshalled(t *testing.T, result *proto.RaidSimResult) []byte {
	t.Helper()
	encoded, err := googleProto.MarshalOptions{Deterministic: true}.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// Blocks added one at a time give the bytes CombineConcurrentSimResults gives for them, Debug on and off.
func TestCombinerAddsAsCombineConcurrentSimResults(t *testing.T) {
	for _, debug := range []bool{false, true} {
		blocks := combinerBlocks(t, debug)
		combiner := core.NewRaidSimResultCombiner(debug)
		for _, block := range blocks {
			combiner.Add(block)
		}
		if !bytes.Equal(marshalled(t, combiner.Result()), marshalled(t, core.CombineConcurrentSimResults(blocks, debug))) {
			t.Errorf("debug %v: the blocks added one at a time differ from CombineConcurrentSimResults", debug)
		}
	}
}

// One block's result is the combined result itself, unchanged.
func TestCombinerKeepsOneBlockWhole(t *testing.T) {
	block := combinerBlocks(t, false)[0]
	before := marshalled(t, block)
	combiner := core.NewRaidSimResultCombiner(false)
	combiner.Add(block)
	if got := combiner.Result(); got != block || !bytes.Equal(marshalled(t, got), before) {
		t.Errorf("one block combined to %p, want the block %p unchanged", got, block)
	}
}

// Each block weighs into the means by its share of every block's iterations, not of those added before it, and the
// death seeds come out sorted.
func TestCombinerWeighsByTheFinalTotal(t *testing.T) {
	blocks := combinerBlocks(t, false)
	combiner := core.NewRaidSimResultCombiner(false)
	var total int32
	var seeds []int64
	for _, block := range blocks {
		combiner.Add(block)
		total += block.IterationsDone
		seeds = append(seeds, block.RaidMetrics.Parties[0].Players[0].DeathSeeds...)
	}
	got := combiner.Result()
	for name, value := range map[string]func(*proto.RaidSimResult) float64{
		"raid DPS":           func(r *proto.RaidSimResult) float64 { return r.RaidMetrics.Dps.Avg },
		"chance of death":    func(r *proto.RaidSimResult) float64 { return r.RaidMetrics.Parties[0].Players[0].ChanceOfDeath },
		"a pet's DPS":        func(r *proto.RaidSimResult) float64 { return r.RaidMetrics.Parties[0].Players[0].Pets[0].Dps.Avg },
		"a target's DPS":     func(r *proto.RaidSimResult) float64 { return r.EncounterMetrics.Targets[2].Dps.Avg },
		"iteration duration": func(r *proto.RaidSimResult) float64 { return r.AvgIterationDuration },
	} {
		var want float64
		for _, block := range blocks {
			want += value(block) * (float64(block.IterationsDone) / float64(total))
		}
		if math.Float64bits(value(got)) != math.Float64bits(want) {
			t.Errorf("%s: %v, want %v", name, value(got), want)
		}
	}
	slices.Sort(seeds)
	player := got.RaidMetrics.Parties[0].Players[0]
	if len(seeds) == 0 || !slices.Equal(player.DeathSeeds, seeds) || player.ChanceOfDeath == 0 {
		t.Errorf("death seeds %v at a chance of death of %v, want every block's %v sorted", player.DeathSeeds, player.ChanceOfDeath, seeds)
	}
}
