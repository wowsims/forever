package core

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

func attackTableUnits(attackerType UnitType, attackerLevel int32, defenderType UnitType, defenderLevel int32) (*Unit, *Unit) {
	attacker := &Unit{Type: attackerType, Level: attackerLevel, PseudoStats: stats.NewPseudoStats()}
	defender := &Unit{Type: defenderType, Level: defenderLevel, PseudoStats: stats.NewPseudoStats()}
	return attacker, defender
}

type attackTableValue struct {
	name       string
	got, value float64
}

func checkAttackTableValues(t *testing.T, when string, values []attackTableValue) {
	t.Helper()
	for _, v := range values {
		if math.Abs(v.got-v.value) > 1e-9 {
			t.Errorf("%s: %s = %v, want %v", when, v.name, v.got, v.value)
		}
	}
}

func TestPlayerAttackTableAgainstEachTargetLevel(t *testing.T) {
	for _, tc := range []struct {
		level                                   int32
		miss, dodge, parry, block               float64
		glance, glanceMin, glanceMax, critSuppr float64
		auraCritSuppr, spellMiss                float64
	}{
		{55, 0.025, 0.025, 0.025, 0.025, 0, 0.91, 0.99, -0.01, 0, 0},
		{56, 0.03, 0.03, 0.03, 0.03, 0, 0.91, 0.99, -0.008, 0, 0},
		{57, 0.035, 0.035, 0.035, 0.035, 0, 0.91, 0.99, -0.006, 0, 0.01},
		{58, 0.04, 0.04, 0.04, 0.04, 0, 0.91, 0.99, -0.004, 0, 0.02},
		{59, 0.045, 0.045, 0.045, 0.045, 0, 0.91, 0.99, -0.002, 0, 0.03},
		{60, 0.05, 0.05, 0.05, 0.05, 0.10, 0.91, 0.99, 0, 0, 0.04},
		{61, 0.055, 0.055, 0.055, 0.05, 0.20, 0.91, 0.99, 0.01, 0, 0.05},
		{62, 0.06, 0.06, 0.06, 0.05, 0.30, 0.80, 0.90, 0.02, 0, 0.06},
		{63, 0.08, 0.065, 0.14, 0.05, 0.40, 0.55, 0.75, 0.03, 0.018, 0.17},
		{64, 0.08, 0.065, 0.14, 0.05, 0.40, 0.55, 0.75, 0.03, 0.018, 0.17},
	} {
		attacker, defender := attackTableUnits(PlayerUnit, 60, EnemyUnit, tc.level)
		table := NewAttackTable(attacker, defender)
		want := AttackTableHand{
			BaseMissChance:       tc.miss,
			BaseDodgeChance:      tc.dodge,
			BaseParryChance:      tc.parry,
			BaseBlockChance:      tc.block,
			BaseGlanceChance:     tc.glance,
			GlanceMultiplierMin:  tc.glanceMin,
			GlanceMultiplierMax:  tc.glanceMax,
			MeleeCritSuppression: tc.critSuppr,
		}
		values := []attackTableValue{
			{"aura crit suppression", table.AuraCritSuppression, tc.auraCritSuppr},
			{"spell miss", table.BaseSpellMissChance, tc.spellMiss},
		}
		for hand, entry := range map[string]AttackTableHand{"main hand": table.MH, "off hand": table.OH, "ranged": table.Ranged} {
			values = append(values, handValues(hand, entry, want)...)
		}
		checkAttackTableValues(t, fmt.Sprintf("level 60 against %d", tc.level), values)
	}
}

func handValues(hand string, got, want AttackTableHand) []attackTableValue {
	return []attackTableValue{
		{hand + " miss", got.BaseMissChance, want.BaseMissChance},
		{hand + " dodge", got.BaseDodgeChance, want.BaseDodgeChance},
		{hand + " parry", got.BaseParryChance, want.BaseParryChance},
		{hand + " block", got.BaseBlockChance, want.BaseBlockChance},
		{hand + " glance chance", got.BaseGlanceChance, want.BaseGlanceChance},
		{hand + " glance multiplier min", got.GlanceMultiplierMin, want.GlanceMultiplierMin},
		{hand + " glance multiplier max", got.GlanceMultiplierMax, want.GlanceMultiplierMax},
		{hand + " melee crit suppression", got.MeleeCritSuppression, want.MeleeCritSuppression},
	}
}

// Skill below the level-based maximum widens the sword hand's table except block. Skill above it narrows miss,
// dodge and glancing damage, while parry, glance chance and crit suppression stay on the level-based skill.
func TestWeaponSkillSettingSetsTheSwordHandsTableAgainstALevel63Target(t *testing.T) {
	sword := &Item{WeaponType: proto.WeaponType_WeaponTypeSword, HandType: proto.HandType_HandTypeOneHand}
	mace := &Item{WeaponType: proto.WeaponType_WeaponTypeMace, HandType: proto.HandType_HandTypeOneHand}
	level63 := AttackTableHand{
		BaseMissChance:       0.08,
		BaseDodgeChance:      0.065,
		BaseParryChance:      0.14,
		BaseBlockChance:      0.05,
		BaseGlanceChance:     0.40,
		GlanceMultiplierMin:  0.55,
		GlanceMultiplierMax:  0.75,
		MeleeCritSuppression: 0.03,
	}

	for _, tc := range []struct {
		skill int32
		sword AttackTableHand
	}{
		{285, AttackTableHand{
			BaseMissChance:       0.11,
			BaseDodgeChance:      0.08,
			BaseParryChance:      0.23,
			BaseBlockChance:      0.05,
			BaseGlanceChance:     0.70,
			GlanceMultiplierMin:  0.01,
			GlanceMultiplierMax:  0.30,
			MeleeCritSuppression: 0.06,
		}},
		{300, level63},
		{305, AttackTableHand{
			BaseMissChance:       0.06,
			BaseDodgeChance:      0.06,
			BaseParryChance:      0.14,
			BaseBlockChance:      0.05,
			BaseGlanceChance:     0.40,
			GlanceMultiplierMin:  0.80,
			GlanceMultiplierMax:  0.90,
			MeleeCritSuppression: 0.03,
		}},
		{315, AttackTableHand{
			BaseMissChance:       0.05,
			BaseDodgeChance:      0.05,
			BaseParryChance:      0.14,
			BaseBlockChance:      0.05,
			BaseGlanceChance:     0.40,
			GlanceMultiplierMin:  0.91,
			GlanceMultiplierMax:  0.99,
			MeleeCritSuppression: 0.03,
		}},
	} {
		character := NewCharacter(&Party{}, 0, &proto.Player{
			Name:         "Skill Tester",
			Class:        proto.Class_ClassWarrior,
			Race:         proto.Race_RaceUndead,
			Spec:         &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}},
			Equipment:    &proto.EquipmentSpec{},
			WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillSwords, Value: tc.skill}},
		})
		defender := &Unit{Type: EnemyUnit, Level: 63, PseudoStats: stats.NewPseudoStats()}
		table := NewAttackTable(&character.Unit, defender)
		table.setWeapons(sword, mace, nil)

		values := handValues("sword hand", table.MH, tc.sword)
		values = append(values, handValues("mace hand", table.OH, level63)...)
		values = append(values, handValues("ranged", table.Ranged, level63)...)
		values = append(values, attackTableValue{"aura crit suppression", table.AuraCritSuppression, 0.018})
		checkAttackTableValues(t, fmt.Sprintf("%d sword skill", tc.skill), values)
	}
}

