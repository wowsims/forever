package protection

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	_ "github.com/wowsims/forever/sim/encounters"
	"github.com/wowsims/forever/sim/paladin"
	googleproto "google.golang.org/protobuf/proto"
)

// A Holy Strike puts up Shieldsworn's spell block, whether or not it lands. While it is up a Fire swing
// rolls the paladin's block chance, and a blocked Fire swing is a block to Holy Shield and to Shield
// Specialization.
func TestShieldswornBlocksNonPhysicalSwings(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets[0].SpellSchool = proto.SpellSchool_SpellSchoolFire
	gear := core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet
	sim, pally, target := shieldswornPaladin(gear, encounter)
	if !pally.Talents.Shieldsworn || !pally.Talents.HolyShield || pally.Talents.ShieldSpecialization != 2 {
		t.Fatal("the default protection talents lack Shieldsworn, Holy Shield or Shield Specialization 2/2")
	}

	swing := target.AutoAttacks.MHAuto()
	spellBlock := pally.GetAuraByID(core.ActionID{SpellID: 1328551})
	holyShield := pally.GetAuraByID(core.ActionID{SpellID: paladin.HolyShieldRankMap.Highest().ID})
	holyStrike := pally.GetSpell(core.ActionID{SpellID: paladin.HolyStrikeRankMap.Highest().ID})
	if swing == nil || spellBlock == nil || holyShield == nil || holyStrike == nil {
		t.Fatal("the boss's swing, Shieldsworn's spell block, Holy Shield or Holy Strike is not registered")
	}
	if swing.SpellSchool != core.SpellSchoolFire {
		t.Fatalf("the boss swings for school %d, not Fire", swing.SpellSchool)
	}
	blocks := func() int32 {
		return swing.SpellMetrics[pally.UnitIndex].Blocks
	}

	holyShield.Activate(sim)
	holyShield.SetStacks(sim, holyShield.MaxStacks)

	for range 50 {
		swing.SkipCastAndApplyEffects(sim, &pally.Unit)
	}
	if blocks() != 0 {
		t.Fatalf("%d of 50 Fire swings were blocked without Shieldsworn's spell block up", blocks())
	}

	// A Holy Strike's shield damage reports under its own spell 456544, and a block's under Holy Shield's
	// tag 2.
	blockDamage := pally.GetSpell(holyShield.ActionID.WithTag(2))
	strikeDamage := pally.GetSpell(core.ActionID{SpellID: 456544})
	if blockDamage == nil || strikeDamage == nil {
		t.Fatal("Holy Shield's block damage or its Shieldsworn copy is not registered")
	}

	// Every strike puts the spell block up, a dodged or missed one too, and only one that lands deals the
	// shield's damage.
	landed, avoided := 0, 0
	for casts := 0; casts < 5000 && (landed == 0 || avoided == 0); casts++ {
		spellBlock.Deactivate(sim)
		strikes, shieldCasts := holyStrike.SpellMetrics[target.UnitIndex], strikeDamage.SpellMetrics[target.UnitIndex].Casts
		holyStrike.SkipCastAndApplyEffects(sim, target)
		after := holyStrike.SpellMetrics[target.UnitIndex]
		wasAvoided := after.Misses+after.Dodges+after.Parries > strikes.Misses+strikes.Dodges+strikes.Parries
		if !spellBlock.IsActive() {
			t.Fatalf("a Holy Strike put up no spell block (avoided: %t)", wasAvoided)
		}
		if dealt := strikeDamage.SpellMetrics[target.UnitIndex].Casts > shieldCasts; dealt == wasAvoided {
			t.Fatalf("a Holy Strike dealt the shield's damage: %t (avoided: %t)", dealt, wasAvoided)
		}
		if wasAvoided {
			avoided++
		} else {
			landed++
		}
	}
	if landed == 0 || avoided == 0 {
		t.Fatalf("%d Holy Strikes landed and %d were avoided, want both", landed, avoided)
	}
	if holyShield.GetStacks() != holyShield.MaxStacks {
		t.Fatalf("a Holy Strike left Holy Shield at %d of %d charges", holyShield.GetStacks(), holyShield.MaxStacks)
	}
	if blockDamage.SpellMetrics[target.UnitIndex].Casts != 0 {
		t.Fatalf("a Holy Strike's shield damage was cast %d times under the block's tag", blockDamage.SpellMetrics[target.UnitIndex].Casts)
	}

	// Mana is drained first so Shield Specialization's restore has room to land.
	pally.SpendMana(sim, pally.CurrentMana()/2, pally.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone}))
	manaBefore := pally.CurrentMana()

	for range 50 {
		swing.SkipCastAndApplyEffects(sim, &pally.Unit)
		if blocks() > 0 {
			break
		}
	}
	if blocks() == 0 {
		t.Fatal("none of 50 Fire swings were blocked with Shieldsworn's spell block up")
	}
	if holyShield.GetStacks() != holyShield.MaxStacks-1 {
		t.Fatalf("a blocked Fire swing left Holy Shield at %d of %d charges", holyShield.GetStacks(), holyShield.MaxStacks)
	}
	restore := pally.MaxMana() * spelldata.MustFind(1310925).EffectN(1).Percent()
	if got := pally.CurrentMana() - manaBefore; math.Abs(got-restore) > 1e-6 {
		t.Fatalf("a blocked Fire swing restored %.2f mana, want Shield Specialization's %.2f", got, restore)
	}
}

