package core

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

// An item's and an enchant's percent PseudoStats reach the wearer as the back-end percent Stats, and
// the dodge they state lands on the same stat dodge rating converts into.
func TestItemAndEnchantPseudoStatsReachTheWearer(t *testing.T) {
	const testItemID, testEnchantID = 990101, 990102

	itemStats := make([]float64, stats.ProtoStatsLen)
	itemStats[stats.DodgeRating] = DodgeRatingPerDodgePercent

	itemPseudoStats := make([]float64, stats.PseudoStatsLen)
	itemPseudoStats[proto.PseudoStat_PseudoStatMeleeHitPercent] = 1
	itemPseudoStats[proto.PseudoStat_PseudoStatRangedHitPercent] = 1
	itemPseudoStats[proto.PseudoStat_PseudoStatDodgePercent] = 2
	itemPseudoStats[proto.PseudoStat_PseudoStatBlockPercent] = 3

	// Shaped like Biznicks 247x128 Accurascope (2523): ranged hit alone, and cut short the way a
	// database array may be.
	enchantPseudoStats := make([]float64, proto.PseudoStat_PseudoStatRangedHitPercent+1)
	enchantPseudoStats[proto.PseudoStat_PseudoStatRangedHitPercent] = 3

	addToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{{
			Id:             testItemID,
			Name:           "Test Pseudo Stat Ranged",
			Type:           proto.ItemType_ItemTypeRanged,
			PseudoStats:    itemPseudoStats,
			ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{int32(stats.DodgeRating): itemStats[stats.DodgeRating]}}},
		}},
		Enchants: []*proto.SimEnchant{{
			EffectId:  testEnchantID,
			Name:      "Test Pseudo Stat Scope",
			UnitStats: &proto.UnitStats{PseudoStats: enchantPseudoStats},
		}},
	})

	equipment := ProtoToEquipment(&proto.EquipmentSpec{Items: []*proto.ItemSpec{{Id: testItemID, Enchant: testEnchantID}}})
	equipStats := equipment.Stats(proto.Spec_SpecUnknown)

	for _, want := range []struct {
		stat  stats.Stat
		value float64
	}{
		{stats.PhysicalHitPercent, 1},
		{stats.RangedHitPercent, 3},
		{stats.DodgePercent, 2},
		{stats.BlockPercent, 3},
		{stats.DodgeRating, DodgeRatingPerDodgePercent},
	} {
		if got := equipStats[want.stat]; math.Abs(got-want.value) > 1e-9 {
			t.Errorf("%s from the item and its enchant: got %v, want %v", want.stat.StatName(), got, want.value)
		}
	}

	unit := &Unit{StatDependencyManager: stats.NewStatDependencyManager()}
	unit.addUniversalStatDependencies()
	unit.AddStatDependency(stats.Agility, stats.DodgeRating, 1/30.0*DodgeRatingPerDodgePercent)
	unit.FinalizeStatDeps()
	unit.stats = unit.ApplyStatDependencies(equipStats.Add(stats.Stats{stats.Agility: 30}))

	// 2% stated by the item, 1% from its rating and 1% from 30 Agility through the rating.
	if got := unit.GetDodgeFromRating(); math.Abs(got-0.04) > 1e-9 {
		t.Errorf("dodge: got %v, want 0.04", got)
	}
	if got := unit.GetBlockFromRating(); math.Abs(got-0.03) > 1e-9 {
		t.Errorf("block: got %v, want 0.03", got)
	}
}

