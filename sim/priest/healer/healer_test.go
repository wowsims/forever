package healer

import (
	"fmt"
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/hunter"
	"github.com/wowsims/forever/sim/priest"
)

func init() {
	RegisterHealerPriest()
	hunter.RegisterHunter()
	common.RegisterAllEffects()
}

// Pins the final character stats for each gear preset so the passives stay covered, and the healing
// of the Disc and Holy preset rotations on a raid-healing encounter. The stats rows' empty APL
// rotation and fake prepull (no SkipRotation) make them exercise a full environment reset, the path
// the UI's stats request takes.
func TestHealerPriest(t *testing.T) {
	var generators []core.TestGenerator
	for _, gearSet := range []string{"preraid"} {
		player := core.WithSpec(
			&proto.Player{
				Class:         proto.Class_ClassPriest,
				Race:          proto.Race_RaceDwarf,
				Equipment:     core.GetGearSet("../../../ui/specs/priest/healer/gear_sets", gearSet).GearSet,
				Consumables:   FullConsumes,
				Buffs:         core.FullIndividualBuffs,
				TalentsString: HolyTalents,
				Profession1:   proto.Profession_Tailoring,
				Profession2:   proto.Profession_Enchanting,
				Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
			},
			PlayerOptions,
		)
		generators = append(generators, &core.SingleCharacterStatsTestGenerator{
			Name: gearSet,
			Request: &proto.ComputeStatsRequest{
				Raid: core.SinglePlayerRaidProto(player, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs),
			},
		})
	}
	for _, preset := range []struct{ name, build, talents string }{
		{"Disc", "disc_testing", DiscTalents},
		{"Holy", "holy_testing", HolyTalents},
	} {
		generators = append(generators, &core.SingleDpsTestGenerator{
			Name:    preset.name + "-RaidHealing10",
			Request: raidHealingRequest(preset.build, preset.talents),
		})
	}
	core.RunTestSuite(t, t.Name(), generators)
}

// A lower rank of Renew with no target checks the priest it goes to. With a higher rank up there it cannot be cast, and
// the rotation goes on without it.
func TestLowRankRenewWithoutTargetWaitsForTheHigherRank(t *testing.T) {
	const highestRenew, lowestRenew = 25315, 139
	player := core.WithSpec(&proto.Player{
		Class: proto.Class_ClassPriest, Race: proto.Race_RaceHuman, Equipment: &proto.EquipmentSpec{},
		Rotation: core.APLRotationFromJsonString(fmt.Sprintf(`{"type": "TypeAPL", "priorityList": [
			{"action": {"condition": {"cmp": {"op": "OpLt", "lhs": {"currentTime": {}}, "rhs": {"const": {"val": "1s"}}}}, "castSpell": {"spellId": {"spellId": %d}}}},
			{"action": {"castSpell": {"spellId": {"spellId": %d}}}}
		]}`, highestRenew, lowestRenew)),
	}, PlayerOptions)
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	priest := result.RaidMetrics.Parties[0].Players[0]
	casts := map[int32]int32{}
	for _, action := range priest.Actions {
		for _, target := range action.Targets {
			if target.UnitIndex == priest.UnitIndex {
				casts[action.Id.GetSpellId()] += target.Casts
			}
		}
	}
	if casts[highestRenew] != 1 || casts[lowestRenew] == 0 {
		t.Errorf("the priest cast %v on themselves, want the highest rank once and the lowest after it ran out", casts)
	}
}

