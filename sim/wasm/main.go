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

	export("computeStats", core.ComputeStatsRecovered)
	js.Global().Set("computeStatsJson", js.FuncOf(computeStatsJson))
	export("reforgeOptimize", reforgeOptimize)
	exportAsync("reforgeOptimizeAsync", reforgeoptimizer.OptimizeWithProgress)
	export("raidSim", core.RunRaidSim)
	js.Global().Set("raidSimJson", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCallJSON(args, &proto.RaidSimRequest{}, core.RunRaidSim)
	}))
	exportAsync("raidSimAsync", core.RunRaidSimAsync)
	// A whole Batch run in this worker. The page sends the candidates: nothing here generates them.
	exportAsync("bulkSimAsync", bulk.BulkSimAsync)
	export("bulkCombinationCount", bulk.BulkCombinationCount)
	export("bulkCandidates", bulk.BulkCandidates)
	export("statWeights", core.StatWeights)
	exportAsync("statWeightsAsync", core.StatWeightsAsync)
	export("statWeightRequests", core.StatWeightRequests)
	export("statWeightCompute", core.StatWeightCompute)
	exportAsync("statSweepAsync", core.StatSweepAsync)
	export("statSweepRequests", core.StatSweepRequests)
	export("roundDecide", core.RoundDecide)
	export("resolvePresims", core.ResolvePresims)
	export("raidSimResultCombinationOpen", core.RaidSimResultCombinationOpen)
	export("raidSimResultCombinationAdd", core.RaidSimResultCombinationAdd)
	export("raidSimResultCombinationClose", core.RaidSimResultCombinationClose)
	export("bulkRankingOpen", bulk.BulkRankingOpen)
	export("bulkRankingDecide", bulk.BulkRankingDecide)
	export("bulkRankingClose", func(request *proto.BulkRankingCloseRequest) *proto.BulkRankingCloseRequest {
		bulk.BulkRankingClose(request)
		return request
	})
	export("abortById", core.Abort)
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

// Gives the page handle as the function name, a protoCall.
func export[Req, Res googleProto.Message](name string, handle func(Req) Res) {
	js.Global().Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		return protoCall(args, core.NewMessage[Req](), handle)
	}))
}

// Gives the page run as the function name, an asyncProtoCall.
func exportAsync[Req googleProto.Message](name string, run func(Req, chan *proto.ProgressMetrics, string)) {
	js.Global().Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		return asyncProtoCall(args, core.NewMessage[Req](), run)
	}))
}

func computeStatsJson(this js.Value, args []js.Value) any {
	log.Printf("Compute stats request: %s", getArgsJson(args[0]))
	return protoCallJSON(args, &proto.ComputeStatsRequest{}, core.ComputeStatsRecovered)
}

// Optimizes under the request's own id, with a panic as the result's error.
func reforgeOptimize(request *proto.ReforgeOptimizeRequest) (result *proto.ReforgeOptimizeResult) {
	defer core.RecoverUnlessTest(false, func(err *proto.ErrorOutcome) { result = &proto.ReforgeOptimizeResult{Error: err} })
	signals, err := simsignals.RegisterWithId(request.GetRequestId())
	if err != nil {
		return &proto.ReforgeOptimizeResult{Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()}}
	}
	defer simsignals.UnregisterId(request.GetRequestId())
	return reforgeoptimizer.OptimizeAsync(request, signals)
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
// args[1]. It returns nil when the request does not unmarshal. run starts its own goroutine.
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
	return bytesToJS(outbytes)
}

// protoCall with JSON strings, the answer's fields all present.
func protoCallJSON[Req, Res googleProto.Message](args []js.Value, req Req, handle func(Req) Res) any {
	if err := protojson.Unmarshal(getArgsJson(args[0]), req); err != nil {
		log.Printf("Failed to parse request: %s", err)
		return nil
	}
	output, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(handle(req))
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		return nil
	}
	return js.ValueOf(string(output))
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

func bytesToJS(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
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

		progFunc.Invoke(bytesToJS(outbytes))

		if core.IsFinalProgress(progMetric) {
			return
		}
	}
}
