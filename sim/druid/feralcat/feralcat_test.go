package feralcat

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	goproto "google.golang.org/protobuf/proto"
)

func init() {
	RegisterFeralCatDruid()
	common.RegisterAllEffects()
}

func TestFeralCat(t *testing.T) {
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{{
		Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
		GearSet:     core.GetGearSet("../../../ui/specs/druid/feralcat/gear_sets", "cat"),
		Talents:     DefaultTalents,
		SpecOptions: core.SpecOptionsCombo{Label: "Standard", SpecOptions: DefaultSpecOptions},
		OtherSpecOptions: []core.SpecOptionsCombo{
			{Label: "BleedAssumed", SpecOptions: &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{
				Options: &proto.FeralCatDruid_Options{AssumeBleedActive: true},
			}}},
			{Label: "PrepullClearcasting", SpecOptions: &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{
				Options: &proto.FeralCatDruid_Options{PrepullClearcasting: true},
			}}},
		},
		OtherTalentSets: []core.TalentsCombo{
			{Label: "Hybrid", Talents: HybridTalents},
		},
		Rotation:    core.GetAplRotation("../../../ui/specs/druid/feralcat/apls", "adaptive"),
		Consumables: &proto.ConsumesSpec{},
		ItemFilter: core.ItemFilter{
			ArmorType: proto.ArmorType_ArmorTypeLeather,
			WeaponTypes: []proto.WeaponType{
				proto.WeaponType_WeaponTypeDagger, proto.WeaponType_WeaponTypeFist,
				proto.WeaponType_WeaponTypeMace, proto.WeaponType_WeaponTypeStaff,
			},
			RangedWeaponTypes: []proto.RangedWeaponType{proto.RangedWeaponType_RangedWeaponTypeIdol},
		},
	}}))
}
func BenchmarkSimulate(b *testing.B) {
	rsr := &proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(
			&proto.Player{
				Class:         proto.Class_ClassDruid,
				Race:          proto.Race_RaceNightElf,
				TalentsString: DefaultTalents,
				Equipment:     core.GetGearSet("../../../ui/specs/druid/feralcat/gear_sets", "cat").GearSet,
				Consumables:   DefaultConsumables,
				Spec:          DefaultSpecOptions,
				Rotation:      core.GetAplRotation("../../../ui/specs/druid/feralcat/apls", "adaptive").Rotation,
			},
			nil, nil, nil,
		),
		Encounter: &proto.Encounter{
			Duration: 300,
			Targets:  []*proto.Target{core.NewDefaultTarget()},
		},
		SimOptions: core.AverageDefaultSimTestOptions,
	}

	core.RaidBenchmark(b, rsr)
}

// The cat UI's Cat and Hybrid presets (presets.ts CatTalents and HybridTalents).
const DefaultTalents = "050021-53200032123012125001-055"
const HybridTalents = "050012-50230302123110125011-055"

var DefaultSpecOptions = &proto.Player_FeralCatDruid{
	FeralCatDruid: &proto.FeralCatDruid{
		Options: &proto.FeralCatDruid_Options{},
	},
}

var DefaultConsumables = &proto.ConsumesSpec{
	ResourcePotId: 13444,                 // Major Mana Potion
	ElixirIds:     []int32{13452, 13447}, // Elixir of the Mongoose, Elixir of the Sages
	FoodId:        250072,                // Swiftstrike Steak
	MhImbueId:     12643,                 // Dense Weightstone
	ConjuredId:    7676,                  // Thistle Tea
	// Goblin Sapper Charge, Scroll of Strength IV
	ExtraIds: []int32{10646, 10310},
}

func TestAvailableThistleTeaRequiresSelection(t *testing.T) {
	if !core.WITH_DB {
		t.Skip("requires the committed game database")
	}
	for _, selected := range []int32{0, 7676} {
		t.Run(fmt.Sprintf("selected=%d", selected), func(t *testing.T) {
			consumables := goproto.Clone(DefaultConsumables).(*proto.ConsumesSpec)
			consumables.ConjuredId = selected
			consumables.ConjuredItems = []int32{7676}
			request := &proto.RaidSimRequest{
				Raid: core.SinglePlayerRaidProto(&proto.Player{
					Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
					TalentsString: DefaultTalents, Spec: DefaultSpecOptions, Consumables: consumables,
					Equipment: core.GetGearSet("../../../ui/specs/druid/feralcat/gear_sets", "cat").GearSet,
					Rotation:  core.GetAplRotation("../../../ui/specs/druid/feralcat/apls", "adaptive").Rotation,
				}, nil, nil, nil),
				Encounter:  &proto.Encounter{Duration: 180, Targets: []*proto.Target{core.NewDefaultTarget()}},
				SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 101, IsTest: true},
			}
			result := core.RunRaidSim(request)
			if result.Error != nil {
				t.Fatal(result.Error.Message)
			}
			casts := int32(0)
			for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
				if action.Id.GetItemId() == 7676 {
					for _, target := range action.Targets {
						casts += target.Casts
					}
				}
			}
			t.Logf("default selected=%d available=[7676] Tea casts=%d", selected, casts)
			if selected == 0 && casts != 0 {
				t.Fatalf("unselected Tea casts = %d, want 0", casts)
			}
			if selected == 7676 && casts == 0 {
				t.Fatal("selected Tea was never used")
			}
		})
	}
}

