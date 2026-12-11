package restoration

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

func TestHealingStreamHealsItsPartyUntilReplaced(t *testing.T) {
	player := core.WithSpec(&proto.Player{Class: proto.Class_ClassShaman, Race: proto.Race_RaceDwarf,
		Equipment: &proto.EquipmentSpec{}, TalentsString: "--5533523315513151"},
		&proto.Player_RestorationShaman{RestorationShaman: &proto.RestorationShaman{}})
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.NumActiveParties = 2
	raid.TargetDummies = 5
	sim := core.NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: core.MakeSingleTargetEncounter(14),
		SimOptions: &proto.SimOptions{RandomSeed: 51}}, simsignals.CreateSignals())
	shaman := sim.Raid.Parties[0].Players[0].GetCharacter()
	for _, unit := range sim.Raid.AllPlayerUnits {
		unit.EnableHealthBar()
	}
	sim.Reset()
	totem := shaman.GetSpell(core.ActionID{SpellID: 10463})
	heal := shaman.GetSpell(core.ActionID{SpellID: 10461})
	tide := shaman.GetSpell(core.ActionID{SpellID: 1325256})
	spring := shaman.GetSpell(core.ActionID{SpellID: 10497})
	if totem == nil || heal == nil || tide == nil || spring == nil {
		t.Fatal("water totem spell missing")
	}
	shaman.RemoveHealth(sim, 300)
	for _, target := range sim.Raid.GetTargetDummies() {
		target.AddStatDynamic(sim, stats.Health, 10000-target.MaxHealth())
		target.SetCurrentHealthPercent(1)
		target.RemoveHealth(sim, 300)
	}
	totem.SkipCastAndApplyEffects(sim, &shaman.Unit)
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: 3 * time.Second, OnAction: func(sim *core.Simulation) {
		tide.SkipCastAndApplyEffects(sim, &shaman.Unit)
		if totem.RelatedSelfBuff.IsActive() {
			t.Fatal("Mana Tide did not replace Healing Stream")
		}
	}}))
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: 9 * time.Second, OnAction: func(sim *core.Simulation) {
		totem.SkipCastAndApplyEffects(sim, &shaman.Unit)
	}}))
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: 11*time.Second + time.Millisecond, OnAction: func(sim *core.Simulation) {
		spring.SkipCastAndApplyEffects(sim, &shaman.Unit)
		if totem.RelatedSelfBuff.IsActive() {
			t.Fatal("Mana Spring did not replace Healing Stream")
		}
	}}))
	for !sim.Step() {
	}
	for i, party := range sim.Raid.Parties {
		for _, agent := range party.Players {
			unit := &agent.GetCharacter().Unit
			metrics := heal.HealthMetrics(unit)
			if i == 0 && (metrics.Events != 2 || metrics.ActualGain <= 0) {
				t.Errorf("%s: got %d ticks for %.2f health, want two effective ticks", unit.Label, metrics.Events, metrics.ActualGain)
			}
			if i != 0 && metrics.Events != 0 {
				t.Errorf("%s: Healing Stream reached another party", unit.Label)
			}
		}
	}
}