// Spell blocks in EV-0228.
func TestShieldswornBlocksEnemySpells(t *testing.T) {
	plan := &proto.EncounterPlan{BossAbilities: []*proto.PlanBossAbility{{
		Kind:      proto.PlanBossAbility_SpellHit,
		Start:     &proto.PlanTime{At: 0.5},
		School:    proto.SpellSchool_SpellSchoolFire,
		MinDamage: 1000,
		MaxDamage: 1000,
	}}}
	gear := core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet
	sim, pally, target := shieldswornPaladin(gear, &proto.Encounter{Duration: core.LongDuration, Targets: []*proto.Target{core.FreshDefaultTargetConfig()}, Plan: plan})

	var magic *core.Spell
	for _, spell := range target.Spellbook {
		if spell.DefenseType == core.DefenseTypeMagic {
			magic = spell
		}
	}
	spellBlock := pally.GetAuraByID(core.ActionID{SpellID: 1328551})
	holyShield := pally.GetAuraByID(core.ActionID{SpellID: paladin.HolyShieldRankMap.Highest().ID})
	if magic == nil || spellBlock == nil || holyShield == nil {
		t.Fatal("the boss's magic spell, Shieldsworn's spell block or Holy Shield is not registered")
	}
	blockDamage := pally.GetSpell(holyShield.ActionID.WithTag(2))
	metrics := func() core.SpellMetrics {
		return magic.SpellMetrics[pally.UnitIndex]
	}

	for range 200 {
		magic.SkipCastAndApplyEffects(sim, &pally.Unit)
	}
	if blocks := metrics().Blocks; blocks != 0 {
		t.Fatalf("%d of 200 spells were blocked without Shieldsworn's spell block up", blocks)
	}

	spellBlock.Activate(sim)
	pally.SpendMana(sim, pally.CurrentMana()/2, pally.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionNone}))
	manaBefore := pally.CurrentMana()
	holyShield.Activate(sim)
	holyShield.SetStacks(sim, holyShield.MaxStacks)
	blocksBefore := metrics().Blocks
	for range 200 {
		magic.SkipCastAndApplyEffects(sim, &pally.Unit)
		if metrics().Blocks > blocksBefore {
			break
		}
	}
	if metrics().Blocks == blocksBefore {
		t.Fatal("none of 200 spells were blocked with the spell block and Holy Shield up")
	}
	if holyShield.GetStacks() != holyShield.MaxStacks-1 || blockDamage.SpellMetrics[target.UnitIndex].Casts != 1 {
		t.Fatalf("a blocked spell left Holy Shield at %d of %d charges and cast its damage %d times, want one charge and one cast",
			holyShield.GetStacks(), holyShield.MaxStacks, blockDamage.SpellMetrics[target.UnitIndex].Casts)
	}
	restore := pally.MaxMana() * spelldata.MustFind(1310925).EffectN(1).Percent()
	if got := pally.CurrentMana() - manaBefore; math.Abs(got-restore) > 1e-6 {
		t.Fatalf("a blocked spell restored %.2f mana, want Shield Specialization's %.2f", got, restore)
	}

	holyShield.Deactivate(sim)
	blocksBefore = metrics().Blocks
	const casts = 4000
	for range casts {
		magic.SkipCastAndApplyEffects(sim, &pally.Unit)
	}
	want := pally.GetTotalBlockChanceAsDefender(magic, target.AttackTables[pally.UnitIndex])
	if got := float64(metrics().Blocks-blocksBefore) / casts; want <= 0 || math.Abs(got-want) > 0.03 {
		t.Fatalf("%v of the spells were blocked with the spell block up, want the block chance %v", got, want)
	}
}

