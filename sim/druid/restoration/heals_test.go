package restoration

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/hunter"
)

func init() {
	hunter.RegisterHunter()
}

// The Restoration list of EV-0274's later logs: Gift of Nature 5/5, Improved Rejuvenation 3/3,
// Improved Regrowth 5/5, Naturalist 5/5, Wild Growth, Genesis 5/5 and Nature's Splendor among them.
var healerTalents = "45302001--0553005103113051"

// The healing power the tests give the druid.
const healingPower = 351

func restoPlayer(name string) *proto.Player {
	return core.WithSpec(&proto.Player{
		Name:          name,
		Class:         proto.Class_ClassDruid,
		Race:          proto.Race_RaceTauren,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: healerTalents,
		Rotation:      &proto.APLRotation{},
	}, PlayerOptions)
}

// The Arcanite Dragonling (16022), a pet that stays out until its trinket is used.
const arcaniteDragonling = 16022

// A Restoration druid with an ally druid holding an unused Arcanite Dragonling and a hunter with a pet in
// its party, and a druid in a second party. Its heals cannot crit, so each heal reads its amount.
func healerSim(t *testing.T) (*core.Simulation, *RestorationDruid, *core.Unit) {
	t.Helper()
	allyPlayer := restoPlayer("Ally")
	allyPlayer.Equipment = &proto.EquipmentSpec{Items: make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotTrinket1+1)}
	for i := range allyPlayer.Equipment.Items {
		allyPlayer.Equipment.Items[i] = &proto.ItemSpec{}
	}
	allyPlayer.Equipment.Items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{Id: arcaniteDragonling}
	raid := core.SinglePlayerRaidProto(restoPlayer("Druid"), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Parties = append(raid.Parties, &proto.Party{Players: []*proto.Player{restoPlayer("Other")}, Buffs: &proto.PartyBuffs{}})
	raid.Parties[0].Players = append(raid.Parties[0].Players, allyPlayer, &proto.Player{
		Name:      "Hunter",
		Class:     proto.Class_ClassHunter,
		Race:      proto.Race_RaceDwarf,
		Equipment: &proto.EquipmentSpec{},
		Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
			ClassOptions: &proto.HunterOptions{PetType: proto.HunterOptions_Cat, PetUptime: 1},
		}}},
		Rotation: &proto.APLRotation{},
	})
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	druid := sim.Raid.Parties[0].Players[0].(*RestorationDruid)
	ally := &sim.Raid.Parties[0].Players[1].(*RestorationDruid).Unit
	druid.AddStatDynamic(sim, stats.HealingPower, healingPower-druid.GetStat(stats.HealingPower))
	druid.AddStatDynamic(sim, stats.SpellCritPercent, -1000)
	return sim, druid, ally
}

// The druid's party split into the players and pets that are present and those that are not (the unused
// Dragonling), and the druid in the second party.
func partyUnits(t *testing.T, sim *core.Simulation) (present []*core.Unit, absent []*core.Unit, other *core.Unit) {
	t.Helper()
	for _, agent := range sim.Raid.Parties[0].PlayersAndPets {
		if unit := &agent.GetCharacter().Unit; unit.IsEnabled() {
			present = append(present, unit)
		} else {
			absent = append(absent, unit)
		}
	}
	if len(absent) == 0 {
		t.Fatal("the party has no pet that is out of the fight, want the unused Arcanite Dragonling")
	}
	return present, absent, &sim.Raid.Parties[1].Players[0].GetCharacter().Unit
}

func spellByID(t *testing.T, druid *RestorationDruid, id int32) *core.Spell {
	t.Helper()
	for _, spell := range druid.Spellbook {
		if spell.SpellID == id && spell.ActionID.Tag == 0 {
			return spell
		}
	}
	t.Fatalf("the druid has no spell %d", id)
	return nil
}

// Runs the sim until the given time. A no-op action at that time keeps the clock moving when nothing else
// is queued.
func runUntil(t *testing.T, sim *core.Simulation, until float64) {
	t.Helper()
	end := core.DurationFromSeconds(until)
	sim.AddPendingAction(&core.PendingAction{NextActionAt: end, OnAction: func(*core.Simulation) {}})
	for sim.CurrentTime < end {
		if sim.Step() {
			t.Fatal("the sim ended early")
		}
	}
}

