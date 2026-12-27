package hunter

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/common"
	_ "github.com/wowsims/forever/sim/common" // imported to get item effects included.
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"

	"testing"
)

func init() {
	RegisterHunter()
	common.RegisterAllEffects()
}

func TestHunter(t *testing.T) {
	weaveRotation := core.GetAplRotation("../../ui/specs/hunter/dps/apls", "default")
	weaveRotation.Label = "weave"

	turretRotation := core.GetAplRotation("../../ui/specs/hunter/dps/apls", "default").Rotation
	stopWeaving(turretRotation)

	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{
		{
			Class:      proto.Class_ClassHunter,
			Race:       proto.Race_RaceOrc,
			OtherRaces: []proto.Race{proto.Race_RaceNightElf},
			GearSet:    core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave"),
			Talents:    DefaultMMTalents,
			OtherTalentSets: []core.TalentsCombo{
				{Label: "SV", Talents: DefaultSVTalents},
			},
			Consumables:      DefaultConsumables,
			SpecOptions:      core.SpecOptionsCombo{Label: "Default", SpecOptions: DefaultOptions},
			StartingDistance: 12,
			Profession1:      proto.Profession_Engineering,
			Profession2:      proto.Profession_Blacksmithing,

			Rotation: core.GetAplRotation("../../ui/specs/hunter/dps/apls", "default"),
			OtherRotations: []core.RotationCombo{
				core.GetAplRotation("../../ui/specs/hunter/dps/apls", "clean_weave"),
				core.RotationWithSpellIds("default_book_ranks", weaveRotation, map[int32]int32{13555: 25295, 14322: 25296}),
			},

			ItemFilter: core.ItemFilter{
				ArmorType: proto.ArmorType_ArmorTypeMail,
				RangedWeaponTypes: []proto.RangedWeaponType{
					proto.RangedWeaponType_RangedWeaponTypeBow,
					proto.RangedWeaponType_RangedWeaponTypeCrossbow,
					proto.RangedWeaponType_RangedWeaponTypeGun,
				},
				WeaponTypes: []proto.WeaponType{
					proto.WeaponType_WeaponTypeAxe,
					proto.WeaponType_WeaponTypeDagger,
					proto.WeaponType_WeaponTypeFist,
					proto.WeaponType_WeaponTypePolearm,
					proto.WeaponType_WeaponTypeStaff,
					proto.WeaponType_WeaponTypeSword,
				},
				HandTypes: []proto.HandType{
					proto.HandType_HandTypeMainHand,
					proto.HandType_HandTypeOffHand,
					proto.HandType_HandTypeOneHand,
					proto.HandType_HandTypeTwoHand,
				},
			},
		},
	}))
}

var DefaultOptions = &proto.Player_Hunter{
	Hunter: &proto.Hunter{
		Options: &proto.Hunter_Options{
			ClassOptions: &proto.HunterOptions{
				Ammo:        proto.HunterOptions_ThoriumHeadedArrow,
				QuiverBonus: proto.HunterOptions_AncientSinewWrappedLamina,
				PetType:     proto.HunterOptions_PetNone,
			},
		},
	},
}

// Every pet family, fully trained: the pet's own suite, so that each family's abilities run without
// multiplying the hunter's. The rotation sends two hawks for each Arcane Shot, the two spells sharing a
// cooldown.
func TestHunterPets(t *testing.T) {
	turretRotation := core.GetAplRotation("../../ui/specs/hunter/dps/apls", "default")
	turretRotation.Label = "turret"
	stopWeaving(turretRotation.Rotation)
	setVariable(turretRotation.Rotation, "Use Summon Hawk", "true")

	families := petOptions()
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{
		{
			Class:            proto.Class_ClassHunter,
			Race:             proto.Race_RaceOrc,
			GearSet:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave"),
			Talents:          DefaultBMTalents,
			Consumables:      DefaultConsumables,
			SpecOptions:      families[0],
			OtherSpecOptions: families[1:],
			StartingDistance: 12,
			Rotation:         turretRotation,
			ItemFilter:       core.ItemFilter{ArmorType: proto.ArmorType_ArmorTypeMail},
		},
	}))
}

// Auto Shot needs the bow, gun or crossbow its spell names: a thrown weapon in the ranged slot fires
// none and starts no windup.
func TestAutoShotNeedsABowGunOrCrossbow(t *testing.T) {
	const thrown = 20814 // Master's Throwing Dagger
	if item := core.GetItemByID(thrown); item == nil || item.RangedWeaponType != proto.RangedWeaponType_RangedWeaponTypeThrown {
		t.Fatalf("item %d is not a thrown weapon", thrown)
	}
	windup := "Casting " + core.ActionID{OtherID: proto.OtherAction_OtherActionShoot}.String()

	autoShots := func(rangedID int32) (casts int32, windups int) {
		gear := googleProto.Clone(core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet).(*proto.EquipmentSpec)
		if rangedID != 0 {
			gear.Items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: rangedID}
		}
		player := &proto.Player{
			Name:               "Auto Shot",
			Race:               proto.Race_RaceOrc,
			Class:              proto.Class_ClassHunter,
			Equipment:          gear,
			TalentsString:      DefaultMMTalents,
			Spec:               DefaultOptions,
			Rotation:           &proto.APLRotation{},
			DistanceFromTarget: 20,
		}
		result := core.RunRaidSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, Debug: true},
		})
		if result.Error != nil {
			t.Fatalf("the sim failed: %s", result.Error.Message)
		}
		for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
			if action.Id.GetOtherId() == proto.OtherAction_OtherActionShoot {
				for _, target := range action.Targets {
					casts += target.Casts
				}
			}
		}
		return casts, strings.Count(result.Logs, windup)
	}

	if casts, windups := autoShots(0); casts == 0 || windups == 0 {
		t.Errorf("the weave set's bow fired %d Auto Shots after %d windups, want some", casts, windups)
	}
	if casts, windups := autoShots(thrown); casts != 0 || windups != 0 {
		t.Errorf("a thrown weapon fired %d Auto Shots after %d windups, want none", casts, windups)
	}
}

