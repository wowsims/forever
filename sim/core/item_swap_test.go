package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

func TestOnUseBuffDropsWhenItsItemIsSwappedOff(t *testing.T) {
	const onUseMaceID, plainMaceID, hasteSpellID int32 = 990911, 990912, 990913

	// A swap in combat changes only the weapon slots, so the on-use is on a weapon.
	twoHander := func(id int32) *proto.SimItem {
		return &proto.SimItem{
			Id:             id,
			Name:           "Test Swap Mace",
			Type:           proto.ItemType_ItemTypeWeapon,
			WeaponType:     proto.WeaponType_WeaponTypeMace,
			HandType:       proto.HandType_HandTypeTwoHand,
			WeaponSpeed:    3.5,
			ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {WeaponDamageMin: 100, WeaponDamageMax: 150}},
		}
	}
	addToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{twoHander(onUseMaceID), twoHander(plainMaceID)}})

	// The spell is keyed by the item and its aura by the haste spell, as a speed on-use from the game
	// files registers them.
	pseudoStats := make([]float64, stats.PseudoStatsLen)
	pseudoStats[proto.PseudoStat_PseudoStatMeleeHastePercent] = 20
	NewItemEffect(onUseMaceID, func(agent Agent) {
		character := agent.GetCharacter()
		aura := character.RegisterAura(Aura{
			Label:    "Test Swap Haste",
			ActionID: ActionID{SpellID: hasteSpellID},
			Duration: time.Second * 20,
		}).AttachHastePseudoStats(pseudoStats)
		spell := character.RegisterSpell(SpellConfig{
			ActionID:        ActionID{ItemID: onUseMaceID},
			Flags:           SpellFlagNoOnCastComplete,
			RelatedSelfBuff: aura,
			Cast:            CastConfig{CD: Cooldown{Timer: character.NewTimer(), Duration: time.Minute * 3}},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				aura.Activate(sim)
			},
		})
		character.AddMajorCooldown(MajorCooldown{Spell: spell, Type: CooldownTypeDPS})
	})

	withMainHand := func(id int32) []*proto.ItemSpec {
		items := EmptyItemSpecs()
		items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: id}
		return items
	}
	sim := NewTestSim(SinglePlayerRaidProto(&proto.Player{
		Name:           "Swap Tester",
		Class:          proto.Class_ClassWarrior,
		Race:           proto.Race_RaceHuman,
		Buffs:          &proto.IndividualBuffs{},
		Spec:           &proto.Player_DpsWarrior{},
		Equipment:      &proto.EquipmentSpec{Items: withMainHand(onUseMaceID)},
		EnableItemSwap: true,
		ItemSwap:       &proto.ItemSwap{Items: withMainHand(plainMaceID)},
		Rotation:       &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, &proto.PartyBuffs{}, nil, nil), &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 63}}, Duration: 180})
	character := sim.Raid.Parties[0].Players[0].GetCharacter()

	use := character.GetSpell(ActionID{ItemID: onUseMaceID})
	if use == nil {
		t.Fatal("the on-use mace has no use")
	}
	before := character.TotalMeleeHasteMultiplier()
	if !use.Cast(sim, character.CurrentTarget) {
		t.Fatal("the on-use did not cast")
	}
	haste := character.GetAuraByID(ActionID{SpellID: hasteSpellID})
	if !haste.IsActive() {
		t.Fatal("haste aura is not up after the use")
	}
	if got, want := character.TotalMeleeHasteMultiplier(), before*1.2; math.Abs(got-want) > 1e-9 {
		t.Fatalf("melee haste after the use = %v, want %v", got, want)
	}

	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	if haste.IsActive() {
		t.Fatal("haste aura stayed up after its mace was swapped off")
	}
	if got := character.TotalMeleeHasteMultiplier(); math.Abs(got-before) > 1e-9 {
		t.Fatalf("melee haste after the swap = %v, want %v", got, before)
	}
}