// The range a direct heal lands in at the given healing power, under a multiplier: the base rolls over its
// range and the healing power part within ±BonusVariance/2 of itself, apart (EV-0267).
func directBounds(heal *spelldata.Effect, healingPower float64, mult float64) (float64, float64) {
	power, spread := heal.Coeff()*healingPower, heal.BonusVariance()/2
	return (heal.Min() + power*(1-spread)) * mult, (heal.Max() + power*(1+spread)) * mult
}

// A talent's effect as a multiplier at its top rank.
func talentMultiplier(id int32, ranks int32, effect int32) float64 {
	return 1 + spelldata.Talent(id, ranks).EffectAt(effect).FractionAt(ranks)
}

// The HoT multipliers EV-0274 reads: Gift of Nature and Genesis on every tick, Improved Rejuvenation on
// Rejuvenation's. Gift of Nature alone takes the direct heals.
func TestHealsTakeTheirTalentMultipliers(t *testing.T) {
	giftDirect, giftTicks := talentMultiplier(17104, 5, 1), talentMultiplier(17104, 5, 2)
	genesisTicks := talentMultiplier(1223081, 5, 1)
	improvedRejuvenation := talentMultiplier(17111, 3, 1)

	for _, heal := range []struct {
		name  string
		id    int32
		ticks int32 // With Nature's Splendor.
		mult  float64
	}{
		{"Rejuvenation Rank 10", 9841, 5, giftTicks * genesisTicks * improvedRejuvenation},
		{"Regrowth Rank 9", 9858, 9, giftTicks * genesisTicks},
	} {
		sim, druid, ally := healerSim(t)
		spell := spellByID(t, druid, heal.id)
		row := spelldata.MustFind(heal.id)
		tick := row.PeriodicEffect()
		want := (tick.Average() + tick.Coeff()*spell.HealingPower(ally)) * heal.mult

		spell.SkipCastAndApplyEffects(sim, ally)
		before := spell.SpellMetrics[ally.UnitIndex].TotalHealing
		if direct := row.HealEffect(); direct != nil {
			// The direct heal lands at the cast. Its roll is spread over its range, so only its bounds are checked.
			low, high := directBounds(direct, spell.HealingPower(ally), giftDirect)
			if before < low-1e-6 || before > high+1e-6 {
				t.Errorf("%s's direct heal healed %.2f, want %.2f to %.2f with Gift of Nature alone", heal.name, before, low, high)
			}
		}
		runUntil(t, sim, 60)
		metrics := spell.SpellMetrics[ally.UnitIndex]
		if metrics.Ticks != heal.ticks || metrics.CritTicks != 0 {
			t.Fatalf("%s ticked %d times (%d crits), want %d", heal.name, metrics.Ticks, metrics.CritTicks, heal.ticks)
		}
		if got := (metrics.TotalHealing - before) / float64(metrics.Ticks); !core.WithinToleranceFloat64(want, got, 1e-6) {
			t.Errorf("%s ticked %.3f at healing power %v, want %.3f", heal.name, got, spell.HealingPower(ally), want)
		}
	}
}

// Healing Touch takes Gift of Nature, and Naturalist takes 0.5 s off its cast (EV-0274).
func TestHealingTouchTakesGiftOfNatureAndNaturalist(t *testing.T) {
	sim, druid, ally := healerSim(t)
	spell := spellByID(t, druid, 9889)
	row := spelldata.MustFind(9889)
	naturalist := time.Duration(spelldata.Talent(17069, 5).EffectAt(1).ValueAt(5)) * time.Millisecond
	if got, want := spell.DefaultCast.CastTime, row.CastTime()+naturalist; got != want {
		t.Errorf("Healing Touch Rank 10 casts in %v, want %v less Naturalist's %v: %v", got, row.CastTime(), -naturalist, want)
	}
	low, high := directBounds(row.HealEffect(), spell.HealingPower(ally), talentMultiplier(17104, 5, 1))
	spell.SkipCastAndApplyEffects(sim, ally)
	if got := spell.SpellMetrics[ally.UnitIndex].TotalHealing; got < low-1e-6 || got > high+1e-6 {
		t.Errorf("Healing Touch healed %.2f, want %.2f to %.2f", got, low, high)
	}
}