// Weapon skill above the target's defense lowers its block by 0.1% a point. Skill below it leaves block at 5%.
func TestWeaponSkillAboveTheTargetsDefenseLowersItsBlock(t *testing.T) {
	sword := &Item{WeaponType: proto.WeaponType_WeaponTypeSword, HandType: proto.HandType_HandTypeOneHand}
	for _, tc := range []struct {
		skill, targetLevel int32
		block              float64
	}{
		{320, 63, 0.045},
		{305, 60, 0.045},
		{300, 63, 0.05},
		{285, 63, 0.05},
	} {
		character := NewCharacter(&Party{}, 0, &proto.Player{
			Name:         "Block Tester",
			Class:        proto.Class_ClassWarrior,
			Race:         proto.Race_RaceUndead,
			Spec:         &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}},
			Equipment:    &proto.EquipmentSpec{},
			WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillSwords, Value: tc.skill}},
		})
		defender := &Unit{Type: EnemyUnit, Level: tc.targetLevel, PseudoStats: stats.NewPseudoStats()}
		table := NewAttackTable(&character.Unit, defender)
		table.setWeapons(sword, nil, nil)
		spell := &Spell{Unit: &character.Unit, ProcMask: ProcMaskMeleeMHSpecial}
		checkAttackTableValues(t, fmt.Sprintf("%d sword skill against level %d", tc.skill, tc.targetLevel), []attackTableValue{
			{"main hand block", table.MH.BaseBlockChance, tc.block},
			{"total block", defender.GetTotalBlockChanceAsDefender(spell, table), tc.block},
		})
	}
}

// The wand hand's spell miss is the spell table's at a level difference of (capped level difference × 5 −
// wand skill above the maximum) / 5, truncated toward zero over the whole expression. The level difference
// is capped at +3 like a spell's.
func TestWandSkillSetsTheRangedHandsSpellMiss(t *testing.T) {
	wand := &Item{RangedWeaponType: proto.RangedWeaponType_RangedWeaponTypeWand}
	for _, tc := range []struct {
		skill, targetLevel int32
		spellMiss          float64
	}{
		{300, 60, 0.04},
		{300, 61, 0.05},
		{300, 63, 0.17},
		{297, 60, 0.04},
		{295, 60, 0.05},
		{290, 60, 0.06},
		{285, 60, 0.17},
		{275, 60, 0.17},
		{305, 63, 0.06},
		{310, 60, 0.02},
		{310, 65, 0.05},
		{315, 65, 0.04},
		{303, 61, 0.04},
		{303, 62, 0.05},
		{308, 62, 0.04},
		{312, 61, 0.03},
	} {
		character := NewCharacter(&Party{}, 0, &proto.Player{
			Name:         "Wand Tester",
			Class:        proto.Class_ClassPriest,
			Race:         proto.Race_RaceHuman,
			Spec:         &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{}},
			Equipment:    &proto.EquipmentSpec{},
			WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillWands, Value: tc.skill}},
		})
		defender := &Unit{Type: EnemyUnit, Level: tc.targetLevel, PseudoStats: stats.NewPseudoStats()}
		table := NewAttackTable(&character.Unit, defender)
		table.setWeapons(nil, nil, wand)
		checkAttackTableValues(t, fmt.Sprintf("%d wand skill against level %d", tc.skill, tc.targetLevel), []attackTableValue{
			{"ranged spell miss", table.Ranged.BaseSpellMissChance, tc.spellMiss},
		})
	}
}

func TestFeralCombatSkillReplacesTheWeaponsSkillInAForm(t *testing.T) {
	staff := &Item{ID: 1, WeaponType: proto.WeaponType_WeaponTypeStaff, HandType: proto.HandType_HandTypeTwoHand}
	for _, tc := range []struct {
		name        string
		inForm      bool
		feralSkill  float64
		weapon      *Item
		weaponSkill float64
	}{
		{"feral skill at the maximum", true, 0, staff, 0},
		{"no weapon in a form", true, -10, nil, -10},
		{"out of a form", false, -10, staff, -15},
	} {
		unit := &Unit{PseudoStats: stats.NewPseudoStats()}
		unit.PseudoStats.WeaponSkills[proto.WeaponSkill_WeaponSkillStaves] = -20
		unit.PseudoStats.MHWeaponSkill = 5
		unit.PseudoStats.FeralCombatEnabled = tc.inForm
		unit.PseudoStats.FeralCombatSkill = tc.feralSkill
		if got := GetWeaponSkill(unit, tc.weapon, proto.ItemSlot_ItemSlotMainHand); got != tc.weaponSkill {
			t.Errorf("%s: weapon skill %v, want %v", tc.name, got, tc.weaponSkill)
		}
	}
}

