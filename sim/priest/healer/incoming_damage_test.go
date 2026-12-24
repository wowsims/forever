package healer

import (
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// The preset's rotation with every random friendly target turned into the most injured one.
func healInjured(t *testing.T, rotation *proto.APLRotation) *proto.APLRotation {
	t.Helper()
	data, err := protojson.Marshal(rotation)
	if err != nil {
		t.Fatal(err)
	}
	out := &proto.APLRotation{}
	if err := protojson.Unmarshal([]byte(strings.ReplaceAll(string(data), `"RandomFriendlyTarget"`, `"MostInjuredFriendlyTarget"`)), out); err != nil {
		t.Fatal(err)
	}
	return out
}

func healing(t *testing.T, request *proto.RaidSimRequest) (hps, effective float64) {
	t.Helper()
	result := core.RunRaidSim(request)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	player := result.RaidMetrics.Parties[0].Players[0]
	return player.Hps.Avg, player.EffectiveHps.Avg
}

// Target dummies with no health take every heal whole, so with no damage only heals on the priest, who is at full
// health, fall short of the HPS. With health and damage, the healing that tops the dummies past full and the
// shielding no hit uses leave the effective healing, and healing the most injured dummy wastes less than healing a
// random one.
func TestTargetDummyDamage(t *testing.T) {
	for _, preset := range []struct{ name, build, talents string }{
		{"Disc", "disc_testing", DiscTalents},
		{"Holy", "holy_testing", HolyTalents},
	} {
		t.Run(preset.name, func(t *testing.T) {
			request := raidHealingRequest(preset.build, preset.talents)
			if hps, effective := healing(t, request); !(hps > 0 && effective <= hps && effective > 0.95*hps) {
				t.Errorf("no damage: HPS %.1f, effective %.1f", hps, effective)
			}
			request.Raid.TargetDummyDamage = &proto.TargetDummyDamage{Health: 4000, Dps: 50, HitInterval: 2, Spread: 0.5}
			hps, random := healing(t, request)
			if !(random > 0 && random < hps) {
				t.Errorf("random target: HPS %.1f, effective %.1f", hps, random)
			}
			player := request.Raid.Parties[0].Players[0]
			player.Rotation = healInjured(t, player.Rotation)
			hps, injured := healing(t, request)
			if !(injured > random && injured < hps) {
				t.Errorf("most injured target: HPS %.1f, effective %.1f, random target's effective %.1f", hps, injured, random)
			}
			t.Logf("HPS %.0f, effective %.0f on random targets, %.0f on the most injured", hps, random, injured)
		})
	}
}
