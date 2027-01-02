package warrior_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/warrior"
	"github.com/wowsims/forever/sim/warrior/dps"
	"github.com/wowsims/forever/sim/warrior/protection"
	googleProto "google.golang.org/protobuf/proto"
)

func init() {
	dps.RegisterDpsWarrior()
	protection.RegisterProtectionWarrior()
	common.RegisterAllEffects()
}

// The fixtures mirror the spec suites' Default* fixtures.
var furyTalents = "30303003-050530355022100031"
var recklessSwingsTalents = "30303003-050530355122100031"
var armsTalents = "30303213032215201-05050034"
var protectionTalents = "05--253533121331021351"

var dpsOptions = &proto.Player_DpsWarrior{
	DpsWarrior: &proto.DpsWarrior{
		Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{
				UseBattleShout: true,
				DefaultStance:  proto.WarriorStance_WarriorStanceBerserker,
			},
		},
	},
}

var protectionOptions = &proto.Player_ProtectionWarrior{
	ProtectionWarrior: &proto.ProtectionWarrior{
		Options: &proto.ProtectionWarrior_Options{
			ClassOptions: &proto.WarriorOptions{
				StartingRage:   100,
				UseBattleShout: true,
				DefaultStance:  proto.WarriorStance_WarriorStanceDefensive,
			},
		},
	},
}

func orcWarriorSim(t *testing.T, gearSet string, talents string) (*core.Simulation, *dps.DpsWarrior) {
	t.Helper()
	return orcWarriorSimWith(t, gearSet, talents, &proto.RaidBuffs{})
}

func orcWarriorSimWith(t *testing.T, gearSet string, talents string, raidBuffs *proto.RaidBuffs) (*core.Simulation, *dps.DpsWarrior) {
	t.Helper()
	player := &proto.Player{
		Name:          "Weapon Scope",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", gearSet).GearSet,
		TalentsString: talents,
		Spec:          dpsOptions,
		Rotation:      core.GetAplRotation("../../ui/specs/warrior/dps/apls", "fury").Rotation,
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}), core.MakeSingleTargetEncounter(0))
	return sim, sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
}

// A reset sim of one ungeared orc fury warrior with no rotation against one target. change edits the player first.
func newWarriorSim(debuffs *proto.Debuffs, raidBuffs *proto.RaidBuffs, change func(*proto.Player)) *core.Simulation {
	player := &proto.Player{
		Name: "Warrior", Race: proto.Race_RaceOrc, Class: proto.Class_ClassWarrior,
		Equipment: &proto.EquipmentSpec{}, TalentsString: furyTalents,
		Spec: dpsOptions, Rotation: &proto.APLRotation{},
	}
	change(player)
	return core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, debuffs), core.MakeSingleTargetEncounter(0))
}

func newWindowSim(t *testing.T) (*core.Simulation, *dps.DpsWarrior, *core.Unit) {
	t.Helper()

	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(*proto.Player) {})

	return sim, sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior), sim.Encounter.AllTargetUnits[0]
}

const (
	mainHandSlot        = 14
	crusader            = 1900
	windfuryTotemStrike = 10610 // The hit Windfury Totem's proc casts.
	sweepingStrikesHit  = 12723 // The spell both of Sweeping Strikes' hits report under.
)

// A protection warrior with a main-hand Crusader, Windfury Totem in the party, the preraid shield and
// no rotation, so stepping the sim casts nothing.
func shieldTestSim(t *testing.T) (*core.Simulation, *core.Character, *core.Unit) {
	t.Helper()

	gear := googleProto.Clone(core.GetGearSet("../../ui/specs/warrior/protection/gear_sets", "preraid").GearSet).(*proto.EquipmentSpec)
	gear.Items[mainHandSlot].Enchant = crusader

	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, func(p *proto.Player) {
		p.Equipment = gear
		p.TalentsString = protectionTalents
		p.Spec = protectionOptions
	})

	return sim, sim.Raid.Parties[0].Players[0].GetCharacter(), sim.Encounter.AllTargetUnits[0]
}

func shieldSpells(t *testing.T, war *core.Character) map[string]*core.Spell {
	t.Helper()
	spells := map[string]*core.Spell{
		"Shield Bash": war.GetSpell(core.ActionID{SpellID: 1672}),
		"Shield Slam": war.GetSpell(core.ActionID{SpellID: 23925}),
	}
	for name, spell := range spells {
		if spell == nil {
			t.Fatalf("the warrior has no %s", name)
		}
	}
	return spells
}

// The trainer's top rank and the rank Manual of Battle Shout VII teaches.
const (
	battleShoutTrainerRank = 11551
	battleShoutBookRank    = 25289
)

// Three pieces of Battlegear of Wrath, through the class option, raise either rank's bid by the 30
// spell 23563 states.
func TestWarriorShoutsForTheTierTwoBonus(t *testing.T) {
	bidOf := func(hasT2 bool, label string) float64 {
		t.Helper()

		player := &proto.Player{
			Name:          "Battlegear of Wrath",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: furyTalents,
			Spec: &proto.Player_DpsWarrior{
				DpsWarrior: &proto.DpsWarrior{
					Options: &proto.DpsWarrior_Options{
						ClassOptions: &proto.WarriorOptions{
							UseBattleShout: true,
							DefaultStance:  proto.WarriorStance_WarriorStanceBerserker,
							HasBsT2:        hasT2,
						},
					},
				},
			},
		}

		env, _, _ := core.NewEnvironment(
			core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			core.MakeSingleTargetEncounter(0), false, true)

		war := env.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
		aura := war.GetAura(label)
		if aura == nil {
			t.Fatalf("the ally aura array holds no aura labelled %q", label)
		}
		return aura.ExclusiveEffects[0].Priority
	}

	for _, rank := range []struct {
		spellID int32
		label   string
	}{
		{battleShoutTrainerRank, "Battle Shout Rank 6 (Player)"},
		{battleShoutBookRank, "Battle Shout Rank 7 (Player)"},
	} {
		bare, withSet := bidOf(false, rank.label), bidOf(true, rank.label)

		if want := buffs.BattleShoutRankValue(spelldata.MustFind(rank.spellID)); bare != want {
			t.Errorf("%s: a warrior without the set bids %v, want the game files' %v", rank.label, bare, want)
		}
		if want := bare + buffs.BattleShoutT2Bonus; withSet != want {
			t.Errorf("%s: a warrior wearing the set bids %v, want %v", rank.label, withSet, want)
		}
	}
}

// The class option decides which rank's own copy the character sheet shows. Both ranks stay registered.
func TestWarriorSheetShowsTheShoutRankTheOptionPicks(t *testing.T) {
	for _, row := range []struct {
		name         string
		rank7        bool
		wantOnSheet  string
		wantOffSheet string
	}{
		{"off", false, "Battle Shout Rank 6 (Player)", "Battle Shout Rank 7 (Player)"},
		{"on", true, "Battle Shout Rank 7 (Player)", "Battle Shout Rank 6 (Player)"},
	} {
		t.Run(row.name, func(t *testing.T) {
			player := &proto.Player{
				Name:          "Sheet",
				Race:          proto.Race_RaceOrc,
				Class:         proto.Class_ClassWarrior,
				Equipment:     &proto.EquipmentSpec{},
				TalentsString: furyTalents,
				Spec: &proto.Player_DpsWarrior{
					DpsWarrior: &proto.DpsWarrior{
						Options: &proto.DpsWarrior_Options{
							ClassOptions: &proto.WarriorOptions{
								UseBattleShout:       true,
								DefaultStance:        proto.WarriorStance_WarriorStanceBerserker,
								HasBattleShoutRank_7: row.rank7,
							},
						},
					},
				},
			}
			env, _, _ := core.NewEnvironment(
				core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
				core.MakeSingleTargetEncounter(0), false, true)
			war := env.Raid.Parties[0].Players[0].(*dps.DpsWarrior)

			for label, want := range map[string]core.CharacterBuildPhase{
				row.wantOnSheet:  core.CharacterBuildPhaseBuffs,
				row.wantOffSheet: core.CharacterBuildPhaseNone,
			} {
				aura := war.GetAura(label)
				if aura == nil {
					t.Fatalf("the warrior carries no aura labelled %q", label)
				}
				if aura.BuildPhase != want {
					t.Errorf("%s has build phase %v, want %v", label, aura.BuildPhase, want)
				}
			}
		})
	}
}

// The shout the rotation casts by the rank's spell id.
func battleShoutSpell(t *testing.T, war *dps.DpsWarrior, spellID int32) *core.Spell {
	t.Helper()
	spell := war.GetSpell(core.ActionID{SpellID: spellID})
	if spell == nil {
		t.Fatalf("the warrior registers no Battle Shout %d", spellID)
	}
	return spell
}

// Casting a weaker shout the Battle Shout category would turn away wastes a global and rage, and so
// does refreshing a copy with most of its three minutes left.
func TestWarriorShoutsOnlyWhenTheCategoryWillTakeIt(t *testing.T) {
	warriorProto := func(name string, hasT2 bool) *proto.Player {
		return &proto.Player{
			Name:          name,
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: furyTalents,
			Spec: &proto.Player_DpsWarrior{
				DpsWarrior: &proto.DpsWarrior{
					Options: &proto.DpsWarrior_Options{
						ClassOptions: &proto.WarriorOptions{
							UseBattleShout: true,
							DefaultStance:  proto.WarriorStance_WarriorStanceBerserker,
							HasBsT2:        hasT2,
						},
					},
				},
			},
		}
	}

	build := func(raidBuffs *proto.RaidBuffs, players ...*proto.Player) *core.Environment {
		t.Helper()
		raid := &proto.Raid{
			Parties:          []*proto.Party{{Players: players, Buffs: &proto.PartyBuffs{}}},
			Buffs:            raidBuffs,
			Debuffs:          &proto.Debuffs{},
			NumActiveParties: 1,
		}
		env, _, _ := core.NewEnvironment(raid, core.MakeSingleTargetEncounter(0), false, true)
		return env
	}

	withSet := buffs.BattleShoutValue(0) + buffs.BattleShoutT2Bonus

	t.Run("the raid's Rank 7 with the set outbids either rank of a warrior without it", func(t *testing.T) {
		sim := &core.Simulation{}
		env := build(&proto.RaidBuffs{BattleShout: 3}, warriorProto("Bare", false))
		war := env.Raid.Parties[0].Players[0].(*dps.DpsWarrior)

		external := war.GetAura("Battle Shout Rank 7 (External)")
		if external == nil {
			t.Fatal("the raid's copy is not registered")
		}
		raidBid := buffs.BattleShoutRankValue(spelldata.MustFind(battleShoutBookRank)) + buffs.BattleShoutT2Bonus
		external.Activate(sim)
		if !external.IsActive() || external.ExclusiveEffects[0].Priority != raidBid {
			t.Fatalf("the raid's copy is active %v at %v, want it up at %v",
				external.IsActive(), external.ExclusiveEffects[0].Priority, raidBid)
		}

		for _, spellID := range []int32{battleShoutTrainerRank, battleShoutBookRank} {
			if battleShoutSpell(t, war, spellID).ExtraCastCondition(sim, &war.Unit) {
				t.Errorf("the warrior would shout %d for %v while a %v copy holds the category, wasting the global",
					spellID, buffs.BattleShoutRankValue(spelldata.MustFind(spellID)), raidBid)
			}
		}
	})

	// The copy holding the category is the warrior's own, shared with a raid member wearing the set.
	// What decides the cast is how long it has left, not what it bids.
	for _, row := range []struct {
		name      string
		remaining time.Duration
		want      bool
	}{
		{"a warrior leaves its own copy alone while it has time to run", time.Second * 10, false},
		{"a warrior refreshes its own copy as it runs out", time.Second * 2, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			sim := &core.Simulation{}
			env := build(&proto.RaidBuffs{}, warriorProto("Set", true), warriorProto("Bare", false))
			bare := env.Raid.Parties[0].Players[1].(*dps.DpsWarrior)

			own := bare.GetAura("Battle Shout Rank 6 (Player)")
			if own == nil {
				t.Fatal("the warrior carries no aura labelled \"Battle Shout Rank 6 (Player)\"")
			}
			own.Activate(sim)
			if !own.IsActive() || own.ExclusiveEffects[0].Priority != withSet {
				t.Fatalf("the shared copy is active %v at %v, want it up at the set warrior's %v",
					own.IsActive(), own.ExclusiveEffects[0].Priority, withSet)
			}

			sim.CurrentTime = own.Duration - row.remaining
			if got := own.RemainingDuration(sim); got != row.remaining {
				t.Fatalf("the shared copy has %v left, want %v", got, row.remaining)
			}

			if got := battleShoutSpell(t, bare, battleShoutTrainerRank).ExtraCastCondition(sim, &bare.Unit); got != row.want {
				t.Errorf("the warrior would cast: %v, want %v with %v left and a %v threshold",
					got, row.want, row.remaining, warrior.ShoutExpirationThreshold)
			}
		})
	}
}