// A caller of the API can leave out the stats, and the pseudo stats at the end of their list.
func TestBonusStatsCanEndEarly(t *testing.T) {
	character := NewCharacter(&Party{}, 0, &proto.Player{
		Class:      proto.Class_ClassWarrior,
		Race:       proto.Race_RaceUndead,
		Spec:       &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}},
		Equipment:  &proto.EquipmentSpec{},
		BonusStats: &proto.UnitStats{PseudoStats: []float64{proto.PseudoStat_PseudoStatMainHandDps: 5, proto.PseudoStat_PseudoStatBlockPercent: 3}},
	})
	if got := character.bonusStats[stats.BlockPercent]; got != 3 {
		t.Errorf("block bonus %v, want 3", got)
	}
	if got := character.PseudoStats.BonusMHDps; got != 5 {
		t.Errorf("main hand DPS bonus %v, want 5", got)
	}
}

// A hand's weapon skill bonus pseudo stat raises the skill of the weapon that hand holds and of no other hand;
// an empty hand stays at the level-based skill.
func TestHandWeaponSkillRaisesOnlyItsOwnHand(t *testing.T) {
	sword := &Item{WeaponType: proto.WeaponType_WeaponTypeSword, HandType: proto.HandType_HandTypeOneHand}
	mace := &Item{WeaponType: proto.WeaponType_WeaponTypeMace, HandType: proto.HandType_HandTypeOneHand}
	bow := &Item{RangedWeaponType: proto.RangedWeaponType_RangedWeaponTypeBow}
	// Against a level 63 target, miss is 8% at the level-based skill and 5.5% at 10 points above it.
	const levelBasedMiss, raisedMiss = 0.08, 0.055
	for _, tc := range []struct {
		name           string
		pseudoStat     proto.PseudoStat
		mhMiss, ohMiss float64
	}{
		{"main hand", proto.PseudoStat_PseudoStatMainHandWeaponSkill, raisedMiss, levelBasedMiss},
		{"off hand", proto.PseudoStat_PseudoStatOffHandWeaponSkill, levelBasedMiss, raisedMiss},
	} {
		pseudoStats := make([]float64, stats.PseudoStatsLen)
		pseudoStats[tc.pseudoStat] = 10
		character := NewCharacter(&Party{}, 0, &proto.Player{
			Name:       "Hand Skill Tester",
			Class:      proto.Class_ClassWarrior,
			Race:       proto.Race_RaceUndead,
			Spec:       &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}},
			Equipment:  &proto.EquipmentSpec{},
			BonusStats: &proto.UnitStats{PseudoStats: pseudoStats},
		})
		defender := &Unit{Type: EnemyUnit, Level: 63, PseudoStats: stats.NewPseudoStats()}
		table := NewAttackTable(&character.Unit, defender)
		table.setWeapons(sword, mace, bow)
		values := []attackTableValue{
			{"main hand miss", table.MH.BaseMissChance, tc.mhMiss},
			{"off hand miss", table.OH.BaseMissChance, tc.ohMiss},
			{"ranged miss", table.Ranged.BaseMissChance, levelBasedMiss},
		}
		table.setWeapons(sword, nil, bow)
		values = append(values, attackTableValue{"empty off hand miss", table.OH.BaseMissChance, levelBasedMiss})
		checkAttackTableValues(t, tc.name+" weapon skill bonus", values)
	}
}

func TestFeralCombatRefreshesExistingAttackTables(t *testing.T) {
	character := NewCharacter(&Party{}, 0, &proto.Player{
		Class:     proto.Class_ClassDruid,
		Race:      proto.Race_RaceNightElf,
		Spec:      &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{}},
		Equipment: &proto.EquipmentSpec{},
		WeaponSkills: []*proto.WeaponSkillValue{{
			Skill: proto.WeaponSkill_WeaponSkillStaves,
			Value: 280,
		}},
	})
	staff := &Item{ID: 1, WeaponType: proto.WeaponType_WeaponTypeStaff, HandType: proto.HandType_HandTypeTwoHand}
	defender := &Unit{Type: EnemyUnit, Level: 63, PseudoStats: stats.NewPseudoStats()}
	character.AttackTables = []*AttackTable{NewAttackTable(&character.Unit, defender)}
	character.Equipment[proto.ItemSlot_ItemSlotMainHand] = *staff
	character.UpdateAttackTableWeapons()
	if got := character.AttackTables[0].MH.BaseMissChance; math.Abs(got-0.12) > 1e-9 {
		t.Fatalf("280 staff skill miss = %v, want 0.12", got)
	}

	character.SetFeralCombat(true)
	if got := character.AttackTables[0].MH.BaseMissChance; math.Abs(got-0.08) > 1e-9 {
		t.Fatalf("feral combat miss = %v, want 0.08", got)
	}

	character.SetFeralCombat(false)
	if got := character.AttackTables[0].MH.BaseMissChance; math.Abs(got-0.12) > 1e-9 {
		t.Fatalf("restored staff skill miss = %v, want 0.12", got)
	}
}

func TestEnemyAttackTableAgainstALevel60Player(t *testing.T) {
	for _, tc := range []struct {
		level                                       int32
		miss, dodge, parry, block, crush, spellMiss float64
	}{
		{58, 0.054, 0.004, 0.054, 0.054, 0, 0.06},
		{59, 0.052, 0.002, 0.052, 0.052, 0, 0.05},
		{60, 0.05, 0, 0.05, 0.05, 0, 0.04},
		{61, 0.048, -0.002, 0.048, 0.048, 0, 0.03},
		{62, 0.046, -0.004, 0.046, 0.046, 0, 0.02},
		{63, 0.044, -0.006, 0.044, 0.044, 0.15, 0.01},
	} {
		attacker, defender := attackTableUnits(EnemyUnit, tc.level, PlayerUnit, 60)
		table := NewAttackTable(attacker, defender)
		want := AttackTableHand{
			BaseMissChance:  tc.miss,
			BaseDodgeChance: tc.dodge,
			BaseParryChance: tc.parry,
			BaseBlockChance: tc.block,
		}
		values := []attackTableValue{
			{"crush", table.BaseCrushChance, tc.crush},
			{"spell miss", table.BaseSpellMissChance, tc.spellMiss},
		}
		for hand, entry := range map[string]AttackTableHand{"main hand": table.MH, "off hand": table.OH, "ranged": table.Ranged} {
			values = append(values, handValues(hand, entry, want)...)
		}
		checkAttackTableValues(t, fmt.Sprintf("level %d against 60", tc.level), values)
	}
}

