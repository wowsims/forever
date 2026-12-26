package shaman_test

import (
	"maps"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	_ "github.com/wowsims/forever/sim/encounters"
	"github.com/wowsims/forever/sim/shaman"
	"github.com/wowsims/forever/sim/shaman/elemental"
	"github.com/wowsims/forever/sim/shaman/enhancement"
	"github.com/wowsims/forever/sim/shaman/restoration"
)

func init() {
	elemental.RegisterElementalShaman()
	enhancement.RegisterEnhancementShaman()
	restoration.RegisterRestorationShaman()
	common.RegisterAllEffects()
}

// The Enhancement suite's talents, which take Elemental Devastation.
const enhancementTalents = "053503102-053030310051012251"

// The Elemental suite's talents, which take Elemental Focus and Lightning Overload.
const elementalTalents = "5500331023001351-05500001-053"

// The raid of one Enhancement shaman with the given talents.
func enhancementRaid(talents string) *proto.Raid {
	player := &proto.Player{
		Name:          "Enhancement",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassShaman,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Spec:          &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
		Rotation:      &proto.APLRotation{},
	}
	return core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
}

// The shaman of enhancementRaid, at the start of the encounter.
func enhancementShaman(t *testing.T, talents string, encounter *proto.Encounter) (*core.Simulation, *shaman.Shaman) {
	t.Helper()
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(talents),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
}

// A totem's trainer rank grants its own amount and takes the book rank's slot, and the book rank takes it back.
func TestTrainerTotemRanksBesideBookRanks(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(enhancementTalents),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()

	for _, tc := range []struct {
		name                                           string
		stat                                           stats.Stat
		trainerTotem, trainerBuff, bookTotem, bookBuff int32
	}{
		{"Strength of Earth Totem", stats.Strength, 10442, 10441, 25361, 25362},
		{"Grace of Air Totem", stats.Agility, 10627, 10626, 25359, 25360},
	} {
		cast := func(totem, buff, otherBuff int32, wantGain float64) {
			t.Helper()
			before := sham.GetStat(tc.stat)
			sham.GetSpell(core.ActionID{SpellID: totem}).SkipCastAndApplyEffects(sim, &sham.Unit)
			if got := sham.GetStat(tc.stat) - before; got != wantGain {
				t.Errorf("%s: casting %d changes the stat by %v, want %v", tc.name, totem, got, wantGain)
			}
			if !sham.GetAuraByID(core.ActionID{SpellID: buff}).IsActive() || sham.GetAuraByID(core.ActionID{SpellID: otherBuff}).IsActive() {
				t.Errorf("%s: casting %d does not leave buff %d alone in the slot", tc.name, totem, buff)
			}
		}

		trainerAmount := spelldata.MustFind(tc.trainerBuff).EffectN(1).Average()
		bookAmount := spelldata.MustFind(tc.bookBuff).EffectN(1).Average()
		cast(tc.trainerTotem, tc.trainerBuff, tc.bookBuff, trainerAmount)
		cast(tc.bookTotem, tc.bookBuff, tc.trainerBuff, bookAmount-trainerAmount)
		cast(tc.trainerTotem, tc.trainerBuff, tc.bookBuff, trainerAmount-bookAmount)
	}
}

// The melee crit cap counts the crit Elemental Devastation's buff grants as taken, and a shaman
// without the talent counts none.
func TestMeleeCritCapCountsElementalDevastation(t *testing.T) {
	critCap := func(talents string) *proto.MeleeCritCapInfo {
		t.Helper()
		info := core.ComputeStats(&proto.ComputeStatsRequest{Raid: enhancementRaid(talents), Encounter: core.MakeSingleTargetEncounter(0)}).RaidStats.Parties[0].Players[0].MeleeCritCap
		if info == nil {
			t.Fatalf("talents %q: the sheet has no melee crit cap", talents)
		}
		return info
	}

	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(enhancementTalents),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	devastation := sham.GetAuraByID(core.ActionID{SpellID: 30165})
	if devastation == nil {
		t.Fatal("Elemental Devastation's buff is not registered")
	}
	before := sham.GetStat(stats.PhysicalCritPercent)
	devastation.Activate(sim)
	granted := sham.GetStat(stats.PhysicalCritPercent) - before
	if granted <= 0 {
		t.Fatalf("Elemental Devastation's buff grants %v crit, want above 0", granted)
	}

	if sham.PseudoStats.InFrontOfTarget {
		t.Fatal("the shaman stands in front of the target, and the room below leaves out parry and block")
	}
	auto := sham.AutoAttacks.MHAuto()
	table := sham.AttackTables[sham.CurrentTarget.UnitIndex]
	critWithBuff := auto.PhysicalCritChance(table)
	room := 1 - auto.GetPhysicalMissChance(table) - sham.CurrentTarget.GetTotalDodgeChanceAsDefender(auto, table) - table.MH.BaseGlanceChance

	with := critCap(enhancementTalents)
	if !core.WithinToleranceFloat64(granted, with.SpecOffset, 1e-9) {
		t.Errorf("spec offset %v, want the buff's %v crit", with.SpecOffset, granted)
	}
	if want := 100*critWithBuff - 100*room; !core.WithinToleranceFloat64(want, with.Delta, 1e-9) {
		t.Errorf("delta %v, want the crit the auto rolls with the buff up less the white-hit table's room for it, %v", with.Delta, want)
	}
	if without := critCap("-053030310051012251"); without.SpecOffset != 0 {
		t.Errorf("without the talent the spec offset is %v, want 0", without.SpecOffset)
	}

}

// Fire Nova's hits are a spell the cast triggers, and the spell lacks Not a Proc, so Elemental
// Devastation, which cannot proc from procs, never hears their crits.
func TestFireNovaHitsAreProcs(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(enhancementTalents),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	target := sham.CurrentTarget
	devastation := sham.GetAuraByID(core.ActionID{SpellID: 30165})
	novaHits := sham.GetSpell(core.ActionID{SpellID: sham.FireNova.ActionID.SpellID, Tag: 1})
	earthShock := sham.EarthShock[len(sham.EarthShock)-1]
	if devastation == nil || novaHits == nil {
		t.Fatalf("Elemental Devastation %v, Fire Nova's hits %v; want both registered", devastation, novaHits)
	}

	devastatedByCrit := func(cast *core.Spell, hits *core.Spell) bool {
		t.Helper()
		devastation.Deactivate(sim)
		casts := 0
		for casts < 1000 {
			crits := hits.SpellMetrics[target.UnitIndex].Crits
			cast.SkipCastAndApplyEffects(sim, target)
			casts++
			stepFor(t, sim, core.SpellBatchWindow+1)
			if hits.SpellMetrics[target.UnitIndex].Crits > crits {
				return devastation.IsActive()
			}
		}
		t.Fatalf("%d casts of %v never crit", casts, cast.ActionID)
		return false
	}

	if devastatedByCrit(sham.FireNova, novaHits) {
		t.Error("a Fire Nova crit procced Elemental Devastation")
	}
	if !devastatedByCrit(earthShock, earthShock) {
		t.Error("an Earth Shock crit did not proc Elemental Devastation, so the check above proves nothing")
	}
}

