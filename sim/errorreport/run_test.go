package errorreport

import (
	"fmt"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func TestStartRun(t *testing.T) {
	player := &proto.Player{Name: "Thrall", Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}}}
	sim := &proto.RaidSimRequest{Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}}}}}
	aborted := &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted}
	for name, test := range map[string]struct {
		request    googleProto.Message
		outcome    *proto.ErrorOutcome
		iterations int32
		want       []string
	}{
		"a sim":            {sim, nil, 1000, []string{"server.sim.duration dps_warrior complete", "server.sim.speed dps_warrior "}},
		"a batch":          {&proto.BulkSimRequest{BaseRequest: sim}, nil, 0, []string{"server.sim.duration dps_warrior complete"}},
		"stat weights":     {&proto.StatWeightsRequest{Player: player}, nil, 0, []string{"server.sim.duration dps_warrior complete"}},
		"an aborted sim":   {sim, aborted, 500, []string{"server.sim.duration dps_warrior cancel"}},
		"a crash":          {sim, &proto.ErrorOutcome{Message: "boom"}, 0, []string{"server.sim.duration dps_warrior error"}},
		"a sim of no raid": {&proto.RaidSimRequest{}, &proto.ErrorOutcome{Message: "boom"}, 0, []string{"server.sim.duration  error"}},
	} {
		t.Run(name, func(t *testing.T) {
			transport := &sentry.MockTransport{}
			if err := sentry.Init(sentry.ClientOptions{Dsn: "https://key@example.com/1", Transport: transport}); err != nil {
				t.Fatal(err)
			}
			StartRun("/raidSim", test.request)(test.outcome, test.iterations)
			sentry.Flush(time.Second)
			var got []string
			for _, event := range transport.Events() {
				for _, metric := range event.Metrics {
					got = append(got, fmt.Sprintf("%s %s %s", metric.Name, metric.Attributes["spec"].AsString(), metric.Attributes["outcome"].AsString()))
				}
			}
			if fmt.Sprint(got) != fmt.Sprint(test.want) {
				t.Errorf("sent %q, want %q", got, test.want)
			}
		})
	}
}
