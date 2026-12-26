//go:build with_db

package sim

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

const jomGabbar = 23570

func trinketItems(trinket int32) []*proto.ItemSpec {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotTrinket1+1)
	for slot := range items {
		items[slot] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotTrinket1].Id = trinket
	return items
}

// Jom Gabbar's use is keyed by its own spell, not by the item: it is castable only while the trinket is worn, and its
// buff ends when the trinket comes off.
func TestJomGabbarFollowsTheItemSwap(t *testing.T) {
	const otherTrinket = 11815
	id := core.ActionID{SpellID: 29602}
	for _, set := range []struct {
		name              string
		worn, swapped     int32
		atStart, afterOne bool
	}{
		{"in the main set only", jomGabbar, otherTrinket, true, false},
		{"in the swap set only", otherTrinket, jomGabbar, false, true},
		{"in both sets", jomGabbar, jomGabbar, true, true},
	} {
		t.Run(set.name, func(t *testing.T) {
			sim := core.NewSim(&proto.RaidSimRequest{
				Raid: core.SinglePlayerRaidProto(&proto.Player{
					Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
					Spec:      &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}},
					Equipment: &proto.EquipmentSpec{Items: trinketItems(set.worn)}, EnableItemSwap: true, ItemSwap: &proto.ItemSwap{Items: trinketItems(set.swapped)},
					Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
				}, nil, nil, nil),
				Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
				SimOptions: &proto.SimOptions{Iterations: 1},
			}, simsignals.CreateSignals())
			sim.Reset()
			character := sim.Raid.Parties[0].Players[0].GetCharacter()
			use, buff := character.GetSpell(id), character.GetAuraByID(id)

			check := func(step string, want bool) {
				t.Helper()
				if got := use.CanCast(sim, character.CurrentTarget); got != want {
					t.Errorf("%s: castable %v, want %v", step, got, want)
				}
			}
			sim.PrePull()
			check("at the start", set.atStart)
			if set.atStart {
				buff.Activate(sim)
			}
			// Only a swap before the pull changes a trinket.
			sim.CurrentTime = -10 * time.Second
			character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			if buff.IsActive() {
				t.Error("the buff outlasts the swap")
			}
			sim.CurrentTime = 0
			check("swapped, inside the 30 s an equipped use waits", false)
			use.CD.Reset()
			check("swapped, after them", set.afterOne)

			sim.Cleanup()
			sim.Reset()
			check("next iteration", set.atStart)
		})
	}
}

// Jom Gabbar used before the pull and swapped off again: its buff stops stacking, and the fight runs on.
func TestJomGabbarStopsStackingOnceSwappedOff(t *testing.T) {
	const otherTrinket, use = 11815, 29602
	at := func(doAt string, action *proto.APLAction) *proto.APLPrepullAction {
		return &proto.APLPrepullAction{Action: action, DoAtValue: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: doAt}}}}
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			Spec:      &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}},
			Equipment: &proto.EquipmentSpec{Items: trinketItems(jomGabbar)}, EnableItemSwap: true, ItemSwap: &proto.ItemSwap{Items: trinketItems(otherTrinket)},
			Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PrepullActions: []*proto.APLPrepullAction{
				at("-8s", &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: core.ActionID{SpellID: use}.ToProto()}}}),
				at("-4s", &proto.APLAction{Action: &proto.APLAction_ItemSwap{ItemSwap: &proto.APLActionItemSwap{SwapSet: proto.APLActionItemSwap_Swap1}}}),
			}},
		}, nil, nil, nil),
		Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Iterations: 2},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	casts := int32(0)
	for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if action.Id.GetSpellId() == use {
			casts += action.Targets[0].Casts
		}
	}
	if casts != 2 {
		t.Errorf("Jom Gabbar was used %d times in 2 iterations, want once in each", casts)
	}
}