func TestTargetBaseCritAndBlockValue(t *testing.T) {
	for _, tc := range []struct {
		level int32
		crit  float64
	}{
		{58, 5.0},
		{60, 5.0},
		{61, 5.2},
		{62, 5.4},
		{63, 5.6},
	} {
		target := NewTarget(&proto.Target{Level: tc.level}, 0)
		if got := target.GetStat(stats.PhysicalCritPercent); math.Abs(got-tc.crit) > 1e-9 {
			t.Errorf("level %d target crit = %v, want %v", tc.level, got, tc.crit)
		}
		if got := target.GetStat(stats.BlockValue); got != 0 {
			t.Errorf("level %d target block value = %v, want 0", tc.level, got)
		}
	}
}

func TestItemSwapRecomputesTheHandEntries(t *testing.T) {
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead,
		WeaponTestSlots(WeaponTestSwordID, 0, 0),
		WeaponTestSlots(WeaponTestDaggerID, 0, 0),
		func(character *Character) {
			character.PseudoStats.WeaponSkills[proto.WeaponSkill_WeaponSkillSwords] = 5
		})
	table := character.AttackTables[character.CurrentTarget.UnitIndex]

	for _, step := range []struct {
		when string
		swap func()
		miss float64
	}{
		{"sword in the main hand", func() {}, 0.06},
		{"dagger swapped into the main hand", func() { character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false) }, 0.08},
		{"reset to the sword", func() { character.ItemSwap.reset(sim) }, 0.06},
	} {
		step.swap()
		checkAttackTableValues(t, step.when, []attackTableValue{
			{"main hand miss", table.MH.BaseMissChance, step.miss},
		})
	}
}

// Weapon skill on gear goes on top of the stated skill on the character sheet and in the attack table,
// every copy worn adds its own, and an item swap takes it off and puts it back with the item.
func TestGearWeaponSkillFollowsTheItem(t *testing.T) {
	const daggerRingID, plainRingID, ringSkill int32 = 990921, 990922, 5
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{
		{Id: daggerRingID, Name: "Test Dagger Skill Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{
			0: {WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillDaggers, Value: ringSkill}}},
		}},
		{Id: plainRingID, Name: "Test Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {}}},
	}})
	withRings := func(mainHand, first, second int32) []*proto.ItemSpec {
		items := WeaponTestSlots(mainHand, 0, 0)
		items[proto.ItemSlot_ItemSlotFinger1] = &proto.ItemSpec{Id: first}
		items[proto.ItemSlot_ItemSlotFinger2] = &proto.ItemSpec{Id: second}
		return items
	}
	sheetDaggerSkill := func(equipped []*proto.ItemSpec, stated int32) int32 {
		raid := weaponTestRaid(proto.Race_RaceUndead, equipped, nil)
		if stated != 0 {
			raid.Parties[0].Players[0].WeaponSkills = []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillDaggers, Value: stated}}
		}
		result := ComputeStats(&proto.ComputeStatsRequest{Raid: raid, Encounter: weaponTestEncounter()})
		for _, skill := range result.RaidStats.Parties[0].Players[0].WeaponSkills {
			if skill.Skill == proto.WeaponSkill_WeaponSkillDaggers {
				return skill.Value
			}
		}
		t.Fatal("the character sheet lists no dagger skill")
		return 0
	}

	unskilled := sheetDaggerSkill(withRings(WeaponTestDaggerID, plainRingID, plainRingID), 0)
	for _, tc := range []struct {
		name          string
		first, second int32
		stated        int32 // The skill the player states, which the gear goes on top of; 0 states none.
		bonus         int32
	}{
		{"no ring", plainRingID, plainRingID, 0, 0},
		{"one ring", daggerRingID, plainRingID, 0, ringSkill},
		{"two rings", daggerRingID, daggerRingID, 0, 2 * ringSkill},
		{"one ring on a stated skill below the maximum", daggerRingID, plainRingID, unskilled - ringSkill, 0},
	} {
		if got := sheetDaggerSkill(withRings(WeaponTestDaggerID, tc.first, tc.second), tc.stated) - unskilled; got != tc.bonus {
			t.Errorf("%s: the character sheet shows %d dagger skill over the maximum, want %d", tc.name, got, tc.bonus)
		}
		if tc.stated == 0 {
			_, character := NewWeaponTestSim(t, proto.Race_RaceUndead, withRings(WeaponTestDaggerID, tc.first, tc.second), nil, nil)
			if got := character.PseudoStats.WeaponSkills[proto.WeaponSkill_WeaponSkillDaggers]; got != float64(tc.bonus) {
				t.Errorf("%s: the sim reads %v dagger skill over the maximum, want %d", tc.name, got, tc.bonus)
			}
		}
	}

	swapped := WeaponTestSlots(0, 0, 0)
	swapped[proto.ItemSlot_ItemSlotFinger1] = &proto.ItemSpec{Id: plainRingID}
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead, withRings(WeaponTestDaggerID, daggerRingID, plainRingID), swapped, nil)
	table := character.AttackTables[character.CurrentTarget.UnitIndex]
	swapTo := func(set proto.APLActionItemSwap_SwapSet) func() {
		return func() { character.ItemSwap.SwapItems(sim, set, false) }
	}
	sim.CurrentTime = -time.Second // A ring swaps only before the pull.
	for _, step := range []struct {
		when string
		swap func()
		miss float64 // Against a level 63 target: 0.08 at the maximum skill, 0.06 with the ring's 5 over it.
	}{
		{"the ring on", func() {}, 0.06},
		{"the ring swapped off", swapTo(proto.APLActionItemSwap_Swap1), 0.08},
		{"the ring swapped back on", swapTo(proto.APLActionItemSwap_Main), 0.06},
		{"the ring swapped off again", swapTo(proto.APLActionItemSwap_Swap1), 0.08},
		{"reset at the end of the iteration", func() { character.ItemSwap.reset(sim) }, 0.06},
	} {
		step.swap()
		checkAttackTableValues(t, step.when, []attackTableValue{
			{"main hand miss", table.MH.BaseMissChance, step.miss},
		})
	}
}

