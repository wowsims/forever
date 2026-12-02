package core

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// The error of a run whose count or cap is 0 or below.
const noIterations = "Iterations can't be 0 or negative!"

type LanesRun[B any] struct {
	Lanes           int32
	Lane            func(lane int32) *proto.RaidSimRequest // A lane's request, built when a block or a presim needs it, a new one on every call that the run may change. The run holds no request per lane but lane 0's.
	MaxIterations   int32                                  // Per lane.
	BlockIterations int32                                  // A block's iterations; 0 is rounds.BlockIterations.
	Workers         int
	Rule            rounds.Rule[B]
	Progress        func(rounds.Progress)
	Projected       int64                            // As rounds.Plan.Projected.
	ProjectAhead    func(dps, hps rounds.Sums) int64 // As rounds.Plan.ProjectAhead.
	OnPresim        func(running bool)               // Hears true before lane 0's presim runs and false once it is done; nothing when there is nothing to presim.
	Signals         simsignals.Signals
}

// Runs each lane in blocks of the run's BlockIterations, block k at seed RandomSeed + k·BlockIterations, and lets the
// rule decide after every round. Every lane runs at lane 0's seed, and a seed of 0 is drawn once for the run.
func RunLanes[B any](run LanesRun[B]) *proto.ErrorOutcome {
	if run.Lanes <= 0 {
		return &proto.ErrorOutcome{Message: "A run needs at least one lane."}
	}
	if run.MaxIterations <= 0 {
		return &proto.ErrorOutcome{Message: noIterations}
	}
	blockIterations := run.BlockIterations
	if blockIterations <= 0 {
		blockIterations = rounds.BlockIterations
	}
	first := run.Lane(0)
	seed := first.SimOptions.RandomSeed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	presimRan := false
	base, presimFailed := resolvePresims(first, run.Signals, func() {
		presimRan = true
		if run.OnPresim != nil {
			run.OnPresim(true)
		}
	})
	if presimFailed != nil {
		return presimFailed
	}
	if presimRan && run.OnPresim != nil {
		run.OnPresim(false)
	}

	// The lanes differ by gear or bonus stats alone, and the presims read only the healing model, so without a presim
	// in lane 0 no lane has one. With one, each other lane resolves once, on the goroutine that takes its first block,
	// and its later blocks wait for that. A presim writes only the healing model (ApplyToConfig in health.go), so the
	// lane keeps the models it resolved to and builds its request for each block. A failed presim fails each of the
	// lane's blocks.
	type lanePresim struct {
		once   sync.Once
		failed *proto.ErrorOutcome
		models [][]*proto.HealingModel // By party and player.
	}
	lanePresims := make([]lanePresim, run.Lanes)
	block := func(lane, round int32, abort simsignals.Signals, report func(done int32, dps, hps rounds.Sums)) *proto.RaidSimResult {
		var request *proto.RaidSimRequest
		if lane == 0 {
			request = googleProto.Clone(base).(*proto.RaidSimRequest)
		} else {
			presim := &lanePresims[lane]
			if presimRan {
				presim.once.Do(func() {
					resolved, failed := resolvePresims(run.Lane(lane), abort, nil)
					if presim.failed = failed; failed != nil {
						return
					}
					for _, party := range resolved.Raid.Parties {
						models := make([]*proto.HealingModel, len(party.Players))
						for i, player := range party.Players {
							models[i] = player.HealingModel
						}
						presim.models = append(presim.models, models)
					}
				})
				if presim.failed != nil {
					return &proto.RaidSimResult{Error: presim.failed}
				}
			}
			request = run.Lane(lane)
			for partyIndex, models := range presim.models {
				for playerIndex, model := range models {
					if model != nil {
						request.Raid.Parties[partyIndex].Players[playerIndex].HealingModel = googleProto.Clone(model).(*proto.HealingModel)
					}
				}
			}
		}
		start := round * blockIterations
		request.SimOptions.Iterations = min(blockIterations, run.MaxIterations-start)
		request.SimOptions.RandomSeed = seed + int64(start)
		request.SimOptions.DebugFirstIteration = lane == 0 && round == 0 && request.SimOptions.DebugFirstIteration
		return runIterations(request, nil, false, abort, nil, report)
	}
	return rounds.Run(rounds.Plan[B]{
		Lanes:           run.Lanes,
		MaxRounds:       int32(rounds.CeilDiv(int64(run.MaxIterations), int64(blockIterations))),
		BlockIterations: blockIterations,
		Workers:         run.Workers,
		Rule:            run.Rule,
		Block:           block,
		Progress:        run.Progress,
		Projected:       run.Projected,
		ProjectAhead:    run.ProjectAhead,
		Signals:         run.Signals,
		InWasm:          IsRunningInWasm(),
	})
}