// Sniper Shot's buff carries Auto Shot's reach past the 41 yards Hawk Eye gives it, for three Shots.
func TestSniperShotExtendsAutoShotRange(t *testing.T) {
	shots := func(castSniperShot bool) (sniperShots, autoShots, landed int32) {
		rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
		if castSniperShot {
			rotation.PriorityList = []*proto.APLListItem{{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
				CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: sniperShotRank.ID}}},
			}}}}
		}
		player := &proto.Player{
			Name:               "Sniper Shot",
			Race:               proto.Race_RaceOrc,
			Class:              proto.Class_ClassHunter,
			Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
			TalentsString:      DefaultMMTalents,
			Spec:               DefaultOptions,
			Rotation:           rotation,
			DistanceFromTarget: 45,
		}
		result := core.RunRaidSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		})
		if result.Error != nil {
			t.Fatalf("the sim failed: %s", result.Error.Message)
		}
		for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
			for _, target := range action.Targets {
				switch {
				case action.Id.GetOtherId() == proto.OtherAction_OtherActionShoot:
					autoShots += target.Casts
					landed += target.Hits + target.Crits
				case action.Id.GetSpellId() == sniperShotRank.ID:
					sniperShots += target.Casts
				}
			}
		}
		return sniperShots, autoShots, landed
	}

	if _, autoShots, _ := shots(false); autoShots != 0 {
		t.Errorf("a hunter at 45 yards fired %d Auto Shots with no Sniper Shot, want none", autoShots)
	}
	sniperShots, _, landed := shots(true)
	if sniperShots == 0 || landed == 0 || landed > 3*sniperShots {
		t.Errorf("%d Sniper Shots let %d Auto Shots land from 45 yards, want some and at most 3 each", sniperShots, landed)
	}
}