// Attack power on gear against a creature type counts against a target of that type, and an item swap
// takes it off and puts it back with the item.
func TestGearMobTypeStatsFollowTheItem(t *testing.T) {
	const humanoidRingID, plainRingID int32 = 990923, 990924
	const ringAttackPower = 78.0
	AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{
		{Id: humanoidRingID, Name: "Test Humanoid Slaying Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{
			0: {MobTypeStats: []*proto.MobTypeStats{{
				MobTypes:  []proto.MobType{proto.MobType_MobTypeHumanoid},
				UnitStats: stats.Stats{stats.AttackPower: ringAttackPower}.ToUnitStatsProto(),
			}}},
		}},
		{Id: plainRingID, Name: "Test Ring", Type: proto.ItemType_ItemTypeFinger, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {}}},
	}})
	equipped := WeaponTestSlots(WeaponTestDaggerID, 0, 0)
	equipped[proto.ItemSlot_ItemSlotFinger1] = &proto.ItemSpec{Id: humanoidRingID}
	swapped := WeaponTestSlots(0, 0, 0)
	swapped[proto.ItemSlot_ItemSlotFinger1] = &proto.ItemSpec{Id: plainRingID}
	sim, character := NewWeaponTestSim(t, proto.Race_RaceUndead, equipped, swapped, nil)
	attack := character.AutoAttacks.MHAuto()
	swapTo := func(set proto.APLActionItemSwap_SwapSet) func() {
		return func() { character.ItemSwap.SwapItems(sim, set, false) }
	}

	sim.CurrentTime = -time.Second // A ring swaps only before the pull.
	for _, step := range []struct {
		when  string
		swap  func()
		bonus float64
	}{
		{"the ring on", func() {}, ringAttackPower},
		{"the ring swapped off", swapTo(proto.APLActionItemSwap_Swap1), 0},
		{"the ring swapped back on", swapTo(proto.APLActionItemSwap_Main), ringAttackPower},
		{"the ring swapped off again", swapTo(proto.APLActionItemSwap_Swap1), 0},
		{"reset at the end of the iteration", func() { character.ItemSwap.reset(sim) }, ringAttackPower},
	} {
		step.swap()
		if got := character.GetAttackPowerValue(attack, character.CurrentTarget) - character.GetStat(stats.AttackPower); got != step.bonus {
			t.Errorf("%s: attack power against the Humanoid target is %v over the sheet, want %v", step.when, got, step.bonus)
		}
	}
}

func TestAttackTableHandFollowsTheProcMask(t *testing.T) {
	attacker, defender := attackTableUnits(PlayerUnit, 60, EnemyUnit, 63)
	table := NewAttackTable(attacker, defender)

	for _, tc := range []struct {
		name     string
		procMask ProcMask
		want     *AttackTableHand
	}{
		{"main hand auto", ProcMaskMeleeMHAuto, &table.MH},
		{"main hand special", ProcMaskMeleeMHSpecial, &table.MH},
		{"off hand auto", ProcMaskMeleeOHAuto, &table.OH},
		{"off hand special", ProcMaskMeleeOHSpecial, &table.OH},
		{"both hands", ProcMaskMeleeMHSpecial | ProcMaskMeleeOHSpecial, &table.MH},
		{"ranged auto", ProcMaskRangedAuto, &table.Ranged},
		{"ranged special", ProcMaskRangedSpecial, &table.Ranged},
		{"spell", ProcMaskSpellDamage, &table.MH},
	} {
		if got := table.Hand(&Spell{ProcMask: tc.procMask}); got != tc.want {
			t.Errorf("%s picks the wrong hand entry", tc.name)
		}
	}
}

func TestGlanceDamageRollsWithinTheHandsRange(t *testing.T) {
	sim := &Simulation{rand: NewSplitMix(42)}
	table := &AttackTable{
		MH: AttackTableHand{BaseGlanceChance: 1, GlanceMultiplierMin: 0.55, GlanceMultiplierMax: 0.75},
		OH: AttackTableHand{BaseGlanceChance: 1, GlanceMultiplierMin: 0.80, GlanceMultiplierMax: 0.90},
	}
	target := &Unit{}

	for _, tc := range []struct {
		name     string
		procMask ProcMask
		min, max float64
	}{
		{"main hand", ProcMaskMeleeMHAuto, 55, 75},
		{"off hand", ProcMaskMeleeOHAuto, 80, 90},
	} {
		spell := &Spell{ProcMask: tc.procMask, SpellMetrics: make([]SpellMetrics, 1)}
		lowest, highest := math.Inf(1), math.Inf(-1)
		for range 1000 {
			result := &SpellResult{Target: target, Damage: 100}
			chance := 0.0
			if !result.applyAttackTableGlance(sim, spell, table, 0, &chance) || result.Outcome != OutcomeGlance {
				t.Fatalf("%s: a roll of 0 against a 100%% glance chance did not glance", tc.name)
			}
			lowest, highest = min(lowest, result.Damage), max(highest, result.Damage)
		}
		if lowest < tc.min || highest > tc.max {
			t.Errorf("%s: glancing damage ranged %v to %v, want within %v to %v", tc.name, lowest, highest, tc.min, tc.max)
		}
		if spread := tc.max - tc.min; lowest > tc.min+spread/10 || highest < tc.max-spread/10 {
			t.Errorf("%s: glancing damage ranged %v to %v, want it to cover %v to %v", tc.name, lowest, highest, tc.min, tc.max)
		}
	}
}

