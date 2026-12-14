package stats

import (
	"testing"
)

func TestStatDependencies(t *testing.T) {
	baseStat := Stats{
		Stamina:   1,
		Intellect: 1,
		Agility:   2,
		Spirit:    1,
	}

	sdm := NewStatDependencyManager()

	sdm.MultiplyStat(Intellect, 2)
	sdm.AddStatDependency(Stamina, Intellect, 1)
	sdm.MultiplyStat(Stamina, 2)
	sdm.AddStatDependency(Agility, Stamina, 1)

	dep1 := sdm.NewDynamicMultiplyStat(Agility, 2)
	dep2 := sdm.NewDynamicMultiplyStat(Spirit, 3)
	dep3 := sdm.NewDynamicStatDependency(Agility, Spirit, 0.75)

	sdm.FinalizeStatDeps()

	result := sdm.ApplyStatDependencies(baseStat)
	expectedResult := Stats{
		Stamina:   6,
		Intellect: 14,
		Agility:   2,
		Spirit:    1,
	}
	if !result.Equals(expectedResult) {
		t.Fatalf("Stats do not match:\nActual: %s\nExpected: %s", result, expectedResult)
	}

	sdm.EnableDynamicStatDep(dep1)
	result2 := sdm.ApplyStatDependencies(baseStat)
	expectedResult2 := Stats{
		Stamina:   10,
		Intellect: 22,
		Agility:   4,
		Spirit:    1,
	}
	if !result2.Equals(expectedResult2) {
		t.Fatalf("Updated stats do not match:\nActual: %s\nExpected: %s", result2, expectedResult2)
	}

	sdm.EnableDynamicStatDep(dep2)
	result3 := sdm.ApplyStatDependencies(baseStat)
	expectedResult3 := Stats{
		Stamina:   10,
		Intellect: 22,
		Agility:   4,
		Spirit:    3,
	}
	if !result3.Equals(expectedResult3) {
		t.Fatalf("Updated stats do not match:\nActual: %s\nExpected: %s", result3, expectedResult3)
	}

	sdm.DisableDynamicStatDep(dep2)
	result4 := sdm.ApplyStatDependencies(baseStat)
	if !result4.Equals(expectedResult2) {
		t.Fatalf("Updated stats do not match:\nActual: %s\nExpected: %s", result4, expectedResult2)
	}

	sdm.EnableDynamicStatDep(dep3)
	result5 := sdm.ApplyStatDependencies(baseStat)
	expectedResult5 := Stats{
		Stamina:   10,
		Intellect: 22,
		Agility:   4,
		Spirit:    4,
	}
	if !result5.Equals(expectedResult5) {
		t.Fatalf("Updated stats do not match:\nActual: %s\nExpected: %s", result5, expectedResult5)
	}

	sdm.DisableDynamicStatDep(dep3)
	result6 := sdm.ApplyStatDependencies(baseStat)
	if !result6.Equals(expectedResult2) {
		t.Fatalf("Updated stats do not match:\nActual: %s\nExpected: %s", result6, expectedResult2)
	}
}

func TestFlooredStatDepInPlace(t *testing.T) {
	sdm := NewStatDependencyManager()
	sdm.AddFlooredStatDependency(DefenseRating, ReducedCritTakenPercent, 2.5, 0.1)
	sdm.FinalizeStatDeps()

	baseStat := Stats{DefenseRating: 9}
	expectedResult := Stats{DefenseRating: 9, ReducedCritTakenPercent: 7.5 * 0.1}

	result := sdm.ApplyStatDependencies(baseStat)
	if !result.Equals(expectedResult) {
		t.Fatalf("Stats do not match:\nActual: %s\nExpected: %s", result, expectedResult)
	}

	inPlace := baseStat
	sdm.ApplyStatDependenciesInPlace(&inPlace)
	if !inPlace.Equals(expectedResult) {
		t.Fatalf("In-place stats do not match:\nActual: %s\nExpected: %s", inPlace, expectedResult)
	}
}

func TestMultipleStatDep(t *testing.T) {
	sdm := NewStatDependencyManager()

	baseStat := Stats{
		Intellect:   100,
		SpellDamage: 100,
	}

	sdm.AddStatDependency(Intellect, SpellDamage, 0.2)
	sdm.AddStatDependency(Intellect, SpellDamage, 0.2)
	sdm.MultiplyStat(Intellect, 1.2)
	sdm.FinalizeStatDeps()
	result := sdm.ApplyStatDependencies(baseStat)

	expectedResult := Stats{
		Intellect:   100 * 1.2,
		SpellDamage: 100 + (100*1.2)*(0.2+0.2),
	}

	if !result.Equals(expectedResult) {
		t.Fatalf("Stats do not match:\nActual: %s\nExpected: %s", result, expectedResult)
	}
}

