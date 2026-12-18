package dbc

import (
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

func TestAddAreaStatsKeepsOneEntryPerArea(t *testing.T) {
	ap := int32(proto.Stat_StatAttackPower)
	opts := &proto.ScalingItemProperties{Stats: map[int32]float64{ap: 15}}

	addAreaStats(opts, proto.AreaType_AreaTypeForestGrassland, stats.Stats{stats.AttackPower: 29})
	addAreaStats(opts, proto.AreaType_AreaTypeForestGrassland, stats.Stats{stats.AttackPower: 1, stats.SpellDamage: 8})
	addAreaStats(opts, proto.AreaType_AreaTypeMountainous, stats.Stats{stats.SpellDamage: 6})

	if got := opts.Stats[ap]; got != 15 {
		t.Errorf("the unconditional stats changed: attack power = %v, want 15", got)
	}
	if len(opts.AreaStats) != 2 {
		t.Fatalf("got %d area entries, want one per area", len(opts.AreaStats))
	}
	forest, mountain := opts.AreaStats[0], opts.AreaStats[1]
	if forest.AreaType != proto.AreaType_AreaTypeForestGrassland || stats.FromUnitStatsProto(forest.UnitStats) != (stats.Stats{stats.AttackPower: 30, stats.SpellDamage: 8}) {
		t.Errorf("forest entry = %v, want attack power 30 and spell damage 8", forest)
	}
	if mountain.AreaType != proto.AreaType_AreaTypeMountainous || stats.FromUnitStatsProto(mountain.UnitStats) != (stats.Stats{stats.SpellDamage: 6}) {
		t.Errorf("mountain entry = %v, want spell damage 6", mountain)
	}
}

// An equip spell raising only a weapon skill or a stat against a creature type the item's own stats state
// leaves the item. One that states the bonus at another value than the stats stops the build.
func TestEquipSpellRestatingAnItemStatLeavesTheItem(t *testing.T) {
	const fistLine, undeadMask, demonAndUndeadMask = 162, 32, 36
	const fistSpell, fistAndArmorSpell, undeadAttackPowerSpell, undeadSpellDamageSpell, demonAndUndeadSpell = 1, 2, 3, 4, 5
	skill := func(line int) SpellEffect {
		return SpellEffect{EffectAura: dbcenums.A_MOD_SKILL, EffectMiscValues: []int{line, 0}}
	}
	versus := func(aura EffectAuraType, mask int) SpellEffect {
		return SpellEffect{EffectAura: aura, EffectMiscValues: []int{mask, 0}}
	}
	d := NewDBC()
	d.SpellEffects[fistSpell] = map[int]SpellEffect{0: skill(fistLine)}
	d.SpellEffects[fistAndArmorSpell] = map[int]SpellEffect{0: skill(fistLine), 1: {EffectAura: dbcenums.A_MOD_RESISTANCE}}
	d.SpellEffects[undeadAttackPowerSpell] = map[int]SpellEffect{
		0: versus(dbcenums.A_MOD_MELEE_ATTACK_POWER_VERSUS, undeadMask),
		1: versus(dbcenums.A_MOD_RANGED_ATTACK_POWER_VERSUS, undeadMask),
	}
	d.SpellEffects[undeadSpellDamageSpell] = map[int]SpellEffect{0: versus(dbcenums.A_MOD_FLAT_SPELL_DAMAGE_VERSUS, undeadMask)}
	d.SpellEffects[demonAndUndeadSpell] = map[int]SpellEffect{0: versus(dbcenums.A_MOD_MELEE_ATTACK_POWER_VERSUS, demonAndUndeadMask)}

	for _, tc := range []struct {
		name  string
		stats []int
		spell int
		stays bool
	}{
		{"the stat and the spell on the same skill", []int{ITEM_MOD_FIST_WEAPONS_SKILL}, fistSpell, false},
		{"the spell with no weapon skill stat", []int{ITEM_MOD_STAMINA}, fistSpell, true},
		{"the stat on another skill", []int{ITEM_MOD_DAGGERS_SKILL}, fistSpell, true},
		{"a spell that does more than raise the skill", []int{ITEM_MOD_FIST_WEAPONS_SKILL}, fistAndArmorSpell, true},
		{"attack power against the stat's creature type", []int{ITEM_MOD_ATTACK_POWER_VS_UNDEAD}, undeadAttackPowerSpell, false},
		{"spell damage against the stat's creature type", []int{ITEM_MOD_SPELL_DAMAGE_VS_UNDEAD}, undeadSpellDamageSpell, false},
		{"attack power against another creature type", []int{ITEM_MOD_ATTACK_POWER_VS_DEMON}, undeadAttackPowerSpell, true},
		{"spell damage where the stat gives attack power", []int{ITEM_MOD_ATTACK_POWER_VS_UNDEAD}, undeadSpellDamageSpell, true},
		{"a spell against more creature types than the stats", []int{ITEM_MOD_ATTACK_POWER_VS_UNDEAD}, demonAndUndeadSpell, true},
		{"a spell against every creature type the stats state", []int{ITEM_MOD_ATTACK_POWER_VS_DEMON, ITEM_MOD_ATTACK_POWER_VS_UNDEAD}, demonAndUndeadSpell, false},
	} {
		const itemID = 10
		d.Items[itemID] = Item{Id: itemID, BonusStat: tc.stats}
		d.ItemEffectsByParentID[itemID] = []ItemEffect{{SpellID: tc.spell, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: itemID}}
		d.dropRestatedItemStats()
		if stays := len(d.ItemEffectsByParentID[itemID]) == 1; stays != tc.stays {
			t.Errorf("%s: the equip spell stays %v, want %v", tc.name, stays, tc.stays)
		}
	}

	// A rare ring at item level 60 whose stats state 78 attack power against Undead.
	const ringID, ringSpell = 11, 6
	d.RandomPropertiesByIlvl[60] = RandomPropAllocationMap{proto.ItemQuality_ItemQualityRare: {10, 10, 10, 10, 10}}
	d.Items[ringID] = Item{Id: ringID, ItemClass: ITEM_CLASS_ARMOR, InventoryType: INVTYPE_FINGER, ItemLevel: 60, OverallQuality: RARE,
		BonusStat: []int{ITEM_MOD_ATTACK_POWER_VS_UNDEAD}, StatAlloc: []float64{78000}}
	for _, tc := range []struct {
		name       string
		basePoints float64
		panics     bool
	}{
		{"the spell at the stat's value", 78, false},
		{"the spell at another value", 77, true},
	} {
		d.SpellEffects[ringSpell] = map[int]SpellEffect{
			0: {EffectAura: dbcenums.A_MOD_MELEE_ATTACK_POWER_VERSUS, EffectMiscValues: []int{undeadMask, 0}, EffectBasePoints: tc.basePoints},
			1: {EffectAura: dbcenums.A_MOD_RANGED_ATTACK_POWER_VERSUS, EffectMiscValues: []int{undeadMask, 0}, EffectBasePoints: tc.basePoints},
		}
		d.ItemEffectsByParentID[ringID] = []ItemEffect{{SpellID: ringSpell, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: ringID}}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			d.dropRestatedItemStats()
			return false
		}()
		if panicked != tc.panics {
			t.Errorf("%s: the build stops %v, want %v", tc.name, panicked, tc.panics)
		}
		if !tc.panics && len(d.ItemEffectsByParentID[ringID]) != 0 {
			t.Errorf("%s: the equip spell stays, want it dropped", tc.name)
		}
	}
}

