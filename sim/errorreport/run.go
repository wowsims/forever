package errorreport

import (
	"context"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/attribute"
	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

// Starts the clock of a run the server does for endpoint. The returned function ends it: it reports the duration, and
// the speed in iterations per second of a run that states its iterations. The page's own metrics of its runs
// (ui/tracking/metrics.ts) have other names, since a page on this server reports the same run.
func StartRun(endpoint string, request googleProto.Message) func(outcome *proto.ErrorOutcome, iterations int32) {
	started := time.Now()
	attributes := sentry.WithAttributes(attribute.String("endpoint", endpoint), attribute.String("spec", spec(request)))
	return func(outcome *proto.ErrorOutcome, iterations int32) {
		took := time.Since(started)
		ended := "complete"
		if outcome != nil {
			ended = "error"
			if outcome.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted {
				ended = "cancel"
			}
		}
		meter := sentry.NewMeter(context.Background())
		meter.Distribution("server.sim.duration", float64(took.Milliseconds()), sentry.WithUnit(sentry.UnitMillisecond),
			attributes, sentry.WithAttributes(attribute.String("outcome", ended)))
		if outcome == nil && iterations > 0 {
			meter.Distribution("server.sim.speed", float64(iterations)/took.Seconds(), attributes)
		}
	}
}

// The first player's spec, as the field of proto.Player that holds it: "dps_warrior".
func spec(request googleProto.Message) string {
	var player *proto.Player
	switch r := request.(type) {
	case *proto.RaidSimRequest:
		player = firstPlayer(r.Raid)
	case *proto.BulkSimRequest:
		player = firstPlayer(r.BaseRequest.GetRaid())
	case *proto.StatSweepRequest:
		player = firstPlayer(r.BaseRequest.GetRaid())
	case *proto.ReforgeOptimizeRequest:
		player = firstPlayer(r.Raid)
	case *proto.StatWeightsRequest:
		player = r.Player
	}
	message := player.ProtoReflect()
	field := message.WhichOneof(message.Descriptor().Oneofs().ByName("spec"))
	if field == nil {
		return ""
	}
	return string(field.Name())
}

func firstPlayer(raid *proto.Raid) *proto.Player {
	for _, party := range raid.GetParties() {
		for _, player := range party.GetPlayers() {
			return player
		}
	}
	return nil
}