// The cast deals no damage, so the results show Fire Nova as its hit's row. No table counts a Fire Nova
// twice. A low rank hands its count to the hit row of its own rank, which deals that rank's lower damage.
func TestFireNovaHitsHoldTheCastsAndCastTime(t *testing.T) {
	const searingTotem = 10438
	perCast := map[int32]float64{}
	castSpell := func(id int32) *proto.APLListItem {
		return &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
			SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}},
		}}}}
	}
	for _, fireNova := range []int32{408341, 408345} {
		player := &proto.Player{
			Name:          "Fire Nova",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassShaman,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: enhancementTalents,
			Spec:          &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
			Rotation:      &proto.APLRotation{PriorityList: []*proto.APLListItem{castSpell(fireNova), castSpell(searingTotem)}},
		}
		result := core.RunRaidSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 5, RandomSeed: 1},
		})
		if result.Error != nil {
			t.Fatalf("the sim failed: %s", result.Error.Message)
		}

		var cast, hits *proto.ActionMetrics
		for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
			if action.Id.GetSpellId() != fireNova {
				continue
			}
			switch action.Id.Tag {
			case 0:
				cast = action
			case 1:
				hits = action
			}
		}
		if cast == nil || hits == nil {
			t.Fatalf("Fire Nova %d's cast %v, its hits %v; want both in the results", fireNova, cast, hits)
		}
		if hits.IsPassive {
			t.Errorf("Fire Nova %d's hits report as passive, so the results show no casts for them", fireNova)
		}
		if casts, castTime := cast.Targets[0].Casts, cast.Targets[0].CastTimeMs; casts != 0 || castTime != 0 {
			t.Errorf("Fire Nova %d's cast row holds %d casts and %v ms of cast time; want none", fireNova, casts, castTime)
		}
		// Each Fire Nova is instant and takes a 1.5 s GCD.
		hitCasts, castTime := hits.Targets[0].Casts, hits.Targets[0].CastTimeMs
		if hitCasts == 0 || castTime != float64(hitCasts)*1500 {
			t.Errorf("Fire Nova %d's hits hold %d casts and %v ms of cast time; want 1500 ms a cast, above 0 casts", fireNova, hitCasts, castTime)
		}
		perCast[fireNova] = hits.Targets[0].Damage / float64(hitCasts)
	}
	if 2*perCast[408341] >= perCast[408345] {
		t.Errorf("Fire Nova rank 1 deals %v a cast and rank 5 %v; want rank 1's own hit, under half of rank 5's", perCast[408341], perCast[408345])
	}
}

// A Dwarf's beast bonus reaches the shaman's own Fire Nova but not a fire totem's attack.
func TestTotemAttacksTakeNoCreatureTypeBonus(t *testing.T) {
	raid := enhancementRaid(enhancementTalents)
	raid.Parties[0].Players[0].Race = proto.Race_RaceDwarf
	beast := core.FreshDefaultTargetConfig()
	beast.MobType = proto.MobType_MobTypeBeast
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = append(encounter.Targets, beast)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	other := sham.AttackTables[sim.Encounter.AllTargetUnits[0].UnitIndex]
	beastTable := sham.AttackTables[sim.Encounter.AllTargetUnits[1].UnitIndex]
	beastBonus := func(spell *core.Spell) float64 {
		return spell.AttackerDamageMultiplier(beastTable, false) / spell.AttackerDamageMultiplier(other, false)
	}

	if bonus := beastBonus(sham.GetSpell(core.ActionID{SpellID: sham.FireNova.ActionID.SpellID, Tag: 1})); bonus <= 1 {
		t.Errorf("Fire Nova's hits deal %v times the damage to a beast; want the racial's bonus above 1", bonus)
	}
	for _, totem := range []*core.Spell{sham.MagmaTotem, sham.SearingTotem} {
		if bonus := beastBonus(sham.GetSpell(core.ActionID{SpellID: totem.ActionID.SpellID, Tag: 1})); bonus != 1 {
			t.Errorf("%s's attack deals %v times the damage to a beast; want 1", totem.ActionID, bonus)
		}
	}
}

