package main

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	_ "github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

var basicSpec = &proto.Player_ElementalShaman{
	ElementalShaman: &proto.ElementalShaman{
		Options: &proto.ElementalShaman_Options{
			ClassOptions: &proto.ShamanOptions{},
		},
	},
}

var p1Equip = &proto.EquipmentSpec{
	Items: []*proto.ItemSpec{
		{Id: 40516, Enchant: 3820},
		{Id: 44661},
		{Id: 40286, Enchant: 3810},
		{Id: 44005, Enchant: 3722},
		{Id: 40514, Enchant: 3832},
		{Id: 40324, Enchant: 2332},
		{Id: 40302, Enchant: 3246},
		{Id: 40301},
		{Id: 40560, Enchant: 3721},
		{Id: 40519, Enchant: 3826},
		{Id: 37694},
		{Id: 40399},
		{Id: 40432},
		{Id: 40255},
		{Id: 40395, Enchant: 3834},
		{Id: 40401, Enchant: 1128},
		{Id: 40267},
	},
}

var testServer = &server{
	progMut:         sync.RWMutex{},
	asyncProgresses: map[string]*asyncProgress{},
}

func init() {
	go func() {
		testServer.runServer(true, "localhost:3339", false, "", false, bufio.NewReader(bytes.NewBuffer([]byte{})))
	}()

	time.Sleep(time.Second) // hack so we have time for server to startup. Probably could repeatedly curl the endpoint until it responds.
}

// A smoke test that the http server works as expected. Don't modify this test unless the proto
// definitions change and this no longer compiles.
func TestIndividualSim(t *testing.T) {
	req := &proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(
			&proto.Player{
				Race:      proto.Race_RaceTroll,
				Class:     proto.Class_ClassShaman,
				Equipment: p1Equip,
				Spec:      basicSpec,
			},
			&proto.PartyBuffs{},
			&proto.RaidBuffs{},
			&proto.Debuffs{}),
		Encounter: &proto.Encounter{
			Duration: 120,
			Targets: []*proto.Target{
				{},
			},
		},
		SimOptions: &proto.SimOptions{
			Iterations: 5000,
			RandomSeed: 1,
			Debug:      false,
		},
	}

	msgBytes, err := googleProto.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to encode request: %s", err.Error())
	}

	r, err := http.Post("http://localhost:3339/raidSim", "application/x-protobuf", bytes.NewReader(msgBytes))
	if err != nil {
		t.Fatalf("Failed to POST request: %s", err.Error())
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("Failed to read result body: %s", err.Error())
		return
	}

	rsr := &proto.RaidSimResult{}
	if err := googleProto.Unmarshal(body, rsr); err != nil {
		t.Fatalf("Failed to parse request: %s", err.Error())
		return
	}

	log.Printf("RESULT: %#v", rsr)
}

// A table missing on the first SIML request is read on a later one.
func TestSimlNamesMissingAtFirstIsReadLater(t *testing.T) {
	site, saved := fstest.MapFS{}, siteFS
	siteFS = site
	defer func() { siteFS, simlNamesTable = saved, nil }()
	if _, err := simlNames(); err == nil {
		t.Fatal("a site without the table gave one")
	}
	data, err := os.ReadFile("../siml/names.json")
	if err != nil {
		t.Fatal(err)
	}
	site["forever/siml_names.json"] = &fstest.MapFile{Data: data}
	if _, err := simlNames(); err != nil {
		t.Errorf("the table, once the site holds it: %v", err)
	}
}

