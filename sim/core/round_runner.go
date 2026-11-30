package core

import (
	"fmt"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

type LanesRun[B any] struct {
	Lanes           []*proto.RaidSimRequest // Lane 0 first. Every lane runs at the same seed.
	BlockIterations int32
	MaxIterations   int32 // Per lane.
	Workers         int
	Rule            rounds.Rule[B]
	Progress        func(rounds.Progress)
	Projected       int64              // The progress bar's total until the rule's first decision: exact or an upper bound, as a fraction shown against a lower total is held. A one-lane run counts only the blocks that start below it; 0 counts every block.
	OnPresim        func(running bool) // Hears true before lane 0's presim runs and false once it is done; nothing when there is nothing to presim.
	Signals         simsignals.Signals

	// In place of Lanes, LaneCount lanes that LaneRequest builds, a new request on every call that the run may change,
	// when a block needs one. The run takes lane 0's seed for every lane and holds no request per lane, except a lane's
	// resolved request when its presim runs.
	LaneCount   int32
	LaneRequest func(lane int32) *proto.RaidSimRequest
}

// Runs each lane in blocks of BlockIterations, block k at seed RandomSeed + k·BlockIterations, and lets the rule decide
// after every round, and returns the rounds the rule stepped. A seed of 0 is drawn once for the run, and a lane with a
// seed of 0 takes the other lanes' seed.
func RunLanes[B any](run LanesRun[B]) (int32, *proto.ErrorOutcome) {
	laneCount := int32(len(run.Lanes))
	if run.LaneRequest != nil {
		laneCount = run.LaneCount
	}
	if laneCount <= 0 {
		return 0, &proto.ErrorOutcome{Message: "A run needs at least one lane."}
	}
	if run.MaxIterations <= 0 {
		return 0, &proto.ErrorOutcome{Message: "Iterations can't be 0 or negative!"}
	}
	var firstLane *proto.RaidSimRequest
	seed := int64(0)
	if run.LaneRequest != nil {
		firstLane = run.LaneRequest(0)
		seed = firstLane.SimOptions.RandomSeed
	}
	for _, lane := range run.Lanes {
		laneSeed := lane.SimOptions.RandomSeed
		if laneSeed != 0 && seed != 0 && laneSeed != seed {
			return 0, &proto.ErrorOutcome{Message: "Every lane of a run takes the same seed."}
		}
		if laneSeed != 0 {
			seed = laneSeed
		}
	}
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	// Without Precision a block, and the presim's own sim, runs as one fixed sim.
	prepare := func(base *proto.RaidSimRequest) *proto.RaidSimRequest {
		base.SimOptions.Precision = nil
		base.SimOptions.RandomSeed = seed
		return base
	}
	// A built lane's slot stays nil until its presim resolves it.
	bases := make([]*proto.RaidSimRequest, laneCount)
	if run.LaneRequest != nil {
		bases[0] = prepare(firstLane)
	}
	for i, lane := range run.Lanes {
		bases[i] = prepare(googleProto.Clone(lane).(*proto.RaidSimRequest))
	}
	laneBase := func(lane int32) *proto.RaidSimRequest {
		return prepare(run.LaneRequest(lane))
	}

	presimRan := false
	resolved, presimFailed := resolvePresims(bases[0], run.Signals, func() {
		presimRan = true
		if run.OnPresim != nil {
			run.OnPresim(true)
		}
	})
	if presimFailed != nil {
		return 0, presimFailed
	}
	if presimRan && run.OnPresim != nil {
		run.OnPresim(false)
	}
	bases[0] = resolved

	// The lanes differ by gear or bonus stats alone, and the presims read only the healing model, so without a presim
	// in lane 0 no lane has one. With one, each other lane resolves once, on the goroutine that takes its first block,
	// and its later blocks wait for that and use the resolved request. A failed presim fails each of the lane's blocks.
	type lanePresim struct {
		once   sync.Once
		failed *proto.ErrorOutcome
	}
	lanePresims := make([]lanePresim, len(bases))
	block := func(lane, round int32, abort simsignals.Signals, report func(done int32)) *proto.RaidSimResult {
		if presimRan && lane > 0 {
			presim := &lanePresims[lane]
			presim.once.Do(func() {
				base := bases[lane]
				if base == nil {
					base = laneBase(lane)
				}
				bases[lane], presim.failed = resolvePresims(base, abort, nil)
			})
			if presim.failed != nil {
				return &proto.RaidSimResult{Error: presim.failed}
			}
		}
		var request *proto.RaidSimRequest
		if base := bases[lane]; base != nil {
			request = googleProto.Clone(base).(*proto.RaidSimRequest)
		} else {
			request = laneBase(lane)
		}
		start := round * run.BlockIterations
		request.SimOptions.Iterations = min(run.BlockIterations, run.MaxIterations-start)
		request.SimOptions.RandomSeed = seed + int64(start)
		request.SimOptions.DebugFirstIteration = lane == 0 && round == 0 && request.SimOptions.DebugFirstIteration
		return runSimReporting(request, nil, false, abort, nil, report)
	}
	return rounds.Run(rounds.Plan[B]{
		Lanes:           laneCount,
		MaxRounds:       int32((int64(run.MaxIterations) + int64(run.BlockIterations) - 1) / int64(run.BlockIterations)),
		BlockIterations: run.BlockIterations,
		Workers:         run.Workers,
		Rule:            run.Rule,
		Block:           block,
		Progress:        run.Progress,
		Projected:       run.Projected,
		Signals:         run.Signals,
		InWasm:          IsRunningInWasm(),
	})
}

func roundStepFailed(format string, args ...any) *proto.RoundStepResult {
	return &proto.RoundStepResult{Failed: &proto.ErrorOutcome{Message: fmt.Sprintf(format, args...)}}
}

func roundBlockResult(block *proto.RoundBlock) *proto.RaidSimResult {
	return &proto.RaidSimResult{RaidMetrics: &proto.RaidMetrics{Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{block.Player}}}}}
}

