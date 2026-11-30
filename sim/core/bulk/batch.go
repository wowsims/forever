package bulk

import (
	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

// One gear set's lane: the base request in that gear, its imbues fitted to the gear's weapons, at the run's seed. Every
// lane runs the same seeds and keeps its per-iteration values, so the race compares lanes by paired differences.
func bulkSimLaneRequest(request *proto.BulkSimRequest, gear *proto.EquipmentSpec, seed int64) *proto.RaidSimRequest {
	simRequest := googleProto.Clone(request.BaseRequest).(*proto.RaidSimRequest)
	simRequest.SimOptions.RandomSeed = seed
	simRequest.SimOptions.DebugFirstIteration = false
	simRequest.SimOptions.Debug = false
	simRequest.SimOptions.SaveAllValues = true
	player := simRequest.Raid.Parties[0].Players[0]
	player.Equipment = googleProto.Clone(gear).(*proto.EquipmentSpec)
	adjustCandidateImbues(player)
	return simRequest
}
