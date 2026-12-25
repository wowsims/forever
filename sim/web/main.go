package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof"
	"net/url"
	"os"
	"os/signal"
	"runtime/pprof"
	"strings"
	"sync"
	"syscall"
	"time"

	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/pkg/browser"
	dist "github.com/wowsims/forever/binary_dist"
	"github.com/wowsims/forever/sim"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/bulk"
	proto "github.com/wowsims/forever/sim/core/proto"
	reforgeoptimizer "github.com/wowsims/forever/sim/core/reforge_optimizer"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/errorreport"
	"github.com/wowsims/forever/sim/selfupdate"
	"github.com/wowsims/forever/sim/siml"

	googleProto "google.golang.org/protobuf/proto"
)

func init() {
	sim.RegisterAll()
}

var (
	Version string
	updater *selfupdate.Updater // nil when self-update cannot be set up.
)

const versionRecheckInterval = time.Hour

type versionInfo struct {
	Version   string `json:"version"`
	Outdated  int    `json:"outdated"`  // 0 unknown, 1 current, 2 a newer release exists.
	Latest    string `json:"latest"`    // The newer release's tag, "" when there is none.
	CanUpdate bool   `json:"canUpdate"` // A newer release exists and the executable's folder is writable.
	SentryDSN string `json:"sentryDsn"` // Where the page reports its errors, "" when reporting is off (ui/tracking/sentry_init.ts).
}

// What the last successful check found, as /version reports it.
var (
	versionMu   sync.Mutex
	versionSeen versionInfo
)

// Checks for a newer release and records the result. A failed check keeps the previous one.
func checkVersion(timeout time.Duration) *selfupdate.Release {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	rel, err := updater.Check(ctx)
	if err != nil {
		return nil
	}
	writable := rel != nil && updater.CanWrite()
	versionMu.Lock()
	defer versionMu.Unlock()
	if rel == nil {
		versionSeen = versionInfo{Outdated: 1}
	} else {
		versionSeen = versionInfo{Outdated: 2, Latest: rel.Tag, CanUpdate: writable}
	}
	return rel
}

// Before the server listens and the browser opens, updates to a newer release and restarts with the same flags. A
// failed update leaves this version running with a notice.
func updateOnStartup() {
	rel := checkVersion(10 * time.Second)
	if rel == nil {
		return
	}
	notice := fmt.Sprintf("New version of simulator available: %s\n\tDownload at: %s\n", rel.Tag, rel.URL)
	if selfupdate.Restarted() {
		fmt.Print(notice)
		return
	}
	fmt.Printf("Updating to %s...\n", rel.Tag)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := updater.Apply(ctx, rel); err != nil {
		errorreport.UpdateError("apply", err)
		fmt.Printf("Could not update: %s\n", err)
		fmt.Print(notice)
		return
	}
	fmt.Printf("Updated to %s, restarting.\n", rel.Tag)
	if err := updater.Restart(os.Args[1:]); err != nil {
		errorreport.UpdateError("restart", err)
		fmt.Printf("Could not restart: %s\n\tStart the simulator again to run %s.\n", err, rel.Tag)
	}
}

func main() {
	defer errorreport.OnExit()
	if Version == "" {
		Version = "development"
	}
	var useFS = flag.Bool("usefs", false, "Use local file system for client files. Set to true during development.")
	var wasm = flag.Bool("wasm", false, "Use wasm for sim instead of web server apis. Can only be used with usefs=true")
	var simName = flag.String("sim", "", "Name of simulator to launch (ex: balance_druid, elemental_shaman, etc)")
	var host = flag.String("host", "localhost:3333", "URL to host the interface on.")
	var launch = flag.Bool("launch", true, "auto launch browser")
	var skipVersionCheck = flag.Bool("nvc", false, "set true to skip version check")

	flag.Parse()

	fmt.Printf("Version: %s\n", Version)
	if err := errorreport.Init("server", Version); err != nil {
		log.Printf("Error reporting is unavailable: %s", err)
	} else if errorreport.DSN(Version) != "" {
		fmt.Println("Error reports are on. Set DO_NOT_TRACK=1 to turn them off.")
	}
	if u, err := selfupdate.ForExecutable("wowsimforever", Version); err != nil {
		log.Printf("Self-update is unavailable: %s", err)
	} else {
		updater = u
		go updater.RemoveOld()
		if !*skipVersionCheck && Version != "development" {
			updateOnStartup()
			go func() {
				for range time.Tick(versionRecheckInterval) {
					checkVersion(time.Minute)
				}
			}()
		}
	}

	// Warm up the reforge optimizer's HiGHS WASM runtime in the background so the one-time
	// module compile happens at startup instead of stalling the first /reforgeOptimizeAsync request.
	go func() {
		if err := reforgeoptimizer.WarmUp(); err != nil {
			fmt.Printf("reforge optimizer warm-up failed: %v\n", err)
		}
	}()

	s := &server{
		progMut:         sync.RWMutex{},
		asyncProgresses: map[string]*asyncProgress{},
	}
	s.runServer(*useFS, *host, *launch, *simName, *wasm, bufio.NewReader(os.Stdin))
}