// The SIML routes, read with the committed name table served as the site's.
func TestSimlRoutes(t *testing.T) {
	data, err := os.ReadFile("../siml/names.json")
	if err != nil {
		t.Fatal(err)
	}
	saved := siteFS
	siteFS = fstest.MapFS{}
	defer func() { siteFS, simlNamesTable = saved, nil }()

	const text = "siml 1\nspec hunter\n\npriority:\n  cast multi_shot\n"
	// Without the table, a request answers with the reason it does not read.
	missing := &proto.SimlParseResult{}
	if postProto(t, "/simlParse", &proto.SimlParseRequest{Path: "rotation.apl.siml", Text: text}, missing); !strings.HasPrefix(missing.Error, "the SIML name table does not read: ") {
		t.Errorf("/simlParse without the table gave %v", missing)
	}
	siteFS = fstest.MapFS{"forever/siml_names.json": &fstest.MapFile{Data: data}}

	parsed := &proto.SimlParseResult{}
	postProto(t, "/simlParse", &proto.SimlParseRequest{Path: "rotation.apl.siml", Text: text}, parsed)
	if parsed.Error != "" || parsed.Spec != proto.Spec_SpecHunter || len(parsed.Categories) != 1 || parsed.Categories[0] != "r" {
		t.Fatalf("/simlParse gave %v", parsed)
	}

	printed := &proto.SimlPrintResult{}
	postProto(t, "/simlPrint", &proto.SimlPrintRequest{Section: "apl", Spec: proto.Spec_SpecHunter, Settings: parsed.Settings}, printed)
	if printed.Text != text {
		t.Errorf("/simlPrint gave %v, want %q", printed, text)
	}

}

// Posts req to route and reads the answer into result. Returns the status.
func postProto(t *testing.T, route string, req, result googleProto.Message) int {
	t.Helper()
	msgBytes, err := googleProto.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.Post("http://localhost:3339"+route, "application/x-protobuf", bytes.NewReader(msgBytes))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := googleProto.Unmarshal(body, result); err != nil {
		t.Fatalf("%s answered %d %q: %v", route, r.StatusCode, body, err)
	}
	return r.StatusCode
}

