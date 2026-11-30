package bulk

import (
	"fmt"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// A race the browser schedules, held in the one wasm worker every round's values go to. It decides each round as
// runBulkRace's race does, with the same rule.
type bulkRaceSession struct {
	race         *timedBulkRace
	baselineGear *proto.EquipmentSpec
	candidates   []BulkSimCandidate
	seed         int64
	workers      int
	round        int32 // The next round to step.
	startedAt    time.Time
}

var bulkRaceSessions = struct {
	sync.Mutex
	byID map[string]*bulkRaceSession
}{byID: map[string]*bulkRaceSession{}}

func bulkRaceFailed(format string, args ...any) *proto.ErrorOutcome {
	return &proto.ErrorOutcome{Message: fmt.Sprintf(format, args...)}
}

func recoveredBulkRaceError(err any) *proto.ErrorOutcome {
	return bulkRaceFailed("%v\nStack Trace:\n%s", err, debug.Stack())
}

func BulkRaceOpen(request *proto.BulkRaceOpenRequest) (result *proto.BulkRaceOpenResult) {
	defer func() {
		if err := recover(); err != nil {
			result = &proto.BulkRaceOpenResult{Failed: recoveredBulkRaceError(err)}
		}
	}()
	bulkRequest := request.GetRequest()
	if err := validateBulkSimRequest(bulkRequest); err != "" {
		return &proto.BulkRaceOpenResult{Failed: &proto.ErrorOutcome{Message: err}}
	}
	if request.Session == "" {
		return &proto.BulkRaceOpenResult{Failed: bulkRaceFailed("A Batch session needs an id.")}
	}
	seed := bulkRequest.BaseRequest.SimOptions.RandomSeed
	if seed == 0 {
		return &proto.BulkRaceOpenResult{Failed: bulkRaceFailed("A Batch session needs the run's seed.")}
	}
	candidates := bulkSimCandidates(bulkRequest)
	shown := bulkSimShownResults(bulkRequest, len(candidates))
	session := &bulkRaceSession{
		race:         &timedBulkRace{bulkRace: newBulkRace(int32(len(candidates)), shown, bulkRequest.BaseRequest.SimOptions)},
		baselineGear: GetBulkSimBaselineGear(bulkRequest),
		candidates:   candidates,
		seed:         seed,
		workers:      int(max(1, request.Workers)),
		startedAt:    time.Now(),
	}
	bulkRaceSessions.Lock()
	defer bulkRaceSessions.Unlock()
	if bulkRaceSessions.byID[request.Session] != nil {
		return &proto.BulkRaceOpenResult{Failed: bulkRaceFailed("Batch session %q is already open.", request.Session)}
	}
	bulkRaceSessions.byID[request.Session] = session
	return &proto.BulkRaceOpenResult{
		Lanes:               int32(len(candidates) + 1),
		MaxIterations:       session.race.maxIterations,
		ProjectedIterations: estimateBulkSimIterations(len(candidates), shown),
		Stage:               session.race.stage,
		TargetErrorPct:      session.race.bulkRace.finish.targetPct,
	}
}

func closeBulkRaceSession(id string) {
	bulkRaceSessions.Lock()
	delete(bulkRaceSessions.byID, id)
	bulkRaceSessions.Unlock()
}

func BulkRaceClose(request *proto.BulkRaceCloseRequest) {
	closeBulkRaceSession(request.GetSession())
}

// Steps the session's next round, block `round` of every live lane in lane order. A round the session cannot step,
// or a block's error, ends the run: the session is closed and the result says why. The round that ends the race
// carries the result and closes the session.
func BulkRaceStep(request *proto.BulkRaceStepRequest) (result *proto.BulkRaceStepResult) {
	defer func() {
		if err := recover(); err != nil {
			closeBulkRaceSession(request.GetSession())
			result = &proto.BulkRaceStepResult{Failed: recoveredBulkRaceError(err)}
		}
	}()
	bulkRaceSessions.Lock()
	session := bulkRaceSessions.byID[request.Session]
	bulkRaceSessions.Unlock()
	if session == nil {
		return &proto.BulkRaceStepResult{Failed: bulkRaceFailed("Batch session %q is not open in this worker.", request.Session)}
	}
	fail := func(failed *proto.ErrorOutcome) *proto.BulkRaceStepResult {
		closeBulkRaceSession(request.Session)
		return &proto.BulkRaceStepResult{Failed: failed}
	}
	if request.Round != session.round {
		return fail(bulkRaceFailed("Round %d can't be stepped after %d rounds.", request.Round, session.round))
	}
	race := session.race
	var live []int32
	for lane := range race.lanes {
		if race.lanes[lane].state == raceLaneLive {
			live = append(live, int32(lane))
		}
	}
	blockLanes := make([]int32, len(request.Blocks))
	values := make([][]float64, len(request.Blocks))
	for i, block := range request.Blocks {
		if block.Error != nil && slices.Contains(live, block.Lane) {
			return fail(block.Error)
		}
		blockLanes[i], values[i] = block.Lane, block.Values
	}
	if !slices.Equal(blockLanes, live) {
		return fail(bulkRaceFailed("Round %d holds blocks of lanes %v, where lanes %v are live.", request.Round, blockLanes, live))
	}
	for i, blockValues := range values {
		if len(blockValues) != BulkRaceBlockIterations {
			return fail(bulkRaceFailed("Round %d's block of lane %d holds %d values, where a block holds %d.", request.Round, live[i], len(blockValues), BulkRaceBlockIterations))
		}
	}

	decision := race.Step(request.Round, live, values)
	session.round++
	stepResult := &proto.BulkRaceStepResult{
		Leave:               decision.Leave,
		End:                 decision.End,
		ProjectedIterations: decision.Projected,
		Stage:               race.stage,
		BaselineDps:         race.baselineAvg(),
		ErrorPct:            race.errorPct,
	}
	if decision.End {
		closeBulkRaceSession(request.Session)
		stepResult.Result = race.finish(session.baselineGear, session.candidates, session.seed, session.workers, session.startedAt)
	}
	return stepResult
}