// An equip spell raising only weapon skills the item's stats do not state leaves the item and becomes its
// weapon skill at the spell's base points.
func TestEquipSpellRaisingOnlyWeaponSkillsFoldsIntoTheItem(t *testing.T) {
	const fistLine, daggerLine, defenseLine, feralLine = 162, 173, 95, 3014
	const fistSpell, fistAndDaggerSpell, fistAndArmorSpell, defenseSpell, feralSpell = 1, 2, 3, 4, 5
	const points = 3
	skill := func(line int) SpellEffect {
		return SpellEffect{EffectAura: dbcenums.A_MOD_SKILL, EffectMiscValues: []int{line, 0}, EffectBasePoints: points}
	}
	fist := &proto.WeaponSkillValue{Skill: proto.WeaponSkill_WeaponSkillFistWeapons, Value: points}
	dagger := &proto.WeaponSkillValue{Skill: proto.WeaponSkill_WeaponSkillDaggers, Value: points}
	d := NewDBC()
	d.SpellEffects[fistSpell] = map[int]SpellEffect{0: skill(fistLine)}
	d.SpellEffects[fistAndDaggerSpell] = map[int]SpellEffect{1: skill(daggerLine), 0: skill(fistLine)}
	d.SpellEffects[fistAndArmorSpell] = map[int]SpellEffect{0: skill(fistLine), 1: {EffectAura: dbcenums.A_MOD_RESISTANCE}}
	d.SpellEffects[defenseSpell] = map[int]SpellEffect{0: skill(defenseLine)}
	d.SpellEffects[feralSpell] = map[int]SpellEffect{0: skill(feralLine)}

	for _, tc := range []struct {
		name    string
		stats   []int
		spell   int
		trigger int
		want    []*proto.WeaponSkillValue
	}{
		{"two weapon skills", nil, fistAndDaggerSpell, ITEM_SPELLTRIGGER_ON_EQUIP, []*proto.WeaponSkillValue{fist, dagger}},
		{"a weapon skill the stats do not state, beside another they state", []int{ITEM_MOD_DAGGERS_SKILL}, fistSpell, ITEM_SPELLTRIGGER_ON_EQUIP, []*proto.WeaponSkillValue{fist}},
		{"a weapon skill the stats state", []int{ITEM_MOD_FIST_WEAPONS_SKILL}, fistSpell, ITEM_SPELLTRIGGER_ON_EQUIP, nil},
		{"a spell that does more than raise the skill", nil, fistAndArmorSpell, ITEM_SPELLTRIGGER_ON_EQUIP, nil},
		{"the Defense line", nil, defenseSpell, ITEM_SPELLTRIGGER_ON_EQUIP, nil},
		{"the Feral Combat line", nil, feralSpell, ITEM_SPELLTRIGGER_ON_EQUIP, nil},
		{"an on-use spell", nil, fistSpell, ITEM_SPELLTRIGGER_ON_USE, nil},
	} {
		const itemID = 10
		d.Items[itemID] = Item{Id: itemID, BonusStat: tc.stats}
		d.ItemEffectsByParentID[itemID] = []ItemEffect{{SpellID: tc.spell, TriggerType: tc.trigger, ParentItemID: itemID}}
		d.foldEquipWeaponSkills()
		if stays := len(d.ItemEffectsByParentID[itemID]) == 1; stays != (tc.want == nil) {
			t.Errorf("%s: the equip spell stays %v, want %v", tc.name, stays, tc.want == nil)
		}
		if got := d.Items[itemID].EquipWeaponSkills; !slices.EqualFunc(got, tc.want, protoEqual) {
			t.Errorf("%s: the item's folded weapon skills are %v, want %v", tc.name, got, tc.want)
		}
	}

	// The folded skill reaches the weapon skills the item's database entry carries.
	const foldedID = 11
	d.Items[foldedID] = Item{Id: foldedID}
	d.ItemEffectsByParentID[foldedID] = []ItemEffect{{SpellID: fistSpell, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: foldedID}}
	d.foldEquipWeaponSkills()
	item := d.Items[foldedID]
	if got := item.GetWeaponSkills(item.ItemLevel); !slices.EqualFunc(got, []*proto.WeaponSkillValue{fist}, protoEqual) {
		t.Errorf("the database entry's weapon skills are %v, want %v", got, fist)
	}
}

