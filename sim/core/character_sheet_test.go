package core

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

var sheetAttackPseudoStats = []proto.PseudoStat{
	proto.PseudoStat_PseudoStatMeleeHitPercent,
	proto.PseudoStat_PseudoStatMeleeCritPercent,
	proto.PseudoStat_PseudoStatMainHandHitRating,
	proto.PseudoStat_PseudoStatMainHandCritRating,
	proto.PseudoStat_PseudoStatOffHandHitPercent,
	proto.PseudoStat_PseudoStatOffHandCritPercent,
	proto.PseudoStat_PseudoStatOffHandHitRating,
	proto.PseudoStat_PseudoStatOffHandCritRating,
	proto.PseudoStat_PseudoStatRangedHitPercent,
	proto.PseudoStat_PseudoStatRangedCritPercent,
	proto.PseudoStat_PseudoStatRangedHitRating,
	proto.PseudoStat_PseudoStatRangedCritRating,
}

func sheetDeltaOf(character *Character, change func()) map[proto.PseudoStat]float64 {
	before := character.GetPseudoStatsProto()
	change()
	after := character.GetPseudoStatsProto()
	delta := make(map[proto.PseudoStat]float64)
	for _, pseudoStat := range sheetAttackPseudoStats {
		delta[pseudoStat] = after[pseudoStat] - before[pseudoStat]
	}
	return delta
}

func checkSheetDelta(t *testing.T, delta map[proto.PseudoStat]float64, want map[proto.PseudoStat]float64) {
	t.Helper()
	for _, pseudoStat := range sheetAttackPseudoStats {
		if !WithinToleranceFloat64(want[pseudoStat], delta[pseudoStat], 1e-9) {
			t.Errorf("%s moved by %v, want %v", pseudoStat, delta[pseudoStat], want[pseudoStat])
		}
	}
}

func TestSheetAttackPercentsMatchTheAutos(t *testing.T) {
	_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	for _, config := range []SpellModConfig{
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 5, ProcMask: ProcMaskMelee, EquipSubclass: WeaponSubclassMask(proto.WeaponType_WeaponTypeSword)},
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 3, EquipSubclass: dbcenums.ITEM_SUBCLASS_MASK_WEAPON_SHOOTING},
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 2, ProcMask: ProcMaskMeleeOH},
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 1},
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 7, ClassMask: 1 << 40},
		{Kind: SpellMod_BonusCrit_Percent, FloatValue: 7, School: SpellSchoolFire},
		{Kind: SpellMod_BonusHit_Percent, FloatValue: 2, ProcMask: ProcMaskMeleeOH, EquipHand: ProcMaskMeleeOH},
		{Kind: SpellMod_BonusHit_Percent, FloatValue: 3, ProcMask: ProcMaskRanged, EquipSubclass: dbcenums.ITEM_SUBCLASS_MASK_WEAPON_SHOOTING},
		{Kind: SpellMod_BonusHit_Percent, FloatValue: 11},
	} {
		character.AddStaticMod(config)
	}
	character.AddDynamicMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 13})

	pseudoStats := character.GetPseudoStatsProto()
	hit, crit := character.GetStat(stats.PhysicalHitPercent), character.GetStat(stats.PhysicalCritPercent)
	for _, tc := range []struct {
		name                string
		probe               ProcMask
		auto                *Spell
		hitShown, critShown proto.PseudoStat
		hitBase, critBase   float64
		wantHit, wantCrit   float64
	}{
		{"main hand", ProcMaskMeleeMHAuto, character.AutoAttacks.MHAuto(),
			proto.PseudoStat_PseudoStatMeleeHitPercent, proto.PseudoStat_PseudoStatMeleeCritPercent, hit, crit, 11, 6},
		{"off hand", ProcMaskMeleeOHAuto, character.AutoAttacks.OHAuto(),
			proto.PseudoStat_PseudoStatOffHandHitPercent, proto.PseudoStat_PseudoStatOffHandCritPercent, hit, crit, 13, 3},
		{"ranged", ProcMaskRangedAuto, character.AutoAttacks.RangedAuto(),
			proto.PseudoStat_PseudoStatRangedHitPercent, proto.PseudoStat_PseudoStatRangedCritPercent,
			hit + character.GetStat(stats.RangedHitPercent), crit + character.GetStat(stats.RangedCritPercent), 14, 4},
	} {
		probed := character.ScopedPercents(tc.probe)
		probedHit, probedCrit := probed.Hit, probed.Crit
		if probedHit != tc.wantHit || probedCrit != tc.wantCrit {
			t.Errorf("%s: probed %v hit and %v crit, want %v and %v", tc.name, probedHit, probedCrit, tc.wantHit, tc.wantCrit)
		}
		if probedHit != tc.auto.BonusHitPercent || probedCrit != tc.auto.BonusCritPercent {
			t.Errorf("%s: probed %v hit and %v crit, the auto attack carries %v and %v",
				tc.name, probedHit, probedCrit, tc.auto.BonusHitPercent, tc.auto.BonusCritPercent)
		}
		if got, want := pseudoStats[tc.hitShown], tc.hitBase+tc.auto.BonusHitPercent; !WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("%s: sheet shows %v hit, want %v", tc.name, got, want)
		}
		if got, want := pseudoStats[tc.critShown], tc.critBase+tc.auto.BonusCritPercent; !WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("%s: sheet shows %v crit, want %v", tc.name, got, want)
		}
	}
}