// Proc rolls by level in EV-0161.
func TestShieldswornStrikeRollsRevelationAtItsSpellLevel(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Enchant = 8217
	sim, pally, target := shieldswornPaladin(gear, core.MakeSingleTargetEncounter(0))

	revelation := pally.GetAuraByID(core.ActionID{SpellID: 1323419})
	holyShield := pally.GetAuraByID(core.ActionID{SpellID: paladin.HolyShieldRankMap.Highest().ID})
	holyStrike := pally.GetSpell(core.ActionID{SpellID: paladin.HolyStrikeRankMap.Highest().ID})
	strike := pally.GetSpell(core.ActionID{SpellID: 456544})
	if revelation == nil || holyShield == nil || holyStrike == nil || strike == nil {
		t.Fatal("Revelation's buff, Holy Shield, Holy Strike or Shieldsworn's strike is not registered")
	}
	if level := spelldata.MustFind(456544).SpellLevel; level != 30 || pally.Level != 60 {
		t.Fatalf("the strike reads spell level %d under a level %d paladin, want 30 under 60", level, pally.Level)
	}

	// A proc's handler runs one spell batch window after the hit.
	stepPast := func() {
		reached := false
		sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + core.SpellBatchWindow + 1,
			OnAction: func(*core.Simulation) { reached = true },
		}))
		for steps := 0; !reached; steps++ {
			if steps > 10000 {
				t.Fatal("the sim did not reach the end of the spell batch window")
			}
			sim.Step()
		}
	}
	rolls := func(hit func()) int {
		procs := 0
		for range 6000 {
			revelation.Deactivate(sim)
			holyShield.Activate(sim)
			holyShield.SetStacks(sim, holyShield.MaxStacks)
			hit()
			stepPast()
			if revelation.IsActive() {
				procs++
			}
		}
		return procs
	}

	strikeProcs := rolls(func() { holyStrike.SkipCastAndApplyEffects(sim, target) })
	landed := strike.SpellMetrics[target.UnitIndex].Hits
	if landed < 4000 || strikeProcs == 0 || float64(strikeProcs)/float64(landed) > 0.02 {
		t.Errorf("%d Shieldsworn strikes landed and procced Revelation %d times, want some procs at a tenth of its chance", landed, strikeProcs)
	}

	swing := target.AutoAttacks.MHAuto()
	if blockProcs := rolls(func() {
		pally.OnSpellHitTaken(sim, swing, &core.SpellResult{Target: &pally.Unit, Outcome: core.OutcomeBlock, Damage: 100})
	}); blockProcs != 0 {
		t.Errorf("Holy Shield's damage on 6000 blocks procced Revelation %d times, want none", blockProcs)
	}
}