// A shout is no attack, so the Thorns of the teammate it is aimed at strikes back at nobody.
func TestBattleShoutDrawsNoThorns(t *testing.T) {
	player := func(name string, individual *proto.IndividualBuffs) *proto.Player {
		return &proto.Player{
			Name:          name,
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: furyTalents,
			Spec:          dpsOptions,
			Rotation:      &proto.APLRotation{},
			Buffs:         individual,
		}
	}
	sim := core.NewTestSim(&proto.Raid{
		Parties: []*proto.Party{{
			Players: []*proto.Player{player("Shouter", &proto.IndividualBuffs{}), player("Teammate", &proto.IndividualBuffs{Thorns: true})},
			Buffs:   &proto.PartyBuffs{},
		}},
		Buffs:            &proto.RaidBuffs{},
		Debuffs:          &proto.Debuffs{},
		NumActiveParties: 1,
	}, core.MakeSingleTargetEncounter(0))
	party := sim.Raid.Parties[0].Players
	war, mate := party[0].(*dps.DpsWarrior), party[1].GetCharacter()

	thorns := mate.GetAura("Thorns (External)")
	if thorns == nil || !thorns.IsActive() {
		t.Fatal("the teammate's Thorns is not up")
	}
	strikeBack := mate.GetSpell(thorns.ActionID.WithTag(thorns.ActionID.Tag + 2))
	if strikeBack == nil {
		t.Fatal("the teammate's Thorns registered no spell to strike back with")
	}

	battleShoutSpell(t, war, battleShoutTrainerRank).SkipCastAndApplyEffects(sim, &mate.Unit)
	if !mate.HasActiveAura("Battle Shout Rank 6 (Player)") {
		t.Error("the teammate has no Battle Shout")
	}
	stepPastBatch(t, sim)
	if strikes := strikeBack.SpellMetrics[war.UnitIndex].Casts; strikes != 0 {
		t.Errorf("the teammate's Thorns struck the shouting warrior %d times, want 0", strikes)
	}
}

// A warrior that never shouts shares the raid's copy of the rank the raid's state names, which keeps
// the build phase the raid gave it. The other rank's copy stays off the sheet.
func TestRaidShoutKeepsItsBuildPhaseOnAWarriorThatNeverShouts(t *testing.T) {
	const rank6, rank7 = "Battle Shout Rank 6 (External)", "Battle Shout Rank 7 (External)"
	for _, row := range []struct {
		state     int32
		raidLabel string
		ownLabel  string
	}{
		{1, rank6, rank7},
		{2, rank7, rank6},
		{3, rank7, rank6},
	} {
		player := &proto.Player{
			Name:          "Silent",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: furyTalents,
			Spec: &proto.Player_DpsWarrior{
				DpsWarrior: &proto.DpsWarrior{
					Options: &proto.DpsWarrior_Options{
						ClassOptions: &proto.WarriorOptions{DefaultStance: proto.WarriorStance_WarriorStanceBerserker},
					},
				},
			},
		}
		env, _, _ := core.NewEnvironment(
			core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{BattleShout: row.state}, &proto.Debuffs{}),
			core.MakeSingleTargetEncounter(0), false, true)
		war := env.Raid.Parties[0].Players[0].(*dps.DpsWarrior)

		for _, want := range []struct {
			label string
			phase core.CharacterBuildPhase
		}{
			{row.raidLabel, core.CharacterBuildPhaseBuffs},
			{row.ownLabel, core.CharacterBuildPhaseNone},
		} {
			aura := war.GetAura(want.label)
			if aura == nil {
				t.Fatalf("state %d: the warrior carries no aura labelled %q", row.state, want.label)
			}
			if aura.BuildPhase != want.phase {
				t.Errorf("state %d: %q is in build phase %v, want %v", row.state, want.label, aura.BuildPhase, want.phase)
			}
		}
	}
}

// With a warrior in the raid, the raid's Sunder is the player's copy, which the warrior's cast stacks
// up to five, and the armor counts once.
func TestWarriorSunderStacksTheRaidsSunder(t *testing.T) {
	sim := newWarriorSim(&proto.Debuffs{SunderArmor: true}, &proto.RaidBuffs{}, func(*proto.Player) {})
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	target := sim.Encounter.AllTargetUnits[0]
	sunder := war.GetSpell(core.ActionID{SpellID: 11597})

	shared := target.GetAuraByID(core.ActionID{SpellID: 11597})
	if shared == nil {
		t.Fatalf("the rotation finds no Sunder Armor by its id on the target")
	}
	if shared.Label != "Sunder Armor (Player)" {
		t.Errorf("the raid's Sunder is labelled %q, want the player's copy %q", shared.Label, "Sunder Armor (Player)")
	}
	if own := war.SunderArmorAuras.Get(target); own != shared {
		t.Fatalf("the warrior stacks %q, want the raid's %q", own.Label, shared.Label)
	}

	armor := target.GetStats()[stats.Armor]
	shared.Activate(sim)
	shared.SetStacks(sim, 2)

	for range 50 {
		sunder.SkipCastAndApplyEffects(sim, target)
	}

	if got := shared.GetStacks(); got != 5 {
		t.Errorf("the raid's Sunder is at %d stacks after the warrior's casts, want 5", got)
	}
	if got, want := target.GetStats()[stats.Armor], armor-5*450; got != want {
		t.Errorf("armor is %v, want %v: five stacks of -450, counted once", got, want)
	}
	var sunders int
	for _, aura := range target.GetAurasWithTag(buffs.SunderArmorCategory) {
		if aura.ActionID.SpellID == 11597 {
			sunders++
		}
	}
	if sunders != 1 {
		t.Errorf("the target carries %d Sunder Armor auras, want the one both share", sunders)
	}
}

// The warrior's Sunder Armor lands no stack on a target that carries Expose Armor (EV-0256).
func TestWarriorSunderLandsNoStackUnderExposeArmor(t *testing.T) {
	sim := newWarriorSim(&proto.Debuffs{ExposeArmor: true, SunderArmor: true}, &proto.RaidBuffs{}, func(*proto.Player) {})
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	target := sim.Encounter.AllTargetUnits[0]
	sunder := war.GetSpell(core.ActionID{SpellID: 11597})
	aura := war.SunderArmorAuras.Get(target)

	armor := target.GetStats()[stats.Armor]
	for range 50 {
		sunder.SkipCastAndApplyEffects(sim, target)
	}

	if aura.IsActive() || aura.GetStacks() != 0 {
		t.Errorf("the warrior's Sunder Armor is up at %d stacks under Expose Armor, want none", aura.GetStacks())
	}
	if got := target.GetStats()[stats.Armor]; got != armor {
		t.Errorf("armor is %v after the sunders, want Expose Armor's %v unchanged", got, armor)
	}
}

// A Retaliation counterattack is a main-hand special, so it uses no Flurry charge: a crit sets
// the charges to three, and anything else leaves the two the buff holds.
func TestRetaliationCounterattackSpendsNoFlurryCharge(t *testing.T) {
	sim, warrior := orcWarriorSim(t, "p1_fury", furyTalents)
	counterattack := warrior.GetSpell(core.ActionID{SpellID: 20240})
	flurry := warrior.GetAura("Flurry")
	if counterattack == nil || flurry == nil {
		t.Fatalf("counterattack %v, Flurry %v; want both registered", counterattack, flurry)
	}
	warrior.AddRage(sim, 100, warrior.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain}))

	for range 20 {
		flurry.Activate(sim)
		flurry.SetStacks(sim, 2)
		if !counterattack.Cast(sim, warrior.CurrentTarget) {
			t.Fatal("the counterattack was not cast")
		}
		if got := flurry.GetStacks(); got == 1 {
			t.Fatalf("a counterattack left Flurry at %d charges, want 2, or 3 on a crit", got)
		}
	}
}

// Every white swing, Heroic Strike and Cleave uses a Flurry charge whatever its outcome.
func TestFlurryChargesFollowTheSwingOutcome(t *testing.T) {
	mainHand := core.ActionID{OtherID: proto.OtherAction_OtherActionAttack}.WithHand(proto.ItemSlot_ItemSlotMainHand)
	offHand := core.ActionID{OtherID: proto.OtherAction_OtherActionAttack}.WithHand(proto.ItemSlot_ItemSlotOffHand)
	heroicStrike := core.ActionID{SpellID: 11567}
	cleave := core.ActionID{SpellID: 20569}
	whirlwindOffHand := core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotOffHand)
	cases := []struct {
		name    string
		spell   core.ActionID
		outcome core.HitOutcome
		start   int32
		want    int32
	}{
		{"a missed main-hand swing uses a charge", mainHand, core.OutcomeMiss, 3, 2},
		{"a dodged main-hand swing uses a charge", mainHand, core.OutcomeDodge, 3, 2},
		{"a parried main-hand swing uses a charge", mainHand, core.OutcomeParry, 3, 2},
		{"a missed off-hand swing uses a charge", offHand, core.OutcomeMiss, 3, 2},
		{"a missed Heroic Strike uses a charge", heroicStrike, core.OutcomeMiss, 3, 2},
		{"a landed Heroic Strike uses a charge", heroicStrike, core.OutcomeHit, 3, 2},
		{"a missed Cleave uses a charge", cleave, core.OutcomeMiss, 3, 2},
		{"a landed Cleave uses a charge", cleave, core.OutcomeHit, 3, 2},
		{"a missed swing does not start Flurry", mainHand, core.OutcomeMiss, 0, 0},
		{"a critical off-hand Whirlwind strike starts Flurry", whirlwindOffHand, core.OutcomeCrit, 0, 3},
		{"a critical off-hand Whirlwind strike refreshes Flurry", whirlwindOffHand, core.OutcomeCrit, 1, 3},
		{"a landed off-hand Whirlwind strike uses none", whirlwindOffHand, core.OutcomeHit, 3, 3},
		{"a dodged off-hand Whirlwind strike uses none", whirlwindOffHand, core.OutcomeDodge, 3, 3},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, warrior := orcWarriorSim(t, "p1_fury", furyTalents)
			flurry := warrior.GetAura("Flurry")
			spell := warrior.GetSpell(c.spell)
			if flurry == nil || spell == nil {
				t.Fatalf("Flurry %v, spell %v; want both registered", flurry, spell)
			}
			if c.start > 0 {
				flurry.Activate(sim)
				flurry.SetStacks(sim, c.start)
			}

			warrior.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: warrior.CurrentTarget, Outcome: c.outcome})

			if got := flurry.GetStacks(); got != c.want {
				t.Errorf("Flurry holds %d charges, want %d", got, c.want)
			}
		})
	}
}

// A critical main-hand Whirlwind strike starts Flurry, and a critical Sweeping Strikes normalized
// strike (26654) does not.
func TestSweepingStrikesNormalizedStrikeStartsNoFlurry(t *testing.T) {
	const armsWithFlurry = "30303213032215201-00000000000000003"
	for _, c := range []struct {
		name  string
		spell core.ActionID
		want  bool
	}{
		{"main-hand Whirlwind strike", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand), true},
		{"Sweeping Strikes normalized strike", core.ActionID{SpellID: sweepingStrikesHit, Tag: 1}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, warrior := orcWarriorSim(t, "p1_arms", armsWithFlurry)
			flurry := warrior.GetAura("Flurry")
			spell := warrior.GetSpell(c.spell)
			if flurry == nil || spell == nil {
				t.Fatalf("Flurry %v, spell %v; want both registered", flurry, spell)
			}

			warrior.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: warrior.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 1})

			if got := flurry.IsActive(); got != c.want {
				t.Errorf("a critical %s left Flurry active %v, want %v", c.name, got, c.want)
			}
		})
	}
}

// A Cleave uses one Flurry charge and one Reckless Swings charge however many targets it hits, and
// Whirlwind and Bloodthirst use no Reckless Swings charge.
func TestChargesSpentPerCast(t *testing.T) {
	cases := []struct {
		name    string
		aura    string
		spell   core.ActionID
		talents string
		want    int32
	}{
		{"Cleave on Flurry", "Flurry", core.ActionID{SpellID: 20569}, furyTalents, 1},
		{"Cleave on Reckless Swings", "Reckless Swings", core.ActionID{SpellID: 20569}, recklessSwingsTalents, 1},
		{"Whirlwind on Reckless Swings", "Reckless Swings", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand), recklessSwingsTalents, 0},
		{"Bloodthirst on Reckless Swings", "Reckless Swings", core.ActionID{SpellID: 23894}, recklessSwingsTalents, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			chargesAfter := func(hits int) int32 {
				sim, warrior := orcWarriorSim(t, "p1_fury", c.talents)
				aura := warrior.GetAura(c.aura)
				spell := warrior.GetSpell(c.spell)
				if aura == nil || spell == nil {
					t.Fatalf("%s %v, spell %v; want both registered", c.aura, aura, spell)
				}
				// Outside the execute phase the rotation casts Reckless Swings as soon as it is ready, which sets the charges again.
				if recklessSwings := warrior.GetSpell(core.ActionID{SpellID: 1329555}); recklessSwings != nil {
					recklessSwings.CD.Set(time.Minute)
				}
				aura.Activate(sim)
				aura.SetStacks(sim, 3)
				for range hits {
					warrior.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: warrior.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
				}
				stepPastBatch(t, sim)
				return aura.GetStacks()
			}

			none := chargesAfter(0)
			if got := none - chargesAfter(1); got != c.want {
				t.Errorf("one hit spent %d %s charges, want %d", got, c.aura, c.want)
			}
			if got := none - chargesAfter(3); got != c.want {
				t.Errorf("one cast hitting 3 targets spent %d %s charges, want %d", got, c.aura, c.want)
			}
		})
	}
}