func TestSheetOffHandIsZeroWithoutDualWielding(t *testing.T) {
	_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestShieldID, WeaponTestBowID), nil, nil)
	character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 4, ProcMask: ProcMaskMelee})
	character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 2, ProcMask: ProcMaskMeleeOH})

	pseudoStats := character.GetPseudoStatsProto()
	for _, pseudoStat := range []proto.PseudoStat{
		proto.PseudoStat_PseudoStatOffHandHitPercent,
		proto.PseudoStat_PseudoStatOffHandCritPercent,
		proto.PseudoStat_PseudoStatOffHandHitRating,
		proto.PseudoStat_PseudoStatOffHandCritRating,
	} {
		if pseudoStats[pseudoStat] != 0 {
			t.Errorf("sword and shield show %s %v, want 0", pseudoStat, pseudoStats[pseudoStat])
		}
	}
}

func TestSheetRangedHitModRaisesOnlyRanged(t *testing.T) {
	_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	delta := sheetDeltaOf(character, func() {
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 3, ProcMask: ProcMaskRanged, EquipSubclass: dbcenums.ITEM_SUBCLASS_MASK_WEAPON_SHOOTING})
	})
	checkSheetDelta(t, delta, map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatRangedHitPercent: 3,
	})
}

func TestSheetSwordCritReachesOnlyTheSwordHand(t *testing.T) {
	_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	delta := sheetDeltaOf(character, func() {
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 5, ProcMask: ProcMaskMelee,
			EquipSubclass: WeaponSubclassMask(proto.WeaponType_WeaponTypeSword)})
	})
	checkSheetDelta(t, delta, map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatMeleeCritPercent: 5,
	})
}

func TestSheetSwordGatedCritShowsInEveryCritRow(t *testing.T) {
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead,
		WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID),
		WeaponTestSlots(WeaponTestDaggerID, WeaponTestDaggerID, WeaponTestBowID), func(character *Character) {
			character.NewEquipGatedStats(EquipRequirement{SubclassMask: WeaponSubclassMask(proto.WeaponType_WeaponTypeSword)},
				stats.Stats{stats.PhysicalCritPercent: 2, stats.SpellCritPercent: 2}).SetLevel(nil, 1)
		})
	spellCrit := character.GetStat(stats.SpellCritPercent)
	delta := sheetDeltaOf(character, func() {
		character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	})
	checkSheetDelta(t, delta, map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatMeleeCritPercent:   -2,
		proto.PseudoStat_PseudoStatOffHandCritPercent: -2,
		proto.PseudoStat_PseudoStatRangedCritPercent:  -2,
	})
	if got := character.GetStat(stats.SpellCritPercent) - spellCrit; !WithinToleranceFloat64(-2, got, 1e-9) {
		t.Errorf("spell crit moved by %v, want -2", got)
	}
}

func TestSheetRatingShowsOnlyTheModsFromARating(t *testing.T) {
	const meleeWeapons = 173555
	for _, tc := range []struct {
		name       string
		fromRating bool
		want       map[proto.PseudoStat]float64
	}{
		{"a percent talent", false, map[proto.PseudoStat]float64{
			proto.PseudoStat_PseudoStatMeleeCritPercent:   5,
			proto.PseudoStat_PseudoStatOffHandCritPercent: 5,
		}},
		{"a rating", true, map[proto.PseudoStat]float64{
			proto.PseudoStat_PseudoStatMeleeCritPercent:   5,
			proto.PseudoStat_PseudoStatOffHandCritPercent: 5,
			proto.PseudoStat_PseudoStatMainHandCritRating: 5 * CritRatingPerCritPercent,
			proto.PseudoStat_PseudoStatOffHandCritRating:  5 * CritRatingPerCritPercent,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
			delta := sheetDeltaOf(character, func() {
				character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 5, ProcMask: ProcMaskMelee,
					EquipSubclass: meleeWeapons, FromRating: tc.fromRating})
			})
			checkSheetDelta(t, delta, tc.want)
		})
	}
}

func TestSheetRatingsAddTheOneRating(t *testing.T) {
	_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	pseudoStats := character.GetPseudoStatsProto()
	hitRating, critRating := character.GetStat(stats.HitRating), character.GetStat(stats.CritRating)
	for _, tc := range []struct {
		shown proto.PseudoStat
		want  float64
	}{
		{proto.PseudoStat_PseudoStatMainHandHitRating, hitRating + character.ScopedPercents(ProcMaskMeleeMHAuto).HitFromRating*HitRatingPerHitPercent},
		{proto.PseudoStat_PseudoStatOffHandCritRating, critRating + character.ScopedPercents(ProcMaskMeleeOHAuto).CritFromRating*CritRatingPerCritPercent},
		{proto.PseudoStat_PseudoStatRangedHitRating, hitRating + (character.GetStat(stats.RangedHitPercent)+
			character.ScopedPercents(ProcMaskRangedAuto).HitFromRating)*HitRatingPerHitPercent},
	} {
		if !WithinToleranceFloat64(tc.want, pseudoStats[tc.shown], 1e-9) {
			t.Errorf("%s = %v, want %v", tc.shown, pseudoStats[tc.shown], tc.want)
		}
	}
}