// One sting per hunter on a target: a hunter's sting drops that hunter's other sting and leaves
// another hunter's. Two hunters' Scorpid Stings both stay up, and their -2% hit counts once.
func TestEachHunterKeepsOneStingPerTarget(t *testing.T) {
	player := func(name string) *proto.Player {
		return &proto.Player{Name: name, Race: proto.Race_RaceOrc, Class: proto.Class_ClassHunter,
			Equipment: &proto.EquipmentSpec{}, Spec: DefaultOptions, Rotation: &proto.APLRotation{}}
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: &proto.Raid{
			Parties: []*proto.Party{{Players: []*proto.Player{player("A"), player("B")}, Buffs: &proto.PartyBuffs{}}},
			Buffs:   &proto.RaidBuffs{},
			Debuffs: &proto.Debuffs{},
		},
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	other := sim.Raid.Parties[0].Players[1].(*Hunter)
	target := sim.Encounter.AllTargetUnits[0]

	serpent := hunter.GetSpell(core.ActionID{SpellID: serpentStingBookRank.ID}).Dot(target)
	scorpid := target.GetAura("Scorpid Sting-" + hunter.Label)
	otherScorpid := target.GetAura("Scorpid Sting-" + other.Label)

	// What a landed sting does: drop the hunter's other sting, then go up.
	dropOtherSting(sim, otherScorpid)
	otherScorpid.Activate(sim)
	dropOtherSting(sim, scorpid)
	scorpid.Activate(sim)
	dropOtherSting(sim, serpent.Aura)
	serpent.Apply(sim)
	if scorpid.IsActive() {
		t.Error("Serpent Sting landed beside the hunter's own Scorpid Sting, want it dropped")
	}

	dropOtherSting(sim, scorpid)
	scorpid.Activate(sim)
	if serpent.IsActive() {
		t.Error("Scorpid Sting landed beside the hunter's own Serpent Sting, want it dropped")
	}
	if !otherScorpid.IsActive() {
		t.Error("the hunter's stings dropped the other hunter's Scorpid Sting, want it on the target")
	}
	if got := target.GetStats()[stats.PhysicalHitPercent]; got != -2 {
		t.Errorf("two hunters' Scorpid Stings moved hit by %v, want -2 once", got)
	}
}

// The hunter's own Hunter's Mark carries the mark's tag, which Expose Prey reads before it opens
// Mongoose Bite, and gives every attacker its ranged attack power.
func TestTheHuntersOwnMarkCarriesTheMarkTag(t *testing.T) {
	player := &proto.Player{
		Name:          "Mark",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassHunter,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: DefaultSVTalents,
		Spec:          DefaultOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	target := sim.Encounter.AllTargetUnits[0]

	mark := hunter.GetSpell(core.ActionID{SpellID: huntersMarkRank.ID})
	if mark == nil {
		t.Fatal("the hunter has no Hunter's Mark")
	}
	mark.SkipCastAndApplyEffects(sim, target)
	if !target.HasActiveAuraWithTag(buffs.HuntersMarkCategory) {
		t.Error("the hunter's mark is up but no aura tagged HuntersMark is, so Expose Prey never sees it")
	}
	if got, want := target.PseudoStats.BonusRangedAttackPower, buffs.HuntersMarkValue(0); got != want {
		t.Errorf("the mark gives attackers %v ranged attack power, want %v", got, want)
	}
}

// A pet takes the hunter's ranged hit whole as melee hit, and 17/8 of it as spell hit.
func TestPetHitIsTheHuntersRangedHit(t *testing.T) {
	_, pet, _ := newPetSim(proto.HunterOptions_Cat, nil)

	inherited := pet.hunterOwner.makeStatInheritance()(stats.Stats{stats.PhysicalHitPercent: 3, stats.RangedHitPercent: 1})
	if got := inherited[stats.PhysicalHitPercent]; got != 4 {
		t.Errorf("pet melee hit %.4f%% from 4%% ranged hit, want 4%%", got)
	}
	if got := inherited[stats.SpellHitPercent]; got != 8.5 {
		t.Errorf("pet spell hit %.4f%% from 4%% ranged hit, want 8.5%%", got)
	}
}

// A bite while Lacerating Strikes bleeds replaces the bleed: the unticked damage is lost, and the new bite's
// share starts a full set of ticks on a new timer, even when it ticks for less.
func TestLaceratingStrikesReplacesTheBleedOnTheNextBite(t *testing.T) {
	player := &proto.Player{
		Name:          "Lacerate",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassHunter,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: DefaultSVTalents,
		Spec:          DefaultOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	target := sim.Encounter.AllTargetUnits[0]

	trigger := hunter.GetAura("Lacerating Strikes - Trigger")
	bite := hunter.GetSpell(core.ActionID{SpellID: mongooseBiteRank.ID})
	if trigger == nil || bite == nil {
		t.Fatal("the SV hunter has no Lacerating Strikes or no Mongoose Bite")
	}
	bleed := hunter.GetSpell(core.ActionID{SpellID: laceratingStrikesBleed.ID}).Dot(target)
	share := spellData.LaceratingStrikes.FractionAt(1)

	stepUntil := func(what string, done func() bool) {
		for range 1000 {
			if done() {
				return
			}
			sim.Step()
		}
		t.Fatalf("the sim never reached %s", what)
	}
	landBite := func(damage float64) {
		before := bleed.OutstandingDmg()
		trigger.OnSpellHitDealt(trigger, sim, bite, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: damage})
		stepUntil("the bite's bleed", func() bool { return bleed.OutstandingDmg() != before })
	}

	landBite(700)
	ticks := bleed.RemainingTicks()
	stepUntil("the first tick", func() bool { return bleed.RemainingTicks() < ticks })
	firstTimer := bleed.NextTickAt()

	landBite(300)
	if got, want := bleed.OutstandingDmg(), 300*share; math.Abs(got-want) > 1e-6 {
		t.Errorf("a second bite left %v owed on the bleed, want only its own %v", got, want)
	}
	if got := bleed.RemainingTicks(); got != ticks {
		t.Errorf("a second bite left %d ticks on the bleed, want a full %d", got, ticks)
	}
	if got, want := bleed.NextTickAt(), sim.CurrentTime+bleed.TickPeriod(); got != want || got == firstTimer {
		t.Errorf("a second bite left the next tick at %v, want a new timer at %v", got, want)
	}
}

// Strider Kick's 30% speed lasts the spell's 3 seconds, and a walk that outlasts it ends where it was
// going.
func TestStriderKickSpeedRunsOutMidWalk(t *testing.T) {
	player := &proto.Player{
		Name:               "Kick",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          &proto.EquipmentSpec{},
		TalentsString:      DefaultSVTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: core.MaxMeleeRange,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	kick := hunter.GetSpell(core.ActionID{SpellID: striderKickRank.ID})
	if kick == nil {
		t.Fatal("the SV hunter has no Strider Kick")
	}

	stepTo := func(at time.Duration) {
		for sim.CurrentTime < at {
			sim.AddPendingAction(&core.PendingAction{NextActionAt: at, OnAction: func(*core.Simulation) {}})
			sim.Step()
		}
	}
	kick.SkipCastAndApplyEffects(sim, sim.Encounter.AllTargetUnits[0])
	if got, want := hunter.GetMovementSpeed(), 7*(1+striderKickRank.EffectN(3).Percent()); math.Abs(got-want) > 1e-9 {
		t.Fatalf("after Strider Kick the hunter runs %v yd/s, want %v", got, want)
	}

	start := sim.CurrentTime + 2500*time.Millisecond
	stepTo(start)
	const ranged = 15.5
	hunter.MoveTo(hunter.CurrentTarget, ranged, sim)
	for i := 0; hunter.Moving && i < 1000; i++ {
		sim.Step()
	}
	fast := 0.5 * 7 * (1 + striderKickRank.EffectN(3).Percent())
	want := start + 500*time.Millisecond + time.Duration((ranged-core.MaxMeleeRange-fast)/7*float64(time.Second))
	if math.Abs(hunter.DistanceTo(hunter.CurrentTarget)-ranged) > 1e-6 {
		t.Errorf("the walk out ended at %v yd, want %v", hunter.DistanceTo(hunter.CurrentTarget), ranged)
	}
	if got := sim.CurrentTime; (got - want).Abs() > 20*time.Millisecond {
		t.Errorf("the walk out ended at %v, want about %v", got, want)
	}
}

// The run speed, in yards a second, of a hunter with nothing but Enchant Boots - Minor Speed raising it.
var minorSpeedRun = 7 * (1 + spelldata.MustFind(13889).EffectN(1).Percent())

// Enchant Boots - Minor Speed, the boots enchant Forever offers, runs the hunter faster by its share.
func TestMinorSpeedBootsRunFaster(t *testing.T) {
	gear := core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet
	gear = googleProto.Clone(gear).(*proto.EquipmentSpec)
	gear.Items[proto.ItemSlot_ItemSlotFeet].Enchant = 911
	player := &proto.Player{
		Name:          "Boots",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassHunter,
		Equipment:     gear,
		TalentsString: DefaultMMTalents,
		Spec:          DefaultOptions,
		Rotation:      &proto.APLRotation{},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	if got := hunter.GetMovementSpeed(); math.Abs(got-minorSpeedRun) > 1e-9 {
		t.Errorf("with Minor Speed on the boots the hunter runs %v yd/s, want %v", got, minorSpeedRun)
	}
}

// Survivalist's Discipline shortens the traps' shared cooldown by 20% a rank.
func TestSurvivalistsDisciplineShortensTheTrapCooldown(t *testing.T) {
	for points, want := range []time.Duration{30 * time.Second, 24 * time.Second, 18 * time.Second} {
		player := &proto.Player{
			Name:          "Traps",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassHunter,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: "--" + strings.Repeat("0", 14) + strconv.Itoa(points),
			Spec:          DefaultOptions,
			Rotation:      &proto.APLRotation{},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
		target := sim.Encounter.AllTargetUnits[0]

		explosive := hunter.GetSpell(core.ActionID{SpellID: explosiveTrapRank.ID})
		immolation := hunter.GetSpell(core.ActionID{SpellID: immolationTrapRank.ID})
		if explosive == nil || immolation == nil {
			t.Fatal("the hunter has no Explosive Trap or no Immolation Trap")
		}
		if !explosive.Cast(sim, target) {
			t.Fatalf("with %d points, Explosive Trap could not be placed", points)
		}
		if got := immolation.ReadyAt() - sim.CurrentTime; got != want {
			t.Errorf("with %d points, a placed Explosive Trap held Immolation Trap back %v, want %v", points, got, want)
		}
	}
}

// An Auto Shot that comes due while the hunter moves winds up a reaction time after the move ends.
func TestAutoShotWindsUpWhenTheMoveEnds(t *testing.T) {
	player := &proto.Player{
		Name:               "Shot",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
		TalentsString:      DefaultMMTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: 20,
		ReactionTimeMs:     150,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < time.Second && i < 10000; i++ {
		sim.Step()
	}

	due := hunter.AutoAttacks.NextRangedAttackAt()
	moveEnd := due + 300*time.Millisecond
	hunter.MoveDuration(moveEnd-sim.CurrentTime, sim)
	recast := moveEnd + hunter.ReactionTime
	for i := 0; sim.CurrentTime <= recast && i < 10000; i++ {
		sim.Step()
	}
	if got, want := hunter.AutoAttacks.NextRangedAttackAt(), recast+hunter.ApplyRangedSpeed(core.RangedSwingWindup); got != want {
		t.Errorf("a shot due at %v during a move that ended at %v fires at %v, want %v", due, moveEnd, got, want)
	}
}

// A hunter walking out of the deadzone who stops right on the minimum range is back in range only as
// the walk ends. A shot that came due on the way still waits a reaction time before it winds up.
func TestAutoShotWaitsAReactionWhenTheWalkEndsOnTheMinimumRange(t *testing.T) {
	player := &proto.Player{
		Name:               "Line",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
		TalentsString:      DefaultMMTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: 20,
		ReactionTimeMs:     150,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < time.Second && i < 10000; i++ {
		sim.Step()
	}

	// Into the deadzone past melee range, where no melee swing restarts the shot, before the next
	// shot, then out to the minimum range, arriving after it came due.
	deadzone := core.MaxMeleeRange + 1
	hunter.MoveTo(hunter.CurrentTarget, deadzone, sim)
	for i := 0; hunter.Moving && i < 10000; i++ {
		sim.Step()
	}
	due := hunter.AutoAttacks.NextRangedAttackAt()
	hunter.MoveTo(hunter.CurrentTarget, core.MinRangedRange, sim)
	walkEnd := sim.CurrentTime + time.Duration((core.MinRangedRange-deadzone)/hunter.GetMovementSpeed()*float64(time.Second))
	if walkEnd <= due {
		t.Fatalf("the walk out ends at %v, before the shot comes due at %v", walkEnd, due)
	}
	recast := walkEnd + hunter.ReactionTime
	for i := 0; sim.CurrentTime <= recast && i < 10000; i++ {
		sim.Step()
	}
	if got, want := hunter.AutoAttacks.NextRangedAttackAt(), recast+hunter.ApplyRangedSpeed(core.RangedSwingWindup); (got - want).Abs() > time.Millisecond {
		t.Errorf("a walk out ending on the minimum range at %v fires its shot at %v, want %v", walkEnd, got, want)
	}
}

// A main-hand swing restarts Auto Shot: the next shot fires one full ranged swing after the melee
// swing, the windup included.
func TestMeleeSwingRestartsAutoShot(t *testing.T) {
	player := &proto.Player{
		Name:               "Swing",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
		TalentsString:      DefaultMMTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: core.MaxMeleeRange,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < time.Second && i < 10000; i++ {
		sim.Step()
	}

	swing := hunter.AutoAttacks.MainhandSwingAt()
	for i := 0; hunter.AutoAttacks.MainhandPreviousSwing() < swing && i < 10000; i++ {
		sim.Step()
	}
	want := swing + hunter.AutoAttacks.RangedSwingSpeed() - hunter.ApplyRangedSpeed(core.RangedSwingWindup)
	if got := hunter.AutoAttacks.NextRangedAttackAt(); got != want {
		t.Errorf("after a melee swing at %v the next Auto Shot winds up at %v, want %v", swing, got, want)
	}
}

// Minor Speed and Strider Kick are both A_MOD_INCREASE_SPEED, of which only the highest counts: with
// both the hunter runs at Strider Kick's share, and back at the boots' once the kick runs out.
func TestMinorSpeedDoesNotStackWithStriderKick(t *testing.T) {
	gear := googleProto.Clone(core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet).(*proto.EquipmentSpec)
	gear.Items[proto.ItemSlot_ItemSlotFeet].Enchant = 911
	player := &proto.Player{
		Name:               "Boots and Kick",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          gear,
		TalentsString:      DefaultSVTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: core.MaxMeleeRange,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < 0 && i < 10000; i++ {
		sim.Step()
	}

	if got := hunter.GetMovementSpeed(); math.Abs(got-minorSpeedRun) > 1e-9 {
		t.Fatalf("with the boots alone the hunter runs %v yd/s, want %v", got, minorSpeedRun)
	}
	kick := hunter.GetSpell(core.ActionID{SpellID: striderKickRank.ID})
	kick.SkipCastAndApplyEffects(sim, sim.Encounter.AllTargetUnits[0])
	if got, want := hunter.GetMovementSpeed(), 7*(1+striderKickRank.EffectN(3).Percent()); math.Abs(got-want) > 1e-9 {
		t.Errorf("with the boots and Strider Kick the hunter runs %v yd/s, want Strider Kick's %v alone", got, want)
	}
	end := sim.CurrentTime + striderKickRank.Duration() + time.Millisecond
	for i := 0; sim.CurrentTime < end && i < 10000; i++ {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: end, OnAction: func(*core.Simulation) {}})
		sim.Step()
	}
	if got := hunter.GetMovementSpeed(); math.Abs(got-minorSpeedRun) > 1e-9 {
		t.Errorf("after Strider Kick runs out the hunter runs %v yd/s, want the boots' %v", got, minorSpeedRun)
	}
}

// The trainer's top rank of Aspect of the Hawk takes the book rank's place and procs Quick Shots under Deadly
// Aspects. The book rank of Serpent Sting replaces the trainer's, and the trainer's does not land under it.
func TestTrainerRanksBesideBookRanks(t *testing.T) {
	sim, hunter := newTalentSim("5", proto.HunterOptions_PetNone)
	target := hunter.CurrentTarget

	hawkAura := func(rank *spelldata.Spell) *core.Aura {
		return hunter.GetAuraByID(core.ActionID{SpellID: rank.ID})
	}
	castHawk := func(rank *spelldata.Spell) {
		hunter.GetSpell(core.ActionID{SpellID: rank.ID}).SkipCastAndApplyEffects(sim, target)
	}
	castHawk(aspectOfTheHawkBookRank)
	castHawk(aspectOfTheHawkTrainerRank)
	if !hawkAura(aspectOfTheHawkTrainerRank).IsActive() || hawkAura(aspectOfTheHawkBookRank).IsActive() {
		t.Error("the trainer's Aspect of the Hawk left the book rank up, want one aspect at a time")
	}

	quickShotsAura := hunter.GetAuraByID(core.ActionID{SpellID: quickShots.ID})
	for range 500 {
		if quickShotsAura.IsActive() {
			break
		}
		hunter.AutoAttacks.RangedAuto().SkipCastAndApplyEffects(sim, target)
	}
	if !quickShotsAura.IsActive() {
		t.Error("500 Auto Shots under the trainer's Aspect of the Hawk procced no Quick Shots")
	}

	trainerSting := hunter.GetSpell(core.ActionID{SpellID: serpentStingTrainerRank.ID}).Dot(target)
	bookSting := hunter.GetSpell(core.ActionID{SpellID: serpentStingBookRank.ID}).Dot(target)
	trainerSting.Apply(sim)
	bookSting.Apply(sim)
	if trainerSting.IsActive() || !bookSting.IsActive() {
		t.Error("the book rank's Serpent Sting left the trainer's up, want it to replace the trainer's")
	}
	dropOtherSting(sim, trainerSting.Aura)
	trainerSting.Apply(sim)
	if trainerSting.IsActive() || !bookSting.IsActive() {
		t.Error("the trainer's Serpent Sting landed under the book rank, want it refused")
	}
}

// Under Aspect of the Beast and Deadly Aspects, a Windfury Totem hit rolls Quick Strikes as a melee
// swing does, and a main-hand special that is no counted swing never does.
func TestWindfuryTotemsStrikeRollsQuickStrikes(t *testing.T) {
	sim, hunter := newTalentSim("5", proto.HunterOptions_PetNone)
	quickStrikesAura := hunter.GetAuraByID(core.ActionID{SpellID: quickStrikes.ID})
	if hunter.Talents.DeadlyAspects == 0 || quickStrikesAura == nil {
		t.Fatal("the hunter has no Deadly Aspects or no Quick Strikes")
	}
	hunter.AspectOfTheBeastAura.Activate(sim)

	procs := func(spell *core.Spell) int {
		count := 0
		for range 500 {
			quickStrikesAura.Deactivate(sim)
			hunter.OnSpellHitDealt(sim, spell, &core.SpellResult{Target: hunter.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100})
			for end := sim.CurrentTime + 2*core.SpellBatchWindow; sim.CurrentTime < end && !sim.Step(); {
			}
			if quickStrikesAura.IsActive() {
				count++
			}
		}
		return count
	}
	strike := &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, Flags: core.SpellFlagCountsAsSwing, DefenseType: core.DefenseTypeMelee, Unit: &hunter.Unit}
	special := &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee, Unit: &hunter.Unit}
	if got := procs(strike); got == 0 {
		t.Error("500 Windfury Totem hits procced no Quick Strikes")
	}
	if got := procs(special); got != 0 {
		t.Errorf("500 main-hand specials procced Quick Strikes %d times, want none", got)
	}
}

// One combo per pet family, fully trained.
// The default rotation with its "Melee weave" variable turned off: the hunter stays at range.
func stopWeaving(rotation *proto.APLRotation) {
	setVariable(rotation, "Melee weave", "false")
}

func setVariable(rotation *proto.APLRotation, name string, value string) {
	for _, variable := range rotation.ValueVariables {
		if variable.Name == name {
			variable.Value = &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: value}}}
		}
	}
}

func petOptions() []core.SpecOptionsCombo {
	var combos []core.SpecOptionsCombo
	for _, value := range slices.Sorted(maps.Values(proto.HunterOptions_PetType_value)) {
		petType := proto.HunterOptions_PetType(value)
		if petType == proto.HunterOptions_PetNone {
			continue
		}
		combos = append(combos, core.SpecOptionsCombo{
			Label: petType.String(),
			SpecOptions: &proto.Player_Hunter{
				Hunter: &proto.Hunter{
					Options: &proto.Hunter_Options{
						ClassOptions: &proto.HunterOptions{
							PetType:        petType,
							PetUptime:      1,
							CobraReflexes:  true,
							PetAttackSpeed: proto.HunterOptions_FasterAttackII,
						},
					},
				},
			},
		})
	}
	return combos
}

var DefaultBMTalents = "5320001505101251-3050552"
var DefaultMMTalents = "-3053552511523051-5"
var DefaultSVTalents = "-00505505-500250030050220151"

var DefaultConsumables = &proto.ConsumesSpec{
	ElixirIds:      []int32{13452, 250341}, // Elixir of the Mongoose, Greater Mageblood Elixir
	FoodId:         250072,                 // Swiftstrike Steak
	OffensivePotId: 250943,                 // Major Frenzy Potion
	ConjuredId:     12662,                  // Demonic Rune
	ExplosiveId:    18588,                  // Ez-Thro Dynamite II
	// Goblin Sapper Charge, Scroll of Strength IV
	ExtraIds: []int32{10646, 10310},
}

// A Shot the range modifier names uses a Sniper Shot charge at its cast, a miss included. Serpent Sting,
// which it does not name, uses none.
func TestSniperShotChargeGoesAtTheShotsCast(t *testing.T) {
	sim, hunter := newTalentSim(DefaultMMTalents, proto.HunterOptions_PetNone)
	target := hunter.CurrentTarget
	buff := hunter.GetAura(sniperShotRank.Name)
	hunter.AttackTables[target.UnitIndex].Ranged.BaseMissChance = 1

	for _, tc := range []struct {
		name  string
		spell *core.Spell
		spent int32
	}{
		{"a missed Arcane Shot", hunter.GetSpell(core.ActionID{SpellID: arcaneShotRank.ID}), 1},
		{"a missed Auto Shot", hunter.AutoAttacks.RangedAuto(), 1},
		{"a Serpent Sting", hunter.GetSpell(core.ActionID{SpellID: serpentStingBookRank.ID}), 0},
	} {
		buff.Activate(sim)
		buff.SetStacks(sim, buff.MaxStacks)
		tc.spell.SkipCastAndApplyEffects(sim, target)
		if got := buff.MaxStacks - buff.GetStacks(); got != tc.spent {
			t.Errorf("%s spent %d Sniper Shot charges, want %d", tc.name, got, tc.spent)
		}
	}
}

// The sheet's damage multipliers carry Lone Wolf on every school while no pet is out, and the hunter's own
// multipliers stay as they are with one out; healing never moves.
func TestDoneMultipliersCarryLoneWolfWithoutAPet(t *testing.T) {
	doneMultipliers := func(talents string, pet proto.HunterOptions_PetType) *proto.DoneMultipliers {
		player := &proto.Player{
			Name:          "Lone Wolf",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassHunter,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: talents,
			Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
				ClassOptions: &proto.HunterOptions{PetType: pet, PetUptime: 1},
			}}},
			Rotation: &proto.APLRotation{},
		}
		result := core.ComputeStats(&proto.ComputeStatsRequest{
			Raid:      core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter: core.MakeSingleTargetEncounter(0),
		})
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		return result.RaidStats.Parties[0].Players[0].GetDoneMultipliers()
	}
	withoutLoneWolf := strings.Replace(DefaultMMTalents, "25115", "25015", 1)
	loneWolf := spellData.LoneWolf.EffectAt(1).MultiplierAt(1)
	if loneWolf <= 1 {
		t.Fatalf("Lone Wolf multiplies damage by %v, want more than 1", loneWolf)
	}

	for _, pet := range []proto.HunterOptions_PetType{proto.HunterOptions_PetNone, proto.HunterOptions_Cat} {
		base := doneMultipliers(withoutLoneWolf, pet)
		with := doneMultipliers(DefaultMMTalents, pet)
		want := loneWolf
		if pet != proto.HunterOptions_PetNone {
			want = 1
		}
		if len(with.GetDamage()) != len(proto.SpellSchool_name) || len(base.GetDamage()) != len(with.GetDamage()) {
			t.Fatalf("with %s, the sheet states %d and %d school damage multipliers, want %d", pet, len(base.GetDamage()), len(with.GetDamage()), len(proto.SpellSchool_name))
		}
		for school := range with.GetDamage() {
			if got := with.GetDamage()[school] / base.GetDamage()[school]; math.Abs(got-want) > 1e-9 {
				t.Errorf("with %s, Lone Wolf multiplies %s damage on the sheet by %v, want %v", pet, proto.SpellSchool(school), got, want)
			}
		}
		if with.GetHealing() != base.GetHealing() {
			t.Errorf("with %s, Lone Wolf moves healing on the sheet from %v to %v", pet, base.GetHealing(), with.GetHealing())
		}
	}
}