// A random suffix adds its allocations times the item's random property points over 10000, each
// rounded to the nearest point, on top of the item's own stats, and its percent PseudoStats as they are.
func TestRandomSuffixStatsAddToTheItem(t *testing.T) {
	const testItemID, testSuffixID = 990103, 990104

	suffixStats := make([]float64, stats.ProtoStatsLen)
	suffixStats[stats.Intellect] = 1250    // 0.75 at 6 points.
	suffixStats[stats.Stamina] = 3300      // 1.98.
	suffixStats[stats.SpellDamage] = 47500 // 28.5, which the game shows as 29.
	suffixPseudoStats := make([]float64, stats.PseudoStatsLen)
	suffixPseudoStats[proto.PseudoStat_PseudoStatDodgePercent] = 1

	addToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{{
			Id:   testItemID,
			Name: "Test Random Suffix Ring",
			Type: proto.ItemType_ItemTypeFinger,
			ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {
				RandPropPoints: 6,
				Stats:          map[int32]float64{int32(stats.Intellect): 5},
			}},
		}},
		RandomSuffixes: []*proto.ItemRandomSuffix{{
			Id:        testSuffixID,
			Name:      "of the Test",
			UnitStats: &proto.UnitStats{Stats: suffixStats, PseudoStats: suffixPseudoStats},
		}},
	})

	equipment := ProtoToEquipment(&proto.EquipmentSpec{Items: []*proto.ItemSpec{{Id: testItemID, RandomSuffix: testSuffixID}}})
	equipStats := equipment.Stats(proto.Spec_SpecUnknown)

	for _, want := range []struct {
		stat  stats.Stat
		value float64
	}{
		{stats.Intellect, 5 + 1},
		{stats.Stamina, 2},
		{stats.SpellDamage, 29},
		{stats.DodgePercent, 1},
	} {
		if got := equipStats[want.stat]; got != want.value {
			t.Errorf("%s: got %v, want %v", want.stat.StatName(), got, want.value)
		}
	}
}

// A random suffix that reduces caster DPS swaps in the damage the item carries for it. Any other
// suffix leaves the weapon's own damage.
func TestReducedCasterDpsSuffixSwapsTheWeaponDamage(t *testing.T) {
	const testItemID, reducingSuffixID, plainSuffixID = 990105, 990106, 990107

	addToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{{
			Id:          testItemID,
			Name:        "Test Random Suffix Axe",
			Type:        proto.ItemType_ItemTypeWeapon,
			WeaponType:  proto.WeaponType_WeaponTypeAxe,
			HandType:    proto.HandType_HandTypeTwoHand,
			WeaponSpeed: 3.6,
			ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {
				RandPropPoints:            11,
				WeaponDamageMin:           58,
				WeaponDamageMax:           88,
				UnroundedDps:              20.483225,
				ReducedCasterWeaponDamage: &proto.ReducedCasterWeaponDamage{WeaponDamageMin: 43, WeaponDamageMax: 66, UnroundedDps: 15.231116},
			}},
		}},
		RandomSuffixes: []*proto.ItemRandomSuffix{
			{Id: reducingSuffixID, Name: "of the Physician", UnitStats: &proto.UnitStats{Stats: make([]float64, stats.ProtoStatsLen)}, ReducedCasterDps: true},
			{Id: plainSuffixID, Name: "of the Bear", UnitStats: &proto.UnitStats{Stats: make([]float64, stats.ProtoStatsLen)}},
		},
	})

	for _, tc := range []struct {
		name     string
		suffix   int32
		min, max float64
		dps      float32
	}{
		{"no suffix", 0, 58, 88, 20.483225},
		{"a suffix that does not reduce caster DPS", plainSuffixID, 58, 88, 20.483225},
		{"a suffix that reduces caster DPS", reducingSuffixID, 43, 66, 15.231116},
	} {
		equipment := ProtoToEquipment(&proto.EquipmentSpec{Items: []*proto.ItemSpec{{Id: testItemID, RandomSuffix: tc.suffix}}})
		item := equipment.MainHand()
		if item.WeaponDamageMin != tc.min || item.WeaponDamageMax != tc.max || item.UnroundedDPS != tc.dps {
			t.Errorf("%s: damage %v-%v at %v DPS, want %v-%v at %v", tc.name, item.WeaponDamageMin, item.WeaponDamageMax, item.UnroundedDPS, tc.min, tc.max, tc.dps)
		}
	}
}