// The off hand first swings half its weapon speed after the main hand, random melee offset at the pull included,
// whether it is held from the start or a prepull swap equips it.
func TestPrepullOffHandSwapOpensHalfASwingAfterTheMainHand(t *testing.T) {
	dualWield := WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, 0)
	swapToDualWield := []*proto.APLPrepullAction{{DoAtValue: constValue("-5s"), Action: &proto.APLAction{
		Action: &proto.APLAction_ItemSwap{ItemSwap: &proto.APLActionItemSwap{SwapSet: proto.APLActionItemSwap_Swap1}},
	}}}

	for _, tc := range []struct {
		name    string
		raid    *proto.Raid
		prepull []*proto.APLPrepullAction
	}{
		{"held from the start", weaponTestRaid(proto.Race_RaceHuman, dualWield, nil), nil},
		{"swapped in before the pull", weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), dualWield), swapToDualWield},
		{"swapped in for a slower one before the pull", weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, WeaponTestSwordID, 0), dualWield), swapToDualWield},
	} {
		tc.raid.Parties[0].Players[0].Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PrepullActions: tc.prepull}
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: tc.raid, Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
		aa := &sim.Raid.Parties[0].Players[0].GetCharacter().AutoAttacks

		sim.Reset()
		sim.PrePull()
		stepSwingSim(t, sim, 0)
		if got := aa.OH().SwingSpeed; got != 1.8 {
			t.Fatalf("%s: off-hand swing speed at the pull = %v, want the dagger's", tc.name, got)
		}
		halfSwing := DurationFromSeconds(aa.OH().SwingSpeed / 2)
		if got := aa.OffhandPreviousSwing(); got != -aa.OffhandSwingSpeed() {
			t.Errorf("%s: off hand's last swing at the pull %v, want %v, a full swing before the fight", tc.name, got, -aa.OffhandSwingSpeed())
		}
		stepSwingSim(t, sim, halfSwing+100*time.Millisecond)

		mainHand := aa.MainhandPreviousSwing()
		if mainHand <= 0 {
			t.Fatalf("%s: main hand first swung at %v, want it after the pull by a random melee offset", tc.name, mainHand)
		}
		if got := aa.OffhandPreviousSwing(); got != mainHand+halfSwing {
			t.Errorf("%s: off hand first swung at %v, want %v, half its speed after the main hand at %v", tc.name, got, mainHand+halfSwing, mainHand)
		}
	}
}

// Once a swap before the pull or in the fight leaves no weapon in the off hand, the next attack is the main hand's.
func TestNextAttackIsTheMainHandsAfterASwapAwayFromDualWield(t *testing.T) {
	swapToSet := &proto.APLAction{Action: &proto.APLAction_ItemSwap{ItemSwap: &proto.APLActionItemSwap{SwapSet: proto.APLActionItemSwap_Swap1}}}

	beforeThePull := []*proto.APLPrepullAction{{DoAtValue: constValue("-5s"), Action: swapToSet}}
	const twoHanderID int32 = 990914
	ensureWeaponTester()
	addToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{{
		Id: twoHanderID, Name: "Test Greatsword", Type: proto.ItemType_ItemTypeWeapon, WeaponType: proto.WeaponType_WeaponTypeSword, HandType: proto.HandType_HandTypeTwoHand, WeaponSpeed: 3.5,
		ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {WeaponDamageMin: 100, WeaponDamageMax: 150}},
	}}})

	for _, tc := range []struct {
		name    string
		swapSet []*proto.ItemSpec
		prepull []*proto.APLPrepullAction
	}{
		{"two-hander before the pull", WeaponTestSlots(twoHanderID, 0, 0), beforeThePull},
		{"shield before the pull", WeaponTestSlots(WeaponTestSwordID, WeaponTestShieldID, 0), beforeThePull},
		{"two-hander in the fight", WeaponTestSlots(twoHanderID, 0, 0), nil},
		{"shield in the fight", WeaponTestSlots(WeaponTestSwordID, WeaponTestShieldID, 0), nil},
	} {
		raid := weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, WeaponTestDaggerID, 0), tc.swapSet)
		raid.Parties[0].Players[0].Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PrepullActions: tc.prepull}
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
		character := sim.Raid.Parties[0].Players[0].GetCharacter()
		aa := &character.AutoAttacks

		// The second iteration starts from what the first one leaves behind.
		for iteration := 1; iteration <= 2; iteration++ {
			sim.Reset()
			sim.PrePull()
			stepSwingSim(t, sim, 0)
			if tc.prepull == nil {
				stepSwingSim(t, sim, 5*time.Second)
				if aa.OffhandPreviousSwing() <= 0 {
					t.Fatalf("%s, iteration %d: the off hand never swung before the swap", tc.name, iteration)
				}
				character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			}
			if aa.IsDualWielding {
				t.Fatalf("%s, iteration %d: still dual wielding after the swap", tc.name, iteration)
			}
			for end := sim.CurrentTime + 10*time.Second; sim.CurrentTime < end; stepSwingSim(t, sim, sim.CurrentTime+time.Second) {
				if got, want := aa.NextAttackAt(), aa.MainhandSwingAt(); got != want {
					t.Errorf("%s, iteration %d: at %v the next attack is due at %v, want the main hand's %v", tc.name, iteration, sim.CurrentTime, got, want)
					break
				}
			}
			sim.Cleanup()
		}
	}
}

