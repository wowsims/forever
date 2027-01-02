package errorreport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/selfupdate"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
)

func TestDSN(t *testing.T) {
	const other = "https://key@example.com/1"
	unset := "unset"
	for name, test := range map[string]struct {
		version, doNotTrack, sentryDSN, want string
	}{
		"a release reports":                        {"v1.2.3", unset, unset, releaseDSN},
		"a development build does not":             {"development", unset, unset, ""},
		"a build without a version does not":       {"", unset, unset, ""},
		"an empty SENTRY_DSN turns a release off":  {"v1.2.3", unset, "", ""},
		"SENTRY_DSN replaces the target":           {"development", unset, other, other},
		"DO_NOT_TRACK=1 turns a release off":       {"v1.2.3", "1", unset, ""},
		"DO_NOT_TRACK=1 wins over SENTRY_DSN":      {"v1.2.3", "1", other, ""},
		"DO_NOT_TRACK=0 leaves a release as it is": {"v1.2.3", "0", unset, releaseDSN},
	} {
		t.Run(name, func(t *testing.T) {
			for key, value := range map[string]string{"DO_NOT_TRACK": test.doNotTrack, "SENTRY_DSN": test.sentryDSN} {
				// Setenv first, so the test puts the old value back.
				t.Setenv(key, value)
				if value == unset {
					os.Unsetenv(key)
				}
			}
			if got := DSN(test.version); got != test.want {
				t.Errorf("DSN(%q) = %q, want %q", test.version, got, test.want)
			}
		})
	}
}

func TestUpdateError(t *testing.T) {
	for name, test := range map[string]struct {
		err  error
		want string // "" for no report.
	}{
		"a read-only folder": {fmt.Errorf("%w: read-only", selfupdate.ErrNotWritable), ""},
		"a closed page":      {fmt.Errorf("%w a.zip: %w", selfupdate.ErrDownload, context.Canceled), ""},
		"a local path":       {errors.New(`rename C:\Users\PlayerName\sim.exe D:\PlayerName\.sim.old: file busy`), "apply: file busy"},
		"an IP address":      {fmt.Errorf("%w a.zip: %w", selfupdate.ErrDownload, errors.New("403: rate limit exceeded for 203.0.113.77")), "download: failed"},
		"a slow download":    {fmt.Errorf("%w a.zip: %w", selfupdate.ErrDownload, context.DeadlineExceeded), "download: timed out"},
	} {
		t.Run(name, func(t *testing.T) {
			transport := &sentry.MockTransport{}
			if err := sentry.Init(sentry.ClientOptions{Dsn: "https://key@example.com/1", Transport: transport}); err != nil {
				t.Fatal(err)
			}
			UpdateError("apply", test.err)
			var got string
			for _, event := range transport.Events() {
				got += event.Exception[0].Value
			}
			if got != test.want {
				t.Errorf("reported %q, want %q", got, test.want)
			}
		})
	}
}

func TestSimErrorReportsEachCrashOnce(t *testing.T) {
	t.Cleanup(reportedCrashes.Clear)
	transport := &sentry.MockTransport{}
	if err := sentry.Init(sentry.ClientOptions{Dsn: "https://key@example.com/1", Transport: transport}); err != nil {
		t.Fatal(err)
	}
	for _, message := range []string{
		"No item with id: 1\nStack Trace:\n0x1", "No item with id: 2\nStack Trace:\n0x2",
		"No random suffix with id: 212\nStack Trace:\n0x1", "No random suffix with id: 13899\nStack Trace:\n0x2",
		"Over 200 registered auras when registering Ignite-21! There is", "Over 200 registered auras when registering Shoot-2! There is",
		"a crash\nStack Trace:\n0x1", "a crash\nStack Trace:\n0x2",
		"another crash", core.UserError + "Iterations can't be 0 or negative!",
	} {
		SimError(&proto.ErrorOutcome{Message: message}, nil)
	}
	if got := len(transport.Events()); got != 5 {
		t.Errorf("%d reports, want 5: the unknown items, the unknown suffixes, the auras past the limit, a crash and another crash", got)
	}
}