// Legguards of Bitter Cold's (278611) Snowy crit joins in the area alone, ranged crit counts once, and swaps follow the item.
func TestAreaPseudoStatsApplyInTheArea(t *testing.T) {
	const snowySwordID, plainSwordID int32 = 990108, 990109
	critPseudoStats := make([]float64, stats.PseudoStatsLen)
	for _, pseudoStat := range []proto.PseudoStat{proto.PseudoStat_PseudoStatMeleeCritPercent, proto.PseudoStat_PseudoStatRangedCritPercent, proto.PseudoStat_PseudoStatSpellCritPercent} {
		critPseudoStats[pseudoStat] = 1
	}
	sword := func(id int32, areaStats []*proto.AreaStats) *proto.SimItem {
		return &proto.SimItem{Id: id, Name: "Test Snowy Sword", Type: proto.ItemType_ItemTypeWeapon, WeaponType: proto.WeaponType_WeaponTypeSword,
			HandType: proto.HandType_HandTypeOneHand, WeaponSpeed: 2.6, ScalingOptions: map[int32]*proto.ScalingItemProperties{
				0: {WeaponDamageMin: 50, WeaponDamageMax: 90, AreaStats: areaStats},
			}}
	}
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{
		sword(snowySwordID, []*proto.AreaStats{{AreaType: proto.AreaType_AreaTypeSnowy, UnitStats: &proto.UnitStats{PseudoStats: critPseudoStats}}}),
		sword(plainSwordID, nil),
	}})

	inSnow := weaponTestEncounter()
	inSnow.AreaTypes = []proto.AreaType{proto.AreaType_AreaTypeSnowy}
	reset := func(raid *proto.Raid, encounter *proto.Encounter) (*Simulation, *Character) {
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: encounter}, simsignals.CreateSignals())
		sim.Reset()
		return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
	}
	_, plain := reset(weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(plainSwordID, 0, 0), nil), inSnow)
	wantCrit := func(name string, character *Character, bonus float64) {
		t.Helper()
		for _, want := range []struct {
			stat  stats.Stat
			bonus float64
		}{
			{stats.PhysicalCritPercent, bonus},
			{stats.RangedCritPercent, 0},
			{stats.SpellCritPercent, bonus},
		} {
			if got := character.GetStat(want.stat) - plain.GetStat(want.stat); math.Abs(got-want.bonus) > 1e-9 {
				t.Errorf("%s: %s %v over the plain sword's, want %v", name, want.stat.StatName(), got, want.bonus)
			}
		}
	}

	raid := weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(snowySwordID, 0, 0), WeaponTestSlots(plainSwordID, 0, 0))
	sheet := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: inSnow}).RaidStats.Parties[0].Players[0].AreaStats
	if len(sheet) != 1 || sheet[0].AreaType != proto.AreaType_AreaTypeSnowy || !slices.Equal(sheet[0].UnitStats.GetPseudoStats(), critPseudoStats[:proto.PseudoStat_PseudoStatRangedCritPercent+1]) {
		t.Errorf("the sheet lists area stats %v, want the sword's crit in Snowy areas as the item states it", sheet)
	}
	sim, character := reset(raid, inSnow)
	wantCrit("worn in a Snowy area", character, 1)
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	wantCrit("swapped off", character, 0)
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
	wantCrit("swapped back on", character, 1)

	_, outside := reset(raid, weaponTestEncounter())
	wantCrit("worn outside the area", outside, 0)
}

