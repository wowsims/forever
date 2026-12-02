//go:build wasm

package main

import (
	"log"
	"syscall/js"

	"github.com/wowsims/forever/sim"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/bulk"
	proto "github.com/wowsims/forever/sim/core/proto"
	reforgeoptimizer "github.com/wowsims/forever/sim/core/reforge_optimizer"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/siml"
	protojson "google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

func init() {
	core.SetRunningInWasm()
	sim.RegisterAll()
}

func main() {
	c := make(chan struct{})

	js.Global().Set("computeStats", js.FuncOf(computeStats))
	js.Global().Set("computeStatsJson", js.FuncOf(computeStatsJson))
	js.Global().Set("reforgeOptimize", js.FuncOf(reforgeOptimize))
	js.Global().Set("reforgeOptimizeAsync", js.FuncOf(reforgeOptimizeAsync))
	js.Global().Set("raidSim", js.FuncOf(raidSim))
	js.Global().Set("raidSimJson", js.FuncOf(raidSimJson))
	js.Global().Set("raidSimAsync", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return asyncProtoCall(args, &proto.RaidSimRequest{}, core.RunRaidSimAsync)
	}))
	js.Global().Set("raidSimResultCombination", js.FuncOf(raidSimResultCombination))
	// A whole Batch run in this worker. The page sends the candidates: nothing here generates them.
	js.Global().Set("bulkSimAsync", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return asyncProtoCall(args, &proto.BulkSimRequest{}, bulk.BulkSimAsync)
	}))
	js.Global().Set("bulkCombinationCount", js.FuncOf(bulkCombinationCount))
	js.Global().Set("bulkCandidates", js.FuncOf(bulkCandidates))
	js.Global().Set("statWeights", js.FuncOf(statWeights))
	js.Global().Set("statWeightsAsync", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return asyncProtoCall(args, &proto.StatWeightsRequest{}, core.StatWeightsAsync)
	}))
	js.Global().Set("statWeightRequests", js.FuncOf(statWeightRequests))
	js.Global().Set("statWeightCompute", js.FuncOf(statWeightCompute))
	js.Global().Set("statSweepAsync", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return asyncProtoCall(args, &proto.StatSweepRequest{}, core.StatSweepAsync)
	}))
	js.Global().Set("statSweepRequests", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.StatSweepRequest{}, core.StatSweepRequests)
	}))
	js.Global().Set("roundStep", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.RoundStepRequest{}, core.RoundStep)
	}))
	js.Global().Set("resolvePresims", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.RaidSimRequest{}, core.ResolvePresimsProto)
	}))
	js.Global().Set("bulkRaceOpen", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.BulkRaceOpenRequest{}, bulk.BulkRaceOpen)
	}))
	js.Global().Set("bulkRaceStep", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.BulkRaceStepRequest{}, bulk.BulkRaceStep)
	}))
	js.Global().Set("bulkRaceClose", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, &proto.BulkRaceCloseRequest{}, func(request *proto.BulkRaceCloseRequest) *proto.BulkRaceCloseRequest {
			bulk.BulkRaceClose(request)
			return request
		})
	}))
	js.Global().Set("abortById", js.FuncOf(abortById))
	js.Global().Set("simlNames", js.FuncOf(setSimlNames))
	js.Global().Set("simlParse", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return simlCall(args, &proto.SimlParseRequest{}, siml.ParseRequest)
	}))
	js.Global().Set("simlPrint", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return simlCall(args, &proto.SimlPrintRequest{}, siml.PrintRequest)
	}))
	js.Global().Call("wasmready")
	<-c
}

func computeStats(this js.Value, args []js.Value) (response any) {
	defer func() {
		if err := recover(); err != nil {
			errStr := core.RecoveredError(err).Message
			result := &proto.ComputeStatsResult{
				ErrorResult: errStr,
			}
			outbytes, err := googleProto.Marshal(result)
			if err != nil {
				log.Printf("[ERROR] Failed to marshal error (%s) result: %s", errStr, err.Error())
				return
			}
			outArray := js.Global().Get("Uint8Array").New(len(outbytes))
			js.CopyBytesToJS(outArray, outbytes)
			response = outArray
		}
	}()
	csr := &proto.ComputeStatsRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), csr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := core.ComputeStats(csr)

	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}

	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	response = outArray
	return response
}