// Multi-Shot reads ranged attack power once, on its first target, and each target's hit takes its own
// ranged attack power against its mob type. With the same seed, a Humanoid second takes the same damage
// after a Beast as after another Humanoid, which pins the damage each point adds.
func TestMultiShotTakesEachTargetsOwnVersusRangedAttackPower(t *testing.T) {
	humanoid, beast := proto.MobType_MobTypeHumanoid, proto.MobType_MobTypeBeast
	damage := func(mobTypes []proto.MobType, humanoidRangedAttackPower float64) []float64 {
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
			Class:         proto.Class_ClassHunter,
			Equipment:     core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_weave").GearSet,
			TalentsString: DefaultMMTalents,
			Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
				ClassOptions: &proto.HunterOptions{PetType: proto.HunterOptions_PetNone},
			}}},
			Rotation: &proto.APLRotation{},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
		hunter.AutoAttacks.CancelAutoSwing(sim)
		hunter.AddMobTypeBonusStats(core.ActionID{ItemID: 1}, stats.Stats{stats.RangedAttackPower: humanoidRangedAttackPower}, humanoid)
		spell := hunter.GetSpell(core.ActionID{SpellID: multiShotRank.ID})
		if spell == nil {
			t.Fatal("the hunter has no Multi-Shot")
		}

		for range 50 {
			spell.SkipCastAndApplyEffects(sim, sim.Encounter.ActiveTargetUnits[0])
			landed := sim.CurrentTime + 3*time.Second
			sim.AddPendingAction(&core.PendingAction{NextActionAt: landed, OnAction: func(*core.Simulation) {}})
			for sim.CurrentTime < landed {
				sim.Step()
			}
		}
		var dealt []float64
		for _, target := range sim.Encounter.ActiveTargetUnits {
			dealt = append(dealt, spell.SpellMetrics[target.UnitIndex].TotalDamage)
		}
		return dealt
	}

	readOnBeast, readOnHumanoid := damage([]proto.MobType{beast, humanoid}, 300)[1], damage([]proto.MobType{humanoid, humanoid}, 300)[1]
	if math.Abs(readOnBeast-readOnHumanoid) > 1e-9*readOnHumanoid {
		t.Errorf("Multi-Shot dealt the second Humanoid %.6f after a Beast, want the %.6f it takes after a Humanoid", readOnBeast, readOnHumanoid)
	}
	for _, mobTypes := range [][]proto.MobType{{humanoid, beast}, {beast, humanoid}} {
		without, with := damage(mobTypes, 0), damage(mobTypes, 300)
		for i, mobType := range mobTypes {
			if without[i] == 0 {
				t.Fatalf("Multi-Shot on %v dealt no damage to its %v target, so the check proves nothing", mobTypes, mobType)
			}
			if mobType == beast && math.Abs(with[i]-without[i]) > 1e-6*without[i] {
				t.Errorf("Multi-Shot on %v dealt the Beast %.4f with ranged attack power against Humanoids, want its %.4f without", mobTypes, with[i], without[i])
			}
			if mobType == humanoid && with[i] <= without[i] {
				t.Errorf("Multi-Shot on %v dealt the Humanoid %.4f with ranged attack power against Humanoids, want above its %.4f without", mobTypes, with[i], without[i])
			}
		}
	}
}