// In front of the target, a weapon damage special rolls block on the attack table before its crit roll, so a
// blocked attack never crits and blocks come at the full block chance.
func TestWeaponSpecialBlockPreventsTheCrit(t *testing.T) {
	attacker, defender := attackTableUnits(PlayerUnit, 60, EnemyUnit, 63)
	attacker.PseudoStats.InFrontOfTarget = true
	attacker.stats[stats.PhysicalHitPercent] = 20
	attacker.stats[stats.PhysicalCritPercent] = 50
	table := NewAttackTable(attacker, defender)
	crit := (&Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHSpecial}).PhysicalCritChance(table)
	landed := 1 - table.MH.BaseDodgeChance - table.MH.BaseParryChance - table.MH.BaseBlockChance

	for _, tc := range []struct {
		name      string
		outcome   func(*Spell) OutcomeApplier
		wantCrits float64
	}{
		{"weapon special", func(spell *Spell) OutcomeApplier { return spell.OutcomeMeleeWeaponSpecialHitAndCrit }, landed * crit},
		{"block and crit only", func(spell *Spell) OutcomeApplier { return spell.OutcomeMeleeSpecialBlockAndCrit }, (1 - table.MH.BaseBlockChance) * crit},
	} {
		sim := &Simulation{rand: NewSplitMix(42)}
		spell := &Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHSpecial, DefenseType: DefenseTypeMelee, CritMultiplierPct: 1, SpellMetrics: make([]SpellMetrics, 1)}
		outcome := tc.outcome(spell)

		const n = 100000
		for range n {
			outcome(sim, &SpellResult{Target: defender, Damage: 100}, table)
		}

		metrics := spell.SpellMetrics[0]
		if metrics.BlockedCrits != 0 {
			t.Errorf("%s: %d blocked crits, want none", tc.name, metrics.BlockedCrits)
		}
		for _, check := range []struct {
			name      string
			got, want float64
		}{
			{"blocks", float64(metrics.Blocks) / n, table.MH.BaseBlockChance},
			{"crits", float64(metrics.Crits) / n, tc.wantCrits},
		} {
			if math.Abs(check.got-check.want) > 0.005 {
				t.Errorf("%s: %s %v of attacks, want %v", tc.name, check.name, check.got, check.want)
			}
		}
	}
}

// A blocked crit moves one counted crit to the blocked crits and a blocked hit counts as a block. An outcome
// that counts no hits counts neither, so its crits never go below zero.
func TestBlocksCountOnlyWhereHitsCount(t *testing.T) {
	attacker, defender := attackTableUnits(PlayerUnit, 60, EnemyUnit, 63)
	attacker.PseudoStats.InFrontOfTarget = true
	table := NewAttackTable(attacker, defender)
	table.MH = AttackTableHand{BaseBlockChance: 1}
	table.Ranged = AttackTableHand{BaseBlockChance: 1}

	for _, tc := range []struct {
		name     string
		procMask ProcMask
		outcome  func(*Spell, *Simulation, *SpellResult, *AttackTable)
		counted  bool
	}{
		{"melee special", ProcMaskMeleeMHSpecial, (*Spell).OutcomeMeleeSpecialHitAndCrit, true},
		{"melee special without hit counter", ProcMaskMeleeMHSpecial, (*Spell).OutcomeMeleeSpecialHitAndCritNoHitCounter, false},
		{"ranged", ProcMaskRangedSpecial, (*Spell).OutcomeRangedHitAndCrit, true},
		{"ranged without hit counter", ProcMaskRangedSpecial, (*Spell).OutcomeRangedHitAndCritNoHitCounter, false},
		{"ranged crit only", ProcMaskRangedSpecial, (*Spell).OutcomeRangedCritOnly, true},
		{"ranged crit only without hit counter", ProcMaskRangedSpecial, (*Spell).OutcomeRangedCritOnlyNoHitCounter, false},
	} {
		for _, crits := range []bool{true, false} {
			attacker.stats[stats.PhysicalCritPercent] = Ternary(crits, 200.0, 0.0)
			attacker.stats[stats.RangedCritPercent] = Ternary(crits, 200.0, 0.0)
			sim := &Simulation{rand: NewSplitMix(42)}
			defenseType := Ternary(tc.procMask.Matches(ProcMaskRanged), DefenseTypeRanged, DefenseTypeMelee)
			spell := &Spell{Unit: attacker, ProcMask: tc.procMask, DefenseType: defenseType, CritMultiplierPct: 1, SpellMetrics: make([]SpellMetrics, 1)}
			result := &SpellResult{Target: defender, Damage: 100}
			tc.outcome(spell, sim, result, table)

			if result.Outcome.Matches(OutcomeCrit) != crits || !result.Outcome.Matches(OutcomeBlock) {
				t.Fatalf("%s: outcome %v, want a block that crits = %v", tc.name, result.Outcome, crits)
			}
			wantBlockedCrits := Ternary(tc.counted && crits, int32(1), 0)
			wantBlocks := Ternary(tc.counted && !crits, int32(1), 0)
			if m := spell.SpellMetrics[0]; m.Crits != 0 || m.BlockedCrits != wantBlockedCrits || m.Blocks != wantBlocks || m.Hits != 0 {
				t.Errorf("%s, crits = %v: crits %d, blocked crits %d, blocks %d, hits %d, want 0, %d, %d, 0",
					tc.name, crits, m.Crits, m.BlockedCrits, m.Blocks, m.Hits, wantBlockedCrits, wantBlocks)
			}
		}
	}
}

// A spell with SpellFlagNoActiveDefense skips the dodge, parry and block rolls while the target would
// otherwise avoid every attack that way.
func TestNoActiveDefenseSkipsDodgeParryAndBlock(t *testing.T) {
	attacker, defender := attackTableUnits(PlayerUnit, 60, EnemyUnit, 63)
	attacker.PseudoStats.InFrontOfTarget = true
	table := NewAttackTable(attacker, defender)

	for _, tc := range []struct {
		name    string
		hand    AttackTableHand
		avoided func(SpellMetrics) int32
		outcome HitOutcome
	}{
		{"dodge", AttackTableHand{BaseDodgeChance: 1}, func(m SpellMetrics) int32 { return m.Dodges }, OutcomeDodge},
		{"parry", AttackTableHand{BaseParryChance: 1}, func(m SpellMetrics) int32 { return m.Parries }, OutcomeParry},
		{"block", AttackTableHand{BaseBlockChance: 1}, func(m SpellMetrics) int32 { return m.Blocks }, OutcomeBlock},
	} {
		table.MH = tc.hand

		for _, flags := range []SpellFlag{SpellFlagNone, SpellFlagNoActiveDefense} {
			sim := &Simulation{rand: NewSplitMix(42)}
			spell := &Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHSpecial, DefenseType: DefenseTypeMelee, Flags: flags, CritMultiplierPct: 1, SpellMetrics: make([]SpellMetrics, 1)}
			result := &SpellResult{Target: defender, Damage: 100}
			spell.OutcomeMeleeWeaponSpecialHitAndCrit(sim, result, table)

			avoided := tc.avoided(spell.SpellMetrics[0])
			if flags == SpellFlagNone {
				if !result.Outcome.Matches(tc.outcome) || avoided != 1 {
					t.Errorf("%s without the flag: outcome %v with %d counted, want the %s", tc.name, result.Outcome, avoided, tc.name)
				}
			} else if !result.Outcome.Matches(OutcomeHit) || avoided != 0 {
				t.Errorf("%s with the flag: outcome %v with %d counted, want a hit", tc.name, result.Outcome, avoided)
			}
		}
	}
}