// Strike and block crits in EV-0189.
func TestShieldswornStrikeCritsAndBlockDamageDoesNot(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet
	sim, pally, target := shieldswornPaladin(gear, core.MakeSingleTargetEncounter(0))

	holyShield := pally.GetAuraByID(core.ActionID{SpellID: paladin.HolyShieldRankMap.Highest().ID})
	holyStrike := pally.GetSpell(core.ActionID{SpellID: paladin.HolyStrikeRankMap.Highest().ID})
	strike := pally.GetSpell(core.ActionID{SpellID: 456544})
	if holyShield == nil || holyStrike == nil || strike == nil {
		t.Fatal("Holy Shield, Holy Strike or Shieldsworn's strike is not registered")
	}
	blockDamage := pally.GetSpell(holyShield.ActionID.WithTag(2))
	if blockDamage == nil {
		t.Fatal("Holy Shield's block damage is not registered")
	}
	pally.AddStatDynamic(sim, stats.SpellCritPercent, 50)

	swing := target.AutoAttacks.MHAuto()
	for range 2000 {
		holyShield.Activate(sim)
		holyShield.SetStacks(sim, holyShield.MaxStacks)
		holyStrike.SkipCastAndApplyEffects(sim, target)
		pally.OnSpellHitTaken(sim, swing, &core.SpellResult{Target: &pally.Unit, Outcome: core.OutcomeBlock, Damage: 100})
	}

	strikes := strike.SpellMetrics[target.UnitIndex]
	if strikes.Hits == 0 || strikes.Crits == 0 {
		t.Fatalf("Shieldsworn's strike landed %d hits and %d crits, want both", strikes.Hits, strikes.Crits)
	}
	if got, want := float64(strikes.Crits)/float64(strikes.Hits+strikes.Crits), strike.SpellCritChance(target); math.Abs(got-want) > 0.1 {
		t.Errorf("Shieldsworn's strike crits on %v of its landed hits, want the spell crit chance %v", got, want)
	}
	hit := (strikes.TotalDamage - strikes.TotalCritDamage) / float64(strikes.Hits)
	if got := strikes.TotalCritDamage / float64(strikes.Crits) / hit; math.Abs(got-1.5) > 1e-6 {
		t.Errorf("a crit of Shieldsworn's strike deals %v times a hit, want 1.5", got)
	}
	if blocks := blockDamage.SpellMetrics[target.UnitIndex]; blocks.Hits == 0 || blocks.Crits != 0 {
		t.Errorf("Holy Shield's damage on a block landed %d hits and %d crits, want hits and no crits", blocks.Hits, blocks.Crits)
	}
}

// Windfury Totem rolls on a shield-bearing Holy Strike without Shieldsworn and never with it (EV-0008).
func TestWindfuryTotemSkipsShieldswornHolyStrikes(t *testing.T) {
	gear := core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet
	withoutShieldsworn := strings.TrimSuffix(DefaultProtectionTalents, "1-502") + "-502"

	rolls := func(talents string, shieldsworn bool) (landed, totemHits int32) {
		t.Helper()
		player := core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPaladin,
			Race:          proto.Race_RaceHuman,
			Equipment:     gear,
			TalentsString: talents,
			Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
		}, DefaultOptions)
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		pally := sim.Raid.Parties[0].Players[0].(paladin.PaladinAgent).GetPaladin()
		target := sim.Encounter.ActiveTargetUnits[0]

		holyStrike := pally.GetSpell(core.ActionID{SpellID: paladin.HolyStrikeRankMap.Highest().ID})
		totemStrike := pally.GetSpell(core.ActionID{SpellID: spelldata.MustFind(10610).ID})
		if holyStrike == nil || totemStrike == nil || !pally.PseudoStats.CanBlock || pally.Talents.Shieldsworn != shieldsworn {
			t.Fatalf("Holy Strike %v, Windfury Totem hit %v, shield equipped %t, Shieldsworn %t; want all registered, a shield and Shieldsworn %t",
				holyStrike, totemStrike, pally.PseudoStats.CanBlock, pally.Talents.Shieldsworn, shieldsworn)
		}
		pally.AutoAttacks.CancelAutoSwing(sim)
		target.AutoAttacks.CancelAutoSwing(sim)
		pally.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
		target.PseudoStats.BaseDodgeChance, target.PseudoStats.BaseParryChance, target.PseudoStats.BaseBlockChance = 0, 0, 0

		// Each strike steps past the totem's 100 ms ICD, so every one of them rolls.
		for range 300 {
			holyStrike.SkipCastAndApplyEffects(sim, target)
			for at := sim.CurrentTime + 150*time.Millisecond; sim.CurrentTime <= at; {
				sim.AddPendingAction(&core.PendingAction{NextActionAt: at + 1, OnAction: func(*core.Simulation) {}})
				sim.Step()
			}
		}
		metrics := holyStrike.SpellMetrics[target.UnitIndex]
		return metrics.Hits + metrics.Crits, totemStrike.SpellMetrics[target.UnitIndex].Casts
	}

	if landed, got := rolls(DefaultProtectionTalents, true); landed == 0 || got != 0 {
		t.Errorf("%d landed Shieldsworn Holy Strikes brought %d Windfury Totem hits, want some landed and none", landed, got)
	}
	if landed, got := rolls(withoutShieldsworn, false); landed == 0 || got == 0 {
		t.Errorf("%d landed Holy Strikes without Shieldsworn brought %d Windfury Totem hits, want some of each, so the check above proves nothing", landed, got)
	}
}