// A Windfury Totem hit uses no Flurry charge, landed or not, and a critical strike sets the
// charges again.
func TestWindfuryTotemsStrikeUsesNoFlurryCharge(t *testing.T) {
	for _, c := range []struct {
		outcome core.HitOutcome
		start   int32
		want    int32
	}{
		{core.OutcomeHit, 3, 3},
		{core.OutcomeDodge, 3, 3},
		{core.OutcomeCrit, 1, 3},
	} {
		sim, warrior := orcWarriorSimWith(t, "p1_fury", furyTalents, &proto.RaidBuffs{WindfuryTotem: true})
		flurry := warrior.GetAura("Flurry")
		strike := warrior.GetSpell(core.ActionID{SpellID: windfuryTotemStrike})
		if flurry == nil || strike == nil {
			t.Fatalf("Flurry %v, Windfury Totem hit %v; want both registered", flurry, strike)
		}
		flurry.Activate(sim)
		flurry.SetStacks(sim, c.start)

		warrior.OnSpellHitDealt(sim, strike, &core.SpellResult{Target: warrior.CurrentTarget, Outcome: c.outcome})

		if got := flurry.GetStacks(); got != c.want {
			t.Errorf("a Windfury Totem hit with outcome %v left Flurry at %d charges, want %d", c.outcome, got, c.want)
		}
	}
}

const unbridledWrathEnergize = 12964 // The rage Unbridled Wrath's proc grants.

// A Fury warrior with its auto attacks stopped, so every Unbridled Wrath proc comes from the hits the
// test deals.
func unbridledWrathSim(t *testing.T, targets int, raidBuffs *proto.RaidBuffs) (*core.Simulation, *dps.DpsWarrior, func() int32) {
	t.Helper()

	encounter := core.MakeSingleTargetEncounter(0)
	for len(encounter.Targets) < targets {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	player := &proto.Player{
		Name:          "Unbridled",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: furyTalents,
		Spec:          dpsOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}), encounter)
	stepPastBatch(t, sim)
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	war.AutoAttacks.CancelAutoSwing(sim)
	if war.Talents.UnbridledWrath == 0 {
		t.Fatal("the fixture's talents take no Unbridled Wrath")
	}

	procs := func() int32 {
		for _, r := range war.Metrics.ToProto().Resources {
			if r.Id.GetSpellId() == unbridledWrathEnergize {
				return r.Events
			}
		}
		return 0
	}
	if got := procs(); got != 0 {
		t.Fatalf("Unbridled Wrath procced %d times before the test dealt a hit", got)
	}
	return sim, war, procs
}

// Unbridled Wrath rolls on landed white swings, Windfury Totem hits, Heroic Strike and Cleave, and
// on no other melee ability.
func TestUnbridledWrathRollsOnSwingsAlone(t *testing.T) {
	swing := core.ActionID{OtherID: proto.OtherAction_OtherActionAttack}.WithHand(proto.ItemSlot_ItemSlotMainHand)
	cases := []struct {
		name    string
		spell   core.ActionID
		outcome core.HitOutcome
		rolls   bool
	}{
		{"a landed main-hand swing", swing, core.OutcomeHit, true},
		{"a dodged main-hand swing", swing, core.OutcomeDodge, false},
		{"Windfury Windfury hit", core.ActionID{SpellID: windfuryTotemStrike}, core.OutcomeHit, true},
		{"Heroic Strike", core.ActionID{SpellID: 11567}, core.OutcomeHit, true},
		{"Cleave", core.ActionID{SpellID: 20569}, core.OutcomeHit, true},
		{"Bloodthirst", core.ActionID{SpellID: 23894}, core.OutcomeHit, false},
		{"Whirlwind", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand), core.OutcomeHit, false},
		{"Revenge", core.ActionID{SpellID: 11601}, core.OutcomeHit, false},
		{"Hamstring", core.ActionID{SpellID: 7373}, core.OutcomeHit, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Windfury Totem joins only for its own case: a Windfury hit rolled off an ability would roll
			// Unbridled Wrath itself.
			raidBuffs := &proto.RaidBuffs{WindfuryTotem: c.spell.SpellID == windfuryTotemStrike}
			sim, war, procs := unbridledWrathSim(t, 1, raidBuffs)
			spell := war.GetSpell(c.spell)
			if spell == nil {
				t.Fatalf("the warrior has no %s", c.name)
			}

			const hits = 100
			for range hits {
				war.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: war.CurrentTarget, Outcome: c.outcome, Damage: 100})
			}
			stepPastBatch(t, sim)

			got := procs()
			if c.rolls && got == 0 {
				t.Errorf("%d hits procced Unbridled Wrath none of the time, want some", hits)
			}
			if !c.rolls && got != 0 {
				t.Errorf("%d hits procced Unbridled Wrath %d times, want none", hits, got)
			}
		})
	}
}

// Unbridled Wrath rolls once for each target a Cleave lands on.
func TestUnbridledWrathRollsOnEachCleaveTarget(t *testing.T) {
	sim, war, procs := unbridledWrathSim(t, 2, &proto.RaidBuffs{})
	for _, target := range sim.Encounter.AllTargetUnits {
		landEveryCast(sim, war.GetCharacter(), target, war.Cleave)
	}

	const casts = 50
	var castsWithTwo int
	for range casts {
		before := procs()
		war.Cleave.SkipCastAndApplyEffects(sim, war.CurrentTarget)
		stepPastBatch(t, sim)
		got := procs() - before
		if got > 2 {
			t.Fatalf("a Cleave on 2 targets procced Unbridled Wrath %d times, want at most 2", got)
		}
		if got == 2 {
			castsWithTwo++
		}
	}

	if castsWithTwo == 0 {
		t.Errorf("none of %d Cleaves on 2 targets procced Unbridled Wrath twice, want some", casts)
	}
}

// A Deep Wounds application is sized from the average damage of the weapon whose crit cast it, so an off-hand
// crit ticks for the off hand's share and a Windfury Totem hit's for the main hand's.
func TestDeepWoundsTakesTheCrittingHandsWeapon(t *testing.T) {
	swing := core.ActionID{OtherID: proto.OtherAction_OtherActionAttack}
	var want float64
	for _, c := range []struct {
		name    string
		spell   core.ActionID
		offHand bool
	}{
		{"main-hand swing", swing.WithHand(proto.ItemSlot_ItemSlotMainHand), false},
		{"off-hand swing", swing.WithHand(proto.ItemSlot_ItemSlotOffHand), true},
		{"off-hand Whirlwind strike", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotOffHand), true},
		{"Windfury Windfury hit", core.ActionID{SpellID: windfuryTotemStrike}, false},
	} {
		sim, war := orcWarriorSimWith(t, "p1_fury", armsTalents, &proto.RaidBuffs{WindfuryTotem: true})
		bleed := war.GetSpell(core.ActionID{SpellID: 412609})
		spell := war.GetSpell(c.spell)
		if bleed == nil || spell == nil {
			t.Fatalf("Deep Wound %v, %s %v; want both registered", bleed, c.name, spell)
		}
		if mh, oh := war.AutoAttacks.MH().AverageDamage(), war.AutoAttacks.OH().AverageDamage(); mh == oh {
			t.Fatalf("both hands average %0.1f damage; the test needs two different weapons", mh)
		}

		war.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: war.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 1})

		weapon := war.AutoAttacks.MH()
		if c.offHand {
			weapon = war.AutoAttacks.OH()
		}
		got := bleed.Dot(war.CurrentTarget).SnapshotBaseDamage / weapon.AverageDamage()
		if want == 0 {
			if got <= 0 {
				t.Fatalf("a crit from the %s ticks %0.4f of its weapon's average damage, want a positive share", c.name, got)
			}
			want = got
		} else if math.Abs(got-want) > 1e-9 {
			t.Errorf("a crit from the %s ticks %0.4f of its weapon's average damage, want %0.4f as the main hand's", c.name, got, want)
		}
	}
}

// A Thunder Clap crit rolls on the magic hit table and starts no Deep Wounds bleed.
func TestThunderClapCritStartsNoDeepWounds(t *testing.T) {
	sim, war := orcWarriorSim(t, "p1_fury", armsTalents)
	bleed := war.GetSpell(core.ActionID{SpellID: 412609})
	clap := war.GetSpell(core.ActionID{SpellID: 11581})
	if bleed == nil || clap == nil {
		t.Fatalf("Deep Wound %v, Thunder Clap %v; want both registered", bleed, clap)
	}

	war.OnSpellHitDealt(sim, clap, &core.SpellResult{Target: war.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 1})

	if bleed.Dot(war.CurrentTarget).IsActive() {
		t.Error("a Thunder Clap crit started Deep Wounds, want no bleed")
	}
}

// The warrior's physical damage bonuses, the multiplier Death Wish and Enrage raise, leave a Deep Wounds tick unchanged.
func TestDeepWoundsTicksIgnoreTheWarriorsDamageBonuses(t *testing.T) {
	tickDamage := func(bonus float64) float64 {
		sim, war := orcWarriorSim(t, "p1_fury", armsTalents)
		bleed := war.GetSpell(core.ActionID{SpellID: 412609})
		swing := war.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionAttack}.WithHand(proto.ItemSlot_ItemSlotMainHand))
		if bleed == nil || swing == nil {
			t.Fatalf("Deep Wound %v, main-hand swing %v; want both registered", bleed, swing)
		}
		war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= bonus
		war.OnSpellHitDealt(sim, swing, &core.SpellResult{Target: war.CurrentTarget, Outcome: core.OutcomeCrit, Damage: 1})
		bleed.Dot(war.CurrentTarget).TickOnce(sim)
		return bleed.SpellMetrics[war.CurrentTarget.UnitIndex].TotalDamage
	}

	plain, boosted := tickDamage(1), tickDamage(1.2)
	if plain <= 0 {
		t.Fatalf("a Deep Wounds tick dealt %0.2f damage, want some", plain)
	}
	if math.Abs(boosted-plain) > 1e-9 {
		t.Errorf("a tick under a 20%% physical damage bonus dealt %0.2f, want %0.2f as without it", boosted, plain)
	}
}

// Death Wish takes the global cooldown its spell states and does not hold the rotation beyond it, so
// an off-GCD ability can follow it at once.
func TestDeathWishLeavesTheRotationFree(t *testing.T) {
	sim, warrior := orcWarriorSim(t, "p1_fury", furyTalents)
	deathWish := warrior.GetSpell(core.ActionID{SpellID: 12328})
	if deathWish == nil {
		t.Fatal("the warrior has no Death Wish")
	}
	if deathWish.DefaultCast.GCD != core.GCDDefault {
		t.Errorf("Death Wish takes a %v global cooldown, want %v", deathWish.DefaultCast.GCD, core.GCDDefault)
	}

	before := warrior.NextRotationActionAt()
	deathWish.SkipCastAndApplyEffects(sim, &warrior.Unit)
	if got := warrior.NextRotationActionAt(); got != before {
		t.Errorf("the rotation is held until %v after Death Wish, want %v", got, before)
	}
}

// Offensive State 1282735 hears the warrior's melee swings and abilities, and Defensive State 5301
// hears melee and ranged hits taken: a dodged swing opens the Overpower window and an avoided one the
// Revenge window, and a dodged spell or a landed swing opens neither.
func TestOverpowerAndRevengeWindowsOpenOnAvoidedMeleeHits(t *testing.T) {
	cases := []struct {
		name     string
		revenge  bool
		procMask core.ProcMask
		outcome  core.HitOutcome
		opens    bool
	}{
		{"a dodged swing opens the Overpower window", false, core.ProcMaskMeleeMHAuto, core.OutcomeDodge, true},
		{"a dodged spell does not open the Overpower window", false, core.ProcMaskSpellDamage, core.OutcomeDodge, false},
		{"a dodged swing opens the Revenge window", true, core.ProcMaskMeleeMHAuto, core.OutcomeDodge, true},
		{"a dodged spell does not open the Revenge window", true, core.ProcMaskSpellDamage, core.OutcomeDodge, false},
		{"a landed swing does not open the Revenge window", true, core.ProcMaskMeleeMHAuto, core.OutcomeHit, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, war, target := newWindowSim(t)

			window := war.OverpowerAura
			if c.revenge {
				window = war.GetAuraByID(core.ActionID{SpellID: 5302})
				if window == nil {
					t.Fatal("the warrior has no Revenge window")
				}
				war.OnSpellHitTaken(sim, &core.Spell{ProcMask: c.procMask, Unit: target},
					&core.SpellResult{Target: &war.Unit, Outcome: c.outcome})
			} else {
				war.OnSpellHitDealt(sim, &core.Spell{ProcMask: c.procMask, Unit: &war.Unit},
					&core.SpellResult{Target: target, Outcome: c.outcome})
			}

			if got := window.IsActive(); got != c.opens {
				t.Errorf("the window is up: %v, want %v", got, c.opens)
			}
		})
	}
}

