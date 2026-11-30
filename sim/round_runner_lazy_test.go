package sim

import (
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// Lanes that a builder makes when a block needs them run block for block as the same lanes given up front, the
// presims each lane resolves included.
func TestRunLanesBuildsALazyLaneAsTheEagerOne(t *testing.T) {
	tank := fixedAt(presimTankRequest(), 300)
	armored := googleProto.Clone(tank).(*proto.RaidSimRequest)
	armored.Raid.Parties[0].Players[0].BonusStats = &proto.UnitStats{Stats: stats.Stats{stats.Armor: 2000}.ToProtoArray()}
	lanes := []*proto.RaidSimRequest{tank, armored}

	run := func(lazy bool) *laneRecorder {
		rule := &laneRecorder{decisions: map[int32]rounds.Decision{}}
		laneRun := core.LanesRun[*proto.RaidSimResult]{
			BlockIterations: rounds.BlockIterations,
			MaxIterations:   300,
			Workers:         3,
			Rule:            rule,
			Signals:         simsignals.CreateSignals(),
		}
		if lazy {
			laneRun.LaneCount = int32(len(lanes))
			laneRun.LaneRequest = func(lane int32) *proto.RaidSimRequest {
				return googleProto.Clone(lanes[lane]).(*proto.RaidSimRequest)
			}
		} else {
			laneRun.Lanes = lanes
		}
		if _, failed := core.RunLanes(laneRun); failed != nil {
			t.Fatalf("lazy %v: failed %v", lazy, failed)
		}
		return rule
	}
	eager, lazy := run(false), run(true)
	if !slices.EqualFunc(lazy.live, eager.live, slices.Equal) || len(eager.blocks) != 3 {
		t.Fatalf("live lanes by round %v, want %v over 3 rounds", lazy.live, eager.live)
	}
	for round, blocks := range eager.blocks {
		for i, block := range blocks {
			if !slices.Equal(sortedBytes(t, lazy.blocks[round][i]), sortedBytes(t, block)) {
				t.Errorf("round %d, lane %d: the lazy lane's block differs from the eager one's", round, eager.live[round][i])
			}
		}
	}
	if slices.Equal(sortedBytes(t, eager.blocks[0][0]), sortedBytes(t, eager.blocks[0][1])) {
		t.Errorf("the armored lane sims as the baseline, so the test cannot tell their presims apart")
	}
}