// A Shieldsworn Holy Strike rolls the main hand's Crusader and no Windfury Totem while the off hand holds a shield
// (R-0010), and with a two-hander rolls both, through item swaps and into the next iteration.
func TestShieldswornHolyStrikeFollowsTheOffHand(t *testing.T) {
	const crusader = 1900
	mainHand, offHand := proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand
	shieldGear := googleproto.Clone(core.GetGearSet("../../../ui/specs/paladin/protection/gear_sets", "default").GearSet).(*proto.EquipmentSpec)
	shieldGear.Items[mainHand].Enchant = crusader
	twoHanderGear := googleproto.Clone(shieldGear).(*proto.EquipmentSpec)
	twoHanderGear.Items[mainHand] = &proto.ItemSpec{
		Id:      core.GetItemSwapGearSet("../../../ui/specs/paladin/retribution/gear_sets", "holy_shock_item_swap").ItemSwap.Items[mainHand].Id,
		Enchant: crusader,
	}
	twoHanderGear.Items[offHand] = &proto.ItemSpec{}

	for _, c := range []struct {
		name        string
		start, swap *proto.EquipmentSpec
	}{
		{"starts with the shield", shieldGear, twoHanderGear},
		{"starts with a two-hander", twoHanderGear, shieldGear},
	} {
		t.Run(c.name, func(t *testing.T) {
			swapItems := make([]*proto.ItemSpec, len(c.swap.Items))
			swapItems[mainHand], swapItems[offHand] = c.swap.Items[mainHand], c.swap.Items[offHand]
			player := core.WithSpec(&proto.Player{
				Class:          proto.Class_ClassPaladin,
				Race:           proto.Race_RaceHuman,
				Equipment:      c.start,
				EnableItemSwap: true,
				ItemSwap:       &proto.ItemSwap{Items: swapItems},
				TalentsString:  DefaultProtectionTalents,
				Rotation:       &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
			}, DefaultOptions)
			sim := core.NewSim(&proto.RaidSimRequest{
				Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{WindfuryTotem: true}, &proto.Debuffs{}),
				Encounter:  core.MakeSingleTargetEncounter(0),
				SimOptions: &proto.SimOptions{RandomSeed: 1},
			}, simsignals.CreateSignals())
			sim.Reset()
			pally := sim.Raid.Parties[0].Players[0].(paladin.PaladinAgent).GetPaladin()
			target := sim.Encounter.ActiveTargetUnits[0]

			holyStrike := pally.GetSpell(core.ActionID{SpellID: paladin.HolyStrikeRankMap.Highest().ID})
			totemStrike := pally.GetSpell(core.ActionID{SpellID: spelldata.MustFind(10610).ID})
			holyStrength := pally.GetAura("Holy Strength (MH)")
			if holyStrike == nil || totemStrike == nil || holyStrength == nil || !pally.Talents.Shieldsworn {
				t.Fatalf("Holy Strike %v, Windfury Totem hit %v, Crusader %v, Shieldsworn %t; want all registered and Shieldsworn",
					holyStrike, totemStrike, holyStrength, pally.Talents.Shieldsworn)
			}
			wait := func(d time.Duration) {
				at := sim.CurrentTime + d
				sim.AddPendingAction(&core.PendingAction{NextActionAt: at + 1, OnAction: func(*core.Simulation) {}})
				for sim.CurrentTime <= at {
					sim.Step()
				}
			}
			landEveryStrike := func() {
				pally.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
				target.PseudoStats.BaseDodgeChance, target.PseudoStats.BaseParryChance, target.PseudoStats.BaseBlockChance = 0, 0, 0
			}

			// A swap restarts the swings and holds the GCD, so each check stops them and waits. Each strike steps
			// past the totem's 100 ms ICD, and a Windfury Totem hit rolls Crusader itself, so only a strike that
			// brought none counts toward Crusader.
			check := func(state string, holdsShield bool) {
				t.Helper()
				pally.AutoAttacks.CancelAutoSwing(sim)
				target.AutoAttacks.CancelAutoSwing(sim)
				wait(2 * time.Second)
				if !holyStrike.Cast(sim, target) {
					t.Errorf("%s: Holy Strike was not cast", state)
				}
				wait(150 * time.Millisecond)

				landedBefore := holyStrike.SpellMetrics[target.UnitIndex].Hits + holyStrike.SpellMetrics[target.UnitIndex].Crits
				totemBefore := totemStrike.SpellMetrics[target.UnitIndex].Casts
				var crusaderProcs int
				for range 200 {
					holyStrength.Deactivate(sim)
					before := totemStrike.SpellMetrics[target.UnitIndex].Casts
					holyStrike.SkipCastAndApplyEffects(sim, target)
					wait(150 * time.Millisecond)
					if holyStrength.IsActive() && totemStrike.SpellMetrics[target.UnitIndex].Casts == before {
						crusaderProcs++
					}
				}
				landed := holyStrike.SpellMetrics[target.UnitIndex].Hits + holyStrike.SpellMetrics[target.UnitIndex].Crits - landedBefore
				totemHits := totemStrike.SpellMetrics[target.UnitIndex].Casts - totemBefore
				if holdsShield && (landed == 0 || totemHits != 0 || crusaderProcs == 0) {
					t.Errorf("%s: %d landed Holy Strikes made with the shield brought %d Windfury Totem hits and %d Crusader procs, want some landed, no Windfury Totem hit and some Crusader procs",
						state, landed, totemHits, crusaderProcs)
				}
				if !holdsShield && (landed == 0 || totemHits == 0 || crusaderProcs == 0) {
					t.Errorf("%s: %d landed Holy Strikes made with the weapon brought %d Windfury Totem hits and %d Crusader procs, want some of each",
						state, landed, totemHits, crusaderProcs)
				}
			}

			startsWithShield := c.start == shieldGear
			landEveryStrike()
			check("starting gear", startsWithShield)
			pally.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			check("swapped", !startsWithShield)
			pally.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
			check("swapped back", startsWithShield)

			pally.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			sim.Cleanup()
			sim.Reset()
			landEveryStrike()
			check("next iteration after ending swapped", startsWithShield)
		})
	}
}

// A protection paladin with the default talents in the given gear, ready to act by hand, and its target.
func shieldswornPaladin(gear *proto.EquipmentSpec, encounter *proto.Encounter) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     gear,
		TalentsString: DefaultProtectionTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, DefaultOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(paladin.PaladinAgent).GetPaladin(), sim.Encounter.ActiveTargetUnits[0]
}