// Handlers to decode and handle each proto function
var handlers = map[string]apiHandler{
	"/raidSim": {msg: func() googleProto.Message { return &proto.RaidSimRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return core.RunRaidSim(msg.(*proto.RaidSimRequest))
	}},
	"/statWeights": {msg: func() googleProto.Message { return &proto.StatWeightsRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return core.StatWeights(msg.(*proto.StatWeightsRequest))
	}},
	"/statWeightRequests": {msg: func() googleProto.Message { return &proto.StatWeightsRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return core.StatWeightRequests(msg.(*proto.StatWeightsRequest))
	}},
	"/statWeightCompute": {msg: func() googleProto.Message { return &proto.StatWeightsCalcRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return core.StatWeightCompute(msg.(*proto.StatWeightsCalcRequest))
	}},
	"/computeStats": {msg: func() googleProto.Message { return &proto.ComputeStatsRequest{} }, handle: func(msg googleProto.Message) (result googleProto.Message) {
		// As sim/wasm answers a panic.
		defer core.RecoverUnlessTest(false, func(err *proto.ErrorOutcome) { result = &proto.ComputeStatsResult{ErrorResult: err.Message} })
		return core.ComputeStats(msg.(*proto.ComputeStatsRequest))
	}},
	"/bulkCombinationCount": {msg: func() googleProto.Message { return &proto.BulkCombinationCountRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return bulk.BulkCombinationCount(msg.(*proto.BulkCombinationCountRequest))
	}},
	"/bulkCandidates": {msg: func() googleProto.Message { return &proto.BulkCandidatesRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		return bulk.BulkCandidates(msg.(*proto.BulkCandidatesRequest))
	}},
	"/abortById": {msg: func() googleProto.Message { return &proto.AbortRequest{} }, handle: func(msg googleProto.Message) googleProto.Message {
		requestId := msg.(*proto.AbortRequest).RequestId
		triggered := simsignals.AbortById(requestId)
		return &proto.AbortResponse{RequestId: requestId, WasTriggered: triggered}
	}},
	"/simlParse": simlHandler(func() *proto.SimlParseRequest { return &proto.SimlParseRequest{} }, siml.ParseRequest,
		func(err string) *proto.SimlParseResult { return &proto.SimlParseResult{Error: err} }),
	"/simlPrint": simlHandler(func() *proto.SimlPrintRequest { return &proto.SimlPrintRequest{} }, siml.PrintRequest,
		func(err string) *proto.SimlPrintResult { return &proto.SimlPrintResult{Error: err} }),
}

// The site the server serves, which holds the name table SIML requests read with.
var siteFS fs.FS

var (
	simlNamesMu    sync.Mutex
	simlNamesTable *siml.Names
)

// sim/siml/names.json, as the site serves it, read on the first SIML request that finds it: the server is built
// without the with_db tag, so it holds no table of its own.
func simlNames() (*siml.Names, error) {
	simlNamesMu.Lock()
	defer simlNamesMu.Unlock()
	if simlNamesTable != nil {
		return simlNamesTable, nil
	}
	data, err := fs.ReadFile(siteFS, "forever/siml_names.json")
	if err != nil {
		return nil, err
	}
	names, err := siml.ParseNames(data)
	if err == nil {
		simlNamesTable = names
	}
	return names, err
}

// The handler of a SIML request. A name table that does not read answers with the reason, from failed.
func simlHandler[Req, Res googleProto.Message](newReq func() Req, handle func(Req, *siml.Names) Res, failed func(string) Res) apiHandler {
	return apiHandler{msg: func() googleProto.Message { return newReq() }, handle: func(msg googleProto.Message) googleProto.Message {
		names, err := simlNames()
		if err != nil {
			return failed(fmt.Sprintf("the SIML name table does not read: %s", err))
		}
		return handle(msg.(Req), names)
	}}
}

