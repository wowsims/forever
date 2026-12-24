package healer

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

// The healing of defaults.siml (Holy) and of the Disc build over it, with the Raid healing
// assignment of a 10-player group: nine target dummies, four in the priest's party and five in a second one. The Disc
// build also heals with the Tank healing assignment, on its tank-healing rotation.
func TestHealerPriestRaidHealing(t *testing.T) {
	const dir = "../../../ui/specs/priest/healer/"
	core.RunTestSuite(t, t.Name(), []core.TestGenerator{
		&core.SingleDpsTestGenerator{Name: "Holy", Request: raidHealingSetup(t, dir+"defaults.siml", "")},
		&core.SingleDpsTestGenerator{Name: "Disc", Request: raidHealingSetup(t, dir+"defaults.siml", dir+"builds/disc.siml")},
		&core.SingleDpsTestGenerator{Name: "DiscTank", Request: tankHealingSetup(t,
			raidHealingSetup(t, dir+"defaults.siml", dir+"builds/disc.siml"), dir+"apls/disc_tank_healing.apl.siml")},
	})
}

// The raid sim of a defaults.siml, with a preset build loaded over it when build names one.
func raidHealingSetup(t *testing.T, defaultsPath, buildPath string) *proto.RaidSimRequest {
	t.Helper()
	defaults, err := siml.ReadFile(defaultsPath)
	if err != nil {
		t.Fatal(err)
	}
	settings := defaults.Settings
	if buildPath != "" {
		build, err := siml.ReadFile(buildPath)
		if err != nil {
			t.Fatal(err)
		}
		siml.LoadBuild(settings, build.Settings)
	}
	player := settings.GetPlayer()
	player.Class = proto.Class_ClassPriest
	raid := core.SinglePlayerRaidProto(player, settings.GetPartyBuffs(), settings.GetRaidBuffs(), settings.GetDebuffs())
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = settings.GetTargetDummies()
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  settings.GetEncounter(),
		SimOptions: core.DefaultSimTestOptions,
	}
}

// The request with the Tank healing assignment of a 10-player group: one target dummy, the tank, in the healer's
// party, healed by the rotation in apl.
func tankHealingSetup(t *testing.T, req *proto.RaidSimRequest, apl string) *proto.RaidSimRequest {
	t.Helper()
	f, err := siml.ReadFile(apl)
	if err != nil {
		t.Fatal(err)
	}
	req.Raid.Parties[0].Players[0].Rotation = f.Settings.GetPlayer().GetRotation()
	req.Raid.Parties = req.Raid.Parties[:1]
	req.Raid.TargetDummies = 1
	return req
}