// The iteration counts a progress message of a run of many lanes carries as int32. Before its first round is stepped a
// Target ± run's total is its cap, the int32 range without a Max, so it reports its count with no total; past the int32
// range both counts scale by one factor, which a run of up to MaxInt32 iterations per lane reaches over two lanes.
func laneProgressCounts(p rounds.Progress, beforeFirstStep bool) (int32, int32) {
	if beforeFirstStep {
		return int32(min(p.Completed, math.MaxInt32)), 0
	}
	if p.Total <= math.MaxInt32 {
		return int32(p.Completed), int32(p.Total)
	}
	return int32(float64(p.Completed) * math.MaxInt32 / float64(p.Total)), math.MaxInt32
}

// Runs the requests as lanes of one run on the rule, each lane's request a clone. A progress message carries the
// counts, a targeted run's before its first step with no total, and what describe adds.
func runRequestLanes[B any](lanes []*proto.RaidSimRequest, maxIterations int32, options *proto.SimOptions, rule rounds.Rule[B], targeted bool,
	progress chan *proto.ProgressMetrics, describe func(*proto.ProgressMetrics), signals simsignals.Signals) *proto.ErrorOutcome {
	var onProgress func(rounds.Progress)
	if progress != nil {
		onProgress = func(p rounds.Progress) {
			completed, total := laneProgressCounts(p, targeted && p.Stepped == 0)
			message := &proto.ProgressMetrics{TotalIterations: total, CompletedIterations: completed, CompletedSims: p.LanesDone, TotalSims: p.Lanes}
			describe(message)
			progress <- message
		}
	}
	return RunLanes(LanesRun[B]{
		Lanes:         int32(len(lanes)),
		Lane:          func(lane int32) *proto.RaidSimRequest { return googleProto.Clone(lanes[lane]).(*proto.RaidSimRequest) },
		MaxIterations: maxIterations,
		Workers:       LaneWorkers(options),
		Rule:          rule,
		Progress:      onProgress,
		Projected:     int64(len(lanes)) * int64(maxIterations), // Every lane at the cap, the most the run can reach.
		Signals:       signals,
	})
}