// Water Shield's tooltip: a hit taken or one of the shaman's spell crits uses a globe for 2% of
// maximum mana, one globe every few seconds.
func TestWaterShieldSpendsAGlobeOnAHitTakenOrASpellCrit(t *testing.T) {
	player := &proto.Player{
		Name:          "Water Shield",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassShaman,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: enhancementTalents + "-000000001",
		Spec:          &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	target := sham.CurrentTarget
	cast := sham.GetSpell(core.ActionID{SpellID: 408510})
	if cast == nil || sham.WaterShieldAura == nil {
		t.Fatalf("Water Shield %v, aura %v; want both registered under the talent", cast, sham.WaterShieldAura)
	}
	cast.SkipCastAndApplyEffects(sim, &sham.Unit)
	shield := sham.WaterShieldAura
	if got := shield.GetStacks(); got != 3 {
		t.Fatalf("the shield holds %d globes, want 3", got)
	}
	sham.SpendMana(sim, sham.MaxMana()/2, sham.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
	globe := sham.MaxMana() * 0.02

	// A trigger's handler runs a spell batch window after the hit.
	settle := func() { stepFor(t, sim, core.SpellBatchWindow+1) }
	// Regen over a batch window is a fraction of a globe, so a used globe is told apart by the
	// mana it adds.
	expect := func(when string, hit func(), globes int32, spends bool) {
		t.Helper()
		before := sham.CurrentMana()
		hit()
		settle()
		if got := shield.GetStacks(); got != globes {
			t.Errorf("%s: %d globes, want %d", when, got, globes)
		}
		if gained := sham.CurrentMana() - before; (gained >= globe) != spends {
			t.Errorf("%s: gained %v mana, want a globe's %v: %v", when, gained, globe, spends)
		}
	}

	spell := &core.Spell{Unit: &sham.Unit, ProcMask: core.ProcMaskSpellDamage}
	spellHit := func(outcome core.HitOutcome) func() {
		return func() {
			shield.OnSpellHitDealt(shield, sim, spell, &core.SpellResult{Target: target, Outcome: outcome, Damage: 100})
		}
	}
	expect("a spell hit", spellHit(core.OutcomeHit), 3, false)
	expect("a spell crit", spellHit(core.OutcomeCrit), 2, true)
	expect("a second crit within the cooldown", spellHit(core.OutcomeCrit), 2, false)

	sim.CurrentTime += 4 * time.Second
	settle()
	attack := &core.Spell{Unit: target, ProcMask: core.ProcMaskMeleeMHAuto}
	expect("a hit taken", func() {
		shield.OnSpellHitTaken(shield, sim, attack, &core.SpellResult{Target: &sham.Unit, Outcome: core.OutcomeHit, Damage: 100})
	}, 1, true)
}

// Totemic Recall takes down the shaman's standing totems and returns the spell's share of their base
// mana costs.
func TestTotemicRecallReturnsAShareOfTheStandingTotemsBaseCosts(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(enhancementTalents),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	recallRow := spelldata.MustFind(36936)
	recall := sham.GetSpell(core.ActionID{SpellID: recallRow.ID})
	if recall == nil {
		t.Fatal("Totemic Recall is not registered")
	}

	totems := []*core.Spell{sham.SearingTotem, sham.WindfuryTotem}
	var baseCosts float64
	for _, totem := range totems {
		totem.SkipCastAndApplyEffects(sim, sham.CurrentTarget)
		baseCosts += float64(totem.Cost.BaseCost)
	}
	sham.SpendMana(sim, sham.MaxMana()/2, sham.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))

	before := sham.CurrentMana()
	recall.SkipCastAndApplyEffects(sim, &sham.Unit)
	if got, want := sham.CurrentMana()-before, baseCosts*recallRow.EffectN(1).Percent(); got != want || want == 0 {
		t.Errorf("Totemic Recall returned %v mana, want %v above 0", got, want)
	}
	for _, totem := range totems {
		if totem.RelatedSelfBuff.IsActive() {
			t.Errorf("%s still stands after Totemic Recall", totem.ActionID)
		}
	}
}

// Maelstrom Weapon procs off main-hand swings and Windfury Weapon hits, never off Windfury
// Totem hits.
func TestMaelstromWeaponSkipsTheWindfuryTotemStrike(t *testing.T) {
	player := windfuryShaman(&proto.APLRotation{})
	player.TalentsString = enhancementTalents
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	maelstrom := sham.GetAuraByID(core.ActionID{SpellID: spelldata.MustFind(408505).ID})
	trigger := sham.GetAura("Maelstrom Weapon - Trigger")
	strike := sham.GetSpell(windfuryWeaponStrike)
	totemStrike := sham.GetSpell(windfuryTotemStrike)
	if maelstrom == nil || trigger == nil || strike == nil || totemStrike == nil {
		t.Fatalf("Maelstrom Weapon %v, its trigger %v, Windfury Weapon hit %v, Windfury Totem hit %v; want all registered",
			maelstrom, trigger, strike, totemStrike)
	}

	sham.AutoAttacks.CancelAutoSwing(sim)

	// The stack lands a spell batch window after its hit. A no-op action just past the window stops
	// each step there.
	procs := func(spell *core.Spell) int {
		gains := 0
		for range 300 {
			maelstrom.Deactivate(sim)
			trigger.OnSpellHitDealt(trigger, sim, spell, &core.SpellResult{Target: sham.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
			for at := sim.CurrentTime + core.SpellBatchWindow; sim.CurrentTime <= at; {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: at + 1, OnAction: func(*core.Simulation) {}})
				sim.Step()
			}
			if maelstrom.IsActive() {
				gains++
			}
		}
		return gains
	}
	if got := procs(totemStrike); got != 0 {
		t.Errorf("a Windfury Totem hit procced Maelstrom Weapon %d times in 300 hits, want none", got)
	}
	if procs(sham.AutoAttacks.MHAuto()) == 0 || procs(strike) == 0 {
		t.Error("a main-hand swing or Windfury Weapon hit never procced Maelstrom Weapon in 300 hits, so the check above proves nothing")
	}
}

// Windfury Totem never rolls on a landed Windfury Weapon hit, and rolls on a landed Stormstrike (EV-0008).
func TestWindfuryTotemSkipsWindfuryWeaponHits(t *testing.T) {
	player := windfuryShaman(&proto.APLRotation{})
	player.TalentsString = enhancementTalents
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	strike := sham.GetSpell(windfuryWeaponStrike)
	totemStrike := sham.GetSpell(windfuryTotemStrike)
	if strike == nil || totemStrike == nil || sham.Stormstrike == nil {
		t.Fatalf("Windfury Weapon hit %v, Windfury Totem hit %v, Stormstrike %v; want all registered", strike, totemStrike, sham.Stormstrike)
	}

	sham.AutoAttacks.CancelAutoSwing(sim)
	target := sham.CurrentTarget
	sham.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	target.PseudoStats.BaseDodgeChance, target.PseudoStats.BaseParryChance = 0, 0

	// Each hit steps past the totem's 100 ms ICD, so every one of them rolls.
	rolls := func(spell *core.Spell) (landed, totemHits int32) {
		hits, before := spell.SpellMetrics[target.UnitIndex], totemStrike.SpellMetrics[target.UnitIndex].Casts
		for range 300 {
			spell.SkipCastAndApplyEffects(sim, target)
			for at := sim.CurrentTime + 150*time.Millisecond; sim.CurrentTime <= at; {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: at + 1, OnAction: func(*core.Simulation) {}})
				sim.Step()
			}
		}
		after := spell.SpellMetrics[target.UnitIndex]
		return after.Hits + after.Crits - hits.Hits - hits.Crits, totemStrike.SpellMetrics[target.UnitIndex].Casts - before
	}
	if landed, got := rolls(strike); landed == 0 || got != 0 {
		t.Errorf("%d landed Windfury Weapon hits brought %d Windfury Totem hits, want some landed and none", landed, got)
	}
	if landed, got := rolls(sham.Stormstrike); landed == 0 || got == 0 {
		t.Errorf("%d landed Stormstrikes brought %d Windfury Totem hits, want some of each, so the check above proves nothing", landed, got)
	}
}