// A normal hit's Enrage leaves a crit Enrage with 3 s or more left alone and replaces one with less, for its full duration.
func TestNormalEnrageWaitsForACritEnragesLastThreeSeconds(t *testing.T) {
	sim, war, target := newWindowSim(t)
	if war.EnrageAura == nil {
		t.Fatal("the warrior has no Enrage")
	}

	const hitsThatSurelyProc = 200
	physical := &war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	plain := *physical
	swing := &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, SpellSchool: core.SpellSchoolPhysical, Unit: target}
	takeHits := func(outcome core.HitOutcome, hits int) float64 {
		for range hits {
			war.OnSpellHitTaken(sim, swing, &core.SpellResult{Target: &war.Unit, Outcome: outcome, Damage: 100})
		}
		stepPastBatch(t, sim)
		return *physical / plain
	}

	crit := takeHits(core.OutcomeCrit, 1)
	if !war.EnrageAura.IsActive() || crit <= 1 {
		t.Fatalf("a crit taken gives Enrage: %v, at x%0.3f physical damage; want Enrage with a bonus", war.EnrageAura.IsActive(), crit)
	}
	firstEnd := war.EnrageAura.ExpiresAt()
	if takeHits(core.OutcomeCrit, 1); war.EnrageAura.ExpiresAt() <= firstEnd {
		t.Fatalf("a crit on a crit Enrage leaves its end at %v, want a full duration past %v", war.EnrageAura.ExpiresAt(), firstEnd)
	}
	expires := war.EnrageAura.ExpiresAt()

	// The hits' Enrage arrives one batch window after them, with exactly 3 s of the crit Enrage left.
	threeLeft := expires - 3*time.Second - core.SpellBatchWindow
	core.StepTo(sim, threeLeft)
	if got := takeHits(core.OutcomeHit, hitsThatSurelyProc); math.Abs(got-crit) > 1e-9 {
		t.Errorf("normal hits on a crit Enrage with 3 s left leave x%0.3f physical damage, want the crit Enrage's x%0.3f", got, crit)
	}
	if got := war.EnrageAura.ExpiresAt(); got != expires {
		t.Errorf("normal hits on a crit Enrage with 3 s left move its end to %v, want %v as before", got, expires)
	}

	if got := takeHits(core.OutcomeHit, hitsThatSurelyProc); got <= 1 || got >= crit-1e-9 {
		t.Errorf("normal hits on a crit Enrage with under 3 s left leave x%0.3f physical damage, want the normal Enrage's, between x1 and x%0.3f", got, crit)
	}
	if got := war.EnrageAura.ExpiresAt(); got <= expires {
		t.Errorf("the normal Enrage that replaced the crit Enrage ends at %v, want a full duration past %v", got, expires)
	}
}

// A crit gives Enrage when an enemy deals it and none when the warrior's own Goblin Sapper Charge (13241) does.
func TestSelfDamageGivesNoEnrage(t *testing.T) {
	sim, war, target := newWindowSim(t)
	if war.EnrageAura == nil {
		t.Fatal("the warrior has no Enrage")
	}

	enragesOnCritFrom := func(source *core.Unit) bool {
		blast := &core.Spell{ActionID: core.ActionID{SpellID: 13241}, ProcMask: core.ProcMaskSpellDamage, SpellSchool: core.SpellSchoolFire, Unit: source}
		war.OnSpellHitTaken(sim, blast, &core.SpellResult{Target: &war.Unit, Outcome: core.OutcomeCrit, Damage: 100})
		stepPastBatch(t, sim)
		return war.EnrageAura.IsActive()
	}

	if enragesOnCritFrom(&war.Unit) {
		t.Error("the warrior's own crit gives Enrage, want none")
	}
	if !enragesOnCritFrom(target) {
		t.Error("an enemy's crit gives no Enrage, want it")
	}
}

// Furious Precision 3/3 gives the off-hand axe's attacks 10% hit and the main hand's none.
// Cruelty 5/5 gives each axe 5% crit, and a two-handed axe also takes Weaponmaster's 5%.
func TestTalentsReachTheirWeapons(t *testing.T) {
	for _, c := range []struct {
		name     string
		gearSet  string
		talents  string
		mhCrit   float64
		ohHit    float64
		ohCrit   float64
		hasOH    bool
		wantAura string
	}{
		{"Fury dual-wields one-handed axes", "p1_fury", furyTalents, 5, 10, 5, true, ""},
		{"Arms swings a two-handed axe", "p1_arms", armsTalents, 10, 0, 0, false, "Weaponmaster (Axe/Polearm)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, war := orcWarriorSim(t, c.gearSet, c.talents)

			mh := war.AutoAttacks.MHAuto()
			if mh.BonusHitPercent != 0 || mh.BonusCritPercent != c.mhCrit {
				t.Errorf("main-hand hit and crit = %0.2f%% and %0.2f%%, want 0%% and %0.2f%%", mh.BonusHitPercent, mh.BonusCritPercent, c.mhCrit)
			}
			if c.hasOH {
				oh := war.AutoAttacks.OHAuto()
				if oh.BonusHitPercent != c.ohHit || oh.BonusCritPercent != c.ohCrit {
					t.Errorf("off-hand hit and crit = %0.2f%% and %0.2f%%, want %0.2f%% and %0.2f%%", oh.BonusHitPercent, oh.BonusCritPercent, c.ohHit, c.ohCrit)
				}
			}
			if c.wantAura != "" {
				if aura := war.GetAura(c.wantAura); aura == nil || !aura.IsActive() {
					t.Errorf("%s is not up", c.wantAura)
				}
			}
		})
	}
}

// Takes miss, dodge, parry and block off the spell's casts on the target.
func landEveryCast(sim *core.Simulation, war *core.Character, target *core.Unit, spell *core.Spell) {
	war.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
	target.PseudoStats.BaseDodgeChance, target.PseudoStats.BaseParryChance, target.PseudoStats.BaseBlockChance = 0, 0, 0
	hand := war.AttackTables[target.UnitIndex].Hand(spell)
	hand.BaseDodgeChance, hand.BaseParryChance, hand.BaseBlockChance = 0, 0, 0
}

// Landed Shield Slams and Shield Bashes roll neither Windfury Totem (EV-0008) nor the main hand's Crusader,
// and roll both without their shield requirement.
func TestShieldHitsRollNeitherWindfuryTotemNorTheMainHandEnchant(t *testing.T) {
	for _, name := range []string{"Shield Bash", "Shield Slam"} {
		t.Run(name, func(t *testing.T) {
			sim, war, target := shieldTestSim(t)
			spell := shieldSpells(t, war)[name]
			war.AutoAttacks.CancelAutoSwing(sim)
			landEveryCast(sim, war, target, spell)

			holyStrength := war.GetAura("Holy Strength (MH)")
			windfury := war.GetSpell(core.ActionID{SpellID: windfuryTotemStrike})
			if holyStrength == nil || windfury == nil {
				t.Fatal("the main hand's Crusader or Windfury Totem registered no proc")
			}
			landed := func() int32 {
				metrics := spell.SpellMetrics[target.UnitIndex]
				return metrics.Hits + metrics.Crits
			}
			strikes := func() int32 {
				return windfury.SpellMetrics[target.UnitIndex].Casts
			}

			// Each cast's procs go off by the end of its spell batch.
			cast := func() {
				spell.SkipCastAndApplyEffects(sim, target)
				stepPastBatch(t, sim)
			}
			// A Windfury Totem hit is a main-hand weapon hit that rolls Crusader itself, so only a cast
			// whose batch brought no Windfury hit shows Crusader rolling on the cast.
			castProcsCrusader := func() bool {
				holyStrength.Deactivate(sim)
				before := strikes()
				cast()
				return holyStrength.IsActive() && strikes() == before
			}

			const casts = 1000
			var crusaderProcs int
			for range casts {
				if castProcsCrusader() {
					crusaderProcs++
				}
			}
			windfuryProcs := strikes()
			if got := landed(); got != casts {
				t.Fatalf("%d of %d casts landed, want all of them", got, casts)
			}
			if crusaderProcs != 0 {
				t.Errorf("%d of %d landed casts procced the main hand's Crusader, want none", crusaderProcs, casts)
			}
			if windfuryProcs != 0 {
				t.Errorf("%d landed casts brought %d Windfury Totem hits, want none", casts, windfuryProcs)
			}

			spell.CastRequirement.Shield = false
			procced := false
			for i := 0; i < 1000 && (!procced || strikes() == 0); i++ {
				procced = castProcsCrusader() || procced
			}
			if !procced || strikes() == 0 {
				t.Errorf("1000 casts without the shield requirement procced Crusader: %t, and brought %d Windfury Totem hits, want both, so the checks above prove nothing",
					procced, strikes())
			}
		})
	}
}

// Sweeping Strikes' copied hit 12723 rolls neither Nightblade's bolt nor Crusader and the normalized
// hit 26654 rolls both. The copied hit with melee DefenseType rolls them too.
func TestSweepingStrikesCopiedHitRollsNoWeaponProc(t *testing.T) {
	sim, war, _ := swordSpecSim(t, 1, &proto.RaidBuffs{}, crusader)
	target := war.CurrentTarget

	// The copied hit carries both hands' special bits, so Crusader's handler can raise the off-hand
	// buff. The normalized hit is the main hand's.
	holyStrength := []*core.Aura{war.GetAura("Holy Strength (MH)"), war.GetAura("Holy Strength (OH)")}
	shadowBolt := war.GetSpell(core.ActionID{SpellID: 18211})
	copied := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit})
	normalized := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit, Tag: 1})
	if holyStrength[0] == nil || holyStrength[1] == nil || shadowBolt == nil || copied == nil || normalized == nil {
		t.Fatal("the warrior lacks Crusader, Nightblade's bolt or a Sweeping Strikes hit")
	}

	// Each hit's procs go off by the end of its spell batch.
	procs := func(spell *core.Spell) (crusader, offHandCrusader int, bolts int32) {
		t.Helper()
		before := shadowBolt.SpellMetrics[target.UnitIndex].Casts
		for range 1000 {
			for _, aura := range holyStrength {
				aura.Deactivate(sim)
			}
			spell.SkipCastAndApplyEffects(sim, target)
			stepPastBatch(t, sim)
			if holyStrength[0].IsActive() || holyStrength[1].IsActive() {
				crusader++
			}
			if holyStrength[1].IsActive() {
				offHandCrusader++
			}
		}
		return crusader, offHandCrusader, shadowBolt.SpellMetrics[target.UnitIndex].Casts - before
	}

	if crusader, _, bolts := procs(copied); crusader != 0 || bolts != 0 {
		t.Errorf("1000 copied hits procced Crusader %d and Nightblade %d times, want neither", crusader, bolts)
	}
	if crusader, offHand, bolts := procs(normalized); crusader == 0 || offHand != 0 || bolts == 0 {
		t.Errorf("1000 normalized hits procced Crusader %d (%d as the off hand's) and Nightblade %d times, want both, none as the off hand's", crusader, offHand, bolts)
	}
	copied.DefenseType = core.DefenseTypeMelee
	if crusader, _, bolts := procs(copied); crusader == 0 || bolts == 0 {
		t.Errorf("1000 copied hits with melee DefenseType procced Crusader %d and Nightblade %d times, want both, so the first check proves nothing", crusader, bolts)
	}
}

// Sweeping Strikes' copied hit never rolls Windfury Totem. Its normalized hit does.
func TestSweepingStrikesCopiedHitRollsNoWindfuryTotem(t *testing.T) {
	sim, war, _ := swordSpecSim(t, 2, &proto.RaidBuffs{WindfuryTotem: true}, 0)
	target := war.CurrentTarget
	windfury := war.GetSpell(core.ActionID{SpellID: windfuryTotemStrike})
	trigger := war.GetAura("Windfury Totem Trigger")
	copied := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit})
	normalized := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit, Tag: 1})
	if windfury == nil || trigger == nil || copied == nil || normalized == nil {
		t.Fatal("the warrior lacks the Windfury Totem proc or a Sweeping Strikes hit")
	}

	strikes := func(spell *core.Spell) int32 {
		t.Helper()
		before := windfury.SpellMetrics[target.UnitIndex].Casts
		for range 1000 {
			trigger.Icd.Reset()
			spell.SkipCastAndApplyEffects(sim, target)
			stepPastBatch(t, sim)
		}
		return windfury.SpellMetrics[target.UnitIndex].Casts - before
	}
	if got := strikes(copied); got != 0 {
		t.Errorf("1000 copied hits brought %d Windfury Totem hits, want 0", got)
	}
	if got := strikes(normalized); got == 0 {
		t.Error("1000 normalized hits brought no Windfury Totem hit, so the check above proves nothing")
	}
}

// A sim of two level 60 targets, and the damage of Sweeping Strikes' copied hit on the second over the damage of the
// Mortal Strike it copies on the first, for the next one that lands.
func sweepingStrikesCopySim(t *testing.T) (war *dps.DpsWarrior, first, second *core.Unit, ratio func() float64) {
	t.Helper()
	sim, war, _ := swordSpecSim(t, 2, &proto.RaidBuffs{}, 0)
	// No Sword Specialization swing lands in the batch, so the copy measured is the Mortal Strike's.
	war.GetAura("Weaponmaster (Sword)").Deactivate(sim)
	copied := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit})
	if war.MortalStrike == nil || copied == nil || war.SweepingStrikesAura == nil {
		t.Fatal("the warrior lacks Mortal Strike or Sweeping Strikes")
	}
	first = war.CurrentTarget
	second = war.Env.NextActiveTargetUnit(first)
	first.Level, second.Level = core.CharacterLevel, core.CharacterLevel

	return war, first, second, func() float64 {
		t.Helper()
		for range 100 {
			war.SweepingStrikesAura.Activate(sim)
			war.SweepingStrikesAura.SetStacks(sim, war.SweepingStrikesAura.MaxStacks)
			hitBefore := war.MortalStrike.SpellMetrics[first.UnitIndex].TotalDamage
			copyBefore := copied.SpellMetrics[second.UnitIndex].TotalDamage
			war.MortalStrike.SkipCastAndApplyEffects(sim, first)
			stepPastBatch(t, sim)
			if hit := war.MortalStrike.SpellMetrics[first.UnitIndex].TotalDamage - hitBefore; hit > 0 {
				return (copied.SpellMetrics[second.UnitIndex].TotalDamage - copyBefore) / hit
			}
		}
		t.Fatal("100 Mortal Strikes never landed")
		return 0
	}
}