// A preset build's rotation, options, consumables and buffs on its encounter, in the pre-raid gear,
// with the Raid healing assignment of a 10-player group: nine target dummies, four in the priest's
// party and five in a second one.
func raidHealingRequest(buildFile string, talents string) *proto.RaidSimRequest {
	build := core.GetTestBuildFromJSON(proto.Class_ClassPriest, "../../../ui/specs/priest/healer/builds", buildFile,
		core.ItemFilter{}, nil, nil)
	player := core.WithSpec(
		&proto.Player{
			Class:                 proto.Class_ClassPriest,
			Race:                  build.Race,
			Equipment:             core.GetGearSet("../../../ui/specs/priest/healer/gear_sets", "preraid").GearSet,
			Consumables:           build.Consumables,
			Buffs:                 build.IndividualBuffs,
			TalentsString:         talents,
			Profession1:           build.Profession1,
			Profession2:           build.Profession2,
			Rotation:              build.Rotation.Rotation,
			HealingModel:          build.HealingModel,
			DistanceFromTarget:    build.StartingDistance,
			ReactionTimeMs:        build.ReactionTimeMs,
			ReactionTimeMaxMs:     build.ReactionTimeMaxMs,
			ChannelClipDelayMs:    build.ChannelClipDelayMs,
			ChannelClipDelayMaxMs: build.ChannelClipDelayMaxMs,
		},
		build.SpecOptions.SpecOptions,
	)
	raid := core.SinglePlayerRaidProto(player, build.PartyBuffs, build.RaidBuffs, build.Debuffs)
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = 9
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  build.Encounter.Encounter,
		SimOptions: core.DefaultSimTestOptions,
	}
}

// The Holy and Disc presets from ui/specs/priest/healer/presets.ts.
var HolyTalents = "00500502103-33505003030121531"
var DiscTalents = "005005031330011531-335020030301"

func healerPlayer(name string, equipment *proto.EquipmentSpec) *proto.Player {
	return core.WithSpec(&proto.Player{
		Name:          name,
		Class:         proto.Class_ClassPriest,
		Race:          proto.Race_RaceDwarf,
		Equipment:     equipment,
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{},
	}, PlayerOptions)
}

// The spell's threat summed over the encounter's active targets.
func threatOf(sim *core.Simulation, spell *core.Spell) float64 {
	var threat float64
	for _, enemy := range sim.Encounter.ActiveTargetUnits {
		threat += spell.SpellMetrics[enemy.UnitIndex].TotalThreat
	}
	return threat
}

// The highest rank of the healer's spell in the class mask.
func lastRankOf(t *testing.T, healer *HealerPriest, mask int64) *core.Spell {
	t.Helper()
	var found *core.Spell
	for _, spell := range healer.Spellbook {
		if spell.ClassSpellMask == mask {
			found = spell
		}
	}
	if found == nil {
		t.Fatalf("the priest has no spell in class mask %d", mask)
	}
	return found
}