// A Lightning Overload's launch rolls Elemental Focus once, a Chain Lightning overload's included
// however many targets it hits.
func TestLightningOverloadRollsElementalFocusOnce(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = append(encounter.Targets, core.FreshDefaultTargetConfig(), core.FreshDefaultTargetConfig())
	player := &proto.Player{
		Name:          "Elemental",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassShaman,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: elementalTalents,
		Spec:          &proto.Player_ElementalShaman{ElementalShaman: &proto.ElementalShaman{Options: &proto.ElementalShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	target := sham.CurrentTarget
	const boltRank, chainRank = 15208, 10605
	clearcasting := sham.GetAuraByID(core.ActionID{SpellID: 16246})
	bolt := sham.GetSpell(core.ActionID{SpellID: boltRank})
	chainLightning := sham.GetSpell(core.ActionID{SpellID: chainRank})
	boltOverload := sham.GetSpell(core.ActionID{SpellID: boltRank, Tag: shaman.CastTagLightningOverload})
	chainOverload := sham.GetSpell(core.ActionID{SpellID: chainRank, Tag: shaman.CastTagLightningOverload})
	if clearcasting == nil || bolt == nil || chainLightning == nil || boltOverload == nil || chainOverload == nil {
		t.Fatalf("Clearcasting %v, Lightning Bolt %v, Chain Lightning %v, the overloads %v and %v; want all registered",
			clearcasting, bolt, chainLightning, boltOverload, chainOverload)
	}

	// A roll per hit would gain about three times as often off a Chain Lightning overload that hits
	// three targets.
	chance := spelldata.MustFind(16164).StatedChance()
	const launches = 2000
	tolerance := 4 * math.Sqrt(chance*(1-chance)/launches)
	for _, overload := range []*core.Spell{boltOverload, chainOverload} {
		gains := 0
		for range launches {
			clearcasting.Deactivate(sim)
			overload.Proc(sim, target)
			if clearcasting.IsActive() {
				gains++
			}
		}
		if rate := float64(gains) / launches; math.Abs(rate-chance) > tolerance {
			t.Errorf("%v gained Clearcasting on %v of its launches, want the row's %v within %v", overload.ActionID, rate, chance, tolerance)
		}
	}

	// The overload launches inside the cast's effects, before the cast completes.
	gainedAtLaunch := false
	launch := chainOverload.ApplyEffects
	chainOverload.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		launch(sim, target, spell)
		gainedAtLaunch = clearcasting.IsActive()
	}
	// Earth Shock's own roll can refresh the charge it uses, so one use over the loop is enough.
	earthShock := sham.EarthShock[len(sham.EarthShock)-1]
	kept, spent := 0, false
	for range launches {
		clearcasting.Deactivate(sim)
		gainedAtLaunch = false
		chainLightning.Proc(sim, target)
		if !gainedAtLaunch {
			continue
		}
		kept++
		if !clearcasting.IsActive() {
			t.Fatal("the Chain Lightning that launched an overload spent the charge the overload procced")
		}
		earthShock.Proc(sim, target)
		spent = spent || !clearcasting.IsActive()
	}
	if kept == 0 {
		t.Errorf("no Chain Lightning overload procced Clearcasting in %d casts, so the check above proves nothing", launches)
	}
	if !spent {
		t.Error("an Earth Shock in the instant a Chain Lightning overload procced Clearcasting never spent the charge")
	}

	// The bolt's own roll can refresh the charge too.
	boltSpent := false
	for range launches {
		clearcasting.Deactivate(sim)
		boltOverload.Proc(sim, target)
		if !clearcasting.IsActive() {
			continue
		}
		bolt.Proc(sim, target)
		boltSpent = boltSpent || !clearcasting.IsActive()
	}
	if !boltSpent {
		t.Error("a Lightning Bolt in the instant a Lightning Bolt overload procced Clearcasting never spent the charge")
	}
}

// A Lightning Bolt that consumes five Maelstrom Weapon stacks keeps Clearcasting, and so does a
// Chain Lightning cast while Maelstrom Ready! is up.
func TestMaelstromWeaponAtFiveStacksKeepsClearcasting(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       enhancementRaid(enhancementTalents),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	target := sham.CurrentTarget
	clearcasting := sham.GetAuraByID(core.ActionID{SpellID: 16246})
	maelstrom := sham.GetAuraByID(core.ActionID{SpellID: 408505})
	ready := sham.GetAuraByID(core.ActionID{SpellID: 408501})
	bolt := sham.GetSpell(core.ActionID{SpellID: 15208})
	chainLightning := sham.GetSpell(core.ActionID{SpellID: 10605})
	if clearcasting == nil || maelstrom == nil || ready == nil || bolt == nil || chainLightning == nil {
		t.Fatalf("Clearcasting %v, Maelstrom Weapon %v, Maelstrom Ready! %v, Lightning Bolt %v, Chain Lightning %v; want all registered",
			clearcasting, maelstrom, ready, bolt, chainLightning)
	}

	withStacks := func(stacks int32) {
		clearcasting.Activate(sim)
		maelstrom.Deactivate(sim)
		maelstrom.Activate(sim)
		maelstrom.SetStacks(sim, stacks)
	}

	withStacks(maelstrom.MaxStacks)
	if !ready.IsActive() {
		t.Fatal("Maelstrom Ready! is not up at five Maelstrom Weapon stacks")
	}
	bolt.Proc(sim, target)
	if !clearcasting.IsActive() || maelstrom.IsActive() || ready.IsActive() {
		t.Errorf("after a Lightning Bolt at five stacks: Clearcasting up %v, Maelstrom Weapon up %v, Maelstrom Ready! up %v; want true, false, false",
			clearcasting.IsActive(), maelstrom.IsActive(), ready.IsActive())
	}

	withStacks(maelstrom.MaxStacks)
	chainLightning.Proc(sim, target)
	if !clearcasting.IsActive() || ready.IsActive() || maelstrom.GetStacks() != maelstrom.MaxStacks {
		t.Errorf("after a Chain Lightning with Maelstrom Ready! up: Clearcasting up %v, Maelstrom Ready! up %v, %d stacks; want true, false, %d",
			clearcasting.IsActive(), ready.IsActive(), maelstrom.GetStacks(), maelstrom.MaxStacks)
	}
	// The next Chain Lightning uses the charge. Its own roll can refresh it, so one use is enough.
	spent := false
	for range 100 {
		clearcasting.Activate(sim)
		chainLightning.Proc(sim, target)
		spent = spent || !clearcasting.IsActive()
	}
	if !spent {
		t.Error("a Chain Lightning at five stacks with Maelstrom Ready! gone never spent Clearcasting")
	}

	spent = false
	for range 100 {
		withStacks(maelstrom.MaxStacks - 1)
		bolt.Proc(sim, target)
		spent = spent || !clearcasting.IsActive()
	}
	if !spent {
		t.Error("a Lightning Bolt below five stacks never spent Clearcasting")
	}
}

// An untalented Elemental shaman wearing the items, at the start of the encounter.
func shamanWearing(t *testing.T, encounter *proto.Encounter, worn map[proto.ItemSlot]int32) (*core.Simulation, *shaman.Shaman) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{Id: worn[proto.ItemSlot(i)]}
	}
	return shamanWearingSpecs(t, encounter, items)
}