// The hunter stands in melee of the boss and switches to a far add after each main-hand swing, and back once the next one
// is ready.
func TestHunterShootsAFarAddBetweenSwingsAtTheBoss(t *testing.T) {
	target := func(index int32) *proto.UnitReference {
		return &proto.UnitReference{Type: proto.UnitReference_Target, Index: index}
	}
	ready := &proto.APLValue{Value: &proto.APLValue_AutoTimeToNext{AutoTimeToNext: &proto.APLValueAutoTimeToNext{AutoType: proto.APLValueAutoAttackType_MainHandAuto}}}
	switchTo := func(index int32, op proto.APLValueCompare_ComparisonOperator) *proto.APLListItem {
		return &proto.APLListItem{Action: &proto.APLAction{
			Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{NewTarget: target(index)}},
			Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
				Op: op, Lhs: ready, Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "0s"}}},
			}}},
		}}
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
		Name: "far", Adds: []*proto.Target{{Name: "add", Level: 63}}, Spawn: &proto.PlanTime{}, Lifetime: 1, StandsAt: 30,
	}}}
	player := &proto.Player{
		Name:               "Weaver",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          core.GetGearSet("../../ui/specs/hunter/dps/gear_sets", "prebis_melee").GearSet,
		TalentsString:      DefaultSVTalents,
		Spec:               DefaultOptions,
		DistanceFromTarget: core.MaxMeleeRange,
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{
			switchTo(1, proto.APLValueCompare_OpGt),
			switchTo(0, proto.APLValueCompare_OpLe),
		}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	for i := 0; sim.CurrentTime < 30*time.Second && i < 100000; i++ {
		sim.Step()
	}

	boss, add := sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[1]
	aa := &hunter.AutoAttacks
	casts := func(spell *core.Spell, target *core.Unit) int32 { return spell.SpellMetrics[target.UnitIndex].Casts }
	if got, want := casts(aa.MHAuto(), boss), int32(sim.CurrentTime/aa.MainhandSwingSpeed()); got < want {
		t.Errorf("%d main-hand swings at the boss in %v at one per %v, want at least %d", got, sim.CurrentTime, aa.MainhandSwingSpeed(), want)
	}
	if casts(aa.RangedAuto(), add) == 0 {
		t.Error("no Auto Shot went off at the add 30 yd away")
	}
	if mh, oh := casts(aa.MHAuto(), add), casts(aa.OHAuto(), add); mh != 0 || oh != 0 {
		t.Errorf("%d main-hand and %d off-hand swings at the add 30 yd away, want none", mh, oh)
	}
	if got := casts(aa.RangedAuto(), boss); got != 0 {
		t.Errorf("%d Auto Shots at the boss from melee range, want none", got)
	}
}