func TestSheetRangedRatingShowsTheRangedOnlyPercent(t *testing.T) {
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	delta := sheetDeltaOf(character, func() {
		character.AddStatDynamic(sim, stats.RangedHitPercent, 2)
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 1, ProcMask: ProcMaskRanged, EquipSubclass: dbcenums.ITEM_SUBCLASS_MASK_WEAPON_SHOOTING,
			FromRating: true})
	})
	checkSheetDelta(t, delta, map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatRangedHitPercent: 3,
		proto.PseudoStat_PseudoStatRangedHitRating:  3 * HitRatingPerHitPercent,
	})
}

// The ranged offsets the test suite's stats snapshot records: the sheet's ranged row less the physical
// percent.
func sheetRangedOffsets(character *Character) (hit, crit float64) {
	pseudoStats := character.GetPseudoStatsProto()
	return pseudoStats[proto.PseudoStat_PseudoStatRangedHitPercent] - character.GetStat(stats.PhysicalHitPercent),
		pseudoStats[proto.PseudoStat_PseudoStatRangedCritPercent] - character.GetStat(stats.PhysicalCritPercent)
}

func TestSheetRangedOffsetsLeaveOutTheMainHandsMods(t *testing.T) {
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	hitBefore, critBefore := sheetRangedOffsets(character)
	character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 5, ProcMask: ProcMaskMelee,
		EquipSubclass: WeaponSubclassMask(proto.WeaponType_WeaponTypeSword)})
	character.AddStatDynamic(sim, stats.RangedHitPercent, 2)
	character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 1, ProcMask: ProcMaskRanged, EquipSubclass: dbcenums.ITEM_SUBCLASS_MASK_WEAPON_SHOOTING})
	hitAfter, critAfter := sheetRangedOffsets(character)

	if got := critAfter - critBefore; got != 0 {
		t.Errorf("a sword's crit moved the ranged crit offset by %v, want 0", got)
	}
	if got := hitAfter - hitBefore; !WithinToleranceFloat64(3, got, 1e-9) {
		t.Errorf("ranged hit and a ranged hit mod moved the ranged hit offset by %v, want 3", got)
	}
}

// The weapon tester has no crit beyond its base crit, so the level 63 target takes 3% off its autos
// and up to 1.8% more of any crit a buff adds. The sheet's crit less the suppression is the autos' crit.
func TestSheetCritSuppressionIsTheAutosAgainstTheTarget(t *testing.T) {
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID), nil, nil)
	table := character.AttackTables[character.CurrentTarget.UnitIndex]
	for _, tc := range []struct {
		buffCrit, want float64
	}{
		{0, 3.0},
		{1, 4.0},
		{2, 4.8},
		{20, 4.8},
	} {
		character.AddStatDynamic(sim, stats.PhysicalCritPercent, tc.buffCrit)
		pseudoStats := character.GetPseudoStatsProto()
		for _, row := range []struct {
			name        string
			suppression float64
			crit        proto.PseudoStat
			auto        *Spell
		}{
			{"melee", character.meleeCritCapProto(character.AutoAttacks.MHAuto()).Suppression, proto.PseudoStat_PseudoStatMeleeCritPercent, character.AutoAttacks.MHAuto()},
			{"ranged", pseudoStats[proto.PseudoStat_PseudoStatRangedCritSuppressionPercent], proto.PseudoStat_PseudoStatRangedCritPercent, character.AutoAttacks.RangedAuto()},
		} {
			if !WithinToleranceFloat64(tc.want, row.suppression, 1e-9) {
				t.Errorf("%v%% crit buff: the %s row shows %v%% suppression, want %v%%", tc.buffCrit, row.name, row.suppression, tc.want)
			}
			shown := max(pseudoStats[row.crit]-row.suppression-table.Defender.PseudoStats.ReducedCritTakenPercent*100, 0)
			if rolled := row.auto.PhysicalCritChance(table) * 100; !WithinToleranceFloat64(rolled, shown, 1e-9) {
				t.Errorf("%v%% crit buff: the %s row shows %v%% crit after suppression, the auto rolls %v%%", tc.buffCrit, row.name, shown, rolled)
			}
		}
		character.AddStatDynamic(sim, stats.PhysicalCritPercent, -tc.buffCrit)
	}
}

// A hit mod with ShowAsSchoolHit shows in those schools from the talents stage on, with none of the
// spells it names registered. A class-masked hit mod without it shows nowhere.
func TestSheetShowsSchoolHitFromTheTalentsStage(t *testing.T) {
	weaponTestTalents = func(character *Character) {
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 3, ClassMask: 1 << 40, ShowAsSchoolHit: SpellSchoolFrostfire})
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 5, ClassMask: 1 << 41})
	}
	defer func() { weaponTestTalents = nil }()
	raid := weaponTestRaid(proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil)
	playerStats := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: weaponTestEncounter()}).RaidStats.Parties[0].Players[0]

	for name, stage := range map[string]*proto.UnitStats{"talents": playerStats.TalentsStats, "final": playerStats.FinalStats} {
		for pseudoStat, want := range map[proto.PseudoStat]float64{
			proto.PseudoStat_PseudoStatSchoolHitPercentArcane: 0,
			proto.PseudoStat_PseudoStatSchoolHitPercentFire:   3,
			proto.PseudoStat_PseudoStatSchoolHitPercentFrost:  3,
			proto.PseudoStat_PseudoStatSpellHitPercent:        0,
			proto.PseudoStat_PseudoStatMeleeHitPercent:        0,
			proto.PseudoStat_PseudoStatRangedHitPercent:       0,
		} {
			if got := stage.PseudoStats[pseudoStat] - playerStats.GearStats.PseudoStats[pseudoStat]; !WithinToleranceFloat64(want, got, 1e-9) {
				t.Errorf("the %s stage shows %v more %s than the gear stage, want %v", name, got, pseudoStat, want)
			}
		}
	}
}