// An enemy's flagged attack meets no dodge, parry or block from a player, through the same chances its rolls read.
func TestNoActiveDefenseZeroesAPlayersAvoidance(t *testing.T) {
	attacker, defender := attackTableUnits(EnemyUnit, 63, PlayerUnit, 60)
	defender.PseudoStats.BaseDodgeChance = 0.1
	defender.PseudoStats.BaseParryChance = 0.1
	defender.PseudoStats.BaseBlockChance = 0.1
	table := NewAttackTable(attacker, defender)

	// A level 63 enemy's hand adds -0.6% dodge, 4.4% parry and 4.4% block to the player's 10% each.
	for _, tc := range []struct {
		flags               SpellFlag
		dodge, parry, block float64
	}{
		{SpellFlagNone, 0.094, 0.144, 0.144},
		{SpellFlagNoActiveDefense, 0, 0, 0},
	} {
		spell := &Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHAuto, DefenseType: DefenseTypeMelee, Flags: tc.flags}
		checkAttackTableValues(t, tc.flags.String(), []attackTableValue{
			{"dodge", defender.GetTotalDodgeChanceAsDefender(spell, table), tc.dodge},
			{"parry", defender.GetTotalParryChanceAsDefender(spell, table), tc.parry},
			{"block", defender.GetTotalBlockChanceAsDefender(spell, table), tc.block},
		})
	}
}

func TestExpectedWhiteDamageUsesTheGlanceMidpoint(t *testing.T) {
	attacker := &Unit{PseudoStats: stats.NewPseudoStats()}
	target := &Unit{PseudoStats: stats.NewPseudoStats()}
	table := &AttackTable{
		Attacker:       attacker,
		Defender:       target,
		CritMultiplier: 1,
		MH:             AttackTableHand{BaseGlanceChance: 0.4, GlanceMultiplierMin: 0.55, GlanceMultiplierMax: 0.75},
	}
	spell := &Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHAuto, DefenseType: DefenseTypeMelee, CritMultiplierPct: 1}

	result := &SpellResult{Target: target, Damage: 100}
	spell.OutcomeExpectedMeleeWhite(nil, result, table)
	if want := 100 * (1 - 0.4*(1-0.65)); math.Abs(result.Damage-want) > 1e-9 {
		t.Errorf("expected white damage %v, want %v from the 0.65 midpoint", result.Damage, want)
	}
}

func TestExpectedMeleeDamageBlocksNoMoreThanTheDamage(t *testing.T) {
	attacker := &Unit{PseudoStats: stats.NewPseudoStats()}
	attacker.PseudoStats.InFrontOfTarget = true
	target := &Unit{PseudoStats: stats.NewPseudoStats()}
	table := &AttackTable{
		Attacker:       attacker,
		Defender:       target,
		CritMultiplier: 1,
		MH:             AttackTableHand{BaseBlockChance: 0.05},
	}
	spell := &Spell{Unit: attacker, ProcMask: ProcMaskMeleeMHSpecial, DefenseType: DefenseTypeMelee, CritMultiplierPct: 1}

	for name, outcome := range map[string]OutcomeApplier{
		"white":          spell.OutcomeExpectedMeleeWhite,
		"weapon special": spell.OutcomeExpectedMeleeWeaponSpecialHitAndCrit,
	} {
		for _, tc := range []struct {
			blockValue, damage, want float64
		}{
			{20, 100, 99},
			{200, 100, 95},
			{200, 0, 0},
			{0, 0, 0},
		} {
			target.stats[stats.BlockValue] = tc.blockValue
			result := &SpellResult{Target: target, Damage: tc.damage}
			outcome(nil, result, table)
			if !(math.Abs(result.Damage-tc.want) <= 1e-9) {
				t.Errorf("%s, %v block value against %v damage: expected damage %v, want %v", name, tc.blockValue, tc.damage, result.Damage, tc.want)
			}
		}
	}
}

func TestFeralCombatSkillUsesSavedSkillWithoutChangingCasterSkill(t *testing.T) {
	for _, value := range []int32{290, 300, 301, 308} {
		character := NewCharacter(&Party{}, 0, &proto.Player{Spec: &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{}}, Class: proto.Class_ClassDruid, Race: proto.Race_RaceTauren, Equipment: &proto.EquipmentSpec{}, WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillFeralCombat, Value: value}, {Skill: proto.WeaponSkill_WeaponSkillStaves, Value: 280}}})
		staff := &Item{WeaponType: proto.WeaponType_WeaponTypeStaff, HandType: proto.HandType_HandTypeTwoHand}
		character.SetFeralCombat(true)
		if got := GetWeaponSkill(&character.Unit, staff, proto.ItemSlot_ItemSlotMainHand); got != float64(value-300) {
			t.Errorf("Feral bonus %v, want %v", got, value-300)
		}
		character.SetFeralCombat(false)
		if got := GetWeaponSkill(&character.Unit, staff, proto.ItemSlot_ItemSlotMainHand); got != -20 {
			t.Errorf("Caster staff bonus %v, want -20", got)
		}
		found := false
		for _, skill := range character.weaponSkillsProto() {
			if skill.Skill == proto.WeaponSkill_WeaponSkillFeralCombat {
				found = true
				if skill.Value != value {
					t.Errorf("Saved Feral skill %v, want %v", skill.Value, value)
				}
			}
		}
		if !found {
			t.Fatal("Feral Combat missing from character stats")
		}
	}
	character := NewCharacter(&Party{}, 0, &proto.Player{Spec: &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{}}, Class: proto.Class_ClassDruid, Race: proto.Race_RaceTauren, Equipment: &proto.EquipmentSpec{}})
	if character.PseudoStats.FeralCombatSkill != 0 {
		t.Fatal("Missing Feral Combat setting changes the default skill")
	}
}