var asyncAPIHandlers = map[string]asyncAPIHandler{
	"/raidSimAsync": {msg: func() googleProto.Message { return &proto.RaidSimRequest{} }, handle: func(msg googleProto.Message, reporter chan *proto.ProgressMetrics, requestId string) {
		core.RunRaidSimConcurrentAsync(msg.(*proto.RaidSimRequest), reporter, requestId)
	}, errorProgress: func(errorOutcome *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalRaidResult: &proto.RaidSimResult{Error: errorOutcome}}
	}},
	"/statWeightsAsync": {msg: func() googleProto.Message { return &proto.StatWeightsRequest{} }, handle: func(msg googleProto.Message, reporter chan *proto.ProgressMetrics, requestId string) {
		core.StatWeightsAsync(msg.(*proto.StatWeightsRequest), reporter, requestId)
	}, errorProgress: func(errorOutcome *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalWeightResult: &proto.StatWeightsResult{Error: errorOutcome}}
	}},
	"/statSweepAsync": {msg: func() googleProto.Message { return &proto.StatSweepRequest{} }, handle: func(msg googleProto.Message, reporter chan *proto.ProgressMetrics, requestId string) {
		core.StatSweepAsync(msg.(*proto.StatSweepRequest), reporter, requestId)
	}, errorProgress: func(errorOutcome *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalSweepResult: &proto.StatSweepResult{Error: errorOutcome}}
	}},
	"/bulkSimAsync": {msg: func() googleProto.Message { return &proto.BulkSimRequest{} }, handle: func(msg googleProto.Message, reporter chan *proto.ProgressMetrics, requestId string) {
		BulkSimAsync(msg.(*proto.BulkSimRequest), reporter, requestId)
	}, errorProgress: func(errorOutcome *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalBulkSimResult: &proto.BulkSimResult{Error: errorOutcome}}
	}},
	"/reforgeOptimizeAsync": {msg: func() googleProto.Message { return &proto.ReforgeOptimizeRequest{} }, handle: func(msg googleProto.Message, reporter chan *proto.ProgressMetrics, requestId string) {
		ReforgeOptimizeAsync(msg.(*proto.ReforgeOptimizeRequest), reporter, requestId)
	}, errorProgress: func(errorOutcome *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalReforgeResult: &proto.ReforgeOptimizeResult{Error: errorOutcome}}
	}},
}

const asyncProgressSilenceTimeout = 10 * time.Minute

// A run whose progress no one reads for this long, and a tenth more, is aborted: its page went away without sending the
// abort, as after a crash or a killed browser. The page polls from a dedicated Web Worker every 50 ms. Even throttled as
// Chrome throttles a hidden page's own timers, to one wake a minute, it polls several times within this.
const asyncProgressPollTimeout = 5 * time.Minute

func ReforgeOptimizeAsync(request *proto.ReforgeOptimizeRequest, progress chan *proto.ProgressMetrics, requestId string) {
	if requestId == "" {
		requestId = request.GetRequestId()
	}
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{
			FinalReforgeResult: &proto.ReforgeOptimizeResult{
				Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()},
			},
		}
		close(progress)
		return
	}

	go func() {
		defer simsignals.UnregisterId(requestId)
		defer close(progress)
		defer func() {
			if err := recover(); err != nil {
				errStr := core.RecoveredError(err).Message
				log.Printf("[ERROR] Reforge optimization panicked: %s", errStr)
				progress <- &proto.ProgressMetrics{
					FinalReforgeResult: &proto.ReforgeOptimizeResult{Error: &proto.ErrorOutcome{Message: errStr}},
				}
			}
		}()
		progress <- &proto.ProgressMetrics{
			FinalReforgeResult: reforgeoptimizer.OptimizeAsync(request, signals),
		}
	}()
}

type server struct {
	progMut         sync.RWMutex
	asyncProgresses map[string]*asyncProgress
}