// The goroutines a native run sims its lanes on: one in wasm, where goroutines only add overhead and make the worker
// less responsive, and three in tests.
func LaneWorkers(options *proto.SimOptions) int {
	if IsRunningInWasm() {
		return 1
	}
	return TernaryInt(options.IsTest, 3, runtime.NumCPU())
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
			result = &proto.RoundStepResult{Failed: RecoveredError(err)}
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
		return roundStepFailed(noIterations)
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

func roundStepResult(request *proto.RoundStepRequest, state *proto.RoundState, decision rounds.Decision, precisionError float64) *proto.RoundStepResult {
	state.Rounds = request.Round + 1
	return &proto.RoundStepResult{State: state, Leave: decision.Leave, End: decision.End, ProjectedIterations: decision.Projected, Error: precisionError}
}

func roundLiveFailed(request *proto.RoundStepRequest, live []int32) *proto.RoundStepResult {
	if !slices.Equal(request.Live, live) {
		return roundStepFailed("Round %d steps lanes %v, where lanes %v are live.", request.Round, request.Live, live)
	}
	return nil
}

// The round's blocks as the rule takes them, each with all five metrics and `iterations` values in every one; a
// count that differs fails with countFailed, formatted with the round, the lane, the count and `iterations`.
func takeRoundBlocks[B any](request *proto.RoundStepRequest, take func(int32, *proto.RaidSimResult) B, valuesOf func(B) rounds.MetricValues, iterations int64, countFailed string) ([]B, *proto.RoundStepResult) {
	blocks := make([]B, len(request.Blocks))
	for i, block := range request.Blocks {
		if metrics := rounds.Metrics(block.Player); slices.Contains(metrics[:], nil) {
			return nil, roundStepFailed("Round %d's block of lane %d lacks one of the five metrics.", request.Round, block.Lane)
		}
		blocks[i] = take(block.Lane, roundBlockResult(block))
		for _, values := range valuesOf(blocks[i]) {
			if int64(len(values)) != iterations {
				return nil, roundStepFailed(countFailed, request.Round, block.Lane, len(values), iterations)
			}
		}
	}
	return blocks, nil
}

// A round's live lanes are the lanes the state has not seen leave, ascending, and every block holds the round's
// iterations in each of the five metrics.
func stepSweep(request *proto.RoundStepRequest) *proto.RoundStepResult {
	precision := request.Rule.Sweep
	if precision.Lanes <= 0 || precision.UpwardLanes <= 0 || precision.UpwardLanes > precision.Lanes {
		return roundStepFailed("The stat sweep rule has %d upward lanes of %d.", precision.UpwardLanes, precision.Lanes)
	}
	// 0 is the rule without a target, which buildStatSweepRequests writes for a request without one.
	if !(precision.TargetCi >= 0) {
		return roundStepFailed("The stat sweep rule's StatSweepPrecision.target_ci is %v, where a target is above 0.", precision.TargetCi)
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
	if failed := roundLiveFailed(request, rule.Live()); failed != nil {
		return failed
	}

	iterations := min(int64(rounds.BlockIterations), int64(request.Rule.MaxIterations)-int64(request.Round)*rounds.BlockIterations)
	blocks, failed := takeRoundBlocks(request, rule.Take, func(values rounds.MetricValues) rounds.MetricValues { return values }, iterations,
		"Round %d's block of lane %d holds %d values in a metric, where the round runs %d.")
	if failed != nil {
		return failed
	}

	decision := rule.Step(request.Round, request.Live, blocks)
	result := roundStepResult(request, rule.Save(), decision, rule.ErrorCi)
	result.Sweep = rule.Result()
	return result
}

func stepSingle(request *proto.RoundStepRequest) *proto.RoundStepResult {
	rule := request.Rule
	if failed := SimTargetError(rule.Sim); failed != nil {
		return &proto.RoundStepResult{Failed: failed}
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
	return roundStepResult(request, single.Save(), decision, single.ErrorPct)
}

// A round's live lanes are lane 0 and the lanes of every stat not done, ascending, as both runners send them, and
// every block of a round holds as many iterations as the baseline's in each of the five metrics. The round that ends
// the run also carries the weights' inputs.
func stepStatWeights(request *proto.RoundStepRequest) *proto.RoundStepResult {
	if slices.Contains(request.Rule.Weights.Stats, nil) {
		return roundStepFailed("The stat weights rule names a stat with no data.")
	}
	if failed := statWeightsTargetError(request.Rule.Weights.Target); failed != nil {
		return &proto.RoundStepResult{Failed: failed}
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
	if failed := roundLiveFailed(request, live); failed != nil {
		return failed
	}

	iterations := len(request.Blocks[0].Player.GetDps().GetAllValues())
	if iterations == 0 {
		return roundStepFailed("Round %d's block of the baseline has no iterations.", request.Round)
	}
	blocks, failed := takeRoundBlocks(request, rule.Take, func(block statWeightBlock) rounds.MetricValues { return block.values }, int64(iterations),
		"Round %d's block of lane %d holds %d values in a metric, where the baseline's holds %d.")
	if failed != nil {
		return failed
	}

	decision := rule.Step(request.Round, request.Live, blocks)
	result := roundStepResult(request, rule.Save(), decision, rule.errorCi)
	result.WeightStats = rule.statProgress
	if decision.End {
		result.WeightsCalc = rule.calc()
	}
	return result
}