// Sweeping Strikes' copied hit equals the hit under Two-Handed Weapon Specialization alone, and a 10%
// physical damage bonus raises the copy by 10% more.
func TestSweepingStrikesCopiedHitTakesDamageBonusesAgain(t *testing.T) {
	war, _, _, ratio := sweepingStrikesCopySim(t)
	if war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] <= 1 {
		t.Fatal("Two-Handed Weapon Specialization raises no physical damage, so the first check proves nothing")
	}

	without := ratio()
	if math.Abs(without-1) > 1e-9 {
		t.Fatalf("with Two-Handed Weapon Specialization alone the copy is %.6f of its hit, want 1", without)
	}
	war.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1.1
	if got := ratio() / without; math.Abs(got-1.1) > 1e-9 {
		t.Errorf("a 10%% physical damage bonus raises the copy against its hit by a factor of %.6f, want 1.1", got)
	}
}

// What each target does to Sweeping Strikes' copied hit, as the copy's share of its hit.
func TestSweepingStrikesCopiedHitReadsBothTargets(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(first, second *core.Unit)
		want float64
	}{
		{"double damage taken by the first target stays in the hit", func(first, _ *core.Unit) { first.PseudoStats.DamageTakenMultiplier *= 2 }, 1},
		{"a quarter of the damage taken by the second target", func(_, second *core.Unit) { second.PseudoStats.DamageTakenMultiplier *= 0.25 }, 0.25},
		{"flat physical damage taken by the second target adds nothing", func(_, second *core.Unit) { second.PseudoStats.BonusPhysicalDamageTaken += 100 }, 1},
		{"a level 63 first target", func(first, _ *core.Unit) { first.Level = 63 }, core.CreatureStatsByLevel[60].Health / core.CreatureStatsByLevel[63].Health},
		{"a level 63 second target", func(_, second *core.Unit) { second.Level = 63 }, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, first, second, ratio := sweepingStrikesCopySim(t)
			c.set(first, second)
			if got := ratio(); math.Abs(got-c.want) > 1e-9 {
				t.Errorf("the copy is %.6f of its hit, want %.6f", got, c.want)
			}
		})
	}
}

// Which hit of Sweeping Strikes an Execute brings, by the second target's health. Every target reaches 20% at one time,
// so both cases cast on a copy of the first target taken above it.
func TestSweepingStrikesOnExecuteFollowsTheSecondTargetsHealth(t *testing.T) {
	const executeID = 20662 // The top rank.
	for _, c := range []struct {
		name       string
		inExecute  bool
		normalized int32
		copied     int32
	}{
		{"above 20%", false, 1, 0},
		{"at 20%", true, 0, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, war, _ := swordSpecSim(t, 2, &proto.RaidBuffs{}, 0)
			execute := war.GetSpell(core.ActionID{SpellID: executeID})
			copied := war.GetSpell(core.ActionID{SpellID: sweepingStrikesHit})
			if execute == nil || copied == nil || war.SweepingStrikesAura == nil {
				t.Fatal("the warrior lacks Execute or Sweeping Strikes")
			}
			// No Sword Specialization swing follows, so the hits counted are the Execute's.
			war.GetAura("Weaponmaster (Sword)").Deactivate(sim)
			first := *war.CurrentTarget
			second := war.Env.NextActiveTargetUnit(&first)
			if c.inExecute {
				core.StepFor(t, sim, time.Duration((1-sim.Encounter.ExecuteProportion_20)*float64(sim.Duration))-sim.CurrentTime)
			}
			if first.IsExecutePhase20() {
				t.Fatal("the first target is at or below 20% health")
			}
			if got := second.IsExecutePhase20(); got != c.inExecute {
				t.Fatalf("the second target is at or below 20%% health: %v, want %v", got, c.inExecute)
			}

			for range 100 {
				war.SweepingStrikesAura.Activate(sim)
				war.SweepingStrikesAura.SetStacks(sim, war.SweepingStrikesAura.MaxStacks)
				execute.SkipCastAndApplyEffects(sim, &first)
				stepPastBatch(t, sim)
				if execute.SpellMetrics[first.UnitIndex].TotalDamage == 0 {
					continue
				}
				if got := war.SweepingStrikesNormalizedAttack.SpellMetrics[second.UnitIndex].Casts; got != c.normalized {
					t.Errorf("a landed Execute brought %d normalized strikes, want %d", got, c.normalized)
				}
				if got := copied.SpellMetrics[second.UnitIndex].Casts; got != c.copied {
					t.Errorf("a landed Execute brought %d copied hits, want %d", got, c.copied)
				}
				if spent := war.SweepingStrikesAura.MaxStacks - war.SweepingStrikesAura.GetStacks(); spent != 1 {
					t.Errorf("a landed Execute used %d charges, want 1", spent)
				}
				return
			}
			t.Fatal("100 Executes never landed")
		})
	}
}

// Heroic Strike goes off on the next swing, which casts it directly, so the press that queues it is the
// manual cast. A press whose swing never fires still counts.
func TestHeroicStrikeCountsItsQueuingPressAsAManualCast(t *testing.T) {
	player := &proto.Player{
		Name:          "Press Count",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet,
		TalentsString: furyTalents,
		Spec:          dpsOptions,
		Rotation:      core.GetAplRotation("../../ui/specs/warrior/dps/apls", "fury").Rotation,
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 5, RandomSeed: 1},
	})

	const heroicStrike = 11567 // The trainer's rank, the one the Fury preset presses.
	for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if action.Id.GetSpellId() != heroicStrike || action.Id.Tag != 0 {
			continue
		}
		var presses, swings int32
		for _, target := range action.Targets {
			presses += target.ManualCasts
			swings += target.Casts
		}
		if swings == 0 || presses < swings {
			t.Errorf("Heroic Strike: ManualCasts = %d, Casts = %d, want at least as many presses as swings above 0", presses, swings)
		}
		return
	}
	t.Fatal("the result has no Heroic Strike action")
}

// Howling Hide 284262's 1330916, which hears landings that deal no damage, rolls on Execute's damage and never
// on its cast attack: a dodged Execute puts up no Howler's Cry, and a landed one puts it up.
func TestExecuteRollsAZeroDamageLandingProcOnItsDamageAlone(t *testing.T) {
	row := spelldata.MustFind(1330916)
	original := *row
	row.ProcChance, row.ICDMs = 100, 0
	t.Cleanup(func() { *row = original })

	items := core.EmptyItemSpecs()
	items[proto.ItemSlot_ItemSlotBack].Id = 284262
	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(p *proto.Player) { p.Equipment = &proto.EquipmentSpec{Items: items} })
	war := sim.Raid.Parties[0].Players[0].GetCharacter()
	target := sim.Encounter.AllTargetUnits[0]
	war.AutoAttacks.CancelAutoSwing(sim)
	execute := war.GetSpell(core.ActionID{SpellID: 20662})
	howl := target.GetAuraByID(core.ActionID{SpellID: 1315767})
	if execute == nil || howl == nil {
		t.Fatal("the warrior has no Execute, or 284262 registers no debuff")
	}
	landEveryCast(sim, war, target, execute)

	for _, dodged := range []bool{true, false} {
		war.AttackTables[target.UnitIndex].Hand(execute).BaseDodgeChance = core.TernaryFloat64(dodged, 1, 0)
		howl.Deactivate(sim)
		execute.SkipCastAndApplyEffects(sim, target)
		stepPastBatch(t, sim)
		if howl.IsActive() == dodged {
			t.Errorf("an Execute dodged %t left Howler's Cry up %t, want %t", dodged, howl.IsActive(), !dodged)
		}
	}
}

// Runs the sim strictly past one spell batch, so every deferred proc due in it has fired whatever the
// order of actions at the same time.
func stepPastBatch(t *testing.T, sim *core.Simulation) {
	t.Helper()
	at := sim.CurrentTime + core.SpellBatchWindow
	if !core.StepTo(sim, at+1) {
		t.Fatalf("the sim did not pass %v", at)
	}
}

// Victorious State hears the killing blow: a credited kill lets Victory Rush be cast, a death the
// raid gets no kill for does not, and Victory Rush uses the buff.
func TestAKillingBlowEnablesVictoryRush(t *testing.T) {
	sim, war, unit := newWindowSim(t)
	target := sim.Encounter.AllTargets[0]
	victorious := war.VictoryRush.RelatedSelfBuff

	target.Die(sim, 0)
	stepPastBatch(t, sim)
	if victorious.IsActive() {
		t.Error("a death with no kill credit put up Victorious")
	}

	target.Enable(sim)
	target.Die(sim, 1)
	stepPastBatch(t, sim)
	target.Enable(sim)
	if castable := war.VictoryRush.CanCast(sim, unit); !victorious.IsActive() || !castable {
		t.Fatalf("after a killing blow Victorious is up %v and Victory Rush castable %v, want both", victorious.IsActive(), castable)
	}

	war.VictoryRush.Cast(sim, unit)
	if victorious.IsActive() {
		t.Error("Victory Rush left Victorious up")
	}
}

// An engineer warrior at 100 rage with no swing running, its Cleave queue spell and aura, and the
// explosive the consumables register.
func newThrowerSim(t *testing.T, consumes *proto.ConsumesSpec, explosiveID int32, queueDelay int32) (sim *core.Simulation, war *dps.DpsWarrior, queueCleave *core.Spell, queue *core.Aura, explosive *core.Spell) {
	t.Helper()
	sim = newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(p *proto.Player) {
		p.Equipment = core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet
		p.Spec = &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{
				UseBattleShout: true,
				DefaultStance:  proto.WarriorStance_WarriorStanceBerserker,
				QueueDelay:     queueDelay,
			},
		}}}
		p.Profession1 = proto.Profession_Engineering
		p.Consumables = consumes
	})
	war = sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	war.AutoAttacks.CancelAutoSwing(sim)
	war.AddRage(sim, 100, war.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain}))

	queueCleave = war.GetSpell(war.Cleave.ActionID.WithTag(1))
	queue = war.GetAura("HS/Cleave Queue Aura-" + war.Cleave.ActionID.String())
	explosive = war.GetSpell(core.ActionID{ItemID: explosiveID})
	if queueCleave == nil || queue == nil || explosive == nil {
		t.Fatalf("queue spell %v, queue aura %v, explosive %v; want all registered", queueCleave, queue, explosive)
	}
	return sim, war, queueCleave, queue, explosive
}

// Throwing an explosive with a cast drops a Heroic Strike or Cleave queued for the next swing. The
// instant sapper charge keeps it.
func TestExplosiveDropsTheQueuedCleave(t *testing.T) {
	for _, tc := range []struct {
		name       string
		itemID     int32
		consumes   *proto.ConsumesSpec
		wantQueued bool
	}{
		{"Ez-Thro Dynamite II drops it", 18588, &proto.ConsumesSpec{ExplosiveId: 18588}, false},
		{"Goblin Sapper Charge keeps it", 10646, &proto.ConsumesSpec{ExtraIds: []int32{10646}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, war, queueCleave, queue, explosive := newThrowerSim(t, tc.consumes, tc.itemID, 0)
			if !queueCleave.Cast(sim, war.CurrentTarget) || !queue.IsActive() {
				t.Fatal("Cleave could not be queued")
			}
			if !explosive.Cast(sim, war.CurrentTarget) {
				t.Fatal("the explosive could not be thrown")
			}
			if got := queue.IsActive(); got != tc.wantQueued {
				t.Errorf("Cleave queued after the throw = %v, want %v", got, tc.wantQueued)
			}
		})
	}
}

// A Cleave press still waiting out the Queue Delay goes with the throw too, and Cleave can be queued
// again once the throw is done.
func TestExplosiveDropsTheCleavePressInsideTheQueueDelay(t *testing.T) {
	sim, war, queueCleave, queue, explosive := newThrowerSim(t, &proto.ConsumesSpec{ExplosiveId: 18588}, 18588, 250)
	if !queueCleave.Cast(sim, war.CurrentTarget) {
		t.Fatal("Cleave could not be pressed")
	}
	if !explosive.Cast(sim, war.CurrentTarget) {
		t.Fatal("the explosive could not be thrown")
	}
	for sim.CurrentTime < 2*time.Second {
		sim.Step()
	}
	if queue.IsActive() {
		t.Error("Cleave queued during the throw, want the press inside the Queue Delay dropped")
	}
	if !queueCleave.Cast(sim, war.CurrentTarget) {
		t.Error("Cleave could not be queued again after the throw")
	}
}