// Holy Binding heals the priest for its share of a Flash Heal on another player, with no threat. The
// test sits with the healer spec because only the healer registers Flash Heal.
func TestHolyBindingHealsThePriestForFlashHealOnOthers(t *testing.T) {
	preraidGear := core.GetGearSet("../../../ui/specs/priest/healer/gear_sets", "preraid").GearSet
	share := spelldata.MustFind(1328569).EffectN(1).Percent()
	if share == 0 {
		t.Fatal("Holy Binding's row states no share")
	}
	selfHealID := core.ActionID{SpellID: spelldata.MustFind(1328570).ID}

	raid := core.SinglePlayerRaidProto(healerPlayer("Priest", preraidGear), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Parties[0].Players = append(raid.Parties[0].Players, healerPlayer("Ally", preraidGear))
	sim := core.NewTestSim(raid, core.MakeSingleTargetEncounter(0))
	healer := sim.Raid.Parties[0].Players[0].(*HealerPriest)
	ally := sim.Raid.Parties[0].Players[1].(*HealerPriest)
	if !healer.Talents.HolyBinding {
		t.Fatal("the Holy preset takes no Holy Binding")
	}

	selfHeal := healer.GetSpell(selfHealID)
	if selfHeal == nil {
		t.Fatalf("the priest has no Holy Binding heal %v", selfHealID)
	}
	flashHeal, greaterHeal := lastRankOf(t, healer, priest.PriestSpellFlashHeal), lastRankOf(t, healer, priest.PriestSpellGreaterHeal)

	// Heal threat counts only the health a heal restores, so both players start missing health.
	for _, player := range []*HealerPriest{healer, ally} {
		player.RemoveHealth(sim, player.CurrentHealth()-1)
	}
	// The trigger heals one batch window after the Flash Heal lands.
	heal := func(spell *core.Spell, target *core.Unit) {
		spell.SkipCastAndApplyEffects(sim, target)
		if !core.StepTo(sim, sim.CurrentTime+core.SpellBatchWindow+1) {
			t.Fatal("the sim ended inside the batch window")
		}
		if spell.SpellMetrics[target.UnitIndex].TotalHealing == 0 {
			t.Fatalf("%v on %s healed nothing", spell.ActionID, target.Label)
		}
	}
	selfHealing := func() float64 { return selfHeal.SpellMetrics[healer.UnitIndex].TotalHealing }

	heal(flashHeal, &ally.Unit)
	healed := flashHeal.SpellMetrics[ally.UnitIndex].TotalHealing
	if got, want := selfHealing(), share*healed; !core.WithinToleranceFloat64(want, got, 1e-6) {
		t.Errorf("a Flash Heal of %.2f on the ally healed the priest for %.2f, want the row's share %.2f", healed, got, want)
	}
	if threatOf(sim, flashHeal) == 0 {
		t.Error("Flash Heal on the ally made no threat, so the threat check below proves nothing")
	}
	if got := threatOf(sim, selfHeal); got != 0 {
		t.Errorf("Holy Binding's heal made %.2f threat, want none", got)
	}

	before := selfHealing()
	heal(flashHeal, &healer.Unit)
	heal(greaterHeal, &ally.Unit)
	if got := selfHealing(); got != before {
		t.Errorf("Flash Heal on the priest and Greater Heal on the ally healed the priest for %.2f through Holy Binding, want nothing", got-before)
	}
}

// Party heal targets in EV-0242.
func TestPrayerOfHealingHealsTheWholePartyAndItsPets(t *testing.T) {
	raid := core.SinglePlayerRaidProto(healerPlayer("Priest", &proto.EquipmentSpec{}), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Parties[0].Players = append(raid.Parties[0].Players, healerPlayer("First Ally", &proto.EquipmentSpec{}), healerPlayer("Second Ally", &proto.EquipmentSpec{}),
		healerPlayer("Third Ally", &proto.EquipmentSpec{}), &proto.Player{
			Name:      "Hunter",
			Class:     proto.Class_ClassHunter,
			Race:      proto.Race_RaceDwarf,
			Equipment: &proto.EquipmentSpec{},
			Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
				ClassOptions: &proto.HunterOptions{PetType: proto.HunterOptions_Cat, PetUptime: 1},
			}}},
			Rotation: &proto.APLRotation{},
		})
	sim := core.NewTestSim(raid, core.MakeSingleTargetEncounter(0))
	healer := sim.Raid.Parties[0].Players[0].(*HealerPriest)
	party := sim.Raid.Parties[0]
	if len(party.Pets) == 0 {
		t.Fatal("the party has no pets, want the hunter's")
	}

	prayer := lastRankOf(t, healer, priest.PriestSpellPrayerOfHealing)
	prayer.SkipCastAndApplyEffects(sim, &healer.Unit)

	for _, agent := range party.PlayersAndPets {
		unit := &agent.GetCharacter().Unit
		if metrics := prayer.SpellMetrics[unit.UnitIndex]; metrics.Hits+metrics.Crits != 1 {
			t.Errorf("Prayer of Healing healed %s %d times, want once", unit.Label, metrics.Hits+metrics.Crits)
		}
	}
}

// Downranking in EV-0243: every heal rank's +healing coefficient by its MaxLevel.
func TestLowHealRanksKeepLessOfTheirHealingCoefficient(t *testing.T) {
	player := healerPlayer("Priest", &proto.EquipmentSpec{})
	player.TalentsString = "000000000000001000-000001" // Penance and Holy Nova, whose heals register with their talents.
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), core.MakeSingleTargetEncounter(0))
	healer := sim.Raid.Parties[0].Players[0].(*HealerPriest)

	var cut, whole int
	for _, spell := range healer.Spellbook {
		row := spelldata.Find(spell.ActionID.SpellID)
		if row == spelldata.Nil || spell.ActionID.Tag != 0 || !spell.ProcMask.Matches(core.ProcMaskSpellHealing) {
			continue
		}
		want, got := row.HealEffect().Coeff(), spell.BonusCoefficient
		if hot := spell.Hot(&healer.Unit); hot != nil {
			want, got = row.PeriodicEffect().Coeff(), hot.BonusCoefficient
		}
		if want == 0 || row.MaxLevel == 0 { // An absorb, or a heal with no level cap.
			continue
		}
		if share := float64(32+int32(row.MaxLevel)-healer.Level) / 20; share < 1 {
			want *= max(share, 0.1)
			cut++
		} else {
			whole++
		}
		if !core.WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("%s %d (MaxLevel %d) heals with coefficient %v at level %d, want %v", row.Name, row.ID, row.MaxLevel, got, healer.Level, want)
		}
	}
	if cut == 0 || whole == 0 {
		t.Errorf("%d cut and %d whole heal ranks, want some of each", cut, whole)
	}
}