func computeStatsJson(this js.Value, args []js.Value) (response any) {
	defer func() {
		if err := recover(); err != nil {
			errStr := core.RecoveredError(err).Message
			result := &proto.ComputeStatsResult{
				ErrorResult: errStr,
			}

			output, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(result)
			if err != nil {
				log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
			}
			response = js.ValueOf(string(output))
		}
	}()
	csr := &proto.ComputeStatsRequest{}
	log.Printf("Compute stats request: %s", getArgsJson(args[0]))
	if err := protojson.Unmarshal(getArgsJson(args[0]), csr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := core.ComputeStats(csr)

	output, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	response = js.ValueOf(string(output))
	return response
}

func reforgeOptimize(this js.Value, args []js.Value) (response any) {
	defer func() {
		if err := recover(); err != nil {
			errStr := core.RecoveredError(err).Message
			result := &proto.ReforgeOptimizeResult{Error: &proto.ErrorOutcome{Message: errStr}}
			outbytes, err := googleProto.Marshal(result)
			if err != nil {
				log.Printf("[ERROR] Failed to marshal error (%s) result: %s", errStr, err.Error())
				return
			}
			outArray := js.Global().Get("Uint8Array").New(len(outbytes))
			js.CopyBytesToJS(outArray, outbytes)
			response = outArray
		}
	}()
	req := &proto.ReforgeOptimizeRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse ReforgeOptimizeRequest: %s", err)
		return nil
	}
	signals, err := simsignals.RegisterWithId(req.GetRequestId())
	if err != nil {
		result := &proto.ReforgeOptimizeResult{Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()}}
		outbytes, err := googleProto.Marshal(result)
		if err != nil {
			log.Printf("[ERROR] Failed to marshal ReforgeOptimizeResult: %s", err.Error())
			return nil
		}
		outArray := js.Global().Get("Uint8Array").New(len(outbytes))
		js.CopyBytesToJS(outArray, outbytes)
		response = outArray
		return response
	}
	defer simsignals.UnregisterId(req.GetRequestId())
	result := reforgeoptimizer.OptimizeAsync(req, signals)

	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal ReforgeOptimizeResult: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	response = outArray
	return response
}

func reforgeOptimizeAsync(this js.Value, args []js.Value) any {
	req := &proto.ReforgeOptimizeRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse ReforgeOptimizeRequest: %s", err)
		return nil
	}

	requestId := readRequestId(args[2])

	reporter := make(chan *proto.ProgressMetrics, 100)
	go func() {
		// An unrecovered panic here kills the whole wasm instance, not just this call.
		defer func() {
			if err := recover(); err != nil {
				reporter <- &proto.ProgressMetrics{
					FinalReforgeResult: &proto.ReforgeOptimizeResult{Error: core.RecoveredError(err)},
				}
				close(reporter)
			}
		}()
		signals, err := simsignals.RegisterWithId(requestId)
		if err != nil {
			reporter <- &proto.ProgressMetrics{
				FinalReforgeResult: &proto.ReforgeOptimizeResult{
					Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()},
				},
			}
			close(reporter)
			return
		}
		defer simsignals.UnregisterId(requestId)
		result := reforgeoptimizer.OptimizeAsync(req, signals)
		reporter <- &proto.ProgressMetrics{FinalReforgeResult: result}
		close(reporter)
	}()
	go processAsyncProgress(args[1], reporter)
	return js.Undefined()
}

func raidSim(this js.Value, args []js.Value) any {
	rsr := &proto.RaidSimRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), rsr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := core.RunRaidSim(rsr)

	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}

	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

func raidSimJson(this js.Value, args []js.Value) any {
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(getArgsJson(args[0]), rsr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := core.RunRaidSim(rsr)

	output, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	response := js.ValueOf(string(output))
	return response
}

func statWeights(this js.Value, args []js.Value) any {
	swr := &proto.StatWeightsRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), swr); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := core.StatWeights(swr)

	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}

	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

func statWeightRequests(this js.Value, args []js.Value) any {
	req := &proto.StatWeightsRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}

	res := core.StatWeightRequests(req)

	outbytes, err := googleProto.Marshal(res)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

func statWeightCompute(this js.Value, args []js.Value) any {
	req := &proto.StatWeightsCalcRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}

	res := core.StatWeightCompute(req)

	outbytes, err := googleProto.Marshal(res)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