// The doubling scales the 200 armor and adds the 100 ArmorNoMods after it, whichever was registered
// first, and a dependency reading armor counts all of it.
func TestUnmultipliedStatDependencyStaysOutOfTheSameStatMultiplier(t *testing.T) {
	for _, unmultipliedFirst := range []bool{true, false} {
		sdm := NewStatDependencyManager()
		if unmultipliedFirst {
			sdm.AddUnmultipliedStatDependency(ArmorNoMods, Armor)
			sdm.MultiplyStat(Armor, 2)
		} else {
			sdm.MultiplyStat(Armor, 2)
			sdm.AddUnmultipliedStatDependency(ArmorNoMods, Armor)
		}
		sdm.AddStatDependency(Armor, AttackPower, 0.1)
		sdm.FinalizeStatDeps()

		got := sdm.ApplyStatDependencies(Stats{Armor: 200, ArmorNoMods: 100})
		if got[Armor] != 500 {
			t.Errorf("ArmorNoMods registered first %v: armor %v, want 200*2+100 = 500", unmultipliedFirst, got[Armor])
		}
		if got[AttackPower] != 50 {
			t.Errorf("ArmorNoMods registered first %v: attack power from armor %v, want 500*0.1 = 50", unmultipliedFirst, got[AttackPower])
		}
	}
}

// The dependencies give a change of stats as they give whole stats.
func TestUnmultipliedStatDependencyAppliesToAChange(t *testing.T) {
	sdm := NewStatDependencyManager()
	sdm.MultiplyStat(Armor, 2)
	sdm.AddUnmultipliedStatDependency(ArmorNoMods, Armor)
	sdm.FinalizeStatDeps()

	if got := sdm.ApplyStatDependencies(Stats{Armor: 300})[Armor]; got != 600 {
		t.Errorf("a change of 300 armor: %v, want 300*2 = 600", got)
	}
	if got := sdm.ApplyStatDependencies(Stats{ArmorNoMods: 100})[Armor]; got != 100 {
		t.Errorf("a change of 100 ArmorNoMods: %v armor, want all 100", got)
	}
}

// A stat resolves after the stats it reads, whichever was added first.
func TestStatDependenciesResolveAfterTheirSources(t *testing.T) {
	sdm := NewStatDependencyManager()
	sdm.AddStatDependency(SpellCritPercent, Mana, 10)
	sdm.AddStatDependency(Intellect, SpellCritPercent, 0.5)
	sdm.FinalizeStatDeps()

	got := sdm.ApplyStatDependencies(Stats{Intellect: 10, Mana: 100})
	if got[SpellCritPercent] != 5 || got[Mana] != 150 {
		t.Errorf("spell crit %v and mana %v, want 10*0.5 = 5 and 100+5*10 = 150", got[SpellCritPercent], got[Mana])
	}
}

func TestStatDependencyCyclePanics(t *testing.T) {
	sdm := NewStatDependencyManager()
	sdm.AddStatDependency(Armor, AttackPower, 0.1)
	sdm.AddStatDependency(AttackPower, Armor, 0.1)
	defer func() {
		if recover() == nil {
			t.Error("a dependency cycle finalized")
		}
	}()
	sdm.FinalizeStatDeps()
}

// An update recomputes the changed stats and the stats that read them, as ApplyStatDependencies would.
func TestUpdateStatsRecomputesTheStatsAChangeReaches(t *testing.T) {
	sdm := NewStatDependencyManager()
	sdm.AddStatDependency(Agility, Armor, 2)
	sdm.AddUnmultipliedStatDependency(ArmorNoMods, Armor)
	sdm.MultiplyStat(Armor, 1.1)
	sdm.AddStatDependency(Armor, AttackPower, 0.1)
	agilityBuff := sdm.NewDynamicMultiplyStat(Agility, 1.15)
	spellDamage := sdm.NewDynamicStatDependency(Intellect, SpellDamage, 0.3)
	sdm.FinalizeStatDeps()

	own := Stats{Agility: 101, ArmorNoMods: 50, Armor: 1000, Intellect: 77}
	total := sdm.ApplyStatDependencies(own)
	sdm.UpdateStats(0, &own, &total)

	check := func(change string, updated StatSet, want StatSet) {
		t.Helper()
		if updated != want {
			t.Errorf("%s updated %b, want %b", change, updated, want)
		}
		if full := sdm.ApplyStatDependencies(own); total != full {
			t.Errorf("%s:\nupdated %s\nfull    %s", change, total, full)
		}
	}
	armorReach := StatSet(1)<<Agility | 1<<Armor | 1<<AttackPower

	own[Agility] += 13
	check("agility", sdm.UpdateStats(1<<Agility, &own, &total), armorReach)

	sdm.EnableDynamicStatDep(agilityBuff)
	check("agility buff", sdm.UpdateStats(0, &own, &total), armorReach)

	sdm.EnableDynamicStatDep(spellDamage)
	check("spell damage from intellect", sdm.UpdateStats(0, &own, &total), 1<<SpellDamage)

	sdm.UpdateDynamicStatDep(spellDamage, 0.5)
	check("a larger share", sdm.UpdateStats(0, &own, &total), 1<<SpellDamage)

	own[Intellect] += 3
	own[ArmorNoMods] += 20
	check("intellect and ArmorNoMods", sdm.UpdateStats(1<<Intellect|1<<ArmorNoMods, &own, &total),
		1<<Intellect|1<<SpellDamage|1<<ArmorNoMods|1<<Armor|1<<AttackPower)
}