// In Defensive Stance, the rage of Shield Specialization, Master of Defense and Bloodrage's instant
// rage make ThreatPerRageGained threat per rage without the warrior's threat multiplier, Bloodrage's
// rage over time makes it times the multiplier, and rage gained before the pull makes none.
func TestRageThreatFollowsItsSource(t *testing.T) {
	// No rotation: AddRage wakes the rotation, and the default one uses the rage at once.
	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(p *proto.Player) {
		p.Equipment = core.GetGearSet("../../ui/specs/warrior/protection/gear_sets", "preraid").GearSet
		p.TalentsString = protectionTalents
		p.Spec = protectionOptions
	})
	war, target := sim.Raid.Parties[0].Players[0].GetCharacter(), sim.Encounter.AllTargetUnits[0]

	rageThreat := war.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain})
	bloodrage := war.GetSpell(core.ActionID{SpellID: 2687})
	if rageThreat == nil || bloodrage == nil {
		t.Fatal("the warrior has no rage gain threat or no Bloodrage")
	}
	multiplier := war.PseudoStats.ThreatMultiplier * war.PseudoStats.SchoolThreatMultiplier[stats.SchoolIndexPhysical]
	if multiplier == 1 {
		t.Fatal("Defensive Stance sets no threat multiplier, so the checks below prove nothing")
	}

	threatPerRage := func(gainRage func()) float64 {
		t.Helper()
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		threatBefore := rageThreat.SpellMetrics[target.UnitIndex].TotalThreat
		gainRage()
		if war.CurrentRage() == 0 {
			t.Fatal("no rage was gained")
		}
		return (rageThreat.SpellMetrics[target.UnitIndex].TotalThreat - threatBefore) / war.CurrentRage()
	}

	avoid := func(outcome core.HitOutcome) func() {
		return func() {
			for range 1000 {
				war.OnSpellHitTaken(sim, &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, Unit: target},
					&core.SpellResult{Target: &war.Unit, Outcome: outcome})
				if war.CurrentRage() > 0 {
					return
				}
			}
		}
	}
	if got := threatPerRage(avoid(core.OutcomeBlock)); math.Abs(got-core.ThreatPerRageGained) > 1e-9 {
		t.Errorf("Shield Specialization's rage made %v threat per rage, want %v", got, float64(core.ThreatPerRageGained))
	}
	if got := threatPerRage(avoid(core.OutcomeDodge)); math.Abs(got-core.ThreatPerRageGained) > 1e-9 {
		t.Errorf("Master of Defense's rage made %v threat per rage, want %v", got, float64(core.ThreatPerRageGained))
	}

	bloodrageInstant := func() { bloodrage.SkipCastAndApplyEffects(sim, &war.Unit) }
	if got := threatPerRage(bloodrageInstant); math.Abs(got-core.ThreatPerRageGained) > 1e-9 {
		t.Errorf("Bloodrage's instant rage made %v threat per rage, want %v", got, float64(core.ThreatPerRageGained))
	}

	bloodrageTick := func() { bloodrage.SelfHot().TickOnce(sim) }
	if got, want := threatPerRage(bloodrageTick), core.ThreatPerRageGained*multiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("Bloodrage's rage over time made %v threat per rage, want %v", got, want)
	}

	sim.CurrentTime = -time.Second
	if got := threatPerRage(bloodrageTick); got != 0 {
		t.Errorf("rage gained before the pull made %v threat per rage, want 0", got)
	}
}

// Reckless Swings and Bloodrage each cost their share of base health, booked under their own
// action and not as damage taken.
func TestHealthCostsSpendAShareOfBaseHealthUnderTheirOwnAction(t *testing.T) {
	sim, war := orcWarriorSim(t, "p1_fury", recklessSwingsTalents)

	for _, id := range []int32{1329555, 2687} {
		spell := war.GetSpell(core.ActionID{SpellID: id})
		if spell == nil {
			t.Fatalf("the warrior has no spell %d", id)
		}
		want := war.BaseHealth() * float64(spelldata.MustFind(id).Power(dbcenums.POWER_HEALTH).CostPct) / 100
		if want <= 0 {
			t.Fatalf("%s states no health cost", spell.ActionID)
		}

		before := war.CurrentHealth()
		spell.SkipCastAndApplyEffects(sim, &war.Unit)
		if got := before - war.CurrentHealth(); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s took %v health, want %v", spell.ActionID, got, want)
		}
		if got := spell.HealthMetrics(&war.Unit).Gain; math.Abs(got+want) > 1e-9 {
			t.Errorf("%s booked %v health under its own action, want %v", spell.ActionID, got, -want)
		}
	}

	if events := war.DamageTakenHealthMetrics.Events; events != 0 {
		t.Errorf("damage taken counted %d health events, want none", events)
	}
}

// swordSpecSimWith with a two-handed sword, Nightblade.
func swordSpecSim(t *testing.T, targets int, raidBuffs *proto.RaidBuffs, mainHandEnchant int32) (*core.Simulation, *dps.DpsWarrior, func() int32) {
	t.Helper()
	return swordSpecSimWith(t, targets, raidBuffs, mainHandEnchant, 1982, 0)
}

// An Arms warrior with its auto attacks stopped, so every swing the test counts comes from the hits it
// deals. An off-hand item of 0 keeps the gear set's.
func swordSpecSimWith(t *testing.T, targets int, raidBuffs *proto.RaidBuffs, mainHandEnchant, mainHand, offHand int32) (*core.Simulation, *dps.DpsWarrior, func() int32) {
	t.Helper()

	gear := googleProto.Clone(core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_arms").GearSet).(*proto.EquipmentSpec)
	gear.Items[mainHandSlot] = &proto.ItemSpec{Id: mainHand, Enchant: mainHandEnchant}
	if offHand != 0 {
		gear.Items[mainHandSlot+1] = &proto.ItemSpec{Id: offHand}
	}
	encounter := core.MakeSingleTargetEncounter(0)
	for len(encounter.Targets) < targets {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	player := &proto.Player{
		Name:          "Sword",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     gear,
		TalentsString: armsTalents,
		Spec:          dpsOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}), encounter)
	stepPastBatch(t, sim)
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	war.AutoAttacks.CancelAutoSwing(sim)

	swordSpec := war.GetAura("Weaponmaster (Sword)")
	if swordSpec == nil || !swordSpec.IsActive() {
		t.Fatal("Weaponmaster's sword proc is not up")
	}
	swing := war.GetSpell(core.ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: swordSpec.ActionID.SpellID})
	if swing == nil {
		t.Fatal("Weaponmaster registered no extra swing")
	}
	swings := func() int32 {
		var casts int32
		for _, metrics := range swing.SpellMetrics {
			casts += metrics.Casts
		}
		return casts
	}
	return sim, war, swings
}

// Whirlwind rolls Sword Specialization on every landed strike, Execute on its cast and its damage, and
// Cleave once a cast. No cast brings more than one extra swing.
func TestSwordSpecializationBringsOneSwingACast(t *testing.T) {
	for _, c := range []struct {
		name              string
		spell             core.ActionID
		mainHand, offHand int32
		targets           int
		severalRolls      bool
	}{
		{"Whirlwind", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand), 1982, 0, 4, true},
		{"Whirlwind, a sword in each hand", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand), 15806, 6829, 4, true},
		{"Execute", core.ActionID{SpellID: 20662}, 1982, 0, 1, true},
		{"Cleave", core.ActionID{SpellID: 20569}, 1982, 0, 3, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, war, swings := swordSpecSimWith(t, c.targets, &proto.RaidBuffs{}, 0, c.mainHand, c.offHand)
			spell := war.GetSpell(c.spell)
			if spell == nil {
				t.Fatalf("the warrior has no %s", c.name)
			}

			const casts = 4000
			swordSpec := war.GetAura("Weaponmaster (Sword)")
			var total int32
			for range casts {
				swordSpec.Icd.Reset()
				before := swings()
				spell.SkipCastAndApplyEffects(sim, war.CurrentTarget)
				stepPastBatch(t, sim)
				got := swings() - before
				if got > 1 {
					t.Fatalf("one %s brought %d extra swings, want at most 1", c.name, got)
				}
				total += got
			}
			if total == 0 {
				t.Fatalf("%d casts of %s brought no extra swing, so the check above proves nothing", casts, c.name)
			}
			const weaponmaster = 1290261
			oneRoll := casts * spelldata.Talent(weaponmaster, 5).EffectAt(3).FractionAt(war.Talents.Weaponmaster)
			if several := float64(total) >= 1.5*oneRoll; several != c.severalRolls {
				t.Errorf("%d casts of %s on %d targets brought %d extra swings where one roll a cast brings %.0f: several rolls a cast %t, want %t",
					casts, c.name, c.targets, total, oneRoll, several, c.severalRolls)
			}
		})
	}
}

// A hit inside the ICD of Weaponmaster's sword proc 12281 brings no second swing.
func TestSwordSpecializationKeepsItsICD(t *testing.T) {
	sim, war, swings := swordSpecSim(t, 1, &proto.RaidBuffs{}, 0)

	hits := func() int32 {
		t.Helper()
		before := swings()
		for range 1000 {
			war.OnSpellHitDealt(sim, war.MortalStrike, &core.SpellResult{Target: war.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}
		stepPastBatch(t, sim)
		return swings() - before
	}

	if got := hits(); got != 1 {
		t.Errorf("1000 hits at once brought %d extra swings, want 1", got)
	}
	const beforeTheEnd = 3 * core.SpellBatchWindow
	core.StepFor(t, sim, spelldata.MustFind(12281).ICD()-beforeTheEnd)
	if got := hits(); got != 0 {
		t.Errorf("1000 hits just before the ICD ends brought %d extra swings, want 0", got)
	}
	core.StepFor(t, sim, beforeTheEnd)
	if got := hits(); got != 1 {
		t.Errorf("1000 hits after the ICD brought %d extra swings, want 1", got)
	}
}

// Sweeping Strikes' hits bring no Sword Specialization swing. The warrior's own main-hand swings and
// Windfury Totem hits do bring them.
func TestSwordSpecializationSkipsSweepingStrikesHits(t *testing.T) {
	sim, war, swings := swordSpecSim(t, 1, &proto.RaidBuffs{WindfuryTotem: true}, 0)

	hits := func(spell *core.Spell) int32 {
		t.Helper()
		war.GetAura("Weaponmaster (Sword)").Icd.Reset()
		before := swings()
		for range 2000 {
			war.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: war.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
		}
		stepPastBatch(t, sim)
		return swings() - before
	}

	for _, id := range []core.ActionID{
		{SpellID: sweepingStrikesHit},
		{SpellID: sweepingStrikesHit, Tag: 1},
	} {
		spell := war.GetSpell(id)
		if spell == nil {
			t.Fatalf("the warrior has no %v", id)
		}
		if got := hits(spell); got != 0 {
			t.Errorf("2000 landed hits of %v brought %d Sword Specialization swings, want 0", id, got)
		}
	}

	strike := war.GetSpell(core.ActionID{SpellID: windfuryTotemStrike})
	if strike == nil {
		t.Fatal("the warrior has no Windfury Totem hit")
	}
	if got := hits(strike); got == 0 {
		t.Error("2000 landed Windfury Totem hits brought no Sword Specialization swing, want some")
	}
	if got := hits(war.AutoAttacks.MHAuto()); got == 0 {
		t.Error("2000 landed main-hand swings brought no Sword Specialization swing, so the checks above prove nothing")
	}
}

// A Sword Specialization swing is lost when its target dies before it swings.
func TestSwordSpecializationSwingIsLostWhenItsTargetDies(t *testing.T) {
	sim, war, swings := swordSpecSim(t, 2, &proto.RaidBuffs{}, 0)
	target := sim.Encounter.AllTargets[0]
	hits := func() {
		war.GetAura("Weaponmaster (Sword)").Icd.Reset()
		for range 2000 {
			war.OnSpellHitDealt(sim, war.AutoAttacks.MHAuto(), &core.SpellResult{Target: &target.Unit, Outcome: core.OutcomeHit, Damage: 100})
		}
	}

	before := swings()
	hits()
	stepPastBatch(t, sim)
	if swings() == before {
		t.Fatal("2000 landed main-hand swings brought no Sword Specialization swing, so the check below proves nothing")
	}

	before = swings()
	hits()
	target.Die(sim, 1)
	stepPastBatch(t, sim)
	if got := swings() - before; got != 0 {
		t.Errorf("%d Sword Specialization swings went off after their target died, want 0", got)
	}
}

// Victory Rush heals on its own spell, and its heal makes ThreatPerHealingDone threat for each point of
// health it restores, overheal left out, times the warrior's threat multiplier.
func TestVictoryRushHealMakesThreat(t *testing.T) {
	sim, war, target := shieldTestSim(t)
	victoryRush := war.GetSpell(core.ActionID{SpellID: 402927})
	if victoryRush == nil {
		t.Fatal("the warrior has no Victory Rush")
	}
	if heal := war.GetSpell(victoryRush.ActionID.WithTag(1)); heal != nil {
		t.Errorf("Victory Rush registers a separate heal %v, want the heal on Victory Rush itself", heal.ActionID)
	}
	if victoryRush.ThreatMultiplier != 1 || victoryRush.FlatThreatBonus != 0 || victoryRush.ThreatAPCoefficient != 0 {
		t.Fatalf("Victory Rush has threat multiplier %v, flat threat %v and AP threat %v, want 1, 0 and 0 for the checks below",
			victoryRush.ThreatMultiplier, victoryRush.FlatThreatBonus, victoryRush.ThreatAPCoefficient)
	}
	multiplier := war.PseudoStats.ThreatMultiplier * war.PseudoStats.SchoolThreatMultiplier[victoryRush.SchoolIndex]
	if multiplier == 1 {
		t.Fatal("Defensive Stance sets no threat multiplier, so the check below proves nothing")
	}
	healed := war.MaxHealth() * spelldata.MustFind(victoryRush.ActionID.SpellID).EffectN(2).Percent()
	if healed == 0 {
		t.Fatal("the row states no heal, so the check below proves nothing")
	}

	// Half the heal is missing, so the other half overheals.
	war.RemoveHealth(sim, healed/2)
	victoryRush.SkipCastAndApplyEffects(sim, target)

	onTarget := victoryRush.SpellMetrics[target.UnitIndex]
	healThreat := onTarget.TotalThreat - onTarget.TotalDamage*multiplier
	if got, want := healThreat, core.ThreatPerHealingDone*healed/2*multiplier; math.Abs(got-want) > 1e-6 {
		t.Errorf("the heal made %v threat, want %v", got, want)
	}
	onSelf := victoryRush.SpellMetrics[war.UnitIndex]
	if got := onSelf.TotalHealing; math.Abs(got-healed) > 1e-6 {
		t.Errorf("Victory Rush shows %v healing, want the row's %v", got, healed)
	}
	if onSelf.Hits+onSelf.Crits != 0 {
		t.Errorf("the heal counts %d hits and %d crits, want none", onSelf.Hits, onSelf.Crits)
	}
	if got := war.CurrentHealth(); got != war.MaxHealth() {
		t.Errorf("the warrior has %v health after the heal, want the maximum %v", got, war.MaxHealth())
	}
}

// The block that uses Shield Block's last charge leaves the aura up to the end of its spell batch:
// another attack in that batch meets the raised block chance, one in a later batch does not.
func TestShieldBlockLastChargeCoversItsBatch(t *testing.T) {
	const shieldBlockID = 2565
	sim, war, target := shieldTestSim(t)
	shieldBlock := war.GetSpell(core.ActionID{SpellID: shieldBlockID})
	aura := war.GetAuraByID(core.ActionID{SpellID: shieldBlockID})
	if shieldBlock == nil || aura == nil {
		t.Fatal("the warrior has no Shield Block")
	}

	swing := target.AutoAttacks.MHAuto()
	blockChance := func() float64 {
		return war.GetTotalBlockChanceAsDefender(swing, target.AttackTables[war.UnitIndex])
	}
	block := func() {
		war.OnSpellHitTaken(sim, swing, &core.SpellResult{Target: &war.Unit, Outcome: core.OutcomeBlock})
	}

	withoutShieldBlock := blockChance()
	shieldBlock.SkipCastAndApplyEffects(sim, &war.Unit)
	withShieldBlock := blockChance()
	if withShieldBlock <= withoutShieldBlock {
		t.Fatal("Shield Block raised no block chance, so the checks below prove nothing")
	}

	for range aura.MaxStacks {
		block()
	}
	if !aura.IsActive() {
		t.Fatal("Shield Block ended at the block that spent its last charge")
	}
	if got := blockChance(); got != withShieldBlock {
		t.Errorf("a second attack in the batch meets a block chance of %v, want Shield Block's %v", got, withShieldBlock)
	}
	block()
	if !aura.IsActive() || aura.GetStacks() != 1 {
		t.Errorf("a second block in the batch left Shield Block up %v with %d charges, want up with its last one",
			aura.IsActive(), aura.GetStacks())
	}

	// Swings due inside the batch and at its end arrive as pending actions at an auto attack's priority.
	var inBatch, atBatchEnd float64
	swingAt := func(at time.Duration, seen *float64) {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: at, Priority: core.ActionPriorityAuto, OnAction: func(*core.Simulation) {
			*seen = blockChance()
			block()
		}})
	}
	swingAt(sim.CurrentTime+core.SpellBatchWindow/2, &inBatch)
	swingAt(sim.CurrentTime+core.SpellBatchWindow, &atBatchEnd)
	stepPastBatch(t, sim)
	if inBatch != withShieldBlock {
		t.Errorf("a swing inside the batch met a block chance of %v, want Shield Block's %v", inBatch, withShieldBlock)
	}
	if atBatchEnd != withoutShieldBlock {
		t.Errorf("a swing at the end of the batch met a block chance of %v, want %v without Shield Block", atBatchEnd, withoutShieldBlock)
	}
	if aura.IsActive() {
		t.Error("Shield Block is still up in the batch after its last charge was spent")
	}

	shieldBlock.SkipCastAndApplyEffects(sim, &war.Unit)
	for range aura.MaxStacks {
		block()
	}
	shieldBlock.SkipCastAndApplyEffects(sim, &war.Unit)
	stepPastBatch(t, sim)
	if !aura.IsActive() || aura.GetStacks() != aura.MaxStacks {
		t.Errorf("a recast in the batch of the last charge left Shield Block up %v with %d charges, want up with %d",
			aura.IsActive(), aura.GetStacks(), aura.MaxStacks)
	}
}