type apiHandler struct {
	msg    func() googleProto.Message
	handle func(googleProto.Message) googleProto.Message
}
type asyncAPIHandler struct {
	msg    func() googleProto.Message
	handle func(googleProto.Message, chan *proto.ProgressMetrics, string)
	// Wraps a request-level failure in the endpoint's own final result type, so the client's
	// consumer for this endpoint sees the error.
	errorProgress func(*proto.ErrorOutcome) *proto.ProgressMetrics
}

func (s *server) handleAsyncAPI(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	endpoint := r.URL.Path
	handler, ok := asyncAPIHandlers[endpoint]
	if !ok {
		log.Printf("Invalid Endpoint: %s", endpoint)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	msg := handler.msg()
	if err := googleProto.Unmarshal(body, msg); err != nil {
		message := fmt.Sprintf("Failed to parse %s request: %s\n(%s)", endpoint, err.Error(), protoParsePreview(body))
		log.Print(message)
		outcome := &proto.ErrorOutcome{Message: message}
		errorreport.SimError(outcome, nil)
		simProgress := s.addNewSim()
		simProgress.latestProgress.Store(handler.errorProgress(outcome))
		// With no run behind it, a poll reads the error, or the poll check drops it unread.
		go s.drainAsync(simProgress, nil, "", asyncProgressPollTimeout)
		s.writeAsyncAPIResult(w, simProgress.id)
		return
	}

	reporter := make(chan *proto.ProgressMetrics, 100)
	requestId := r.URL.Query().Get("requestId")
	ended := errorreport.StartRun(endpoint, msg)
	handler.handle(msg, reporter, requestId)

	// Generate a new async simulation
	simProgress := s.addNewSim()
	simProgress.ended = func(outcome *proto.ErrorOutcome, iterations int32) {
		ended(outcome, iterations)
		if outcome != nil {
			// Parts of the run may still use msg.
			sent := handler.msg()
			googleProto.Unmarshal(body, sent)
			errorreport.SimError(outcome, sent)
		}
	}
	go s.drainAsync(simProgress, reporter, requestId, asyncProgressPollTimeout)

	s.writeAsyncAPIResult(w, simProgress.id)
}

// Stores each progress the run reports, until a poll reads the final one. If no one reads its progress for pollTimeout
// and a tenth more, the run is aborted, and a final progress no one reads for as long is dropped. A run that reports
// nothing for asyncProgressSilenceTimeout and a tenth more is aborted and dropped, polled or not.
func (s *server) drainAsync(simProgress *asyncProgress, reporter chan *proto.ProgressMetrics, requestId string, pollTimeout time.Duration) {
	defer func() {
		s.progMut.Lock()
		delete(s.asyncProgresses, simProgress.id)
		s.progMut.Unlock()
	}()
	silence := time.NewTimer(asyncProgressSilenceTimeout)
	defer silence.Stop()
	pollCheck := time.NewTimer(pollTimeout)
	defer pollCheck.Stop()
	inGrace, silenceGrace := false, false
	for {
		select {
		case <-simProgress.finalRead:
			return
		case <-silence.C:
			if !silenceGrace {
				// On waking, as for the poll check, the run gets a tenth more to report again.
				silenceGrace = true
				silence.Reset(asyncProgressSilenceTimeout / 10)
				break
			}
			// Nothing drains reporter after this, so the pipeline behind it would block
			// on a full buffer for the process lifetime.
			if requestId != "" {
				simsignals.AbortById(requestId)
			}
			return
		case <-pollCheck.C:
			since := time.Since(*simProgress.lastPoll.Load())
			switch {
			case since < pollTimeout:
				inGrace = false
				pollCheck.Reset(pollTimeout - since)
			case !inGrace:
				// Go's timers on Windows count the time a machine sleeps, so one fires on waking, before the
				// page's next poll.
				inGrace = true
				pollCheck.Reset(pollTimeout / 10)
			case reporter == nil || requestId == "":
				// An unread final progress, or a run with no signal to abort, is dropped.
				return
			default:
				// The entry stays a timeout more, so a page that comes back reads the aborted outcome. The run keeps
				// reporting until its abort lands, so this keeps draining reporter. A bulk sim registers its id
				// twice, and an abort between the two misses, so it is tried again a timeout and a tenth later.
				simsignals.AbortById(requestId)
				inGrace = false
				pollCheck.Reset(pollTimeout)
			}
		case progMetric := <-reporter:
			if progMetric == nil {
				return
			}
			silenceGrace = false
			silence.Reset(asyncProgressSilenceTimeout)
			simProgress.latestProgress.Store(progMetric)
			if core.IsFinalProgress(progMetric) {
				simProgress.ended(finalError(progMetric), progMetric.FinalRaidResult.GetIterationsDone())
				// What is left is a poll reading the final progress, or the poll check dropping it a timeout and a
				// tenth from now, as a page gone quiet gets after an abort.
				reporter = nil
				silence.Stop()
				inGrace = false
				pollCheck.Reset(pollTimeout)
			}
		}
	}
}

// The error a run's final progress holds, nil when it has none.
func finalError(progress *proto.ProgressMetrics) *proto.ErrorOutcome {
	return cmp.Or(progress.FinalRaidResult.GetError(), progress.FinalWeightResult.GetError(), progress.FinalBulkSimResult.GetError(),
		progress.FinalReforgeResult.GetError(), progress.FinalSweepResult.GetError())
}

func (s *server) writeAsyncAPIResult(w http.ResponseWriter, progressId string) {
	protoResult := &proto.AsyncAPIResult{ProgressId: progressId}
	outbytes, err := googleProto.Marshal(protoResult)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/x-protobuf")
	w.Write(outbytes)
}

func (s *server) setupAsyncServer() {
	// All async handlers here will call the addNewSim, generating a new UUID and cached progress state.
	for route := range asyncAPIHandlers {
		http.Handle(route, corsMiddleware(http.HandlerFunc(s.handleAsyncAPI)))
	}

	// asyncProgress will fetch the current progress of a simulation by its UUID.
	http.Handle("/asyncProgress", corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return
		}
		msg := &proto.AsyncAPIResult{}
		if err := googleProto.Unmarshal(body, msg); err != nil {
			log.Printf("Failed to parse /asyncProgress request: %s (%s)", err.Error(), protoParsePreview(body))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Read lock the map of all progress statuses, fetching current one.
		s.progMut.RLock()
		progress, ok := s.asyncProgresses[msg.ProgressId]
		s.progMut.RUnlock()
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		latest := progress.latestProgress.Load().(*proto.ProgressMetrics)
		outbytes, err := googleProto.Marshal(latest)
		if err != nil {
			log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Add("Content-Type", "application/x-protobuf")
		if _, err := w.Write(outbytes); err != nil {
			// Nothing reached the client, so leave the cached progress in place for the next poll.
			log.Printf("[ERROR] Failed to write async progress response: %s", err.Error())
			return
		}
		progress.polled()

		// If this was the last result, delete the cache for this simulation.
		if core.IsFinalProgress(latest) {
			s.progMut.Lock()
			if _, ok := s.asyncProgresses[msg.ProgressId]; ok {
				delete(s.asyncProgresses, msg.ProgressId)
				close(progress.finalRead)
			}
			s.progMut.Unlock()
		}
	})))
}