// A lower Regrowth on a target with a higher one's HoT lands its direct heal and no HoT (EV-0274).
func TestRegrowthRanksShareOneHot(t *testing.T) {
	sim, druid, ally := healerSim(t)
	high, low := spellByID(t, druid, 9858), spellByID(t, druid, 8941)
	high.SkipCastAndApplyEffects(sim, ally)
	low.SkipCastAndApplyEffects(sim, ally)
	if metrics := low.SpellMetrics[ally.UnitIndex]; metrics.Hits != 1 {
		t.Errorf("Regrowth Rank 5 landed %d direct heals, want 1", metrics.Hits)
	}
	if low.Hot(ally).IsActive() || !high.Hot(ally).IsActive() {
		t.Errorf("Rank 5's HoT active %v and Rank 9's %v, want only Rank 9's", low.Hot(ally).IsActive(), high.Hot(ally).IsActive())
	}
}

// Wild Growth cast on the druid heals the druid's party, the players and pets that are present, and not
// the unused Dragonling or another party. Its ticks step down by a seventh of the tick's base under the
// tick's multipliers (EV-0274).
func TestWildGrowthTicksStepDownOverTheDruidsParty(t *testing.T) {
	sim, druid, ally := healerSim(t)
	spell := spellByID(t, druid, 1238215)
	tick := spelldata.MustFind(1238215).PeriodicEffect()
	mult := talentMultiplier(17104, 5, 2) * talentMultiplier(1223081, 5, 1)
	step := tick.Average() * mult / 7

	spell.SkipCastAndApplyEffects(sim, &druid.Unit)
	present, absent, other := partyUnits(t, sim)
	if len(sim.Raid.Parties[0].Pets) < 2 {
		t.Fatal("the party has fewer than two pets, want the hunter's and the Dragonling")
	}
	for _, unit := range present {
		if !spell.Hot(unit).IsActive() {
			t.Errorf("Wild Growth is not on %s", unit.Label)
		}
	}
	for _, unit := range append(absent, other) {
		if spell.Hot(unit).IsActive() {
			t.Errorf("Wild Growth is on %s, which it does not reach", unit.Label)
		}
	}

	healed := 0.0
	for k := 1; k <= 7; k++ {
		runUntil(t, sim, float64(k)+0.01)
		metrics := spell.SpellMetrics[ally.UnitIndex]
		if metrics.Ticks != int32(k) {
			t.Fatalf("after %d s Wild Growth ticked %d times on the ally", k, metrics.Ticks)
		}
		want := (tick.Average()+tick.Coeff()*spell.HealingPower(ally))*mult + float64(4-k)*step
		if got := metrics.TotalHealing - healed; !core.WithinToleranceFloat64(want, got, 1e-6) {
			t.Errorf("tick %d healed %.3f, want %.3f", k, got, want)
		}
		healed = metrics.TotalHealing
	}
}

// Wild Growth cast on a member of another party heals that party, not the druid's.
func TestWildGrowthHealsTheTargetsParty(t *testing.T) {
	sim, druid, ally := healerSim(t)
	spell := spellByID(t, druid, 1238215)
	_, _, other := partyUnits(t, sim)

	spell.SkipCastAndApplyEffects(sim, other)
	if !spell.Hot(other).IsActive() {
		t.Errorf("Wild Growth cast on %s is not on it", other.Label)
	}
	for _, unit := range []*core.Unit{&druid.Unit, ally} {
		if spell.Hot(unit).IsActive() {
			t.Errorf("Wild Growth cast on %s is on %s in the druid's party", other.Label, unit.Label)
		}
	}
}