// The same shaman wearing the item specs, one per slot.
func shamanWearingSpecs(t *testing.T, encounter *proto.Encounter, items []*proto.ItemSpec) (*core.Simulation, *shaman.Shaman) {
	t.Helper()
	player := &proto.Player{
		Name:      "Wearer",
		Race:      proto.Race_RaceOrc,
		Class:     proto.Class_ClassShaman,
		Equipment: &proto.EquipmentSpec{Items: items},
		Spec:      &proto.Player_ElementalShaman{ElementalShaman: &proto.ElementalShaman{Options: &proto.ElementalShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
		Rotation:  &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
}

// Gift of the Gathering Storm's 3-piece bonus multiplies the share of the damage each Chain Lightning
// jump keeps by its percent.
func TestGiftOfTheGatheringStormRaisesEachChainLightningJump(t *testing.T) {
	const bonusRow, chainRank = 26123, 10605
	multiplier := 1 + spelldata.MustFind(bonusRow).EffectN(1).Percent()
	if multiplier <= 1 {
		t.Fatalf("the bonus multiplies the jumps' share by %v, want above 1", multiplier)
	}
	worn := map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotBack:     21400,
		proto.ItemSlot_ItemSlotFinger1:  21399,
		proto.ItemSlot_ItemSlotMainHand: 21398,
	}

	// The sims with the bonus up and taken down draw the same rolls, so the jumps' share alone sets them
	// apart.
	dealt := func(bonusUp bool) [3]float64 {
		t.Helper()
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Targets = append(encounter.Targets, core.FreshDefaultTargetConfig(), core.FreshDefaultTargetConfig())
		sim, sham := shamanWearing(t, encounter, worn)
		bonus := sham.GetAuraByID(core.ActionID{SpellID: bonusRow})
		chainLightning := sham.GetSpell(core.ActionID{SpellID: chainRank})
		if bonus == nil || !bonus.IsActive() || chainLightning == nil {
			t.Fatalf("the set bonus %v, Chain Lightning %v; want both registered and the bonus up", bonus, chainLightning)
		}
		if !bonusUp {
			bonus.Deactivate(sim)
		}
		for range 50 {
			chainLightning.Proc(sim, sham.CurrentTarget)
		}
		var damage [3]float64
		for i, target := range sim.Encounter.ActiveTargetUnits {
			damage[i] = chainLightning.SpellMetrics[target.UnitIndex].TotalDamage
		}
		return damage
	}

	with, without := dealt(true), dealt(false)
	for i, want := range []float64{1, multiplier, multiplier * multiplier} {
		if without[i] <= 0 {
			t.Fatalf("target %d takes no damage without the bonus", i)
		}
		if got := with[i] / without[i]; math.Abs(got-want) > 1e-9 {
			t.Errorf("target %d takes %v times its damage with the bonus, want %v", i, got, want)
		}
	}
}

// Stormcaller's Garb's 3-piece bonus grants Stormcaller's Wrath off the spells its tooltip names, and
// never off Fire Nova, another harmful shaman spell the buff's listener would hear on its own.
func TestStormcallersGarbProcsOnlyOffTheSpellsItsTooltipNames(t *testing.T) {
	const boltRank, chainRank, wrathRow = 15208, 10605, 26121
	sim, sham := shamanWearing(t, core.MakeSingleTargetEncounter(0), map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotHead:  21372,
		proto.ItemSlot_ItemSlotFeet:  21373,
		proto.ItemSlot_ItemSlotChest: 21374,
	})
	wrath := sham.GetAuraByID(core.ActionID{SpellID: wrathRow})
	if wrath == nil {
		t.Fatal("Stormcaller's Wrath is not registered with three pieces worn")
	}

	// A trigger's handler runs a spell batch window after the cast.
	const casts = 200
	grants := func(spell *core.Spell) bool {
		t.Helper()
		for range casts {
			wrath.Deactivate(sim)
			spell.Proc(sim, sham.CurrentTarget)
			stepFor(t, sim, core.SpellBatchWindow+1)
			if wrath.IsActive() {
				return true
			}
		}
		return false
	}

	named := []*core.Spell{
		sham.GetSpell(core.ActionID{SpellID: boltRank}),
		sham.GetSpell(core.ActionID{SpellID: chainRank}),
		sham.EarthShock[len(sham.EarthShock)-1],
		sham.FlameShock[len(sham.FlameShock)-1],
		sham.FrostShock[len(sham.FrostShock)-1],
	}
	for _, spell := range named {
		if spell == nil {
			t.Fatal("a spell the tooltip names is not registered")
		}
		if !grants(spell) {
			t.Errorf("%v never granted Stormcaller's Wrath in %d casts", spell.ActionID, casts)
		}
	}
	if grants(sham.FireNova) {
		t.Error("a Fire Nova granted Stormcaller's Wrath")
	}
}

// The Earthshatterer's 8-piece bonus gives the shaman its mana per 5 sec while Lightning Shield is up.
func TestEarthshattererGivesManaWhileLightningShieldIsUp(t *testing.T) {
	want := spelldata.MustFind(28820).EffectN(1).BaseValue()
	if want <= 0 {
		t.Fatalf("the bonus states %v mana per 5 sec, want above 0", want)
	}
	eight := map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotHead:     22466,
		proto.ItemSlot_ItemSlotShoulder: 22467,
		proto.ItemSlot_ItemSlotChest:    22464,
		proto.ItemSlot_ItemSlotWrist:    22471,
		proto.ItemSlot_ItemSlotHands:    22469,
		proto.ItemSlot_ItemSlotWaist:    22470,
		proto.ItemSlot_ItemSlotLegs:     22465,
		proto.ItemSlot_ItemSlotFeet:     22468,
	}

	// The mana per 5 sec the shaman gains with the shield up, and still has once it falls.
	shieldMP5 := func(worn map[proto.ItemSlot]int32) (up, fallen float64) {
		t.Helper()
		sim, sham := shamanWearing(t, core.MakeSingleTargetEncounter(0), worn)
		before := sham.GetStat(stats.MP5)
		sham.LightningShield.SkipCastAndApplyEffects(sim, &sham.Unit)
		up = sham.GetStat(stats.MP5) - before
		sham.LightningShieldAura.Deactivate(sim)
		return up, sham.GetStat(stats.MP5) - before
	}

	if up, fallen := shieldMP5(eight); up != want || fallen != 0 {
		t.Errorf("with eight pieces, Lightning Shield gives %v mana per 5 sec and leaves %v when it falls, want %v and 0", up, fallen, want)
	}
	seven := maps.Clone(eight)
	delete(seven, proto.ItemSlot_ItemSlotFeet)
	if up, _ := shieldMP5(seven); up != 0 {
		t.Errorf("with seven pieces, Lightning Shield gives %v mana per 5 sec, want 0", up)
	}
}

// A Magma Totem that stands its full 40 s pulses every 2 s and once more as it ends, 20 pulses. A low rank's totem
// casts the pulse of its own rank, which deals that rank's lower damage.
func TestMagmaTotemPulsesAsItEnds(t *testing.T) {
	perPulse := map[int32]float64{}
	for _, magmaTotem := range []int32{8190, 10587} {
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       enhancementRaid(enhancementTalents),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()

		sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
		target := sham.CurrentTarget
		totem := sham.GetSpell(core.ActionID{SpellID: magmaTotem})
		pulse := sham.GetSpell(core.ActionID{SpellID: magmaTotem, Tag: 1})
		if totem == nil || pulse == nil {
			t.Fatalf("Magma Totem %d's cast %v, its pulse %v; want both registered", magmaTotem, totem, pulse)
		}
		totem.SkipCastAndApplyEffects(sim, target)
		for totem.RelatedSelfBuff.IsActive() {
			if sim.Step() {
				t.Fatal("the encounter ended before the totem")
			}
		}
		metrics := pulse.SpellMetrics[target.UnitIndex]
		if metrics.Casts != 20 {
			t.Errorf("a 40 s Magma Totem %d pulsed %d times, want 20", magmaTotem, metrics.Casts)
		}
		perPulse[magmaTotem] = metrics.TotalDamage / float64(metrics.Casts)
	}
	if 2*perPulse[8190] >= perPulse[10587] {
		t.Errorf("Magma Totem rank 1 deals %v a pulse and rank 4 %v; want rank 1's own pulse, under half of rank 4's", perPulse[8190], perPulse[10587])
	}
}