func protoParsePreview(body []byte) string {
	previewLen := min(len(body), 16)
	return fmt.Sprintf("len=%d first_bytes=% x ascii=%q", len(body), body[:previewLen], body[:previewLen])
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// Held from the start of an update until the restart, so a second request cannot run one alongside it.
var updating sync.Mutex

// Installs the newest release and restarts on it, answering 202 with the new version before the restart.
func handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSONError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	// The API answers any origin, but another site must not be able to restart the simulator. The Host check stops a
	// site that points a DNS name of its own at this machine.
	if origin := r.Header.Get("Origin"); origin != "" {
		if u, err := url.Parse(origin); err != nil || u.Host != r.Host || !servedHost(r.Host) {
			writeJSONError(w, http.StatusForbidden, "updates are only started from the simulator's own page")
			return
		}
	}
	if updater == nil {
		writeJSONError(w, http.StatusConflict, "self-update is unavailable")
		return
	}
	if !updating.TryLock() {
		writeJSONError(w, http.StatusConflict, "an update is already running")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	rel, err := updater.Check(ctx)
	if errors.Is(err, selfupdate.ErrDevelopmentBuild) || (err == nil && rel == nil) {
		updating.Unlock()
		message := "no newer release"
		if err != nil {
			message = err.Error()
		}
		writeJSONError(w, http.StatusConflict, message)
		return
	}
	if err == nil {
		if err = updater.Apply(ctx, rel); err != nil {
			errorreport.UpdateError("apply", err)
		}
	}
	if err != nil {
		updating.Unlock()
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("Updated to %s, restarting.", rel.Tag)
	writeJSON(w, http.StatusAccepted, map[string]string{"version": rel.Tag})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		// Frees the port and drops the page's open connections, so its /version polling reaches the new process.
		httpServer.Close()
		errorreport.Flush()
		if err := updater.Restart(restartArgs(os.Args[1:])); err != nil {
			errorreport.UpdateError("restart", err)
			errorreport.Flush()
			log.Printf("Could not restart: %s. Start the simulator again to run %s.", err, rel.Tag)
			os.Exit(1)
		}
	}()
}

// The process's flags with --launch=false, so the restart opens no second browser tab. It goes first because flag
// parsing stops at the first argument that is not a flag.
func restartArgs(args []string) []string {
	kept := []string{"--launch=false"}
	for _, arg := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if strings.HasPrefix(arg, "-") && name == "launch" {
			continue
		}
		kept = append(kept, arg)
	}
	return kept
}