// Shield threat in EV-0244. The test sits with the healer spec because only the healer registers the shield.
func TestPowerWordShieldMakesThreatOnCastAndNoneOnAbsorb(t *testing.T) {
	raid := core.SinglePlayerRaidProto(healerPlayer("Priest", &proto.EquipmentSpec{}), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Parties[0].Players = append(raid.Parties[0].Players, healerPlayer("Ally", &proto.EquipmentSpec{}))
	sim := core.NewTestSim(raid, core.MakeSingleTargetEncounter(0))
	healer := sim.Raid.Parties[0].Players[0].(*HealerPriest)
	ally := &sim.Raid.Parties[0].Players[1].(*HealerPriest).Unit

	// The lowest rank, whose absorb gains levels past its base, so the threat shows which of the two it reads.
	var shield *core.Spell
	for _, spell := range healer.Spellbook {
		if spell.ClassSpellMask == priest.PriestSpellPowerWordShield {
			shield = spell
			break
		}
	}
	if shield == nil {
		t.Fatal("the priest has no Power Word: Shield")
	}
	absorb := spelldata.MustFind(shield.SpellID).AbsorbEffect()
	silentResolve, improvedShield := healer.Talents.SilentResolve, healer.Talents.ImprovedPowerWordShield
	if absorb.Average() <= absorb.BasePoints || silentResolve == 0 || improvedShield == 0 {
		t.Fatalf("%v absorbs %v over its base %v, Silent Resolve %d, Improved Power Word: Shield %d; want a level gain and both talents",
			shield.ActionID, absorb.Average(), absorb.BasePoints, silentResolve, improvedShield)
	}

	shield.SkipCastAndApplyEffects(sim, ally)
	want := absorb.BasePoints * core.ThreatPerHealingDone *
		spelldata.Talent(14748, 3).MultiplierAt(improvedShield) * spelldata.Talent(14523, 3).EffectAt(1).MultiplierAt(silentResolve)
	if got := threatOf(sim, shield); !core.WithinToleranceFloat64(want, got, 1e-6) {
		t.Errorf("the cast made %.3f threat, want half the base absorb with Improved Power Word: Shield and Silent Resolve, %.3f", got, want)
	}

	hit := &core.SpellResult{Target: ally, Damage: 1}
	(&core.Spell{SpellSchool: core.SpellSchoolPhysical, Unit: sim.Encounter.ActiveTargetUnits[0]}).ApplyPostOutcomeDamageModifiers(sim, hit, false)
	if shielded := shield.SpellMetrics[ally.UnitIndex].TotalShielding; hit.Damage != 0 || shielded == 0 {
		t.Fatalf("a hit after the cast took %v damage and the shield %v, want the shield to take it all", hit.Damage, shielded)
	}
	if got := threatOf(sim, shield); !core.WithinToleranceFloat64(want, got, 1e-6) {
		t.Errorf("the absorb moved the shield's threat to %.3f, want %.3f", got, want)
	}
}

// A Holy build with Holy Binding.
var StandardTalents = "00520101133-33505003030121531"

var FullConsumes = &proto.ConsumesSpec{
	FoodId:        250066, // Soaring Pamplona
	ResourcePotId: 13444,  // Major Mana Potion
}

var PlayerOptions = &proto.Player_HealerPriest{
	HealerPriest: &proto.HealerPriest{
		Options: &proto.HealerPriest_Options{
			ClassOptions: &proto.PriestOptions{},
		},
	},
}