// A run no one polls is aborted and a late poll reads its aborted outcome, a polled run keeps going, and a final
// progress or a parse error no one reads is dropped.
func TestUnpolledAsyncRunIsAborted(t *testing.T) {
	const pollTimeout = 1 * time.Second
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassWarrior,
		Race:          proto.Race_RaceOrc,
		Equipment:     core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet,
		Rotation:      core.GetAplRotation("../../ui/specs/warrior/dps/apls", "fury").Rotation,
		TalentsString: "30303213002-050530045122100231",
		Buffs:         core.FullIndividualBuffs,
	}, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{
		Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{
			UseBattleShout: true,
			DefaultStance:  proto.WarriorStance_WarriorStanceBerserker,
		}},
	}})
	// Starts a run as /raidSimAsync does, with the short poll timeout. The channel closes when its loop returns.
	start := func(requestId string) (*proto.AsyncAPIResult, chan struct{}) {
		reporter := make(chan *proto.ProgressMetrics, 100)
		asyncAPIHandlers["/raidSimAsync"].handle(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs),
			Encounter:  &proto.Encounter{Duration: 180, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Iterations: 100000000, IsTest: true, RandomSeed: 1},
		}, reporter, requestId)
		simProgress := testServer.addNewSim()
		simProgress.request = func() googleProto.Message { return nil }
		simProgress.ended = func(*proto.ErrorOutcome, int32) {}
		done := make(chan struct{})
		go func() {
			testServer.drainAsync(simProgress, reporter, requestId, pollTimeout)
			close(done)
		}()
		return &proto.AsyncAPIResult{ProgressId: simProgress.id}, done
	}
	returned := func(done chan struct{}, within time.Duration) {
		t.Helper()
		select {
		case <-done:
		case <-time.After(within):
			t.Fatalf("a run's loop did not return within %v", within)
		}
	}
	poll := func(started *proto.AsyncAPIResult) (*proto.ProgressMetrics, int) {
		progress := &proto.ProgressMetrics{}
		return progress, postProto(t, "/asyncProgress", started, progress)
	}
	// Polls until the run has done some iterations.
	running := func(started *proto.AsyncAPIResult) int32 {
		for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if progress, status := poll(started); status != http.StatusOK || core.IsFinalProgress(progress) {
				t.Fatalf("a run starting answered %d with %v", status, progress)
			} else if progress.CompletedIterations > 0 {
				return progress.CompletedIterations
			}
		}
		t.Fatal("a run did no iterations in a minute")
		return 0
	}

	unpolled, unpolledDone := start("unpolled")
	running(unpolled)
	// Past the timeout and its grace, then until the aborted outcome lands, well before a retried abort.
	time.Sleep(pollTimeout * 3 / 2)
	for deadline := time.Now().Add(2 * pollTimeout); ; time.Sleep(50 * time.Millisecond) {
		progress, status := poll(unpolled)
		if status != http.StatusOK || time.Now().After(deadline) {
			t.Fatalf("the unpolled run answered %d with %v", status, progress)
		}
		if core.IsFinalProgress(progress) {
			if progress.FinalRaidResult.GetError().GetType() != proto.ErrorOutcomeType_ErrorOutcomeAborted {
				t.Errorf("the unpolled run ended with %v", progress)
			}
			break
		}
	}
	// Once read, the final progress needs no poll check.
	returned(unpolledDone, pollTimeout/2)

	polled, polledDone := start("polled")
	first := running(polled)
	for end := time.Now().Add(pollTimeout * 3 / 2); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if progress, status := poll(polled); status != http.StatusOK || core.IsFinalProgress(progress) {
			t.Fatalf("the polled run answered %d with %v", status, progress)
		}
	}
	if last := running(polled); last <= first {
		t.Errorf("the polled run stayed at %d iterations", last)
	}

	// The run ends half a timeout after its page went quiet, and its unread final progress stays a timeout and a tenth.
	time.Sleep(pollTimeout / 2)
	aborted := &proto.AbortResponse{}
	if postProto(t, "/abortById", &proto.AbortRequest{RequestId: "polled"}, aborted); !aborted.WasTriggered {
		t.Fatal("the polled run had no signals")
	}
	abortedAt := time.Now()
	returned(polledDone, time.Minute)
	if kept := time.Since(abortedAt); kept < pollTimeout {
		t.Errorf("the polled run's unread final progress was dropped %v after it ended", kept)
	}
	if progress, status := poll(polled); status != http.StatusNoContent {
		t.Errorf("the polled run's unread final progress answered %d with %v", status, progress)
	}

	// A request that fails to parse has no run behind it, and its unread error is dropped as a final progress is.
	unparsed := testServer.addNewSim()
	unparsed.latestProgress.Store(asyncAPIHandlers["/raidSimAsync"].errorProgress(&proto.ErrorOutcome{Message: "unparsed"}))
	unparsedDone := make(chan struct{})
	go func() {
		testServer.drainAsync(unparsed, nil, "", pollTimeout)
		close(unparsedDone)
	}()
	returned(unparsedDone, 2*pollTimeout)
	if progress, status := poll(&proto.AsyncAPIResult{ProgressId: unparsed.id}); status != http.StatusNoContent {
		t.Errorf("the unparsed request's unread error answered %d with %v", status, progress)
	}
}

// The page asks for the stats on every change, so a setup the sim cannot build crashes here first.
func TestComputeStatsAnswersACrash(t *testing.T) {
	player := &proto.Player{Class: proto.Class_ClassShaman, Spec: basicSpec, Equipment: &proto.EquipmentSpec{Items: []*proto.ItemSpec{{Id: 1204812727}}}}
	result := &proto.ComputeStatsResult{}
	request := &proto.ComputeStatsRequest{Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}}}}, Encounter: &proto.Encounter{}}
	if status := postProto(t, "/computeStats", request, result); status != http.StatusOK || !strings.HasPrefix(result.ErrorResult, "No item with id: 1204812727") {
		t.Errorf("answered %d with %q", status, result.ErrorResult)
	}
}