// Swiftmend heals one full duration of the HoT on the target under the HoT's own multipliers, the larger
// when Rejuvenation and Regrowth are both up, and consumes neither (EV-0274).
func TestSwiftmendHealsTheLargerHotTotal(t *testing.T) {
	sim, druid, ally := healerSim(t)
	swiftmend := spellByID(t, druid, 18562)
	if swiftmend.CanCast(sim, ally) {
		t.Fatal("Swiftmend can be cast on a target with no Rejuvenation or Regrowth")
	}

	gift, genesis := talentMultiplier(17104, 5, 2), talentMultiplier(1223081, 5, 1)
	total := func(id int32, ticks float64) float64 {
		tick := spelldata.MustFind(id).PeriodicEffect()
		return ticks * (tick.Average() + tick.Coeff()*swiftmend.HealingPower(ally)) * gift * genesis
	}
	rejuvenation := total(9841, 5) * talentMultiplier(17111, 3, 1)
	regrowth := total(9858, 9)

	cast := func() float64 {
		before := swiftmend.SpellMetrics[ally.UnitIndex].TotalHealing
		swiftmend.SkipCastAndApplyEffects(sim, ally)
		return swiftmend.SpellMetrics[ally.UnitIndex].TotalHealing - before
	}

	spellByID(t, druid, 9841).SkipCastAndApplyEffects(sim, ally)
	if got := cast(); !core.WithinToleranceFloat64(rejuvenation, got, 1e-3) {
		t.Errorf("Swiftmend on Rejuvenation healed %.2f, want %.2f", got, rejuvenation)
	}
	spellByID(t, druid, 9858).SkipCastAndApplyEffects(sim, ally)
	if got := cast(); !core.WithinToleranceFloat64(regrowth, got, 1e-3) {
		t.Errorf("Swiftmend on Rejuvenation and Regrowth healed %.2f, want Regrowth's %.2f", got, regrowth)
	}
	if !spellByID(t, druid, 9841).Hot(ally).IsActive() || !spellByID(t, druid, 9858).Hot(ally).IsActive() {
		t.Error("Swiftmend consumed a HoT")
	}
}

// Bloom heals the druid's spirit when a Rejuvenation expires, and nothing when it is refreshed (EV-0274).
func TestBloomHealsSpiritOnExpiry(t *testing.T) {
	sim, druid, ally := healerSim(t)
	rejuvenation := spellByID(t, druid, 9841)
	bloom := spellByID(t, druid, 1328622)

	rejuvenation.SkipCastAndApplyEffects(sim, ally)
	runUntil(t, sim, 6)
	rejuvenation.SkipCastAndApplyEffects(sim, ally)
	runUntil(t, sim, 20)
	if metrics := bloom.SpellMetrics[ally.UnitIndex]; metrics.Hits != 0 {
		t.Fatalf("Bloom healed %d times after a refresh, want none before the expiry", metrics.Hits)
	}
	runUntil(t, sim, 22)
	metrics := bloom.SpellMetrics[ally.UnitIndex]
	if metrics.Hits != 1 {
		t.Fatalf("Bloom healed %d times, want once at the expiry", metrics.Hits)
	}
	if spirit := druid.GetStat(stats.Spirit); !core.WithinToleranceFloat64(spirit, metrics.TotalHealing, 1e-6) {
		t.Errorf("Bloom healed %.2f, want the druid's spirit %.2f", metrics.TotalHealing, spirit)
	}
}

// Tranquility heals the druid's party, the players and pets that are present, 5 times under Genesis alone
// (EV-0274), and not the unused Dragonling or another party.
func TestTranquilityHealsTheParty(t *testing.T) {
	sim, druid, ally := healerSim(t)
	spell := spellByID(t, druid, 9863)
	tick := spelldata.MustFind(9863).Effect(dbcenums.A_PERIODIC_HEAL, 0)
	want := (tick.Average() + tick.Coeff()*spell.HealingPower(ally)) * talentMultiplier(1223081, 5, 1)

	spell.SkipCastAndApplyEffects(sim, &druid.Unit)
	runUntil(t, sim, 11)
	present, absent, other := partyUnits(t, sim)
	for _, unit := range append(absent, other) {
		if ticks := spell.SpellMetrics[unit.UnitIndex].Ticks; ticks != 0 {
			t.Errorf("Tranquility ticked %d times on %s, which it does not reach", ticks, unit.Label)
		}
	}
	for _, unit := range present {
		metrics := spell.SpellMetrics[unit.UnitIndex]
		if metrics.Ticks != 5 {
			t.Errorf("Tranquility ticked %d times on %s, want 5", metrics.Ticks, unit.Label)
			continue
		}
		if got := metrics.TotalHealing / 5; unit == ally && !core.WithinToleranceFloat64(want, got, 1e-6) {
			t.Errorf("Tranquility ticked %.2f on the ally, want %.2f", got, want)
		}
	}
}