// Immolation Trap (14305), placed with a far add targeted.
func TestTrapSpringsOnTheBossBesideTheHunterWithAFarAddTargeted(t *testing.T) {
	for _, tc := range []struct {
		yards   float64 // The hunter's distance from the boss.
		springs bool
	}{
		{core.MaxMeleeRange, true},
		{20, false},
	} {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
			Name: "far", Adds: []*proto.Target{{Name: "add", Level: 63}}, Spawn: &proto.PlanTime{}, Lifetime: 1, StandsAt: 30,
		}}}
		sim, hunter, targets := hunterInEncounter(proto.HunterOptions_PetNone, encounter, tc.yards)
		sim.PrePull()
		stepFor(sim, time.Second-sim.CurrentTime)
		boss, add := targets[0], targets[1]
		hunter.SetCurrentTarget(sim, add)
		if !hunter.GetSpell(core.ActionID{SpellID: immolationTrapRank.ID}).Cast(sim, add) {
			t.Fatalf("%v yd from the boss, Immolation Trap could not be placed", tc.yards)
		}
		stepFor(sim, 3*time.Second)

		burn := hunter.GetSpell(core.ActionID{SpellID: immolationTrapRank.ID, Tag: 1})
		if got := burn.SpellMetrics[boss.UnitIndex].Casts; (got > 0) != tc.springs {
			t.Errorf("%v yd from the boss, the trap sprang %d times on it, want some %t", tc.yards, got, tc.springs)
		}
		if got := burn.SpellMetrics[add.UnitIndex].Casts; got != 0 {
			t.Errorf("%v yd from the boss, the trap sprang %d times on the add 30 yd away, want none", tc.yards, got)
		}
	}
}