// The melee crit cap of each hand is what its auto's white-hit roll leaves for crit, plus the suppression
// the sheet's crit keeps in. Without dual wielding the off hand has none.
func TestSheetMeleeCritCapIsWhatTheWhiteHitTableLeaves(t *testing.T) {
	// Hit and crit on the off-hand auto alone, so that neither hand's cap or crit can stand in for the other's.
	weaponTestTalents = func(character *Character) {
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusHit_Percent, FloatValue: 10, ProcMask: ProcMaskMeleeOHAuto})
		character.AddStaticMod(SpellModConfig{Kind: SpellMod_BonusCrit_Percent, FloatValue: 5, ProcMask: ProcMaskMeleeOHAuto})
	}
	defer func() { weaponTestTalents = nil }()

	for _, tc := range []struct {
		name          string
		offHand       int32
		inFront       bool
		targetDefense float64
	}{
		{"one weapon behind", 0, false, 0},
		{"one weapon in front", 0, true, 0},
		{"dual wield behind", WeaponTestDaggerID, false, 0},
		{"dual wield in front", WeaponTestDaggerID, true, 0},
		{"one weapon behind a target with defense", 0, false, DefenseRatingPerAvoidancePercent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raid := weaponTestRaid(proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, tc.offHand, 0), nil)
			raid.Parties[0].Players[0].InFrontOfTarget = tc.inFront
			encounter := weaponTestEncounter()
			encounter.Targets[0].Stats = stats.Stats{stats.DefenseRating: tc.targetDefense}.ToProtoArray()
			playerStats := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: encounter}).RaidStats.Parties[0].Players[0]
			sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: encounter}, simsignals.CreateSignals())
			character := sim.Raid.Parties[0].Players[0].GetCharacter()
			if character.AutoAttacks.IsDualWielding != (tc.offHand != 0) {
				t.Fatalf("dual wielding %t, want %t", character.AutoAttacks.IsDualWielding, tc.offHand != 0)
			}
			table := character.AttackTables[character.CurrentTarget.UnitIndex]
			reducedCritTaken := table.Defender.PseudoStats.ReducedCritTakenPercent * 100
			if (tc.targetDefense > 0) != (reducedCritTaken > 0) {
				t.Fatalf("a target with %v defense rating takes %v%% less crit", tc.targetDefense, reducedCritTaken)
			}

			type handCap struct {
				name string
				info *proto.MeleeCritCapInfo
				auto *Spell
				crit proto.PseudoStat
			}
			hands := []handCap{{"main hand", playerStats.MeleeCritCap, character.AutoAttacks.MHAuto(), proto.PseudoStat_PseudoStatMeleeCritPercent}}
			if tc.offHand != 0 {
				hands = append(hands, handCap{"off hand", playerStats.OffHandMeleeCritCap, character.AutoAttacks.OHAuto(), proto.PseudoStat_PseudoStatOffHandCritPercent})
			} else if playerStats.OffHandMeleeCritCap != nil {
				t.Errorf("the off hand has the crit cap %v without a weapon in it", playerStats.OffHandMeleeCritCap)
			}
			for _, hand := range hands {
				if hand.info == nil {
					t.Fatalf("the sheet has no crit cap for the %s", hand.name)
				}
				miss := hand.auto.GetPhysicalMissChance(table)
				dodge := table.Defender.GetTotalDodgeChanceAsDefender(hand.auto, table)
				var parry, block float64
				if tc.inFront {
					parry = table.Defender.GetTotalParryChanceAsDefender(hand.auto, table)
					block = table.Defender.GetTotalBlockChanceAsDefender(hand.auto, table)
					if parry <= 0 || block <= 0 {
						t.Fatalf("the target has %v parry and %v block from the front, want both above 0", parry, block)
					}
				}
				sheetCrit := playerStats.FinalStats.PseudoStats[hand.crit]
				levelSuppression := hand.auto.physicalCritSuppression(table, table.Hand(hand.auto), sheetCrit) * 100
				if levelSuppression <= 0 {
					t.Fatalf("the level takes %v suppression, want above 0", levelSuppression)
				}
				suppression := levelSuppression + reducedCritTaken

				want := 100*(1-miss-dodge-parry-table.Hand(hand.auto).BaseGlanceChance-block) + suppression
				if !WithinToleranceFloat64(want, hand.info.CritCap, 1e-9) {
					t.Errorf("%s: crit cap %v, want %v", hand.name, hand.info.CritCap, want)
				}
				if !WithinToleranceFloat64(sheetCrit-want, hand.info.Delta, 1e-9) {
					t.Errorf("%s: delta %v, want the sheet's crit less the cap, %v", hand.name, hand.info.Delta, sheetCrit-want)
				}
				if !WithinToleranceFloat64(hand.info.Suppression, suppression, 1e-9) {
					t.Errorf("%s: the cap counts %v suppression, want the level's plus the target's reduced crit taken, %v", hand.name, hand.info.Suppression, suppression)
				}
			}
			if tc.offHand != 0 && WithinToleranceFloat64(playerStats.MeleeCritCap.CritCap, playerStats.OffHandMeleeCritCap.CritCap, 1e-9) {
				t.Errorf("both hands have the crit cap %v, want the off hand's hit in its own alone", playerStats.MeleeCritCap.CritCap)
			}
		})
	}
}