func TestFeralSkillBonusAddsToSavedSkillOnlyForDruids(t *testing.T) {
	for _, class := range []proto.Class{proto.Class_ClassDruid, proto.Class_ClassMage} {
		bonus := make([]float64, stats.PseudoStatsLen)
		bonus[proto.PseudoStat_PseudoStatFeralCombatSkill] = 1
		player := &proto.Player{
			Class: class, Race: proto.Race_RaceNightElf,
			Spec:      &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{}},
			Equipment: &proto.EquipmentSpec{}, BonusStats: &proto.UnitStats{PseudoStats: bonus},
			WeaponSkills: []*proto.WeaponSkillValue{{Skill: proto.WeaponSkill_WeaponSkillFeralCombat, Value: 302}},
		}
		if class == proto.Class_ClassMage {
			player.Spec = &proto.Player_Mage{Mage: &proto.Mage{}}
		}
		character := NewCharacter(&Party{}, 0, player)
		want := 0.0
		if class == proto.Class_ClassDruid {
			want = 3
		}
		if got := character.PseudoStats.FeralCombatSkill; got != want {
			t.Errorf("class %v skill %v, want %v", class, got, want)
		}
		if got := character.GetPseudoStatsProto()[proto.PseudoStat_PseudoStatFeralCombatSkill]; got != want {
			t.Errorf("character sheet skill %v, want %v", got, want)
		}
	}
}

func TestEnemyWeaponDamageAttackPowerShare(t *testing.T) {
	sim := &Simulation{rand: NewSplitMix(1)}
	weapon := &Weapon{BaseDamageMin: 1000}
	for _, tc := range []struct {
		name string
		mod  float64
		want float64
	}{
		{"no mod", 0, 1000 * (1 + 300*EnemyAutoAttackAPCoefficient)},
		{"mod 1.05", 1.05, 1000 * (1 + 300*CreatureAutoAttackAPCoefficient/1.05)},
	} {
		if got := weapon.EnemyWeaponDamage(sim, 300, 0, tc.mod); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: lowest roll %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A unit that would otherwise avoid every melee hit avoids none while stunned or in the middle of its own hardcast or
// channel, and avoids again once that is over. An enemy and a player alike (EV-0358).
func TestACastingOrStunnedUnitAvoidsNothing(t *testing.T) {
	for _, defenderType := range []UnitType{EnemyUnit, PlayerUnit} {
		var strike, hardcast, channel, shoot *Spell
		var stun *Aura
		sim, fw := setupLifecycleSimWith(lifecycleTargets(1), nil, func(char *Character) {
			attacker, defender := &char.Unit, &char.Env.Encounter.AllTargets[0].Unit
			if defenderType == PlayerUnit {
				attacker, defender = defender, attacker
			}
			strike = attacker.RegisterSpell(SpellConfig{
				ActionID:    ActionID{SpellID: 910403},
				SpellSchool: SpellSchoolPhysical,
				DefenseType: DefenseTypeMelee,
				ProcMask:    ProcMaskMeleeMHSpecial,
			})
			shoot = fakeShoot(char, new([]time.Duration))
			defender.StunImmune = false
			stun = defender.RegisterStunAura("Test Stun", ActionID{SpellID: 910404}, 2*time.Second)
			hardcast = defender.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: 910401},
				Cast:     CastConfig{DefaultCast: Cast{CastTime: 2 * time.Second}},
			})
			channel = defender.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: 910402},
				Flags:    SpellFlagChanneled,
				Dot: DotConfig{
					IsAOE:         true,
					Aura:          Aura{Label: "Channel"},
					NumberOfTicks: 1,
					TickLength:    2 * time.Second,
					OnTick:        func(*Simulation, *Unit, *Dot) {},
				},
				ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) { spell.AOEDot().Apply(sim) },
			})
		})
		for _, spell := range []*Spell{strike, hardcast, channel, shoot} {
			spell.finalize()
		}
		attacker, defender := strike.Unit, hardcast.Unit
		attacker.PseudoStats.InFrontOfTarget = true
		defender.PseudoStats.CanParry = true
		defender.PseudoStats.CanBlock = true

		check := func(when string, avoids bool) {
			t.Helper()
			for _, tc := range []struct {
				chance  *float64
				outcome HitOutcome
			}{
				{&defender.PseudoStats.BaseDodgeChance, OutcomeDodge},
				{&defender.PseudoStats.BaseParryChance, OutcomeParry},
				{&defender.PseudoStats.BaseBlockChance, OutcomeBlock},
			} {
				defender.PseudoStats.BaseDodgeChance, defender.PseudoStats.BaseParryChance, defender.PseudoStats.BaseBlockChance = -1, -1, -1
				*tc.chance = 2
				outcome := Ternary(defenderType == EnemyUnit, strike.OutcomeMeleeWeaponSpecialHitAndCrit, strike.OutcomeEnemyMeleeWhite)
				for range 20 {
					result := strike.CalcOutcome(sim, defender, outcome)
					if result.Outcome.Matches(OutcomeMiss) {
						continue
					}
					if got := result.Outcome.Matches(tc.outcome); got != avoids {
						t.Errorf("%v %s: a hit ended as %v, want %v = %v", defender.Label, when, result.Outcome, tc.outcome, avoids)
						break
					}
				}
			}
		}

		check("idle", true)
		hardcast.Cast(sim, attacker)
		check("in a hardcast", false)
		runLifecycleUntil(sim, sim.CurrentTime+3*time.Second)
		check("after the hardcast landed", true)
		hardcast.Cast(sim, attacker)
		defender.Interrupt(sim)
		check("after an interrupt", true)
		channel.Cast(sim, attacker)
		check("in a channel", false)
		runLifecycleUntil(sim, sim.CurrentTime+3*time.Second)
		check("after the channel", true)
		ApplyStun(sim, stun)
		check("stunned", false)
		runLifecycleUntil(sim, sim.CurrentTime+3*time.Second)
		check("after the stun", true)
		if defenderType == PlayerUnit {
			shoot.Cast(sim, attacker)
			if !fw.Wand.wanding() {
				t.Fatal("test setup: expected the player wanding")
			}
			check("wanding", true)
		}
	}
}