// An equip spell that grants only stats against creature types leaves the item's effects for its mob type
// stats, at the amounts the spell states. An equip spell with no stats and no such bonus stays an effect.
func TestEquipSpellGrantingOnlyVersusStatsFoldsIntoMobTypeStats(t *testing.T) {
	once.Do(func() {})
	previous := dbcInstance
	dbcInstance = NewDBC()
	t.Cleanup(func() { dbcInstance = previous })
	const sealOfTheDawn, runeOfTheDawn, lessThreat = 23930, 24198, 1298501
	seal, rune := spelldata.MustFind(sealOfTheDawn), spelldata.MustFind(runeOfTheDawn)
	undead := []proto.MobType{proto.MobType_MobTypeUndead}
	for _, tc := range []struct {
		name    string
		spellID int
		want    []*proto.MobTypeStats
	}{
		{"Seal of the Dawn's attack power", sealOfTheDawn, []*proto.MobTypeStats{{MobTypes: undead, UnitStats: stats.Stats{
			stats.AttackPower:       seal.EffectN(1).Average(),
			stats.RangedAttackPower: seal.EffectN(2).Average(),
		}.ToUnitStatsProto()}}},
		{"Rune of the Dawn's spell damage", runeOfTheDawn, []*proto.MobTypeStats{{MobTypes: undead, UnitStats: stats.Stats{
			stats.SpellDamage: rune.EffectN(1).Average(),
		}.ToUnitStatsProto()}}},
		{"a threat reduction", lessThreat, nil},
	} {
		const itemID = 10
		dbcInstance.ItemEffectsByParentID[itemID] = []ItemEffect{{SpellID: tc.spellID, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: itemID}}
		parsed := &proto.UIItem{Id: itemID, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
		effects := MergeItemEffectsForAllStates(parsed)
		if folds := len(effects) == 0; folds != (tc.want != nil) {
			t.Errorf("%s: the equip spell leaves the item's effects %v, want %v", tc.name, folds, tc.want != nil)
		}
		if got := parsed.ScalingOptions[0].MobTypeStats; !slices.EqualFunc(got, tc.want, func(a, b *proto.MobTypeStats) bool { return googleProto.Equal(a, b) }) {
			t.Errorf("%s: the item's mob type stats are %v, want %v", tc.name, got, tc.want)
		}
		if got := parsed.ScalingOptions[0].Stats; len(got) != 0 {
			t.Errorf("%s: the item's stats are %v, want none", tc.name, got)
		}
	}
}

// An equip spell raising main stats in an area group leaves the item's effects for the area stats of that
// group: one main stat by its misc value, all five for a misc value of -1.
func TestEquipSpellRaisingMainStatsInAnAreaFoldsIntoAreaStats(t *testing.T) {
	once.Do(func() {})
	previous := dbcInstance
	dbcInstance = NewDBC()
	t.Cleanup(func() { dbcInstance = previous })
	const spellID, itemID, mountainous, points = 1, 10, 9165, 6
	for _, tc := range []struct {
		name string
		misc int
		want map[int32]float64
	}{
		{"Strength", 0, map[int32]float64{int32(proto.Stat_StatStrength): points}},
		{"every main stat", -1, map[int32]float64{int32(proto.Stat_StatStrength): points, int32(proto.Stat_StatAgility): points,
			int32(proto.Stat_StatStamina): points, int32(proto.Stat_StatIntellect): points, int32(proto.Stat_StatSpirit): points}},
	} {
		dbcInstance.SpellEffects[spellID] = map[int]SpellEffect{0: {SpellID: spellID, EffectType: dbcenums.E_APPLY_AURA,
			EffectAura: dbcenums.A_MOD_STAT, EffectMiscValues: []int{tc.misc, 0}, EffectBasePoints: points}}
		dbcInstance.Spells[spellID] = Spell{ID: spellID, RequiredAreasID: mountainous}
		dbcInstance.indexSpellEffects()
		dbcInstance.ItemEffectsByParentID[itemID] = []ItemEffect{{SpellID: spellID, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: itemID}}
		parsed := &proto.UIItem{Id: itemID, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
		if effects := MergeItemEffectsForAllStates(parsed); len(effects) != 0 {
			t.Errorf("%s: the equip spell stays among the item's effects", tc.name)
		}
		opts := parsed.ScalingOptions[0]
		if len(opts.Stats) != 0 {
			t.Errorf("%s: the item's stats are %v, want none", tc.name, opts.Stats)
		}
		want := []*proto.AreaStats{{AreaType: spelldata.AreaTypeOfGroup(mountainous), UnitStats: stats.FromProtoMap(tc.want).ToUnitStatsProto()}}
		if !slices.EqualFunc(opts.AreaStats, want, func(a, b *proto.AreaStats) bool { return googleProto.Equal(a, b) }) {
			t.Errorf("%s: the item's area stats are %v, want %v", tc.name, opts.AreaStats, want)
		}
	}
}

// Legguards of Bitter Cold (278611): Bitter Cold (1308511) puts 1% crit on all three channels into the Snowy entry.
func TestEquipSpellRaisingCritInAnAreaFoldsIntoAreaStats(t *testing.T) {
	once.Do(func() {})
	previous := dbcInstance
	dbcInstance = NewDBC()
	t.Cleanup(func() { dbcInstance = previous })
	const bitterCold, legguards = 1308511, 278611
	row := spelldata.MustFind(bitterCold)
	crit := row.EffectN(1)
	dbcInstance.SpellEffects[bitterCold] = map[int]SpellEffect{0: {SpellID: bitterCold, EffectType: crit.Type, EffectAura: crit.Aura,
		EffectMiscValues: []int{0, 0}, EffectBasePoints: crit.BasePoints}}
	dbcInstance.Spells[bitterCold] = Spell{ID: bitterCold, RequiredAreasID: int32(row.RequiredAreas)}
	dbcInstance.indexSpellEffects()
	dbcInstance.ItemEffectsByParentID[legguards] = []ItemEffect{{SpellID: bitterCold, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: legguards}}
	parsed := &proto.UIItem{Id: legguards, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
	if effects := MergeItemEffectsForAllStates(parsed); len(effects) != 0 {
		t.Errorf("Bitter Cold stays among the item's effects")
	}
	if len(parsed.PseudoStats) != 0 {
		t.Errorf("the item's own pseudo stats are %v, want none", parsed.PseudoStats)
	}
	opts := parsed.ScalingOptions[0]
	if len(opts.AreaStats) != 1 || opts.AreaStats[0].AreaType != proto.AreaType_AreaTypeSnowy {
		t.Fatalf("the item's area stats are %v, want one Snowy entry", opts.AreaStats)
	}
	got := opts.AreaStats[0].UnitStats.GetPseudoStats()
	for _, pseudoStat := range []proto.PseudoStat{proto.PseudoStat_PseudoStatMeleeCritPercent, proto.PseudoStat_PseudoStatRangedCritPercent, proto.PseudoStat_PseudoStatSpellCritPercent} {
		if value := stats.PseudoStatValue(got, pseudoStat); value != crit.Average() {
			t.Errorf("the Snowy entry states %s %v, want %v", pseudoStat, value, crit.Average())
		}
	}
}

// An equip spell stating a pseudo stat the area stats cannot hold, here attack speed, stops the run.
func TestEquipSpellRaisingSpeedInAnAreaStops(t *testing.T) {
	once.Do(func() {})
	previous := dbcInstance
	dbcInstance = NewDBC()
	t.Cleanup(func() { dbcInstance = previous })
	const spellID, itemID, mountainous = 1, 10, 9165
	dbcInstance.SpellEffects[spellID] = map[int]SpellEffect{0: {SpellID: spellID, EffectType: dbcenums.E_APPLY_AURA,
		EffectAura: dbcenums.A_MOD_ATTACKSPEED, EffectMiscValues: []int{0, 0}, EffectBasePoints: 5}}
	dbcInstance.Spells[spellID] = Spell{ID: spellID, RequiredAreasID: mountainous}
	dbcInstance.indexSpellEffects()
	dbcInstance.ItemEffectsByParentID[itemID] = []ItemEffect{{SpellID: spellID, TriggerType: ITEM_SPELLTRIGGER_ON_EQUIP, ParentItemID: itemID}}
	parsed := &proto.UIItem{Id: itemID, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
	defer func() {
		if r, _ := recover().(string); !strings.Contains(r, "item 10: equip spell 1 states PseudoStatMeleeHastePercent") {
			t.Errorf("the run stops with %q, want the item, the spell and the pseudo stat named", r)
		}
	}()
	MergeItemEffectsForAllStates(parsed)
}

func protoEqual(a, b *proto.WeaponSkillValue) bool {
	return googleProto.Equal(a, b)
}