// A character with no main-hand auto, as a caster has, gets no melee crit cap.
func TestSheetHasNoMeleeCritCapWithoutMainHandAuto(t *testing.T) {
	raid := weaponTestRaid(proto.Race_RaceUndead, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil)
	sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	if character.meleeCritCapProto(character.AutoAttacks.MHAuto()) == nil {
		t.Fatal("the character with a main-hand auto has no melee crit cap")
	}
	character.AutoAttacks.SetMHSpell(nil)
	if info := character.meleeCritCapProto(character.AutoAttacks.MHAuto()); info != nil {
		t.Errorf("melee crit cap %v, want none without a main-hand auto", info)
	}
}

// The sheet lists the bonuses against every mob type, the target's or not, each as the attack table
// against a target of that type holds it once the sim resets. It lists the gear's area stats per area
// type, in an area or not.
func TestSheetListsBonusesAgainstEveryMobType(t *testing.T) {
	const ringID int32 = 990925
	const ringAttackPower, ringAreaAttackPower, auraSpellDamage = 78.0, 29.0, 21.0
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{
		{Id: ringID, Name: "Test Humanoid Slaying Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{
			0: {
				MobTypeStats: []*proto.MobTypeStats{{
					MobTypes:  []proto.MobType{proto.MobType_MobTypeHumanoid},
					UnitStats: stats.Stats{stats.AttackPower: ringAttackPower}.ToUnitStatsProto(),
				}},
				AreaStats: []*proto.AreaStats{{
					AreaType:  proto.AreaType_AreaTypeForestGrassland,
					UnitStats: stats.Stats{stats.AttackPower: ringAreaAttackPower}.ToUnitStatsProto(),
				}},
			},
		}},
	}})
	weaponTestTalents = func(character *Character) {
		MakePermanent(character.RegisterAura(Aura{Label: "Test Undead Bane", BuildPhase: CharacterBuildPhaseTalents})).
			AttachMobTypeBonusStats(ActionID{SpellID: 1}, stats.Stats{stats.SpellDamage: auraSpellDamage}, proto.MobType_MobTypeUndead)
	}
	defer func() { weaponTestTalents = nil }()
	equipped := WeaponTestSlots(WeaponTestSwordID, 0, 0)
	equipped[proto.ItemSlot_ItemSlotFinger1] = &proto.ItemSpec{Id: ringID}
	raid := weaponTestRaid(proto.Race_RaceTroll, equipped, nil)
	playerStats := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: weaponTestEncounter()}).RaidStats.Parties[0].Players[0]

	wantStats := map[proto.MobType]stats.Stats{
		proto.MobType_MobTypeHumanoid: {stats.AttackPower: ringAttackPower},
		proto.MobType_MobTypeUndead:   {stats.SpellDamage: auraSpellDamage},
		proto.MobType_MobTypeBeast:    {},
	}
	sheet := map[proto.MobType]*proto.MobTypeBonus{}
	for _, bonus := range playerStats.MobTypeBonuses {
		sheet[bonus.MobType] = bonus
	}
	if len(playerStats.MobTypeBonuses) != len(wantStats) || len(sheet) != len(wantStats) {
		t.Fatalf("the sheet lists bonuses %v, want one entry each against Humanoids, Undead and Beasts", playerStats.MobTypeBonuses)
	}
	if beast := sheet[proto.MobType_MobTypeBeast]; beast == nil || beast.DamageMultiplier <= 1 {
		t.Fatalf("the sheet lists %v against Beasts, want the racial's damage multiplier", beast)
	}
	if sources := sheet[proto.MobType_MobTypeHumanoid].Sources; len(sources) != 1 || ProtoToActionID(sources[0].ActionId) != (ActionID{ItemID: ringID}) {
		t.Errorf("the sheet credits %v against Humanoids, want the ring alone", sources)
	}
	if len(playerStats.AreaStats) != 1 || playerStats.AreaStats[0].AreaType != proto.AreaType_AreaTypeForestGrassland ||
		stats.FromUnitStatsProto(playerStats.AreaStats[0].UnitStats) != (stats.Stats{stats.AttackPower: ringAreaAttackPower}) {
		t.Errorf("the sheet lists area stats %v, want the ring's attack power in Forest and Grassland", playerStats.AreaStats)
	}

	for mobType, bonus := range sheet {
		if got := stats.FromUnitStatsProto(bonus.UnitStats); got != wantStats[mobType] {
			t.Errorf("the sheet lists %v against %s, want %v", got, mobType, wantStats[mobType])
		}
		encounter := weaponTestEncounter()
		encounter.Targets[0].MobType = mobType
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: encounter}, simsignals.CreateSignals())
		sim.Reset()
		character := sim.Raid.Parties[0].Players[0].GetCharacter()
		table := character.AttackTables[character.CurrentTarget.UnitIndex]
		if got := table.VersusStats; got != wantStats[mobType] {
			t.Errorf("against %s the attack table holds %v, the sheet %v", mobType, got, wantStats[mobType])
		}
		if !WithinToleranceFloat64(table.DamageDealtMultiplier, bonus.DamageMultiplier, 1e-9) {
			t.Errorf("against %s the attack table multiplies damage by %v, the sheet by %v", mobType, table.DamageDealtMultiplier, bonus.DamageMultiplier)
		}
	}
}