// A deprecated stats map loads as unit stats, and unit stats count alone where a payload sets both.
func TestDeprecatedBucketStatsLoadOnce(t *testing.T) {
	const legacyID, bothID int32 = 990110, 990111
	legacy := map[int32]float64{int32(stats.AttackPower): 29}
	unitStats := stats.Stats{stats.AttackPower: 29}.ToUnitStatsProto()
	ring := func(id int32, unitStats *proto.UnitStats) *proto.SimItem {
		return &proto.SimItem{Id: id, Name: "Test Legacy Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {
			AreaStats:    []*proto.AreaStats{{AreaType: proto.AreaType_AreaTypeSnowy, Stats: maps.Clone(legacy), UnitStats: unitStats}},
			MobTypeStats: []*proto.MobTypeStats{{MobTypes: []proto.MobType{proto.MobType_MobTypeUndead}, Stats: maps.Clone(legacy), UnitStats: unitStats}},
		}}}
	}
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{ring(legacyID, nil), ring(bothID, unitStats)}})

	for _, id := range []int32{legacyID, bothID} {
		opts := GetItemByID(id).ScalingOptions[0]
		area, mobType := opts.AreaStats[0], opts.MobTypeStats[0]
		if len(area.Stats) != 0 || len(mobType.Stats) != 0 {
			t.Errorf("item %d keeps the deprecated maps %v and %v, want them cleared", id, area.Stats, mobType.Stats)
		}
		for _, got := range []*proto.UnitStats{area.UnitStats, mobType.UnitStats} {
			if stats.FromUnitStatsProto(got) != (stats.Stats{stats.AttackPower: 29}) {
				t.Errorf("item %d loads unit stats %v, want 29 attack power", id, got)
			}
		}
	}
}

// Deprecated enchant, random suffix, consumable and oil stat arrays load as unit stats unchanged, haste kept, and set unit stats win.
func TestDeprecatedStatArraysLoadOnce(t *testing.T) {
	const legacyID, bothID int32 = 990112, 990113
	legacyStats := stats.Stats{stats.AttackPower: 29}.ToProtoArray()
	legacyPseudoStats := make([]float64, stats.PseudoStatsLen)
	legacyPseudoStats[proto.PseudoStat_PseudoStatMeleeHastePercent] = 3
	legacyPseudoStats[proto.PseudoStat_PseudoStatMeleeCritPercent] = 1
	both := &proto.UnitStats{Stats: stats.Stats{stats.AttackPower: 7}.ToProtoArray()}
	AddToDatabase(&proto.SimDatabase{
		Enchants: []*proto.SimEnchant{
			{EffectId: legacyID, Name: "Test Legacy Enchant", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats)},
			{EffectId: bothID, Name: "Test Enchant", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats), UnitStats: both},
		},
		RandomSuffixes: []*proto.ItemRandomSuffix{
			{Id: legacyID, Name: "of the Legacy", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats)},
			{Id: bothID, Name: "of the Test", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats), UnitStats: both},
		},
		Consumables: []*proto.Consumable{
			{Id: legacyID, Name: "Test Legacy Oil", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats),
				TemporaryEnchant: &proto.SimEnchant{EffectId: legacyID, Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats)}},
			{Id: bothID, Name: "Test Oil", Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats), UnitStats: both,
				TemporaryEnchant: &proto.SimEnchant{EffectId: bothID, Stats: slices.Clone(legacyStats), PseudoStats: slices.Clone(legacyPseudoStats), UnitStats: both}},
		},
	})

	for _, tc := range []struct {
		id          int32
		attackPower float64
		pseudoStats []float64
	}{{legacyID, 29, legacyPseudoStats}, {bothID, 7, nil}} {
		enchant, suffix, consumable := GetEnchantRowsByEffectID(tc.id)[0], randomSuffixesByID[tc.id], GetConsumableByID(tc.id)
		temporary := consumable.TemporaryEnchant
		for name, got := range map[string]stats.Stats{"enchant": enchant.Stats, "random suffix": suffix.Stats, "consumable": consumable.Stats, "temporary enchant": temporary.Stats} {
			if got != (stats.Stats{stats.AttackPower: tc.attackPower}) {
				t.Errorf("%d: the %s loads stats %v, want %v attack power", tc.id, name, got.FlatString(), tc.attackPower)
			}
		}
		for name, got := range map[string][]float64{"enchant": enchant.PseudoStats, "random suffix": suffix.PseudoStats, "temporary enchant": temporary.PseudoStats} {
			if !slices.Equal(got, tc.pseudoStats) {
				t.Errorf("%d: the %s loads pseudo stats %v, want %v", tc.id, name, got, tc.pseudoStats)
			}
		}
	}
}
