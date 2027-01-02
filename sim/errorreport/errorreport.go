// Package errorreport sends the errors of the released wowsimforever and wowsimcli binaries, and how long the server's
// runs took, to the project's Sentry.
// sim/wasm must not import it: the page reports for the wasm sim (ui/tracking/sentry.ts).
package errorreport

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/selfupdate"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protopath"
	"google.golang.org/protobuf/reflect/protorange"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Public by design: it only lets a holder send events. ui/tracking/sentry_init.ts holds the same one.
const releaseDSN = "https://dfb57ea910a417b1c3a283552dab376a@o4512644922540032.ingest.de.sentry.io/4512644938203216"

// Where a build of version reports to, "" when it reports nothing. DO_NOT_TRACK turns reporting off, a set SENTRY_DSN
// replaces the target, and an empty one turns reporting off too. Without either, only a release reports.
func DSN(version string) string {
	switch strings.ToLower(os.Getenv("DO_NOT_TRACK")) {
	case "", "0", "false":
	default:
		return ""
	}
	if dsn, ok := os.LookupEnv("SENTRY_DSN"); ok {
		return dsn
	}
	if isRelease(version) {
		return releaseDSN
	}
	return ""
}

// The release build sets the version to its tag. Any other build has none, which the web server calls "development".
func isRelease(version string) bool {
	return version != "" && version != "development"
}

// Starts reporting for the binary of component, "server" or "cli". Without a DSN every other call here does nothing.
func Init(component, version string) error {
	dsn := DSN(version)
	if dsn == "" {
		return nil
	}
	environment, sampleRate, metricsRate := "development", 1.0, 1.0
	if isRelease(version) {
		environment, sampleRate, metricsRate = "native", 0.1, 0.05
	}
	off := &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff}
	return sentry.Init(sentry.ClientOptions{
		Dsn:         dsn,
		Release:     version,
		Environment: environment,
		Tags:        map[string]string{"component": component, "runtime": "native"},
		// Unset, the SDK sends the machine's host name.
		ServerName: component,
		// A kind left out here is collected.
		DataCollection: &sentry.DataCollection{
			UserInfo:    sentry.Set(false),
			Cookies:     off,
			HTTPHeaders: &sentry.HeaderCollectionConfig{Request: off, Response: off},
			HTTPBodies:  []sentry.BodyType{},
			QueryParams: off,
		},
		EnableTracing: true,
		// Only the API calls: the page's files are plain reads, and a running sim is polled every 50 ms.
		TracesSampler: func(ctx sentry.SamplingContext) float64 {
			if !strings.HasPrefix(ctx.Span.Name, "POST ") || ctx.Span.Name == "POST /asyncProgress" {
				return 0
			}
			return sampleRate
		},
		BeforeSendMetric: func(metric *sentry.Metric) *sentry.Metric {
			if rand.Float64() >= metricsRate {
				return nil
			}
			return metric
		},
	})
}

// Sends what is still queued. os.Exit runs no deferred call, so it goes before each exit.
func Flush() {
	sentry.Flush(2 * time.Second)
}

// Deferred first in main: reports the panic that ends it and lets it go on, and sends what is queued.
func OnExit() {
	defer Flush()
	if r := recover(); r != nil {
		sentry.CurrentHub().Recover(r)
		panic(r)
	}
}

// The function a recovered panic came from, in the stack trace core.RecoveredError appends.
var panickedIn = regexp.MustCompile(`(?s)\npanic\(.*?\n(github\.com/wowsims/forever/[^\n]+)\(`)

// Each unknown item or random suffix is the same crash, and so is each aura past the limit.
var sameCrash = regexp.MustCompile(`^(No item with id|No random suffix with id|Over \d+ registered auras)\b.*`)

// The crashes this process has reported. A sim runs many times, and each run of a broken setup crashes alike.
var reportedCrashes sync.Map