// Explosive Trap (14317) and Immolation Trap (14305), placed at 1 s while an add walks in to 3 yd from the hunter or has yet
// to spawn. The boss stands beside the trap or 20 yd away. The trap springs on the add once it is within 5 yd.
func TestTrapWaitsForAnAddToComeNear(t *testing.T) {
	const placed, checks = time.Second, trapArmingDelay + 2*trapCheckInterval
	const boss, add = 0, 1
	for _, tc := range []struct {
		name            string
		bossYards       float64
		spawn, lifetime float64 // Seconds, the first from the pull.
		near            float64 // Seconds after the spawn at which it is 5 yd from the hunter's spot, 0 for one that spawns in place.
		on              int     // The enemy it springs on, -1 for none.
		from            time.Duration
	}{
		{"the boss beside the hunter", core.MaxMeleeRange, 0, 100, 8, boss, placed},
		{"the add near at 8 s", 20, 0, 100, 8, add, 8 * time.Second},
		{"the add up at 20 s and near at 28 s", 20, 20, 80, 8, add, 28 * time.Second},
		{"the add up in place at 20 s", 20, 20, 80, 0, add, 20 * time.Second},
		{"the add dead at 5 s, before it is near", 20, 0, 5, 8, -1, 0},
		{"the add near after the trap's 60 s", 20, 0, 100, 65, -1, 0},
	} {
		for _, rank := range []*spelldata.Spell{explosiveTrapRank, immolationTrapRank} {
			encounter := core.MakeSingleTargetEncounter(0)
			encounter.Duration = 100
			encounter.Targets = []*proto.Target{core.FreshDefaultTargetConfig()}
			encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
				Adds: []*proto.Target{{Name: "add", Level: 63}}, Spawn: &proto.PlanTime{At: tc.spawn / 100}, Lifetime: tc.lifetime / 100,
				StandsAt: 3, WalkInYards: core.TernaryFloat64(tc.near > 0, 8*tc.near+2, 0),
			}}}
			sim, hunter, targets := hunterInEncounter(proto.HunterOptions_PetNone, encounter, tc.bossYards)
			sim.PrePull()
			stepTo := func(end time.Duration) { stepFor(sim, end-sim.CurrentTime) }
			stepTo(placed)
			if !hunter.GetSpell(core.ActionID{SpellID: rank.ID}).Cast(sim, hunter.CurrentTarget) {
				t.Fatalf("%s: %s could not be placed", tc.name, rank.Name)
			}

			trigger := hunter.GetSpell(core.ActionID{SpellID: rank.ID, Tag: 1})
			sprung := func() (on int, times int32) {
				on = -1
				for i, enemy := range targets {
					if casts := trigger.SpellMetrics[enemy.UnitIndex].Casts; casts > 0 {
						on, times = i, times+casts
					}
				}
				return on, times
			}
			if tc.on != -1 {
				stepTo(tc.from)
				if on, _ := sprung(); on != -1 {
					t.Errorf("%s: %s sprang on enemy %d before %v", tc.name, rank.Name, on, tc.from)
				}
				stepTo(tc.from + checks)
				if on, _ := sprung(); on != tc.on {
					t.Errorf("%s: %s sprang on enemy %d by %v, want %d", tc.name, rank.Name, on, tc.from+checks, tc.on)
				}
			}
			stepTo(90 * time.Second)
			if on, times := sprung(); on != tc.on || times > 1 {
				t.Errorf("%s: %s sprang on enemy %d, %d times, want %d and once at most", tc.name, rank.Name, on, times, tc.on)
			}
		}
	}
}

// Only one trap can be active at a time: Immolation Trap, placed at 5 s while Explosive Trap waits for an add that spawns at
// 20 s, takes its place.
func TestALaterTrapTakesThePlaceOfOneThatWaits(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 100
	encounter.Targets = []*proto.Target{core.FreshDefaultTargetConfig()}
	encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
		Adds: []*proto.Target{{Name: "add", Level: 63}}, Spawn: &proto.PlanTime{At: 0.2}, Lifetime: 0.5, StandsAt: 3,
	}}}
	sim, hunter, targets := hunterInEncounter(proto.HunterOptions_PetNone, encounter, 20)
	sim.PrePull()
	for i, rank := range []*spelldata.Spell{explosiveTrapRank, immolationTrapRank} {
		stepFor(sim, time.Duration(1+4*i)*time.Second-sim.CurrentTime)
		placement := hunter.GetSpell(core.ActionID{SpellID: rank.ID})
		placement.CD.Reset()
		if !placement.Cast(sim, hunter.CurrentTarget) {
			t.Fatalf("%s could not be placed", rank.Name)
		}
	}
	stepFor(sim, 25*time.Second-sim.CurrentTime)
	for i, rank := range []*spelldata.Spell{explosiveTrapRank, immolationTrapRank} {
		if got := hunter.GetSpell(core.ActionID{SpellID: rank.ID, Tag: 1}).SpellMetrics[targets[1].UnitIndex].Casts; got != int32(i) {
			t.Errorf("%s sprang %d times on the add, want %d", rank.Name, got, i)
		}
	}
}

// The tamed pet and the hawks take the same share of the hunter's attack power against a mob type as of its plain
// attack power (EV-0336).
func TestPetsTakeTheirShareOfTheHuntersVersusAttackPower(t *testing.T) {
	sim, pet, target := newPetSim(proto.HunterOptions_Cat, nil)
	hunter := pet.hunterOwner
	hawk := hunter.Hawks[0]
	hawk.Enable(sim, hawk)
	hawkBefore := hawk.GetInheritedStats()[stats.AttackPower]

	bonus := stats.Stats{stats.RangedAttackPower: 100}
	hunter.AddMobTypeBonusStats(core.ActionID{ItemID: 1}, bonus, target.MobType)
	hunter.AddStatsDynamic(sim, bonus)
	pet.RefreshInheritedStats(sim)
	hawk.RefreshInheritedStats(sim)

	check := func(name string, pet *core.Pet, plain float64) {
		t.Helper()
		if got := pet.AttackTables[target.UnitIndex].VersusStats[stats.AttackPower]; math.Abs(got-plain) > 1e-9 {
			t.Errorf("the %s takes %v attack power against the mob type, want the %v it takes of plain attack power", name, got, plain)
		}
	}
	// A tamed pet keeps the attack power of its summon, so its plain share is read off the inheritance itself.
	check("tamed pet", &pet.Pet, hunter.makeStatInheritance()(bonus)[stats.AttackPower])
	check("hawk", &hawk.Pet, hawk.GetInheritedStats()[stats.AttackPower]-hawkBefore)
}

// A hunter with a pet in melee of the boss, with the rest of the targets at their yards from the hunter.
func hunterAgainst(petType proto.HunterOptions_PetType, standsAt ...float64) (*core.Simulation, *Hunter, []*core.Unit) {
	encounter := core.MakeSingleTargetEncounter(0)
	for _, yards := range standsAt {
		target := core.FreshDefaultTargetConfig()
		target.StandsAt = yards
		encounter.Targets = append(encounter.Targets, target)
	}
	return hunterInEncounter(petType, encounter, 0)
}