// The host part of the -host flag; "", 0.0.0.0 or :: when the server listens on every address.
var listenHost string

// Whether a request's Host names this server: a loopback name, the -host flag's host, or any IP address when the
// server listens on every address, as other machines on the network reach it by IP. Any other DNS name is refused.
func servedHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	if listenHost == "" || listenHost == "0.0.0.0" || listenHost == "::" {
		return net.ParseIP(host) != nil
	}
	return host == listenHost
}

// The server /update closes before the restart. net/http still logs a handler's panic after Sentry has it.
var httpServer = &http.Server{Handler: sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(http.DefaultServeMux)}

// Listens on host. A process restarted after an update retries for a few seconds, in case the port is not free yet.
func listen(host string) (net.Listener, error) {
	listener, err := net.Listen("tcp", host)
	for i := 0; err != nil && selfupdate.Restarted() && i < 20; i++ {
		time.Sleep(250 * time.Millisecond)
		listener, err = net.Listen("tcp", host)
	}
	return listener, err
}

func (s *server) runServer(useFS bool, host string, launchBrowser bool, simName string, wasm bool, inputReader *bufio.Reader) {
	s.setupAsyncServer()
	listenHost, _, _ = net.SplitHostPort(host)

	var fs http.Handler
	if useFS {
		log.Printf("Using local file system for development.")
		fs = http.FileServer(http.Dir("./dist"))
		siteFS = os.DirFS("./dist")
	} else {
		log.Printf("Embedded file server running.")
		fs = http.FileServer(http.FS(dist.FS))
		siteFS = dist.FS
	}

	for route := range handlers {
		http.Handle(route, corsMiddleware(http.HandlerFunc(handleAPI)))
	}

	http.HandleFunc("/version", func(resp http.ResponseWriter, req *http.Request) {
		versionMu.Lock()
		msg := versionSeen
		versionMu.Unlock()
		msg.Version = Version
		msg.SentryDSN = errorreport.DSN(Version)
		writeJSON(resp, http.StatusOK, msg)
	})
	http.HandleFunc("/update", handleUpdate)
	http.HandleFunc("/", func(resp http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/" {
			http.Redirect(resp, req, "/forever/", http.StatusPermanentRedirect)
			return
		}
		resp.Header().Add("Cache-Control", "no-cache")
		if strings.HasSuffix(req.URL.Path, ".wasm") {
			resp.Header().Set("Content-Type", "application/wasm")
		}
		if strings.HasSuffix(req.URL.Path, ".js") {
			resp.Header().Set("Content-Type", "application/javascript")
		}
		if !useFS || (useFS && !wasm) {
			if strings.HasSuffix(req.URL.Path, "sim_worker.js") {
				req.URL.Path = strings.Replace(req.URL.Path, "sim_worker.js", "net_worker.js", 1)
			}
		}
		fs.ServeHTTP(resp, req)
	})

	if launchBrowser {
		if strings.HasPrefix(host, ":") {
			host = "localhost" + host
		}
		url := fmt.Sprintf("http://%s/forever/%s", host, simName)
		log.Printf("Launching interface on %s", url)
		go func() {
			err := browser.OpenURL(url)
			if err != nil {
				fmt.Printf("Error launching browser: %#v\n", err.Error())
				fmt.Printf("You will need to manually open your web browser to %s\n", url)
			}
		}()
	}

	go func() {
		// Launch server!
		listener, err := listen(host)
		if err != nil {
			log.Printf("Failed to listen on %s: %s", host, err)
			os.Exit(1)
		}
		// Serve returns ErrServerClosed only when /update closes the server for the restart.
		if err := httpServer.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Failed to shutdown server: %s", err)
			exit(1)
		}
	}()

	// used to read a CTRL+C
	c := make(chan os.Signal, 10)
	signal.Notify(c, syscall.SIGINT)

	go func() {
		<-c
		log.Printf("Shutting down")
		exit(0)
	}()
	fmt.Printf("Enter Command... '?' for list\n")
	for {
		fmt.Printf("> ")
		text, err := inputReader.ReadString('\n')
		if err != nil {
			// block forever
			<-c
			exit(-1)
		}
		if len(text) == 0 {
			continue
		}
		command := strings.TrimSpace(text)
		switch command {
		case "profile":
			filename := fmt.Sprintf("profile_%d.cpu", time.Now().Unix())
			fmt.Printf("Running profiling for 15 seconds, output to %s\n", filename)
			f, err := os.Create(filename)
			if err != nil {
				log.Fatal("could not create CPU profile: ", err)
			}
			if err := pprof.StartCPUProfile(f); err != nil {
				log.Fatal("could not start CPU profile: ", err)
			}
			go func() {
				time.Sleep(time.Second * 15)
				pprof.StopCPUProfile()
				f.Close()
				fmt.Printf("Profiling complete.\n> ")
			}()
		case "heap_profile":
			filename := fmt.Sprintf("profile_%d.heap", time.Now().Unix())
			fmt.Printf("Capturing heap snapshot, output to %s\n", filename)
			f, err := os.Create(filename)
			if err != nil {
				log.Fatal("could not create output file: ", err)
			}
			if err := pprof.WriteHeapProfile(f); err != nil {
				log.Fatal("could not capture heap profile: ", err)
			}
			go func() {
				time.Sleep(time.Second)
				f.Close()
				fmt.Printf("Profiling complete.\n> ")
			}()
		case "sims":
			s.progMut.RLock()
			fmt.Printf("Total Sims Running: %d\n", len(s.asyncProgresses))
			for _, v := range s.asyncProgresses {
				latest := (v.latestProgress.Load()).(*proto.ProgressMetrics)
				fmt.Printf("Process: %s (%d sims)\n\t  Progress: %d/%d\n", v.id, latest.TotalSims, latest.CompletedIterations, latest.TotalIterations)
			}
			s.progMut.RUnlock()
		case "quit":
			exit(1)
		case "?":
			fmt.Printf("Commands:\n\tsims - Lists all active async sims running currently.\n\tprofile - start a CPU profile for debugging performance\n\theap_profile - capture a memory snapshot for debugging performance\n\tquit - exits\n\n")
		case "":
			// nothing.
		default:
			fmt.Printf("Unknown command: '%s'", command)
		}
	}
}