func newFormScenario(t *testing.T) (*core.Simulation, *FeralDruid) {
	t.Helper()
	if !core.WITH_DB {
		t.Skip("requires the committed game database")
	}
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand].Id = 1613
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1, Iterations: 1},
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name: "Cat", Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
			Spec: DefaultSpecOptions, Equipment: &proto.EquipmentSpec{Items: items},
			Consumables: &proto.ConsumesSpec{}, Buffs: &proto.IndividualBuffs{}, Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, nil, nil),
		Encounter: &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 60},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*FeralDruid)
}

func fillFormScenarioResources(sim *core.Simulation, cat *FeralDruid) {
	cat.AddEnergy(sim, cat.MaximumEnergy(), cat.NewEnergyMetrics(core.ActionID{SpellID: 1}))
	cat.AddMana(sim, cat.MaxMana(), cat.NewManaMetrics(core.ActionID{SpellID: 1}))
	cat.AddRage(sim, cat.MaximumRage(), cat.NewRageMetrics(core.ActionID{SpellID: 1}))
}

func TestFeralFormsUseFeralSkillAndRestoreEquippedSkill(t *testing.T) {
	sim, cat := newFormScenario(t)
	cat.ClearForm(sim)
	cat.PseudoStats.WeaponSkills[proto.WeaponSkill_WeaponSkillStaves] = -20
	cat.SetFeralCombat(false)
	table := cat.AttackTables[cat.CurrentTarget.UnitIndex]
	if got := table.MH.BaseMissChance; got != 0.09 {
		t.Fatalf("humanoid staff miss = %v, want 0.09", got)
	}

	fillFormScenarioResources(sim, cat)
	if !cat.CatForm.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Cat Form did not cast")
	}
	if got := table.MH.BaseMissChance; got != 0.05 {
		t.Fatalf("Cat Form miss = %v, want 0.05", got)
	}

	cat.ClearForm(sim)
	sim.CurrentTime += 2 * time.Second
	fillFormScenarioResources(sim, cat)
	if !cat.BearForm.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Bear Form did not cast")
	}
	if got := table.MH.BaseMissChance; got != 0.05 {
		t.Fatalf("Bear Form miss = %v, want 0.05", got)
	}

	cat.ClearForm(sim)
	if got := table.MH.BaseMissChance; got != 0.09 {
		t.Fatalf("restored humanoid staff miss = %v, want 0.09", got)
	}
}

func TestFeralAttackPowerConvertsOneForOneOnlyInFeralForms(t *testing.T) {
	// Given a cat with 77 Feral Attack Power added after initialization.
	sim, cat := newFormScenario(t)
	catAP := cat.GetStat(stats.AttackPower)
	cat.AddStatDynamic(sim, stats.FeralAttackPower, 77)

	// When the druid moves through Cat, humanoid, Bear, and humanoid forms.
	if got := cat.GetStat(stats.AttackPower) - catAP; got != 77 {
		t.Errorf("Cat Form gained %v attack power, want 77", got)
	}
	cat.ClearForm(sim)
	humanoidAP := cat.GetStat(stats.AttackPower)
	cat.AddStatDynamic(sim, stats.FeralAttackPower, -77)
	if got := cat.GetStat(stats.AttackPower); got != humanoidAP {
		t.Errorf("removing Feral Attack Power in humanoid form changed attack power from %v to %v", humanoidAP, got)
	}
	cat.AddStatDynamic(sim, stats.FeralAttackPower, 77)
	fillFormScenarioResources(sim, cat)
	if !cat.BearForm.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Bear Form did not cast")
	}
	bearAP := cat.GetStat(stats.AttackPower)
	cat.AddStatDynamic(sim, stats.FeralAttackPower, -77)
	if got := bearAP - cat.GetStat(stats.AttackPower); got != 77 {
		t.Errorf("Bear Form gained %v attack power, want 77", got)
	}
	cat.AddStatDynamic(sim, stats.FeralAttackPower, 77)
	cat.ClearForm(sim)

	// Then the form-only dependency is removed again on exit.
	secondHumanoidAP := cat.GetStat(stats.AttackPower)
	cat.AddStatDynamic(sim, stats.FeralAttackPower, -77)
	if got := cat.GetStat(stats.AttackPower); got != secondHumanoidAP {
		t.Errorf("removing Feral Attack Power after Bear changed humanoid attack power from %v to %v", secondHumanoidAP, got)
	}
}