// Each source's share against a mob type is its own entry, named by its ActionID, in the order the sources
// were added. A share taken back off is left out, and a share that keeps one of its stats lists that one.
func TestSheetListsEachSourceOfAMobTypeBonus(t *testing.T) {
	sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid: weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil), Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	item, spell, removedItem, removedSpell := ActionID{ItemID: 990928}, ActionID{SpellID: 990929}, ActionID{ItemID: 990930}, ActionID{SpellID: 990931}
	demon := proto.MobType_MobTypeDemon
	character.AddMobTypeBonusStats(item, stats.Stats{stats.AttackPower: 10, stats.SpellDamage: 5}, demon)
	character.AddMobTypeBonusStats(removedItem, stats.Stats{stats.AttackPower: 7}, demon)
	character.MultiplyDamageVersus(spell, 1.1, demon)
	character.MultiplyCritDamageVersus(removedSpell, 1.2, demon)
	character.AddMobTypeBonusStats(removedItem, stats.Stats{stats.AttackPower: -7}, demon)
	character.MultiplyCritDamageVersus(removedSpell, 1/1.2, demon)
	character.AddMobTypeBonusStats(item, stats.Stats{stats.SpellDamage: -5}, demon)

	var sources []*proto.MobTypeBonusSource
	for _, bonus := range character.mobTypeBonusesProto() {
		if bonus.MobType == demon {
			sources = bonus.Sources
		}
	}
	if len(sources) != 2 {
		t.Fatalf("the sheet credits %v against Demons, want the item's and the spell's shares alone", sources)
	}
	if got := ProtoToActionID(sources[0].ActionId); got != item || stats.FromUnitStatsProto(sources[0].UnitStats) != (stats.Stats{stats.AttackPower: 10}) ||
		sources[0].DamageMultiplier != 1 || sources[0].CritDamageMultiplier != 1 {
		t.Errorf("the first share is %v, want %v with 10 attack power alone", sources[0], item)
	}
	if got := ProtoToActionID(sources[1].ActionId); got != spell || sources[1].UnitStats != nil ||
		!WithinToleranceFloat64(sources[1].DamageMultiplier, 1.1, 1e-9) || sources[1].CritDamageMultiplier != 1 {
		t.Errorf("the second share is %v, want %v with a 1.1 damage multiplier alone", sources[1], spell)
	}
}

// A percent against a mob type reaches the sheet as a pseudo stat, ranged crit holding the melee share.
func TestSheetListsPercentsAgainstAMobType(t *testing.T) {
	sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid: weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil), Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	bonus := stats.Stats{stats.PhysicalCritPercent: 2, stats.SpellHitPercent: 1}
	character.AddMobTypeBonusStats(ActionID{SpellID: 990932}, bonus, proto.MobType_MobTypeDragonkin)

	for _, sheet := range character.mobTypeBonusesProto() {
		if sheet.MobType != proto.MobType_MobTypeDragonkin {
			continue
		}
		pseudoStats := sheet.UnitStats.GetPseudoStats()
		for _, want := range []struct {
			pseudoStat proto.PseudoStat
			value      float64
		}{
			{proto.PseudoStat_PseudoStatMeleeCritPercent, 2},
			{proto.PseudoStat_PseudoStatRangedCritPercent, 2},
			{proto.PseudoStat_PseudoStatSpellHitPercent, 1},
		} {
			if got := stats.PseudoStatValue(pseudoStats, want.pseudoStat); got != want.value {
				t.Errorf("the sheet lists %s %v against Dragonkin, want %v", want.pseudoStat, got, want.value)
			}
		}
		if got := stats.FromUnitStatsProto(sheet.Sources[0].UnitStats); got != bonus {
			t.Errorf("the source's share decodes as %v, want %v", got.FlatString(), bonus.FlatString())
		}
		return
	}
	t.Error("the sheet lists nothing against Dragonkin")
}