func exit(code int) {
	errorreport.Flush()
	os.Exit(code)
}

// The generic handler for any api function using protos.
func handleAPI(w http.ResponseWriter, r *http.Request) {
	endpoint := r.URL.Path

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	handler, ok := handlers[endpoint]
	if !ok {
		log.Printf("Invalid Endpoint: %s", endpoint)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	msg := handler.msg()
	if err := googleProto.Unmarshal(body, msg); err != nil {
		log.Printf("Failed to parse request: %s", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if googleProto.Equal(msg, msg.ProtoReflect().New().Interface()) {
		log.Printf("Request is empty")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ended := errorreport.StartRun(endpoint, msg)
	result := handler.handle(msg)
	switch run := result.(type) {
	case *proto.RaidSimResult:
		ended(run.Error, run.IterationsDone)
	case *proto.StatWeightsResult:
		// /statWeightCompute answers with one too, but runs no sim.
		if endpoint == "/statWeights" {
			ended(run.Error, 0)
		}
	}
	if failed, ok := result.(interface{ GetError() *proto.ErrorOutcome }); ok {
		errorreport.SimError(failed.GetError(), msg)
	} else if stats, ok := result.(*proto.ComputeStatsResult); ok && stats.ErrorResult != "" {
		errorreport.SimError(&proto.ErrorOutcome{Message: stats.ErrorResult}, msg)
	}

	outbytes, err := googleProto.Marshal(result)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal result: %s", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/x-protobuf")
	w.Write(outbytes)
}