// Shield Slam adds twice the block value to its roll. Two sims on one seed roll the same damage, so
// the casts differ only by the block value they add.
func TestShieldSlamAddsTwiceTheBlockValue(t *testing.T) {
	slam := func(extraBlockValue float64) (*core.Simulation, *core.Unit, *core.Spell, float64) {
		sim, war, target := shieldTestSim(t)
		shieldSlam := shieldSpells(t, war)["Shield Slam"]
		war.AddStatDynamic(sim, stats.BlockValue, extraBlockValue)
		war.AddStatDynamic(sim, stats.PhysicalCritPercent, -200)
		landEveryCast(sim, war, target, shieldSlam)

		shieldSlam.SkipCastAndApplyEffects(sim, target)
		if hits := shieldSlam.SpellMetrics[target.UnitIndex].Hits; hits != 1 {
			t.Fatalf("Shield Slam landed %d plain hits, want 1", hits)
		}
		return sim, target, shieldSlam, war.BlockDamageReduction()
	}

	sim, target, base, baseBlock := slam(0)
	_, _, raised, raisedBlock := slam(10)
	added := raisedBlock - baseBlock
	if added == 0 {
		t.Fatal("the extra block value raised no block, so the check below proves nothing")
	}

	got := raised.SpellMetrics[target.UnitIndex].TotalDamage - base.SpellMetrics[target.UnitIndex].TotalDamage
	want := base.CalcDamage(sim, target, 2*added, base.OutcomeAlwaysHit).Damage
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("%v more block value added %v damage, want %v for twice the block value", added, got, want)
	}
}

// An Execute that misses, is dodged or is parried uses none of the rage above its cost and refunds
// nothing. A landed one uses all of it. The casts skip the cost, so only the extra rage moves.
func TestExecuteSpendsItsExtraRageOnlyWhenItLands(t *testing.T) {
	const executeID = 20662 // The top rank.
	for _, c := range []struct {
		name    string
		hand    core.AttackTableHand
		outcome func(core.SpellMetrics) int32
		lands   bool
	}{
		{"a miss", core.AttackTableHand{BaseMissChance: 2}, func(m core.SpellMetrics) int32 { return m.Misses }, false},
		{"a dodge", core.AttackTableHand{BaseDodgeChance: 1}, func(m core.SpellMetrics) int32 { return m.Dodges }, false},
		{"a parry", core.AttackTableHand{BaseParryChance: 1}, func(m core.SpellMetrics) int32 { return m.Parries }, false},
		{"a landed hit", core.AttackTableHand{}, func(m core.SpellMetrics) int32 { return m.Hits + m.Crits }, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, war, target := newWindowSim(t)
			execute := war.GetSpell(core.ActionID{SpellID: executeID})
			if execute == nil {
				t.Fatal("the warrior has no Execute")
			}
			war.PseudoStats.InFrontOfTarget = true
			target.PseudoStats.BaseDodgeChance, target.PseudoStats.BaseParryChance, target.PseudoStats.BaseBlockChance = 0, 0, 0
			*war.AttackTables[target.UnitIndex].Hand(execute) = c.hand

			war.AddRage(sim, 30, war.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain}))
			before := war.CurrentRage()
			if before == 0 || before > war.MaximumRage()-execute.Cost.GetCurrentCost() {
				t.Fatalf("the warrior holds %v rage, want some within what Execute can spend", before)
			}

			execute.SkipCastAndApplyEffects(sim, target)
			if got := c.outcome(execute.SpellMetrics[target.UnitIndex]); got != 1 {
				t.Fatalf("Execute counted %d of %s, want 1", got, c.name)
			}
			want := before
			if c.lands {
				want = 0
			}
			if got := war.CurrentRage(); got != want {
				t.Errorf("%s left %v of %v rage, want %v", c.name, got, before, want)
			}
		})
	}
}

// Execute's cast makes an attack of its own before the damage, and that attack rolls Windfury Totem
// when it lands, so a cast whose damage is dodged can still bring a Windfury Totem hit.
func TestExecuteCastAttackRollsWindfuryTotem(t *testing.T) {
	const executeID = 20662 // The top rank.
	sim, war, target := shieldTestSim(t)
	war.AutoAttacks.CancelAutoSwing(sim)
	execute := war.GetSpell(core.ActionID{SpellID: executeID})
	windfury := war.GetSpell(core.ActionID{SpellID: windfuryTotemStrike})
	trigger := war.GetAura("Windfury Totem Trigger")
	if execute == nil || windfury == nil || trigger == nil {
		t.Fatal("the warrior has no Execute or no Windfury Totem proc")
	}
	landEveryCast(sim, war, target, execute)
	war.AttackTables[target.UnitIndex].Hand(execute).BaseDodgeChance = 0.5

	var dodged, dodgedStrikes int32
	for range 2000 {
		trigger.Icd.Reset()
		dodges := execute.SpellMetrics[target.UnitIndex].Dodges
		strikes := windfury.SpellMetrics[target.UnitIndex].Casts
		execute.SkipCastAndApplyEffects(sim, target)
		stepPastBatch(t, sim)
		if execute.SpellMetrics[target.UnitIndex].Dodges > dodges {
			dodged++
			dodgedStrikes += windfury.SpellMetrics[target.UnitIndex].Casts - strikes
		}
	}
	if dodged == 0 {
		t.Fatal("no Execute damage was dodged, so the check below proves nothing")
	}
	if dodgedStrikes == 0 {
		t.Errorf("%d casts whose damage was dodged brought no Windfury Totem hit, want some from the cast's own attack", dodged)
	}
}

// Execute's cast attack deals no damage, so Iceblade Hacker's every-hit swing damage answers only
// the damage: one per landed Execute (EV-0272).
func TestExecuteCastsIcebladeHackersSwingDamageOnce(t *testing.T) {
	const executeID = 20662 // The top rank.
	gear := googleProto.Clone(core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_arms").GearSet).(*proto.EquipmentSpec)
	gear.Items[mainHandSlot] = &proto.ItemSpec{Id: 13952}
	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(p *proto.Player) { p.Equipment = gear })
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	target := sim.Encounter.AllTargetUnits[0]
	war.AutoAttacks.CancelAutoSwing(sim)
	execute := war.GetSpell(core.ActionID{SpellID: executeID})
	swingDamage := war.GetSpell(core.ActionID{SpellID: 1298414})
	if execute == nil || swingDamage == nil {
		t.Fatal("the warrior has no Execute or no Iceblade Hacker swing damage")
	}
	landEveryCast(sim, &war.Character, target, execute)

	const casts = 20
	for range casts {
		execute.SkipCastAndApplyEffects(sim, target)
		stepPastBatch(t, sim)
	}
	if got := swingDamage.SpellMetrics[target.UnitIndex].Casts; got != casts {
		t.Errorf("%d landed Executes cast the swing damage %d times, want %d", casts, got, casts)
	}
}

// Execute's cast attack deals no damage, so Old Guard Retaliator's crit stays for Execute's damage (EV-0272).
func TestExecuteCastAttackLeavesOldGuardRetaliatorsCrit(t *testing.T) {
	const executeID = 20662 // The top rank.
	gear := googleProto.Clone(core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_arms").GearSet).(*proto.EquipmentSpec)
	gear.Items[mainHandSlot] = &proto.ItemSpec{Id: 208222}
	sim := newWarriorSim(&proto.Debuffs{}, &proto.RaidBuffs{}, func(p *proto.Player) { p.Equipment = gear })
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	target := sim.Encounter.AllTargetUnits[0]
	war.AutoAttacks.CancelAutoSwing(sim)
	execute := war.GetSpell(core.ActionID{SpellID: executeID})
	crit := war.GetAura("Primal Bloodthirst")
	if execute == nil || crit == nil {
		t.Fatal("the warrior has no Execute or no Old Guard Retaliator crit")
	}
	landEveryCast(sim, &war.Character, target, execute)

	const casts = 20
	for range casts {
		crit.Activate(sim)
		execute.SkipCastAndApplyEffects(sim, target)
		stepPastBatch(t, sim)
	}
	if got := execute.SpellMetrics[target.UnitIndex].Crits; got != casts {
		t.Errorf("%d Executes with the crit up crit %d times, want %d", casts, got, casts)
	}
}

// Sweeping Strikes gives a landed Whirlwind one strike for one charge, against two targets or more.
// Thunder Clap uses no charge and brings no strike, and Whirlwind against a single target uses none.
func TestSweepingStrikesSpendsOneChargeAWhirlwindAndNoneAThunderClap(t *testing.T) {
	const thunderClapID = 11581 // The top rank.
	whirlwindID := core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand)
	for _, c := range []struct {
		name    string
		spell   core.ActionID
		targets int
		spends  bool
	}{
		{"Thunder Clap on three targets", core.ActionID{SpellID: thunderClapID}, 3, false},
		{"Whirlwind on three targets", whirlwindID, 3, true},
		{"Whirlwind on one target", whirlwindID, 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, war, _ := swordSpecSim(t, c.targets, &proto.RaidBuffs{}, 0)
			spell := war.GetSpell(c.spell)
			sweepingStrikes := war.SweepingStrikesAura
			if spell == nil || sweepingStrikes == nil {
				t.Fatal("the warrior has no Sweeping Strikes or no spell to cast")
			}
			// No Sword Specialization swing follows the casts, so the charges and strikes counted are
			// the casts' own.
			war.GetAura("Weaponmaster (Sword)").Deactivate(sim)

			sum := func(spell *core.Spell, count func(core.SpellMetrics) int32) int32 {
				var total int32
				for _, metrics := range spell.SpellMetrics {
					total += count(metrics)
				}
				return total
			}
			landed := func() int32 { return sum(spell, func(m core.SpellMetrics) int32 { return m.Hits + m.Crits }) }
			strikes := func() int32 {
				return sum(war.SweepingStrikesNormalizedAttack, func(m core.SpellMetrics) int32 { return m.Casts })
			}

			var landedCasts int
			for i := 0; i < 100 && landedCasts < 10; i++ {
				sweepingStrikes.Activate(sim)
				sweepingStrikes.SetStacks(sim, sweepingStrikes.MaxStacks)
				landedBefore, strikesBefore := landed(), strikes()

				spell.SkipCastAndApplyEffects(sim, war.CurrentTarget)
				stepPastBatch(t, sim)
				if landed() == landedBefore {
					continue
				}
				landedCasts++

				var want int32
				if c.spends {
					want = 1
				}
				if spent := sweepingStrikes.MaxStacks - sweepingStrikes.GetStacks(); spent != want {
					t.Fatalf("a landed %s spent %d charges, want %d", c.name, spent, want)
				}
				if got := strikes() - strikesBefore; got != want {
					t.Fatalf("a landed %s brought %d strikes, want %d", c.name, got, want)
				}
			}
			if landedCasts == 0 {
				t.Fatal("100 casts never landed, so the checks above prove nothing")
			}
		})
	}
}