// Chain Lightning (10605) off the boss passes over the add 30 yd away, which takes no jump, and Magma Totem (10587) pulses
// around the spot it was dropped on, which the shaman has left.
func TestAreaSpellsLeaveAFarAddOut(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	for _, yards := range []float64{30, 0} {
		target := core.FreshDefaultTargetConfig()
		target.StandsAt = yards
		encounter.Targets = append(encounter.Targets, target)
	}
	sim, sham := enhancementShaman(t, enhancementTalents, encounter)
	sim.PrePull()
	stepFor(t, sim, time.Millisecond-sim.CurrentTime)
	targets := sim.Encounter.AllTargetUnits
	damage := func(spell *core.Spell) (dealt [3]float64) {
		for i, target := range targets {
			dealt[i] = spell.SpellMetrics[target.UnitIndex].TotalDamage
		}
		return dealt
	}

	bolt := sham.GetSpell(core.ActionID{SpellID: 10605})
	for range 200 {
		bolt.Proc(sim, targets[0])
	}
	if dealt := damage(bolt); dealt[1] != 0 || dealt[2] == 0 || dealt[2] < 0.6*dealt[0] {
		t.Errorf("200 Chain Lightnings dealt %v, want none on the far add and one jump's share on the third target", dealt)
	}

	totem, pulse := sham.GetSpell(core.ActionID{SpellID: 10587}), sham.GetSpell(core.ActionID{SpellID: 10587, Tag: 1})
	totem.SkipCastAndApplyEffects(sim, targets[0])
	sham.StandAt(sim, 25)
	for range 20 {
		pulse.Cast(sim, targets[0])
	}
	if dealt := damage(pulse); dealt[0] == 0 || dealt[1] != 0 || dealt[2] == 0 {
		t.Errorf("Magma Totem, the shaman 25 yd off, dealt %v, want damage on all but the far add", dealt)
	}
}

// Fire Nova (408345) hits around the last fire totem dropped, Flametongue Totem included.
func TestFireNovaHitsAroundTheLastFireTotemDropped(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	far := core.FreshDefaultTargetConfig()
	far.StandsAt = 25
	encounter.Targets = append(encounter.Targets, far)
	sim, sham := enhancementShaman(t, enhancementTalents, encounter)
	sim.PrePull()
	stepFor(t, sim, time.Millisecond-sim.CurrentTime)
	targets := sim.Encounter.AllTargetUnits
	nova := sham.GetSpell(core.ActionID{SpellID: sham.FireNova.ActionID.SpellID, Tag: 1})

	for _, tc := range []struct {
		totem             *core.Spell
		droppedAt, castAt float64
		hit               [2]bool
	}{
		{sham.SearingTotem, 25, 25, [2]bool{false, false}},
		{sham.FlametongueTotem, 5, 25, [2]bool{true, false}},
	} {
		sham.StandAt(sim, tc.droppedAt)
		tc.totem.SkipCastAndApplyEffects(sim, targets[0])
		sham.StandAt(sim, tc.castAt)
		var before [2]float64
		for i, target := range targets {
			before[i] = nova.SpellMetrics[target.UnitIndex].TotalDamage
		}
		for range 20 {
			sham.FireNova.CD.Reset()
			sham.GCD.Reset()
			sham.AddMana(sim, sham.MaxMana(), sham.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
			if !sham.FireNova.Cast(sim, targets[0]) {
				t.Fatalf("Fire Nova was not cast %v yd from the boss with %s standing", tc.castAt, tc.totem.ActionID)
			}
		}
		for i, target := range targets {
			if hit := nova.SpellMetrics[target.UnitIndex].TotalDamage > before[i]; hit != tc.hit[i] {
				t.Errorf("%s dropped at %v yd and Fire Nova cast at %v: hits on target %d %t, want %t", tc.totem.ActionID, tc.droppedAt, tc.castAt, i, hit, tc.hit[i])
			}
		}
	}
}

// Proc spell hits in R-0051, EV-0149.
func TestLightningShieldOrbRollsRevelation(t *testing.T) {
	const hits = 300
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 2244, Enchant: 8217} // Revelation
	sim, sham := shamanWearingSpecs(t, &proto.Encounter{Duration: hits, Targets: []*proto.Target{core.NewDefaultTarget()}}, items)
	sham.AutoAttacks.CancelAutoSwing(sim)
	target := sim.Encounter.ActiveTargetUnits[0]
	buff := sham.GetAuraByID(core.ActionID{SpellID: 1323418})
	orb := sham.GetSpell(core.ActionID{SpellID: spelldata.MustFind(10432).Refs()[0].ID})
	if buff == nil || orb == nil {
		t.Fatal("the shaman's Revelation buff or Lightning Shield's orb is not registered")
	}

	procs := 0
	for range hits {
		buff.Deactivate(sim)
		sham.OnSpellHitDealt(sim, orb, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 1})
		stepFor(t, sim, 5*core.SpellBatchWindow)
		if buff.IsActive() {
			procs++
		}
	}
	if procs == 0 {
		t.Errorf("%d Lightning Shield orb hits procced Revelation none of the time, want some", hits)
	}
}

