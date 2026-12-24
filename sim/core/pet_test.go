package core_test

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

// A pet set on the target before the pull swings from then on. One left alone waits for the pull.
func TestPetAttackStartsThePetBeforeThePull(t *testing.T) {
	prepullAt := func(doAt string, action *proto.APLAction) *proto.APLPrepullAction {
		return &proto.APLPrepullAction{
			DoAtValue: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: doAt}}},
			Action:    action,
		}
	}
	// The owner's move at -5 s starts every run's prepull there.
	moveAway := prepullAt("-5s", &proto.APLAction{Action: &proto.APLAction_Move{Move: &proto.APLActionMove{
		RangeFromTarget: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "10"}}},
	}}})
	petAttack := prepullAt("-5s", &proto.APLAction{Action: &proto.APLAction_PetAttack{PetAttack: &proto.APLActionPetAttack{}}})

	swingsBeforePull := func(prepull ...*proto.APLPrepullAction) int32 {
		sim := core.NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100},
			Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{{
				Name:      "Owner",
				Class:     proto.Class_ClassHunter,
				Spec:      &proto.Player_Hunter{},
				Equipment: &proto.EquipmentSpec{},
				Rotation:  &proto.APLRotation{PrepullActions: prepull},
			}}}}},
			Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		stepTo(t, sim, -time.Millisecond)
		return sim.Raid.Parties[0].Players[0].(*petOwner).pet.AutoAttacks.MHAuto().SpellMetrics[0].Casts
	}

	if got := swingsBeforePull(moveAway); got != 0 {
		t.Errorf("with no Pet Attack the pet swings %d times before the pull, want none", got)
	}
	// In reach from the start, with a 2 s swing: at -5 s, -3 s and -1 s.
	if got := swingsBeforePull(moveAway, petAttack); got != 3 {
		t.Errorf("set on the target at -5 s the pet swings %d times before the pull, want 3", got)
	}
}

// Command raises the damage of an orc hunter's or warlock's pets by 5%, and no other class's. A guardian takes none.
func TestCommandRaisesHunterAndWarlockPetDamage(t *testing.T) {
	owner := func(class proto.Class, race proto.Race) *petOwner {
		sim := core.NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100},
			Raid: &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{{
				Name:      "Owner",
				Class:     class,
				Race:      race,
				Spec:      &proto.Player_Hunter{},
				Equipment: &proto.EquipmentSpec{},
			}}}}},
			Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
		}, simsignals.CreateSignals())
		sim.Reset()
		return sim.Raid.Parties[0].Players[0].(*petOwner)
	}

	for class, want := range map[proto.Class]float64{
		proto.Class_ClassHunter:  1.05,
		proto.Class_ClassWarlock: 1.05,
		proto.Class_ClassShaman:  1,
	} {
		orc, troll := owner(class, proto.Race_RaceOrc), owner(class, proto.Race_RaceTroll)
		if got := orc.pet.PseudoStats.DamageDealtMultiplier / troll.pet.PseudoStats.DamageDealtMultiplier; !core.WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("an orc %s's pet deals x%0.4f a troll's damage, want x%v", class, got, want)
		}
		if got := orc.guardian.PseudoStats.DamageDealtMultiplier / troll.guardian.PseudoStats.DamageDealtMultiplier; got != 1 {
			t.Errorf("an orc %s's guardian deals x%0.4f a troll's damage, want the same", class, got)
		}
	}
}

// A dynamic pet inherits from its owner's totals: strength the owner gains reaches the pet at the
// next pet heartbeat, and comes back off at the heartbeat after the owner loses it.
func TestDynamicPetInheritsFromTheOwnersTotals(t *testing.T) {
	sim, owner := setupPetOwnerSim(&proto.RaidBuffs{}, &proto.PartyBuffs{})
	for _, unit := range slices.Concat(sim.Raid.AllUnits, sim.Encounter.AllTargetUnits) {
		unit.AutoAttacks.CancelAutoSwing(sim)
	}
	pet := owner.dynamic
	pet.Enable(sim, pet)

	inherited := func() float64 { return max(owner.GetStat(stats.Strength), owner.GetStat(stats.Agility)) }
	start := pet.GetStat(stats.AttackPower)
	if want := inherited(); start != want {
		t.Fatalf("the pet starts with %v attack power, want the owner's better of strength and agility, %v", start, want)
	}

	owner.AddStatsDynamic(sim, stats.Stats{stats.Strength: 100})
	stepTo(t, sim, sim.CurrentTime+core.PetUpdateInterval)
	if got, want := pet.GetStat(stats.AttackPower), inherited(); got != want {
		t.Errorf("with +100 strength on the owner the pet has %v attack power, want %v", got, want)
	}

	owner.AddStatsDynamic(sim, stats.Stats{stats.Strength: -100})
	stepTo(t, sim, sim.CurrentTime+core.PetUpdateInterval)
	if got := pet.GetStat(stats.AttackPower); got != start {
		t.Errorf("with the strength gone the pet has %v attack power, want the %v it started with", got, start)
	}
}

// A pet with a versus inheritance holds its share of the owner's stats against a mob type: from before the summon,
// gained and lost while it is up, and once after a resummon. A pet without one holds none.
func TestPetInheritsTheOwnersStatsAgainstAMobType(t *testing.T) {
	sim, owner := setupPetOwnerSim(&proto.RaidBuffs{}, &proto.PartyBuffs{})
	pet := owner.dynamic
	target := sim.Encounter.AllTargetUnits[0].UnitIndex
	source, mobType := core.ActionID{SpellID: 1}, sim.Encounter.AllTargetUnits[0].MobType
	check := func(when string, want float64) {
		t.Helper()
		if got := pet.AttackTables[target].VersusStats[stats.AttackPower]; got != want {
			t.Errorf("%s: the pet has %v attack power against the target, want %v", when, got, want)
		}
	}

	owner.AddMobTypeBonusStats(source, stats.Stats{stats.AttackPower: 100}, mobType)
	pet.Enable(sim, pet)
	check("bonus before the summon", 50)
	owner.AddMobTypeBonusStats(source, stats.Stats{stats.AttackPower: 60}, mobType)
	check("more while the pet is up", 80)
	pet.Disable(sim)
	owner.AddMobTypeBonusStats(source, stats.Stats{stats.AttackPower: -100}, mobType)
	pet.Enable(sim, pet)
	check("less after a resummon", 30)
	owner.AddMobTypeBonusStats(source, stats.Stats{stats.AttackPower: -60}, mobType)
	check("bonus gone", 0)

	owner.AddMobTypeBonusStats(source, stats.Stats{stats.AttackPower: 100}, mobType)
	if got := owner.pet.AttackTables[target].VersusStats; got != (stats.Stats{}) {
		t.Errorf("the pet without a versus inheritance has %v against the target, want nothing", got)
	}
}