func TestSimErrorAttachesTheSetup(t *testing.T) {
	player := &proto.Player{
		Name:          "Thrall",
		TalentsString: "30303213002",
		Database:      &proto.SimDatabase{Enchants: []*proto.SimEnchant{{EffectId: 8737}}},
		Rotation: &proto.APLRotation{
			PriorityList: []*proto.APLListItem{{Notes: "Written by Thrall", Hide: true}},
			Groups:       []*proto.APLGroup{{Name: "opener", Actions: []*proto.APLListItem{{Notes: "Thrall again"}}}},
		},
	}
	raid := &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}}}}
	sim := &proto.RaidSimRequest{RequestId: "sim", Raid: raid}
	for name, test := range map[string]struct {
		request  googleProto.Message
		attached bool
	}{
		"a sim":           {sim, true},
		"stat weights":    {&proto.StatWeightsRequest{Player: player}, true},
		"a stat sweep":    {&proto.StatSweepRequest{BaseRequest: sim}, true},
		"the optimizer":   {&proto.ReforgeOptimizeRequest{Raid: raid}, true},
		"the stats":       {&proto.ComputeStatsRequest{Raid: raid}, true},
		"the candidates":  {&proto.BulkCandidatesRequest{BaseRequest: sim}, true},
		"a bulk sim":      {&proto.BulkSimRequest{BaseRequest: sim, Candidates: []*proto.BulkGearCandidate{{}}}, true},
		"combined blocks": {&proto.RaidSimResultCombinationAddRequest{Session: "Thrall"}, false},
		"no request":      {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(reportedCrashes.Clear)
			transport := &sentry.MockTransport{}
			if err := sentry.Init(sentry.ClientOptions{Dsn: "https://key@example.com/1", Transport: transport}); err != nil {
				t.Fatal(err)
			}
			SimError(&proto.ErrorOutcome{Message: "Thrall (#1): cannot wait negative time"}, test.request)
			event := transport.Events()[0]
			attachments := event.Attachments
			if !test.attached {
				if len(attachments) != 0 {
					t.Fatalf("attached %s", attachments[0].Payload)
				}
				return
			}
			if len(attachments) != 1 {
				t.Fatalf("%d attachments, want 1", len(attachments))
			}
			if want := "Player (#1): cannot wait negative time"; event.Exception[0].Value != want || event.Fingerprint[1] != want {
				t.Errorf("reported %q in the group %q, want %q", event.Exception[0].Value, event.Fingerprint, want)
			}
			text := string(attachments[0].Payload)
			if !strings.Contains(text, player.TalentsString) {
				t.Errorf("the setup lost the talents: %s", text)
			}
			for _, left := range []string{"Thrall", "8737", "candidates"} {
				if strings.Contains(text, left) {
					t.Errorf("the setup holds %q: %s", left, text)
				}
			}
		})
	}
	if player.Name != "Thrall" || player.Database == nil {
		t.Error("the report changed the request")
	}
}

func TestSetupHidesTheNamesInTheEncounter(t *testing.T) {
	abilityIsActive := &proto.APLValueBossAbilityIsActive{AbilityName: "Secret breath"}
	player := &proto.Player{Rotation: &proto.APLRotation{PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
		Condition: &proto.APLValue{Value: &proto.APLValue_BossAbilityIsActive{BossAbilityIsActive: abilityIsActive}},
	}}}}}
	data, _ := setup(&proto.RaidSimRequest{
		Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}}}},
		Encounter: &proto.Encounter{
			Name:    "Secret fight",
			Targets: []*proto.Target{{Id: 31147, Name: "Secret boss"}},
			Plan: &proto.EncounterPlan{
				AddWaves:      []*proto.AddWave{{Name: "Secret wave", Adds: []*proto.Target{{Name: "Secret add"}}}},
				BossAbilities: []*proto.PlanBossAbility{{Name: "Secret stomp"}, {Name: "Secret breath"}},
			},
		},
	})
	if strings.Contains(string(data), "Secret") {
		t.Errorf("the setup holds a name: %s", data)
	}
	sent := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, sent); err != nil {
		t.Fatal(err)
	}
	if id := sent.Encounter.Targets[0].Id; id != 31147 {
		t.Errorf("the target's id is %d, want 31147", id)
	}
	abilities := sent.Encounter.Plan.BossAbilities
	condition := sent.Raid.Parties[0].Players[0].Rotation.PriorityList[0].Action.Condition.GetBossAbilityIsActive()
	if abilities[0].Name == abilities[1].Name || condition.AbilityName != abilities[1].Name {
		t.Errorf("the condition names %q, the abilities are %q and %q", condition.AbilityName, abilities[0].Name, abilities[1].Name)
	}
}