// An area factor applies in an encounter in any of its areas, once however many, and the sheet lists it under
// its source and areas in every encounter. A factor of 1 or in no area is not listed. A flat amount in the
// areas is listed the same way, with its amount.
func TestSheetListsEachAreaFactorInEveryEncounter(t *testing.T) {
	areas := AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted}}
	source, flatSource := ActionID{SpellID: 990932}, ActionID{SpellID: 990933}
	for _, tc := range []struct {
		name  string
		areas []proto.AreaType
		want  float64
	}{
		{"in no area", nil, 1},
		{"in another area", []proto.AreaType{proto.AreaType_AreaTypeSnowy}, 1},
		{"in one of the areas", []proto.AreaType{proto.AreaType_AreaTypeSnowy, proto.AreaType_AreaTypeHaunted}, 3},
		{"in both areas", []proto.AreaType{proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted}, 3},
	} {
		encounter := weaponTestEncounter()
		encounter.AreaTypes = tc.areas
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1},
			Raid: weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil), Encounter: encounter}, simsignals.CreateSignals())
		character := sim.Raid.Parties[0].Players[0].GetCharacter()
		if got := character.RegisterArea(source, proto.VersusEffectKind_VersusEffectKindRestore, AreaBonus{AreaTargets: areas, Multiplier: 3}); got != tc.want {
			t.Errorf("%s: the factor is x%v, want x%v", tc.name, got, tc.want)
		}
		character.RegisterArea(source, proto.VersusEffectKind_VersusEffectKindDuration, AreaBonus{AreaTargets: areas, Multiplier: 1})
		character.RegisterArea(source, proto.VersusEffectKind_VersusEffectKindEffect, AreaBonus{Multiplier: 3})

		var listed []*proto.VersusEffect
		for _, effect := range character.versusEffectsProto() {
			if ProtoToActionID(effect.Source) == source {
				listed = append(listed, effect)
			}
		}
		if len(listed) != 1 || listed[0].Kind != proto.VersusEffectKind_VersusEffectKindRestore || listed[0].Multiplier != 3 ||
			!slices.Equal(listed[0].AreaTypes, areas.Areas) || len(listed[0].MobTypes)+len(listed[0].CreatureFamilies) != 0 {
			t.Errorf("%s: the sheet lists %v for the source, want its x3 restore in Wasteland and Haunted areas alone", tc.name, listed)
		}

		if inArea := character.RegisterAreaAmount(flatSource, areas, 44); inArea != (tc.want != 1) {
			t.Errorf("%s: the flat amount reads the encounter in the areas as %v", tc.name, inArea)
		}
		flat := character.versusEffectsProto()
		if last := flat[len(flat)-1]; ProtoToActionID(last.Source) != flatSource || last.Kind != proto.VersusEffectKind_VersusEffectKindFlatHeal ||
			last.Amount != 44 || !slices.Equal(last.AreaTypes, areas.Areas) {
			t.Errorf("%s: the sheet lists %v last, want the flat heal of 44 in Wasteland and Haunted areas", tc.name, last)
		}
	}
}

// An expiring buff lists each of its versus stats, also two against one mob type.
// A permanent or build-phase buff lists none.
func TestSheetListsAnExpiringBuffsVersusStats(t *testing.T) {
	undead := []proto.MobType{proto.MobType_MobTypeUndead}
	weaponTestTalents = func(character *Character) {
		buff := func(label string, duration time.Duration, phase CharacterBuildPhase, id int32) {
			aura := character.RegisterAura(Aura{Label: label, ActionID: ActionID{SpellID: id}, Duration: duration, BuildPhase: phase})
			aura.AttachMobTypeBonusStats(ActionID{SpellID: id}, stats.Stats{stats.AttackPower: 30}, undead...)
			aura.AttachMobTypeBonusStats(ActionID{SpellID: id}, stats.Stats{stats.RangedAttackPower: 30}, undead...)
		}
		buff("Test Versus Proc", 10*time.Second, CharacterBuildPhaseNone, 990940)
		buff("Test Versus Equip", NeverExpires, CharacterBuildPhaseNone, 990941)
		buff("Test Versus Elixir", time.Hour, CharacterBuildPhaseConsumes, 990942)
	}
	defer func() { weaponTestTalents = nil }()
	sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid: weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), nil), Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
	character := sim.Raid.Parties[0].Players[0].GetCharacter()

	var listed []stats.Stats
	for _, effect := range character.versusEffectsProto() {
		if effect.Kind == proto.VersusEffectKind_VersusEffectKindStats {
			if source := ProtoToActionID(effect.Source); source != (ActionID{SpellID: 990940}) || !slices.Equal(effect.MobTypes, undead) {
				t.Errorf("the sheet lists stats of %v against %v, want only the expiring buff's against Undead", source, effect.MobTypes)
			}
			listed = append(listed, stats.FromUnitStatsProto(effect.UnitStats))
		}
	}
	want := []stats.Stats{{stats.AttackPower: 30}, {stats.RangedAttackPower: 30}}
	if !slices.Equal(listed, want) {
		t.Errorf("the sheet lists %v, want %v", listed, want)
	}
}