// Steps one round of a run the browser schedules, by the single sim's rule, the stat weights rule or the stat sweep
// rule, whichever the request names. The rule is rebuilt from the request and its state loaded on every call, so it
// decides each round as the rule the Go runner holds does. As in the Ledger, the first block of the round that holds an
// error, in live order, ends the run.
func RoundStep(request *proto.RoundStepRequest) (result *proto.RoundStepResult) {
	defer func() {
		if err := recover(); err != nil {
			result = &proto.RoundStepResult{Failed: &proto.ErrorOutcome{
				Message: fmt.Sprint(err) + "\nStack Trace:\n" + string(debug.Stack()),
			}}
		}
	}()
	rule := request.GetRule()
	named := 0
	for _, set := range []bool{rule.GetSim() != nil, rule.GetWeights() != nil, rule.GetSweep() != nil} {
		if set {
			named++
		}
	}
	if named != 1 {
		return roundStepFailed("A round step needs one rule, the single sim's, stat weights' or the stat sweep's.")
	}
	if rule.MaxIterations <= 0 {
		return roundStepFailed("Iterations can't be 0 or negative!")
	}
	if stepped := request.GetState().GetRounds(); request.Round != stepped {
		return roundStepFailed("Round %d can't be stepped after %d rounds.", request.Round, stepped)
	}
	if len(request.Live) == 0 {
		return roundStepFailed("Round %d has no live lane.", request.Round)
	}
	if len(request.Blocks) != len(request.Live) {
		return roundStepFailed("Round %d has %d blocks for %d live lanes.", request.Round, len(request.Blocks), len(request.Live))
	}
	for i, block := range request.Blocks {
		if block.Lane != request.Live[i] {
			return roundStepFailed("Round %d's block %d is lane %d's, where lane %d is live.", request.Round, i, block.Lane, request.Live[i])
		}
		if block.Error != nil {
			return &proto.RoundStepResult{Failed: block.Error}
		}
		if block.Player == nil {
			return roundStepFailed("Round %d's block of lane %d has no player.", request.Round, block.Lane)
		}
	}
	if rule.Sim != nil {
		return stepSingle(request)
	}
	if rule.Sweep != nil {
		return stepSweep(request)
	}
	return stepStatWeights(request)
}

// A round's live lanes are the lanes the state has not seen leave, ascending, and every block holds the round's
// iterations in each of the five metrics.
func stepSweep(request *proto.RoundStepRequest) *proto.RoundStepResult {
	precision := request.Rule.Sweep
	if precision.Lanes <= 0 || precision.UpwardLanes <= 0 || precision.UpwardLanes > precision.Lanes {
		return roundStepFailed("The stat sweep rule has %d upward lanes of %d.", precision.UpwardLanes, precision.Lanes)
	}
	rule := rounds.NewSweep(request.Rule)
	if saved := int32(len(request.GetState().GetSweepLanes())); (request.Round > 0 || saved > 0) && saved != precision.Lanes {
		return roundStepFailed("The state holds %d lanes, where the rule has %d.", saved, precision.Lanes)
	}
	for lane, saved := range request.GetState().GetSweepLanes() {
		if len(saved.GetMetrics()) != 5 {
			return roundStepFailed("The state's lane %d holds %d metrics, where the rule folds 5.", lane, len(saved.GetMetrics()))
		}
	}
	rule.Load(request.State)
	if live := rule.Live(); !slices.Equal(request.Live, live) {
		return roundStepFailed("Round %d steps lanes %v, where lanes %v are live.", request.Round, request.Live, live)
	}

	iterations := min(int64(rounds.BlockIterations), int64(request.Rule.MaxIterations)-int64(request.Round)*rounds.BlockIterations)
	blocks := make([]rounds.SweepBlock, len(request.Blocks))
	for i, block := range request.Blocks {
		if player := block.Player; player.Dps == nil || player.Hps == nil || player.Threat == nil || player.Dtps == nil || player.Tmi == nil {
			return roundStepFailed("Round %d's block of lane %d lacks one of the five metrics.", request.Round, block.Lane)
		}
		blocks[i] = rule.Take(block.Lane, roundBlockResult(block))
		for _, values := range blocks[i] {
			if int64(len(values)) != iterations {
				return roundStepFailed("Round %d's block of lane %d holds %d values in a metric, where the round runs %d.", request.Round, block.Lane, len(values), iterations)
			}
		}
	}

	decision := rule.Step(request.Round, request.Live, blocks)
	state := rule.Save()
	state.Rounds = request.Round + 1
	return &proto.RoundStepResult{
		State:               state,
		Leave:               decision.Leave,
		End:                 decision.End,
		ProjectedIterations: decision.Projected,
		Error:               rule.ErrorCi,
		Sweep:               rule.Result(),
	}
}