// Cat Form adds 15 attack power per point of the stat-less staff's table DPS (EV-0259), and none outside the form.
func TestCatFormTakesFifteenAttackPowerPerWeaponDPS(t *testing.T) {
	sim, staff := newFormScenario(t)
	_, bare := newCatWearing(t, "", nil, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 0})
	if !staff.CatFormAura.IsActive() || !bare.CatFormAura.IsActive() {
		t.Fatal("both cats should start in Cat Form")
	}
	if got, want := staff.GetStat(stats.AttackPower)-bare.GetStat(stats.AttackPower), 15*float64(staff.GetMHWeapon().UnroundedDPS); math.Abs(got-want) > 1e-3 {
		t.Errorf("in Cat Form the staff adds %.3f attack power, want %.3f", got, want)
	}
	staff.ClearForm(sim)
	bare.ClearForm(sim)
	if got := staff.GetStat(stats.AttackPower) - bare.GetStat(stats.AttackPower); got != 0 {
		t.Errorf("out of Cat Form the staff adds %.3f attack power, want 0", got)
	}
}

// Swapping the staff for Harpy Skinner 5279 in Cat Form reads what a cat that wore Harpy Skinner throughout reads.
func TestCatFormWeaponAttackPowerFollowsAMainHandSwap(t *testing.T) {
	player := catPlayer("Cat", "", nil, nil)
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand].Id = 5279
	player.EnableItemSwap, player.ItemSwap = true, &proto.ItemSwap{Items: items}
	sim, swapped := newCatAgainst(t, player, 1)
	_, harpy := newCatWearing(t, "", nil, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 5279})

	swapped.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	if got := swapped.Equipment[proto.ItemSlot_ItemSlotMainHand].ID; got != 5279 {
		t.Fatalf("main hand %d after the swap, want 5279", got)
	}
	if got, want := swapped.GetStat(stats.AttackPower), harpy.GetStat(stats.AttackPower); math.Abs(got-want) > 1e-3 {
		t.Errorf("after the swap Cat Form has %.3f attack power, want %.3f as with Harpy Skinner worn", got, want)
	}

	// Leaving Cat Form takes the swapped weapon's attack power with it.
	swapped.ClearForm(sim)
	harpy.ClearForm(sim)
	if got, want := swapped.GetStat(stats.AttackPower), harpy.GetStat(stats.AttackPower); math.Abs(got-want) > 1e-3 {
		t.Errorf("out of Cat Form after the swap the druid has %.3f attack power, want %.3f", got, want)
	}

	// The next iteration starts on the staff again.
	_, staff := newFormScenario(t)
	sim.Cleanup()
	sim.Reset()
	if got, want := swapped.GetStat(stats.AttackPower), staff.GetStat(stats.AttackPower); math.Abs(got-want) > 1e-3 {
		t.Errorf("after a reset Cat Form has %.3f attack power, want %.3f as with the staff", got, want)
	}
}

// Stat weights raise Main Hand DPS through bonus stats, which Cat Form takes at 15 attack power a point too (EV-0259).
func TestCatFormTakesBonusMainHandDPSAsAttackPower(t *testing.T) {
	player := catPlayer("Cat", "", nil, nil)
	pseudo := make([]float64, len(proto.PseudoStat_name))
	pseudo[proto.PseudoStat_PseudoStatMainHandDps] = 10
	player.BonusStats = &proto.UnitStats{PseudoStats: pseudo}
	_, bonus := newCatAgainst(t, player, 1)
	_, plain := newFormScenario(t)
	if got := bonus.GetStat(stats.AttackPower) - plain.GetStat(stats.AttackPower); math.Abs(got-150) > 1e-3 {
		t.Errorf("10 bonus Main Hand DPS adds %.3f attack power in Cat Form, want 150", got)
	}
}

func TestDashSpeedExpiresAfterItsDuration(t *testing.T) {
	sim, cat := newFormScenario(t)
	wantExpires := sim.CurrentTime + time.Duration(spelldata.MustFind(cat.Dash.SpellID).DurationMs)*time.Millisecond
	before := cat.GetMovementSpeed()
	if !cat.Dash.Cast(sim, cat.CurrentTarget) {
		t.Fatal("Dash did not cast in Cat Form")
	}
	if got, want := cat.GetMovementSpeed(), before*1.6; math.Abs(got-want) > 1e-9 {
		t.Fatalf("Dash movement speed = %g, want %g", got, want)
	}
	for cat.DashAura.IsActive() {
		if sim.Step() {
			t.Fatal("simulation ended before Dash expired")
		}
	}
	if sim.CurrentTime != wantExpires {
		t.Fatalf("Dash expired at %s, want %s from its row", sim.CurrentTime, wantExpires)
	}
	if got := cat.GetMovementSpeed(); math.Abs(got-before) > 1e-9 {
		t.Fatalf("movement after Dash = %g, want %g", got, before)
	}
	t.Logf("Dash speed %g -> %g -> %g; expired at %s", before, before*1.6, cat.GetMovementSpeed(), sim.CurrentTime)
}
