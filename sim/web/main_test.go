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

func init() {
	s := &server{
		progMut:         sync.RWMutex{},
		asyncProgresses: map[string]*asyncProgress{},
	}
	go func() {
		s.runServer(true, "localhost:3339", false, "", false, bufio.NewReader(bytes.NewBuffer([]byte{})))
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

// A run no one polls is aborted and its progress dropped, while a polled run keeps going.
func TestUnpolledAsyncRunIsAborted(t *testing.T) {
	saved := asyncProgressPollTimeout
	asyncProgressPollTimeout = 2 * time.Second
	defer func() { asyncProgressPollTimeout = saved }()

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
	start := func(requestId string) *proto.AsyncAPIResult {
		started := &proto.AsyncAPIResult{}
		postProto(t, "/raidSimAsync?requestId="+requestId, &proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs),
			Encounter:  &proto.Encounter{Duration: 180, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Iterations: 100000000, IsTest: true, RandomSeed: 1},
		}, started)
		return started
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

	unpolled := start("unpolled")
	running(unpolled)
	polled := start("polled")
	first := running(polled)
	for end := time.Now().Add(3 * asyncProgressPollTimeout); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if progress, status := poll(polled); status != http.StatusOK || core.IsFinalProgress(progress) {
			t.Fatalf("the polled run answered %d with %v", status, progress)
		}
	}
	if last := running(polled); last <= first {
		t.Errorf("the polled run stayed at %d iterations", last)
	}

	if progress, status := poll(unpolled); status != http.StatusNoContent {
		t.Errorf("the unpolled run's progress answered %d with %v", status, progress)
	}
	// Its signals go once the run returns, so an abort finding none shows the run stopped.
	aborted := &proto.AbortResponse{}
	if postProto(t, "/abortById", &proto.AbortRequest{RequestId: "unpolled"}, aborted); aborted.WasTriggered {
		t.Error("the unpolled run still had its signals")
	}

	if postProto(t, "/abortById", &proto.AbortRequest{RequestId: "polled"}, aborted); !aborted.WasTriggered {
		t.Fatal("the polled run had no signals")
	}
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(50 * time.Millisecond) {
		progress, _ := poll(polled)
		if core.IsFinalProgress(progress) {
			if progress.FinalRaidResult.GetError().GetType() != proto.ErrorOutcomeType_ErrorOutcomeAborted {
				t.Errorf("the polled run ended with %v", progress.FinalRaidResult.GetError())
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the polled run did not end a minute after its abort")
		}
	}
}