// Guardian Totems' effect 1 raises Stoneskin's and Windwall's amounts, truncated, and effect 2 cuts Grounding's cooldown.
func TestGuardianTotemsRaisesStoneskinAndWindwallAndShortensGrounding(t *testing.T) {
	const stoneskinTotem, stoneskin, windwallTotem, windwall, groundingTotem = 10408, 10405, 15112, 15110, 8177
	talent := spelldata.Talent(16258, 2).Rank(2)
	raise, shorter := 1+talent.EffectN(1).Percent(), talent.EffectN(2).TimeValue()
	if raise <= 1 || shorter >= 0 {
		t.Fatalf("Guardian Totems multiplies the amounts by %v and changes the cooldown by %v, want a raise and a cut", raise, shorter)
	}

	// The flat physical and ranged damage taken with both totems standing, and Grounding Totem's cooldown.
	stand := func(talents string) (physical, ranged float64, cooldown time.Duration) {
		t.Helper()
		sim, sham := enhancementShaman(t, talents, core.MakeSingleTargetEncounter(0))
		grounding := sham.GetSpell(core.ActionID{SpellID: groundingTotem})
		if grounding == nil {
			t.Fatal("Grounding Totem is not registered")
		}
		for _, totem := range []int32{stoneskinTotem, windwallTotem} {
			spell := sham.GetSpell(core.ActionID{SpellID: totem})
			if spell == nil {
				t.Fatalf("totem %d is not registered", totem)
			}
			spell.SkipCastAndApplyEffects(sim, &sham.Unit)
		}
		return sham.PseudoStats.BonusPhysicalDamageTaken, sham.PseudoStats.BonusRangedDamageTaken, grounding.CD.Duration
	}

	basePhysical, baseRanged := spelldata.MustFind(stoneskin).EffectN(1).Average(), spelldata.MustFind(windwall).EffectN(1).Average()
	if basePhysical >= 0 || baseRanged >= 0 {
		t.Fatalf("Stoneskin states %v and Windwall %v, want both to take damage off", basePhysical, baseRanged)
	}
	physical, ranged, cooldown := stand("")
	if physical != basePhysical || ranged != baseRanged {
		t.Errorf("untalented, the totems change physical damage taken by %v and ranged by %v, want %v and %v", physical, ranged, basePhysical, baseRanged)
	}

	// Guardian Totems alone, at rank 2.
	physical, ranged, shortened := stand("-0002")
	if want := math.Trunc(basePhysical * raise); physical != want {
		t.Errorf("with Guardian Totems, Stoneskin Totem changes physical damage taken by %v, want %v", physical, want)
	}
	if want := math.Trunc(baseRanged * raise); ranged != want {
		t.Errorf("with Guardian Totems, Windwall Totem changes ranged damage taken by %v, want %v", ranged, want)
	}
	if want := cooldown + shorter; shortened != want {
		t.Errorf("with Guardian Totems, Grounding Totem's cooldown is %v, want %v", shortened, want)
	}
}

// The default boss with a planned Arcane Spell Hit.
func bossWithMagicSpell() *proto.Encounter {
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{{
		Kind:      proto.PlanBossAbility_SpellHit,
		Start:     &proto.PlanTime{At: 0.5},
		School:    proto.SpellSchool_SpellSchoolArcane,
		MinDamage: 3000,
		MaxDamage: 5000,
	}}}
	return &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.FreshDefaultTargetConfig()}, Plan: plan}
}

// The magic spell of bossWithMagicSpell.
func magicSpellOf(target *core.Unit) *core.Spell {
	for _, spell := range target.Spellbook {
		if spell.DefenseType == core.DefenseTypeMagic {
			return spell
		}
	}
	return nil
}

// Grounding Totem takes one enemy spell and falls, and a melee swing leaves it standing.
func TestGroundingTotemTakesOneEnemySpell(t *testing.T) {
	sim, sham := enhancementShaman(t, enhancementTalents, bossWithMagicSpell())
	target := sim.Encounter.ActiveTargetUnits[0]

	magic := magicSpellOf(target)
	swing := target.AutoAttacks.MHAuto()
	grounding := sham.GetSpell(core.ActionID{SpellID: 8177})
	if magic == nil || swing == nil || grounding == nil {
		t.Fatal("the boss's magic spell, its swing or Grounding Totem is not registered")
	}
	totem := grounding.RelatedSelfBuff
	// The damage one cast of the spell deals the shaman.
	taken := func(spell *core.Spell) float64 {
		before := spell.SpellMetrics[sham.UnitIndex].TotalDamage
		spell.SkipCastAndApplyEffects(sim, &sham.Unit)
		return spell.SpellMetrics[sham.UnitIndex].TotalDamage - before
	}

	grounding.SkipCastAndApplyEffects(sim, &sham.Unit)
	swung := 0.0
	for range 50 {
		swung += taken(swing)
	}
	if swung == 0 {
		t.Fatal("none of 50 swings dealt damage, so the check below proves nothing")
	}
	if !totem.IsActive() {
		t.Fatal("a melee swing took Grounding Totem down")
	}

	if got := taken(magic); got != 0 || totem.IsActive() {
		t.Errorf("with Grounding Totem standing, the spell dealt %v and left the totem standing: %v; want no damage and the totem down", got, totem.IsActive())
	}
	if got := sham.TotemExpirations[shaman.AirTotem]; got != sim.CurrentTime {
		t.Errorf("the air totem's slot empties at %v after the totem took a spell, want now, %v", got, sim.CurrentTime)
	}
	landed := 0.0
	for range 20 {
		landed += taken(magic)
	}
	if landed <= 0 {
		t.Errorf("20 casts of the spell after the one Grounding Totem took dealt %v, want them to land", landed)
	}
}

// Grounding Totem lets through a magic spell that hits an area: Onyxia's Flame Breath (18435) and Wing Buffet (18500)
// hit a cone.
func TestGroundingTotemLetsAnAreaSpellThrough(t *testing.T) {
	onyxia := core.GetPresetTargetWithPath("Onyxia's Lair/Onyxia").Config
	sim, sham := enhancementShaman(t, enhancementTalents, &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{onyxia}})
	boss := sim.Encounter.ActiveTargetUnits[0]
	grounding := sham.GetSpell(core.ActionID{SpellID: 8177})
	if grounding == nil {
		t.Fatal("Grounding Totem is not registered")
	}
	totem := grounding.RelatedSelfBuff

	grounding.SkipCastAndApplyEffects(sim, &sham.Unit)
	for _, id := range []int32{18435, 18500} {
		spell := boss.GetSpell(core.ActionID{SpellID: id})
		if spell == nil || spell.DefenseType != core.DefenseTypeMagic {
			t.Fatalf("Onyxia's spell %d is not registered as a magic spell, so the check below proves nothing", id)
		}
		before := spell.SpellMetrics[sham.UnitIndex].TotalDamage
		for range 20 {
			spell.SkipCastAndApplyEffects(sim, &sham.Unit)
		}
		if dealt := spell.SpellMetrics[sham.UnitIndex].TotalDamage - before; dealt <= 0 || !totem.IsActive() {
			t.Errorf("with Grounding Totem standing, 20 casts of %d dealt %v and left the totem standing: %v; want damage and the totem up", id, dealt, totem.IsActive())
		}
	}
}