func raidSimResultCombination(this js.Value, args []js.Value) any {
	combRequest := &proto.RaidSimResultCombinationRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), combRequest); err != nil {
		log.Printf("Failed to parse RaidSimResultCombinationRequest: %s", err)
		return nil
	}

	combineRes := func() (res *proto.RaidSimResult) {
		defer func() {
			if err := recover(); err != nil {
				res = &proto.RaidSimResult{Error: core.RecoveredError(err)}
			}
		}()
		return core.CombineConcurrentSimResults(combRequest.Results, combRequest.Debug)
	}()

	outbytes, err := googleProto.Marshal(combineRes)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal RaidSimResult: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

func bulkCombinationCount(this js.Value, args []js.Value) any {
	request := &proto.BulkCombinationCountRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), request); err != nil {
		log.Printf("Failed to parse BulkCombinationCountRequest: %s", err)
		return nil
	}

	result := bulk.BulkCombinationCount(request)
	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal BulkCombinationCountResult: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)
	return outArray
}

func bulkCandidates(this js.Value, args []js.Value) any {
	request := &proto.BulkCandidatesRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), request); err != nil {
		log.Printf("Failed to parse BulkCandidatesRequest: %s", err)
		return nil
	}

	result := bulk.BulkCandidates(request)
	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal BulkCandidatesResult: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)
	return outArray
}

func abortById(this js.Value, args []js.Value) any {
	abortRequest := &proto.AbortRequest{}
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), abortRequest); err != nil {
		log.Printf("Failed to parse AbortRequest: %s", err)
		return nil
	}

	success := simsignals.AbortById(abortRequest.RequestId)

	outbytes, err := googleProto.Marshal(&proto.AbortResponse{
		RequestId:    abortRequest.RequestId,
		WasTriggered: success,
	})
	if err != nil {
		log.Printf("[ERROR] Failed to marshal AbortResponse: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)

	return outArray
}

// The name table SIML requests read and write names with: lib.wasm is built without the with_db tag,
// so it holds none of its own.
var simlNames *siml.Names

// Reads args[0], the bytes of sim/siml/names.json, as the name table. Gives the error, or "" once it is read.
func setSimlNames(this js.Value, args []js.Value) any {
	names, err := siml.ParseNames(getArgsBinary(args[0]))
	if err != nil {
		return js.ValueOf(err.Error())
	}
	simlNames = names
	return js.ValueOf("")
}

// Answers the SIML request in args[0] with handle, or nil when the request does not unmarshal.
func simlCall[Req, Res googleProto.Message](args []js.Value, req Req, handle func(Req, *siml.Names) Res) any {
	return protoCall(args, req, func(req Req) Res { return handle(req, simlNames) })
}

// Starts run on the request in args[0] with the id in args[2], and hands each progress message to the function in
// args[1]; nil when the request does not unmarshal. run starts its own goroutine.
func asyncProtoCall[Req googleProto.Message](args []js.Value, req Req, run func(Req, chan *proto.ProgressMetrics, string)) any {
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	reporter := make(chan *proto.ProgressMetrics, 100)
	run(req, reporter, readRequestId(args[2]))
	go processAsyncProgress(args[1], reporter)
	return js.Undefined()
}

// Answers the request in args[0] with handle as a Uint8Array, or nil when the request does not unmarshal.
func protoCall[Req, Res googleProto.Message](args []js.Value, req Req, handle func(Req) Res) any {
	if err := googleProto.Unmarshal(getArgsBinary(args[0]), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	result := handle(req)
	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	outArray := js.Global().Get("Uint8Array").New(len(outbytes))
	js.CopyBytesToJS(outArray, outbytes)
	return outArray
}

// A missing argument renders as js.Value strings like "<undefined>", which must be treated as no id
// (an empty id makes the signal API return its error).
func readRequestId(arg js.Value) string {
	if arg.Type() != js.TypeString {
		return ""
	}
	return arg.String()
}

func getArgsBinary(value js.Value) []byte {
	data := make([]byte, value.Get("length").Int())
	js.CopyBytesToGo(data, value)
	return data
}

func getArgsJson(value js.Value) []byte {
	str := value.String()
	return []byte(str)
}

func processAsyncProgress(progFunc js.Value, reporter chan *proto.ProgressMetrics) {
	for progMetric := range reporter {
		outbytes, err := googleProto.Marshal(progMetric)
		if err != nil {
			log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
			return
		}

		outArray := js.Global().Get("Uint8Array").New(len(outbytes))
		js.CopyBytesToJS(outArray, outbytes)
		progFunc.Invoke(outArray)

		if core.IsFinalProgress(progMetric) {
			return
		}
	}
}