// A set swapped in before the pull stays on until an Item Swap: Main runs. The prepull swap warns when nothing swaps
// back.
func TestPrepullSwapStaysOnIntoTheFight(t *testing.T) {
	swapTo := func(set proto.APLActionItemSwap_SwapSet) *proto.APLAction {
		return &proto.APLAction{Action: &proto.APLAction_ItemSwap{ItemSwap: &proto.APLActionItemSwap{SwapSet: set}}}
	}
	prepullSwapTo := func(set proto.APLActionItemSwap_SwapSet, doAt string) *proto.APLPrepullAction {
		return &proto.APLPrepullAction{DoAtValue: constValue(doAt), Action: swapTo(set)}
	}
	swapAway := prepullSwapTo(proto.APLActionItemSwap_Swap1, "-5s")
	swapBackGroup := []*proto.APLGroup{{Name: "swap back", Actions: []*proto.APLListItem{{Action: swapTo(proto.APLActionItemSwap_Main)}}}}
	swapBackGroupRef := func(hide bool) []*proto.APLListItem {
		return []*proto.APLListItem{{Hide: hide, Action: &proto.APLAction{Action: &proto.APLAction_GroupReference{
			GroupReference: &proto.APLActionGroupReference{GroupName: "swap back"},
		}}}}
	}

	cases := []struct {
		name                     string
		rotation                 *proto.APLRotation
		wantWarning, wantSwapped bool
	}{
		{"no swap back", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway},
		}, true, true},
		{"swap back in the priority list", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway},
			PriorityList:   []*proto.APLListItem{{Action: swapTo(proto.APLActionItemSwap_Main)}},
		}, false, true},
		{"swap back in a group", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway},
			PriorityList:   swapBackGroupRef(false),
			Groups:         swapBackGroup,
		}, false, true},
		{"swap back only in a hidden group", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway},
			PriorityList:   swapBackGroupRef(true),
			Groups:         swapBackGroup,
		}, true, true},
		{"swap back in the prepull", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway, prepullSwapTo(proto.APLActionItemSwap_Main, "-1s")},
		}, false, false},
		{"swap to main before the prepull swap", &proto.APLRotation{
			PrepullActions: []*proto.APLPrepullAction{swapAway, prepullSwapTo(proto.APLActionItemSwap_Main, "-10s")},
		}, true, true},
	}
	for _, tc := range cases {
		tc.rotation.Type = proto.APLRotation_TypeAPL
		// The sword swings slower than the dagger, so the swings show which one is in hand.
		raid := weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, 0), WeaponTestSlots(WeaponTestDaggerID, 0, 0))
		raid.Parties[0].Players[0].Rotation = tc.rotation
		sim := NewSim(&proto.RaidSimRequest{SimOptions: &proto.SimOptions{RandomSeed: 1}, Raid: raid, Encounter: weaponTestEncounter()}, simsignals.CreateSignals())
		character := sim.Raid.Parties[0].Players[0].GetCharacter()

		var wantMessages []string
		if tc.wantWarning {
			wantMessages = []string{"Nothing swaps back to the main set"}
		}
		wantWarnings(t, tc.name, character.Rotation.prepullValidations[0], wantMessages...)

		sim.Reset()
		sim.PrePull()
		stepSwingSim(t, sim, 0)
		if got := character.ItemSwap.IsSwapped(); got != tc.wantSwapped {
			t.Errorf("%s: swapped at the pull = %v, want %v", tc.name, got, tc.wantSwapped)
		}
		if got, want := character.AutoAttacks.MH().SwingSpeed, Ternary(tc.wantSwapped, 1.8, 2.6); got != want {
			t.Errorf("%s: main-hand swing speed at the pull = %v, want %v", tc.name, got, want)
		}
	}
}