// A spell Grounding Totem takes leaves the shaman's absorb shield as it was, and the next spell lands on the shield.
func TestGroundingTotemTakesTheSpellAheadOfAShield(t *testing.T) {
	raid := enhancementRaid(enhancementTalents)
	// The shaman tanks, and the healing model heals into an absorb shield alone.
	raid.Parties[0].Players[0].HealingModel = &proto.HealingModel{Hps: 100_000, CadenceSeconds: 1, AbsorbFrac: 1}
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: bossWithMagicSpell(), SimOptions: &proto.SimOptions{RandomSeed: 1}}, simsignals.CreateSignals())
	sim.Reset()
	sham := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
	magic := magicSpellOf(sim.Encounter.ActiveTargetUnits[0])
	grounding := sham.GetSpell(core.ActionID{SpellID: 8177})
	shield := sham.GetAuraByID(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel})
	if magic == nil || grounding == nil || shield == nil {
		t.Fatal("the boss's magic spell, Grounding Totem or the healing model's absorb shield is not registered")
	}

	stepFor(t, sim, 5*time.Second)
	if !shield.IsActive() {
		t.Fatal("the absorb shield is down, so the check below proves nothing")
	}
	grounding.SkipCastAndApplyEffects(sim, &sham.Unit)
	before := shield.GetStacks()
	magic.SkipCastAndApplyEffects(sim, &sham.Unit)
	if got := shield.GetStacks(); got != before || grounding.RelatedSelfBuff.IsActive() {
		t.Errorf("the spell Grounding Totem took moved the shield from %d to %d and left the totem standing: %v; want the shield unchanged and the totem down", before, got, grounding.RelatedSelfBuff.IsActive())
	}
	for range 20 {
		magic.SkipCastAndApplyEffects(sim, &sham.Unit)
	}
	if got := shield.GetStacks(); got >= before {
		t.Errorf("20 more casts of the spell left the shield at %d of %d, want it to absorb them", got, before)
	}
}

// Runs the sim for d, failing the test if the encounter ends first. An empty action at the end keeps the queue from
// running dry.
func stepFor(t *testing.T, sim *core.Simulation, d time.Duration) {
	t.Helper()
	end := sim.CurrentTime + d
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: end, OnAction: func(*core.Simulation) {}}))
	for sim.CurrentTime < end {
		if sim.Step() {
			t.Fatal("the encounter ended early")
		}
	}
}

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

func TestHealingStreamTicksCanCrit(t *testing.T) {
	healing := func(crit float64) float64 {
		t.Helper()
		player := core.WithSpec(&proto.Player{Class: proto.Class_ClassShaman, Race: proto.Race_RaceDwarf,
			Equipment: &proto.EquipmentSpec{}},
			&proto.Player_RestorationShaman{RestorationShaman: &proto.RestorationShaman{}})
		raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
		sim := core.NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: &proto.Encounter{Duration: 3, Targets: core.MakeSingleTargetEncounter(0).Targets},
			SimOptions: &proto.SimOptions{RandomSeed: 51}}, simsignals.CreateSignals())
		sim.Reset()
		sh := sim.Raid.Parties[0].Players[0].GetCharacter()
		sh.AddStatDynamic(sim, stats.SpellCritPercent, crit)
		totem := sh.GetSpell(core.ActionID{SpellID: 10463})
		heal := sh.GetSpell(core.ActionID{SpellID: 10461})
		if totem == nil || heal == nil {
			t.Fatal("Healing Stream is not registered")
		}
		totem.SkipCastAndApplyEffects(sim, &sh.Unit)
		for !sim.Step() {
		}
		return heal.SpellMetrics[sh.UnitIndex].TotalHealing
	}
	ordinary, critical := healing(-100), healing(100)
	t.Logf("Healing Stream: %.2f without crit, %.2f at full crit", ordinary, critical)
	if ordinary <= 0 || critical <= ordinary {
		t.Fatalf("Healing Stream with and without crit: %.2f and %.2f", critical, ordinary)
	}
}

func chainHealTargetingFixture(t *testing.T) (*core.Simulation, *core.Character, []*core.TargetDummy) {
	t.Helper()
	player := core.WithSpec(&proto.Player{
		Class: proto.Class_ClassShaman, Race: proto.Race_RaceDwarf,
		Equipment: &proto.EquipmentSpec{},
	}, &proto.Player_RestorationShaman{RestorationShaman: &proto.RestorationShaman{
		Options: &proto.RestorationShaman_Options{ClassOptions: &proto.ShamanOptions{}},
	}})
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.TargetDummies = 4
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 51},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter(), sim.Raid.GetTargetDummies()
}

func TestChainHealPrefersLargerHealthDeficits(t *testing.T) {
	const seed = 79
	sim, sh, targets := chainHealTargetingFixture(t)
	chain := sh.GetSpell(core.ActionID{SpellID: 10623})
	if chain == nil {
		t.Fatal("Chain Heal is not registered")
	}
	for i, v := range targets {
		v.EnableHealthBar()
		want := 10000.0
		if i == 1 {
			want = 5000
		}
		v.AddStatDynamic(sim, stats.Health, want-v.MaxHealth())
		if math.Abs(v.MaxHealth()-want) > .01 {
			t.Fatalf("dummy %d max health = %g want %g", i, v.MaxHealth(), want)
		}
	}
	// Index 1: 4000/5000 (80%, 1000 missing); index 3 in the first
	// cast: 8500/10000 (85%, 1500 missing). Absolute and percentage
	// priorities differ for the second overall hit.
	cast := func(pct [4]float64, want [4]bool) (raw, effective float64, amounts [4]float64) {
		t.Helper()
		var before [4]float64
		for i, v := range targets {
			v.SetCurrentHealthPercent(pct[i])
			before[i] = chain.SpellMetrics[v.UnitIndex].TotalHealing
		}
		sim.Reseed(seed)
		chain.SkipCastAndApplyEffects(sim, &targets[0].Unit)
		for i, v := range targets {
			amount := chain.SpellMetrics[v.UnitIndex].TotalHealing - before[i]
			amounts[i] = amount
			raw += amount
			effective += v.CurrentHealth() - pct[i]*v.MaxHealth()
			if (amount > 0) != want[i] {
				t.Errorf("dummy %d raw heal = %.2f; want hit %t", i, amount, want[i])
			}
		}
		return
	}
	fullRaw, fullEffective, full := cast([4]float64{1, 1, 1, 1}, [4]bool{true, true, true, false})
	raw, eff, priority := cast([4]float64{.7, .8, 1, .85}, [4]bool{true, true, false, true})
	if priority[3] <= priority[1] {
		t.Error("Expected larger-deficit dummy to take the higher second hit")
	}
	if math.Abs(raw-fullRaw) > .01 || fullEffective != 0 {
		t.Fatalf("raw %.2f vs %.2f; full health effective %.2f", raw, fullRaw, fullEffective)
	}
	oldEffective := full[0] + math.Min(full[1], 1000)
	t.Logf("same seed / same cast: raw %.2f, synthetic effective %.2f smart vs %.2f original roster on the same injury profile; all-full effective %.2f", raw, eff, oldEffective, fullEffective)
	if eff <= oldEffective {
		t.Fatal("injury-aware route did not improve this synthetic case")
	}
	_, _, moved := cast([4]float64{.7, 1, .8, 1}, [4]bool{true, true, true, false})
	if moved[2] <= moved[1] {
		t.Error("Expected newly injured dummy before a full-health fallback")
	}
}