func stepSingle(request *proto.RoundStepRequest) *proto.RoundStepResult {
	rule := request.Rule
	if rule.Sim.TargetErrorPct <= 0 {
		return roundStepFailed("A Target ± run needs a target above 0.")
	}
	if len(request.Live) > 1 {
		return roundStepFailed("The single sim's rule steps one lane, where round %d has %d.", request.Round, len(request.Live))
	}
	single := rounds.NewSingle(rule.Sim, rule.MaxIterations)
	block := request.Blocks[0]
	if single.MetricOf(block.Player).GetAggregatorData() == nil {
		return roundStepFailed("Round %d's block of lane %d has no %v.", request.Round, block.Lane, rule.Sim.Metric)
	}

	single.Load(request.State)
	decision := single.Step(request.Round, request.Live, []rounds.SingleBlock{single.Take(block.Lane, roundBlockResult(block))})
	state := single.Save()
	state.Rounds = request.Round + 1
	return &proto.RoundStepResult{
		State:               state,
		Leave:               decision.Leave,
		End:                 decision.End,
		ProjectedIterations: decision.Projected,
		Error:               single.ErrorPct,
	}
}

// A round's live lanes are lane 0 and the lanes of every stat not done, ascending, as both runners send them, and
// every block of a round holds as many iterations as the baseline's in each of the five metrics. The round that ends
// the run also carries the weights' inputs.
func stepStatWeights(request *proto.RoundStepRequest) *proto.RoundStepResult {
	if slices.Contains(request.Rule.Weights.Stats, nil) {
		return roundStepFailed("The stat weights rule names a stat with no data.")
	}
	rule := newStatWeightRule(request.Rule)
	if request.Round > 0 && len(request.State.Lanes) != len(rule.lanes) {
		return roundStepFailed("The state holds %d lanes, where the rule has %d.", len(request.State.Lanes), len(rule.lanes))
	}
	for _, stat := range request.GetState().GetDoneStats() {
		if stat < 0 || int(stat) >= len(rule.done) {
			return roundStepFailed("The state names stat %d as done, where the rule has %d stats.", stat, len(rule.done))
		}
	}
	rule.Load(request.State)
	live := []int32{0}
	for stat, lanes := range rule.statLanes {
		if !rule.done[stat] {
			live = append(live, lanes...)
		}
	}
	if !slices.Equal(request.Live, live) {
		return roundStepFailed("Round %d steps lanes %v, where lanes %v are live.", request.Round, request.Live, live)
	}

	iterations := len(request.Blocks[0].Player.GetDps().GetAllValues())
	if iterations == 0 {
		return roundStepFailed("Round %d's block of the baseline has no iterations.", request.Round)
	}
	blocks := make([]statWeightBlock, len(request.Blocks))
	for i, block := range request.Blocks {
		if player := block.Player; player.Dps == nil || player.Hps == nil || player.Threat == nil || player.Dtps == nil || player.Tmi == nil {
			return roundStepFailed("Round %d's block of lane %d lacks one of the five metrics.", request.Round, block.Lane)
		}
		blocks[i] = rule.Take(block.Lane, roundBlockResult(block))
		for _, values := range blocks[i].values {
			if len(values) != iterations {
				return roundStepFailed("Round %d's block of lane %d holds %d values in a metric, where the baseline's holds %d.", request.Round, block.Lane, len(values), iterations)
			}
		}
	}

	decision := rule.Step(request.Round, request.Live, blocks)
	state := rule.Save()
	state.Rounds = request.Round + 1
	result := &proto.RoundStepResult{
		State:               state,
		Leave:               decision.Leave,
		End:                 decision.End,
		ProjectedIterations: decision.Projected,
		Error:               rule.errorCi,
	}
	if decision.End {
		result.WeightsCalc = rule.calc()
	}
	return result
}
