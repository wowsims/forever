package restoration

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

const specDir = "../../../ui/specs/shaman/restoration/"

// The healing of defaults.siml on the Raid healing assignment, and on the Tank healing one with its rotation.
func TestRestorationShamanRaidHealing(t *testing.T) {
	core.RunTestSuite(t, t.Name(), []core.TestGenerator{
		&core.SingleDpsTestGenerator{Name: "Default", Request: raidHealingRequest(t)},
		&core.SingleDpsTestGenerator{Name: "Tank", Request: tankHealingRequest(t)},
	})
}

// defaults.siml with the Raid healing assignment of a 10-player group: nine target dummies, four in the shaman's party
// and five in a second one.
func raidHealingRequest(t *testing.T) *proto.RaidSimRequest {
	t.Helper()
	defaults, err := siml.ReadFile(specDir + "defaults.siml")
	if err != nil {
		t.Fatal(err)
	}
	settings := defaults.Settings
	raid := core.SinglePlayerRaidProto(settings.GetPlayer(), settings.GetPartyBuffs(), settings.GetRaidBuffs(), settings.GetDebuffs())
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = settings.GetTargetDummies()
	return &proto.RaidSimRequest{Raid: raid, Encounter: settings.GetEncounter(), SimOptions: core.DefaultSimTestOptions}
}

// The Tank healing assignment of a 10-player group: one target dummy, the tank, in the healer's party, healed by the
// tank-healing rotation.
func tankHealingRequest(t *testing.T) *proto.RaidSimRequest {
	t.Helper()
	req := raidHealingRequest(t)
	req.Raid.Parties = req.Raid.Parties[:1]
	req.Raid.TargetDummies = 1
	req.Raid.Parties[0].Players[0].Rotation = core.GetAplRotation(specDir+"apls", "tank_healing").Rotation
	return req
}