// Every landed strike of Whirlwind and Cleave uses a Gore Drinker charge and heals once, until the
// charges run out.
func TestGoreDrinkerSpendsOneChargePerLandedStrike(t *testing.T) {
	const goreDrinkerHeal = 1323968
	whirlwind := core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand)
	cases := []struct {
		name      string
		spell     core.ActionID
		charges   int32
		wantHeals int32
	}{
		{"Whirlwind, four landed strikes, three charges", whirlwind, 3, 3},
		{"Whirlwind, four landed strikes, two charges", whirlwind, 2, 2},
		{"Cleave, two landed strikes, three charges", core.ActionID{SpellID: 20569}, 3, 2},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			player := &proto.Player{
				Name:          "Gore Drinker",
				Race:          proto.Race_RaceOrc,
				Class:         proto.Class_ClassWarrior,
				Equipment:     core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet,
				TalentsString: "30303003-050530355022120031", // furyTalents with Gore Drinker 2/2.
				Spec:          dpsOptions,
				Rotation:      &proto.APLRotation{},
			}
			encounter := core.MakeSingleTargetEncounter(0)
			encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
			sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
			war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
			war.AutoAttacks.CancelAutoSwing(sim)

			spell := war.GetSpell(c.spell)
			heal := war.GetSpell(core.ActionID{SpellID: goreDrinkerHeal})
			gore := war.GoreDrinkerAura
			if spell == nil || heal == nil || gore == nil {
				t.Fatalf("spell %v, heal %v, Gore Drinker %v; want all registered", spell, heal, gore)
			}
			// Whirlwind's off-hand strike rolls on the off hand's attack table, which the main hand's
			// spell leaves as it is.
			offHand := war.GetSpell(core.ActionID{SpellID: c.spell.SpellID}.WithHand(proto.ItemSlot_ItemSlotOffHand))
			for _, target := range sim.Encounter.AllTargetUnits {
				landEveryCast(sim, &war.Character, target, spell)
				if offHand != nil {
					landEveryCast(sim, &war.Character, target, offHand)
				}
			}
			gore.Activate(sim)
			gore.SetStacks(sim, c.charges)
			war.AddRage(sim, 100, war.NewRageMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionRageGain}))

			spell.SkipCastAndApplyEffects(sim, war.CurrentTarget)
			stepPastBatch(t, sim)

			var heals int32
			for _, metrics := range heal.SpellMetrics {
				heals += metrics.Casts
			}
			if heals != c.wantHeals {
				t.Errorf("%d heals, want %d", heals, c.wantHeals)
			}
		})
	}
}

// The sheet states the form of the stance the warrior starts the fight in, its stance spell's shapeshift form.
func TestSheetStatesTheDefaultStancesForm(t *testing.T) {
	for stance, name := range map[proto.WarriorStance]string{
		proto.WarriorStance_WarriorStanceBattle:    "Battle Stance",
		proto.WarriorStance_WarriorStanceDefensive: "Defensive Stance",
		proto.WarriorStance_WarriorStanceBerserker: "Berserker Stance",
	} {
		var want dbcenums.ShapeshiftForm
		for _, row := range spelldata.ByName(name) {
			if form := row.ShapeshiftForm(); form != 0 {
				want = form
			}
		}
		if want == 0 {
			t.Fatalf("no %s row shifts into a form", name)
		}
		player := &proto.Player{
			Name:          name,
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: furyTalents,
			Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
				ClassOptions: &proto.WarriorOptions{DefaultStance: stance},
			}}},
		}
		result := core.ComputeStats(&proto.ComputeStatsRequest{
			Raid:      core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter: core.MakeSingleTargetEncounter(0),
		})
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		if got := result.RaidStats.Parties[0].Players[0].GetShapeshiftForm(); got != int32(want) {
			t.Errorf("starting in %s, the sheet states form %d, want %d", name, got, want)
		}
	}
}

// An Arms warrior with no rotation and no auto attacks at its yards from the boss, with an add at yards to its side.
func warriorNearAnAdd(t *testing.T, bossYards, addYards float64) (sim *core.Simulation, war *dps.DpsWarrior, boss, add *core.Unit) {
	t.Helper()
	encounter := core.MakeSingleTargetEncounter(0)
	far := core.FreshDefaultTargetConfig()
	far.StandsAt = addYards
	encounter.Targets = append(encounter.Targets, far)
	player := &proto.Player{
		Name:               "Sweeper",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassWarrior,
		Equipment:          core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_arms").GearSet,
		TalentsString:      armsTalents,
		Spec:               dpsOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: bossYards,
	}
	sim = core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
	war = sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	sim.PrePull()
	stepPastBatch(t, sim)
	war.AutoAttacks.CancelAutoSwing(sim)
	return sim, war, sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[1]
}

// With the boss 20 yd away and an add 3 yd away, a Whirlwind and a Mortal Strike that land on the add bring no Sweeping
// Strikes on the boss.
func TestSweepingStrikesSkipsABossOutOfMeleeReach(t *testing.T) {
	for name, id := range map[string]core.ActionID{
		"Whirlwind":     core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand),
		"Mortal Strike": {SpellID: 21553},
	} {
		t.Run(name, func(t *testing.T) {
			sim, war, boss, add := warriorNearAnAdd(t, 20, 3)
			for range 20 {
				war.SweepingStrikesAura.Activate(sim)
				war.SweepingStrikesAura.SetStacks(sim, war.SweepingStrikesAura.MaxStacks)
				war.GetSpell(id).SkipCastAndApplyEffects(sim, add)
				stepPastBatch(t, sim)
			}
			dealt := func(target *core.Unit) (damage float64) {
				for _, spell := range war.Spellbook {
					damage += spell.SpellMetrics[target.UnitIndex].TotalDamage
				}
				return damage
			}
			if onBoss, onAdd := dealt(boss), dealt(add); onBoss != 0 || onAdd == 0 {
				t.Errorf("20 casts dealt %v to the boss and %v to the add, want none and some", onBoss, onAdd)
			}
		})
	}
}

// Whirlwind (1680) reaches 8 yd: past melee reach it hits a boss and an add to the warrior's side.
func TestWhirlwindHitsEveryEnemyInItsRadius(t *testing.T) {
	sim, war, boss, add := warriorNearAnAdd(t, 7, 7)
	whirlwind := war.GetSpell(core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand))
	for range 20 {
		whirlwind.SkipCastAndApplyEffects(sim, boss)
	}
	if onBoss, onAdd := whirlwind.SpellMetrics[boss.UnitIndex].TotalDamage, whirlwind.SpellMetrics[add.UnitIndex].TotalDamage; onBoss == 0 || onAdd == 0 {
		t.Errorf("20 Whirlwinds dealt %v to the boss and %v to the add, both 7 yd away, want some to each", onBoss, onAdd)
	}
}

// Cleave (20569) on the boss in melee reach takes the add up to 8 yd from the warrior.
func TestCleaveReachesASecondEnemyPastMeleeReach(t *testing.T) {
	for addYards, hit := range map[float64]bool{3: true, 8: true, 9: false} {
		sim, war, boss, add := warriorNearAnAdd(t, 3, addYards)
		for range 20 {
			war.Cleave.SkipCastAndApplyEffects(sim, boss)
		}
		if onBoss, onAdd := war.Cleave.SpellMetrics[boss.UnitIndex].TotalDamage, war.Cleave.SpellMetrics[add.UnitIndex].TotalDamage; onBoss == 0 || (onAdd > 0) != hit {
			t.Errorf("20 Cleaves dealt %v to the boss and %v to the add %v yd away, want some to the boss and to the add %t", onBoss, onAdd, addYards, hit)
		}
	}
}

// A Fury warrior with no rotation and no auto attacks against a target of each mob type in order,
// with the given attack power against Humanoids.
func versusCleaveSim(t *testing.T, mobTypes []proto.MobType, humanoidAttackPower float64) (*core.Simulation, *dps.DpsWarrior) {
	t.Helper()
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = nil
	for _, mobType := range mobTypes {
		target := core.FreshDefaultTargetConfig()
		target.MobType = mobType
		encounter.Targets = append(encounter.Targets, target)
	}
	player := &proto.Player{
		Name:          "Versus",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet,
		TalentsString: furyTalents,
		Spec:          dpsOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}), encounter)
	war := sim.Raid.Parties[0].Players[0].(*dps.DpsWarrior)
	war.AutoAttacks.CancelAutoSwing(sim)
	war.AddMobTypeBonusStats(core.ActionID{ItemID: 1}, stats.Stats{stats.AttackPower: humanoidAttackPower}, proto.MobType_MobTypeHumanoid)
	return sim, war
}

// Whirlwind, Thunder Clap and Cleave read attack power once, on their first target, and each target's
// hit takes its own attack power against its mob type. With the same seed, a Humanoid second takes the
// same damage after a Beast as after another Humanoid, which pins the damage each point adds.
func TestCleavesTakeEachTargetsOwnVersusAttackPower(t *testing.T) {
	humanoid, beast := proto.MobType_MobTypeHumanoid, proto.MobType_MobTypeBeast
	for _, c := range []struct {
		name  string
		spell core.ActionID
	}{
		{"Whirlwind", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotMainHand)},
		{"Whirlwind's off-hand strike", core.ActionID{SpellID: 1680}.WithHand(proto.ItemSlot_ItemSlotOffHand)},
		{"Thunder Clap", core.ActionID{SpellID: 11581}},
		{"Cleave", core.ActionID{SpellID: 20569}},
	} {
		damage := func(mobTypes []proto.MobType, humanoidAttackPower float64) []float64 {
			sim, war := versusCleaveSim(t, mobTypes, humanoidAttackPower)
			spell := war.GetSpell(c.spell)
			if spell == nil {
				t.Fatalf("the warrior has no %s", c.name)
			}
			for range 50 {
				spell.SkipCastAndApplyEffects(sim, sim.Encounter.ActiveTargetUnits[0])
			}
			var dealt []float64
			for _, target := range sim.Encounter.ActiveTargetUnits {
				dealt = append(dealt, spell.SpellMetrics[target.UnitIndex].TotalDamage)
			}
			return dealt
		}
		readOnBeast, readOnHumanoid := damage([]proto.MobType{beast, humanoid}, 300)[1], damage([]proto.MobType{humanoid, humanoid}, 300)[1]
		if math.Abs(readOnBeast-readOnHumanoid) > 1e-9*readOnHumanoid {
			t.Errorf("%s dealt the second Humanoid %.6f after a Beast, want the %.6f it takes after a Humanoid", c.name, readOnBeast, readOnHumanoid)
		}
		for _, mobTypes := range [][]proto.MobType{{humanoid, beast}, {beast, humanoid}} {
			without, with := damage(mobTypes, 0), damage(mobTypes, 300)
			for i, mobType := range mobTypes {
				if without[i] == 0 {
					t.Fatalf("%s on %v dealt no damage to its %v target, so the check proves nothing", c.name, mobTypes, mobType)
				}
				if mobType == beast && math.Abs(with[i]-without[i]) > 1e-6*without[i] {
					t.Errorf("%s on %v dealt the Beast %.4f with attack power against Humanoids, want its %.4f without", c.name, mobTypes, with[i], without[i])
				}
				if mobType == humanoid && with[i] <= without[i] {
					t.Errorf("%s on %v dealt the Humanoid %.4f with attack power against Humanoids, want above its %.4f without", c.name, mobTypes, with[i], without[i])
				}
			}
		}
	}
}