// Reports each kind of sim error once, unless it is nil, an abort or a [USER_ERROR], which asks the user to change the
// setup. The report carries the setup in request, which may be nil.
func SimError(outcome *proto.ErrorOutcome, request googleProto.Message) {
	message := outcome.GetMessage()
	if outcome == nil || outcome.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted || strings.HasPrefix(message, "[USER_ERROR]") {
		return
	}
	data, names := setup(request)
	for _, name := range names {
		// A panic can name a unit by its label, "<name> (#1)".
		message = strings.ReplaceAll(message, name+" (#", playerName+" (#")
	}
	// Groups the same crash into one issue, as reportSimError in ui/tracking/sentry.ts does: the full message holds
	// addresses that differ on every run.
	firstLine, _, _ := strings.Cut(message, "\n")
	fingerprint := []string{"sim", sameCrash.ReplaceAllString(firstLine, "$1")}
	if match := panickedIn.FindStringSubmatch(message); match != nil {
		fingerprint = append(fingerprint, match[1])
	}
	if _, reported := reportedCrashes.LoadOrStore(strings.Join(fingerprint, "\n"), true); reported {
		return
	}
	event := sentry.NewEvent()
	event.Level = sentry.LevelError
	event.Tags["component"] = "sim"
	event.Fingerprint = fingerprint
	event.Exception = []sentry.Exception{{Type: "SimError", Value: message}}
	if data != nil {
		event.Attachments = []*sentry.Attachment{{Filename: "request.json", ContentType: "application/json", Payload: data}}
	}
	sentry.CaptureEvent(event)
}

// What the site calls every player.
const playerName = "Player"

// The request as JSON and the names of its players, both nil for a request that holds no setup. A bulk request's is its
// base request. The JSON leaves out the players' names, the notes in a rotation and the names in the encounter, which are
// the user's own text, and the item data. A number replaces each name in the encounter, so a condition still finds its
// boss ability.
func setup(request googleProto.Message) (data []byte, names []string) {
	switch r := request.(type) {
	case *proto.BulkSimRequest:
		request = r.BaseRequest
	case *proto.BulkCandidatesRequest:
		request = r.BaseRequest
	case *proto.ComputeStatsRequest, *proto.RaidSimRequest, *proto.StatWeightsRequest, *proto.StatSweepRequest, *proto.ReforgeOptimizeRequest:
	default:
		return nil, nil
	}
	request = googleProto.Clone(request)
	aliases := map[string]string{}
	alias := func(m protoreflect.Message, field protoreflect.Name) {
		fd := m.Descriptor().Fields().ByName(field)
		if fd == nil || !m.Has(fd) {
			return
		}
		name := m.Get(fd).String()
		if aliases[name] == "" {
			aliases[name] = fmt.Sprintf("Name %d", len(aliases)+1)
		}
		m.Set(fd, protoreflect.ValueOfString(aliases[name]))
	}
	protorange.Range(request.ProtoReflect(), func(path protopath.Values) error {
		if message, ok := path.Index(-1).Value.Interface().(protoreflect.Message); ok {
			alias(message, "ability_name")
			switch m := message.Interface().(type) {
			case *proto.Player:
				if m.Name != "" {
					names = append(names, m.Name)
				}
				m.Name, m.Database = playerName, nil
			case *proto.APLListItem:
				m.Notes = ""
			case *proto.Encounter:
				protorange.Range(message, func(path protopath.Values) error {
					if message, ok := path.Index(-1).Value.Interface().(protoreflect.Message); ok {
						alias(message, "name")
					}
					return nil
				})
			}
		}
		return nil
	})
	data, err := protojson.Marshal(request)
	if err != nil {
		return nil, names
	}
	return data, names
}

// Reports a self-update that failed at step, "apply" or "restart". A folder the user cannot write to and a page closed
// during the update are not failures of ours.
func UpdateError(step string, err error) {
	if errors.Is(err, selfupdate.ErrNotWritable) || errors.Is(err, context.Canceled) {
		return
	}
	// Paths can hold the user's name and stand before the cause: "rename <old> <new>: file busy".
	cause := err.Error()
	if i := strings.LastIndex(cause, ": "); i >= 0 {
		cause = cause[i+2:]
	}
	// The error of a failed download can name the user's IP address.
	if errors.Is(err, selfupdate.ErrDownload) {
		step, cause = "download", "failed"
		if errors.Is(err, context.DeadlineExceeded) {
			cause = "timed out"
		}
	}
	event := sentry.NewEvent()
	event.Level = sentry.LevelError
	event.Fingerprint = []string{"update", step}
	event.Exception = []sentry.Exception{{Type: "UpdateError", Value: step + ": " + cause}}
	sentry.CaptureEvent(event)
}