// Pulls, which puts the enemies in place, with the pet in melee range of the boss and idle.
func pullAndStandStill(sim *core.Simulation, pet *HunterPet) {
	pet.StandAt(sim, core.MaxMeleeRange-1)
	pet.WaitUntil(sim, core.NeverExpires)
	sim.PrePull()
	stepFor(sim, time.Millisecond-sim.CurrentTime)
	pet.AutoAttacks.CancelAutoSwing(sim)
}

// A hunter with a pet and no rotation, at the yards from the boss.
func hunterInEncounter(petType proto.HunterOptions_PetType, encounter *proto.Encounter, yards float64) (*core.Simulation, *Hunter, []*core.Unit) {
	player := &proto.Player{
		Name:          "Areas",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassHunter,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: DefaultSVTalents,
		Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
			ClassOptions: &proto.HunterOptions{PetType: petType, PetUptime: 1},
		}}},
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: yards,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*Hunter), sim.Encounter.AllTargetUnits
}

// Explosive Trap (14317) hits and burns where it was placed: the boss and the add 9 yd off, after the hunter has walked
// out, and not the add 30 yd off.
func TestExplosiveTrapStaysWhereItWasPlaced(t *testing.T) {
	sim, hunter, targets := hunterAgainst(proto.HunterOptions_Bear, 9, 30)
	sim.PrePull()
	stepFor(sim, time.Second-sim.CurrentTime)
	if !hunter.GetSpell(core.ActionID{SpellID: explosiveTrapRank.ID}).Cast(sim, targets[0]) {
		t.Fatal("Explosive Trap could not be placed")
	}
	hunter.MoveTo(hunter.CurrentTarget, 25, sim)
	burn := hunter.GetSpell(core.ActionID{SpellID: explosiveTrapRank.ID, Tag: 1})
	stepFor(sim, 9*time.Second)
	for i, want := range []bool{true, true, false} {
		metrics := burn.SpellMetrics[targets[i].UnitIndex]
		if hit := metrics.TotalDamage > metrics.TotalTickDamage; hit != want {
			t.Errorf("target %d takes the trap's hit: %t, want %t", i, hit, want)
		}
		if ticks := metrics.TotalTickDamage > 0; ticks != want {
			t.Errorf("target %d takes the trap's ticks: %t, want %t", i, ticks, want)
		}
	}
}

// The Bear's Swipe and the Crab's Pinch, which states up to 4 targets and no area, hit the enemies beside the pet's own
// target, and autocast picks them only while there is one more.
func TestPetMeleeAreasCountTheEnemiesBesideTheirTarget(t *testing.T) {
	for _, tc := range []struct {
		pet      proto.HunterOptions_PetType
		rank     *spelldata.Spell
		standsAt []float64
		castable bool
	}{
		{proto.HunterOptions_Bear, spellData.SwipeTriggered.Highest(), []float64{30}, false},
		{proto.HunterOptions_Bear, spellData.SwipeTriggered.Highest(), []float64{0, 30}, true},
		{proto.HunterOptions_Crab, spellData.PinchTriggered.Highest(), []float64{30}, false},
		{proto.HunterOptions_Crab, spellData.PinchTriggered.Highest(), []float64{0, 30}, true},
	} {
		sim, hunter, targets := hunterAgainst(tc.pet, tc.standsAt...)
		pet := hunter.Pet
		pullAndStandStill(sim, pet)
		ability := pet.GetSpell(core.ActionID{SpellID: tc.rank.ID})
		if got := ability.CanCast(sim, targets[0]); got != tc.castable {
			t.Errorf("%s with the other enemies at %v yd: castable %t, want %t", tc.rank.Name, tc.standsAt, got, tc.castable)
		}
		for range 20 {
			ability.SkipCastAndApplyEffects(sim, targets[0])
		}
		far := targets[len(targets)-1]
		if near, far := ability.SpellMetrics[targets[0].UnitIndex].TotalDamage, ability.SpellMetrics[far.UnitIndex].TotalDamage; near == 0 || far != 0 {
			t.Errorf("%s on the target beside the pet dealt %v to it and %v to the enemy 30 yd away, want some and none", tc.rank.Name, near, far)
		}
	}
}

// A pet ability whose damage reaches an area hits the enemies around the pet up to the spell's MaxTargets, and none out of
// it.
func TestPetAreaAbilitiesHitUpToTheirMaxTargets(t *testing.T) {
	checked := 0
	for name, family := range petFamilies {
		for _, ladder := range family.Abilities {
			rank := ladder.Highest()
			maxTargets := int(rank.MaxTargets)
			if !rank.DamageEffect().HitsAnArea() || maxTargets < 2 {
				continue
			}
			checked++
			for _, beside := range []int{1, maxTargets} {
				petType := proto.HunterOptions_PetType(proto.HunterOptions_PetType_value[name])
				sim, hunter, targets := hunterAgainst(petType, append(make([]float64, beside), 30)...)
				pullAndStandStill(sim, hunter.Pet)
				ability := hunter.Pet.GetSpell(core.ActionID{SpellID: rank.ID})
				for range 20 {
					ability.SkipCastAndApplyEffects(sim, targets[0])
				}
				for i, target := range targets {
					want := i < min(1+beside, maxTargets)
					if hit := ability.SpellMetrics[target.UnitIndex].TotalDamage > 0; hit != want {
						t.Errorf("%s's %s with %d enemies beside its target hits enemy %d: %t, want %t", name, rank.Name, beside, i, hit, want)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Error("no pet ability's damage reaches an area, nothing to check")
	}
}

// The boss goes down with the only other enemy 30 yd off, and the pet runs to it at once. The hunter stays where he stands.
func TestPetRunsToItsNextTarget(t *testing.T) {
	sim, hunter, _ := hunterAgainst(proto.HunterOptions_Cat, 30)
	pet := hunter.Pet
	sim.PrePull()
	stepFor(sim, 3*time.Second-sim.CurrentTime)
	far := sim.Encounter.AllTargets[1]
	sim.Encounter.AllTargets[0].Disable(sim, false)

	if pet.CurrentTarget != &far.Unit || !pet.Moving || pet.DistanceTo(&far.Unit) != 30 {
		t.Errorf("as the boss goes down: the pet moving %t at %v yd, want it on its way from 30 yd", pet.Moving, pet.DistanceTo(&far.Unit))
	}
	stepFor(sim, 5*time.Second)
	if swings := pet.AutoAttacks.MHAuto().SpellMetrics[far.UnitIndex].Casts; swings == 0 {
		t.Error("the pet lands no swing on the far enemy")
	}
	if hunter.CurrentTarget != &far.Unit || hunter.DistanceTo(&far.Unit) != 30 {
		t.Errorf("the hunter is %v yd from the far enemy, want 30", hunter.DistanceTo(&far.Unit))
	}
}