// Gear stats for the encounter's area are out of the sheet's totals and join the character's stats at the reset,
// as the same stats on the item itself do.
func TestAreaStatsJoinTheStatsAtTheReset(t *testing.T) {
	const areaSwordID, plainSwordID int32 = 990926, 990927
	bonus := stats.Stats{stats.Strength: 20, stats.Stamina: 30, stats.Intellect: 40, stats.AttackPower: 29}.ToProtoMap()
	sword := func(id int32, scaling *proto.ScalingItemProperties) *proto.SimItem {
		scaling.WeaponDamageMin, scaling.WeaponDamageMax = 50, 90
		return &proto.SimItem{Id: id, Name: "Test Area Sword", Type: proto.ItemType_ItemTypeWeapon, WeaponType: proto.WeaponType_WeaponTypeSword,
			HandType: proto.HandType_HandTypeOneHand, WeaponSpeed: 2.6, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: scaling}}
	}
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{
		sword(areaSwordID, &proto.ScalingItemProperties{AreaStats: []*proto.AreaStats{{AreaType: proto.AreaType_AreaTypeForestGrassland, UnitStats: stats.FromProtoMap(bonus).ToUnitStatsProto()}}}),
		sword(plainSwordID, &proto.ScalingItemProperties{Stats: bonus}),
	}})
	weaponTestTalents = func(character *Character) { character.EnableManaBar() }
	defer func() { weaponTestTalents = nil }()

	inForest := weaponTestEncounter()
	inForest.AreaTypes = []proto.AreaType{proto.AreaType_AreaTypeForestGrassland}
	areaSword := WeaponTestSlots(areaSwordID, 0, 0)
	testSword := WeaponTestSlots(WeaponTestSwordID, 0, 0)
	reset := func(raid *proto.Raid, encounter *proto.Encounter) (*Simulation, *Character) {
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: encounter}, simsignals.CreateSignals())
		sim.Reset()
		return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
	}
	_, withBonus := reset(weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(plainSwordID, 0, 0), nil), weaponTestEncounter())
	_, withoutBonus := reset(weaponTestRaid(proto.Race_RaceHuman, testSword, nil), inForest)
	// A swap moves max health and max mana, and leaves current health and mana as any stat change in combat does.
	wantStats := func(name string, character *Character, want *Character) {
		t.Helper()
		if got := character.GetStats(); got != want.GetStats() {
			t.Errorf("%s: stats %v, want %v", name, got.FlatString(), want.GetStats().FlatString())
		}
		if character.MaxHealth() != want.MaxHealth() || character.MaxMana() != want.MaxMana() {
			t.Errorf("%s: max health %v and mana %v, want %v and %v", name, character.MaxHealth(), character.MaxMana(), want.MaxHealth(), want.MaxMana())
		}
	}
	wantReset := func(name string, character *Character, want *Character) {
		t.Helper()
		wantStats(name, character, want)
		if character.CurrentHealth() != want.CurrentHealth() || character.CurrentMana() != want.CurrentMana() {
			t.Errorf("%s: health %v and mana %v, want %v and %v", name, character.CurrentHealth(), character.CurrentMana(), want.CurrentHealth(), want.CurrentMana())
		}
	}

	raid := weaponTestRaid(proto.Race_RaceHuman, areaSword, testSword)
	sheet := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: inForest}).RaidStats.Parties[0].Players[0]
	plainSheet := ComputeStats(&proto.ComputeStatsRequest{Raid: weaponTestRaid(proto.Race_RaceHuman, testSword, nil), Encounter: inForest}).RaidStats.Parties[0].Players[0]
	if got, want := stats.FromUnitStatsProto(sheet.FinalStats), stats.FromUnitStatsProto(plainSheet.FinalStats); got != want {
		t.Errorf("the sheet's totals in the area %v, want %v, the area stats left out", got.FlatString(), want.FlatString())
	}
	if len(sheet.AreaStats) != 1 || sheet.AreaStats[0].AreaType != proto.AreaType_AreaTypeForestGrassland || stats.FromUnitStatsProto(sheet.AreaStats[0].UnitStats) != stats.FromProtoMap(bonus) {
		t.Errorf("the sheet lists area stats %v, want the sword's in Forest and Grassland", sheet.AreaStats)
	}

	sim, character := reset(raid, inForest)
	wantReset("worn in the area", character, withBonus)
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	wantStats("swapped off", character, withoutBonus)
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
	wantStats("swapped back on", character, withBonus)
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	sim.Cleanup()
	sim.Reset()
	wantReset("the next iteration after ending swapped off", character, withBonus)

	_, outside := reset(raid, weaponTestEncounter())
	wantReset("worn outside the area", outside, withoutBonus)

	sim, swapOnly := reset(weaponTestRaid(proto.Race_RaceHuman, testSword, areaSword), inForest)
	wantReset("in the swap set", swapOnly, withoutBonus)
	swapOnly.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	wantStats("swapped on from the swap set", swapOnly, withBonus)
}

// The stat sweep reads each hand's speed off the sheet and drops the steps that take it below 0.
func TestSheetShowsEachHandsWeaponSpeed(t *testing.T) {
	for _, hands := range []struct{ mainHand, offHand, ranged int32 }{
		{WeaponTestSwordID, WeaponTestDaggerID, WeaponTestBowID},
		{WeaponTestSwordID, 0, 0},
	} {
		_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, WeaponTestSlots(hands.mainHand, hands.offHand, hands.ranged), nil, nil)
		want := map[proto.PseudoStat]float64{proto.PseudoStat_PseudoStatMainHandWeaponSpeed: GetItemByID(hands.mainHand).SwingSpeed}
		if hands.offHand != 0 {
			want[proto.PseudoStat_PseudoStatOffHandWeaponSpeed] = GetItemByID(hands.offHand).SwingSpeed
		}
		if hands.ranged != 0 {
			want[proto.PseudoStat_PseudoStatRangedAttacksPerSecond] = 1 / GetItemByID(hands.ranged).SwingSpeed
		}
		pseudoStats := character.GetPseudoStatsProto()
		for _, hand := range weaponHands {
			pseudoStat := proto.PseudoStat(hand.speed.PseudoStatIdx())
			if !WithinToleranceFloat64(want[pseudoStat], pseudoStats[pseudoStat], 1e-9) {
				t.Errorf("%+v: %s %v, want %v", hands, pseudoStat, pseudoStats[pseudoStat], want[pseudoStat])
			}
		}
	}
}
