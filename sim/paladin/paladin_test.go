package paladin_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/paladin"
	"github.com/wowsims/forever/sim/paladin/retribution"
)

// A neck the game files do not hold, whose effect gives its wearer the listeners below.
const listenerNeck int32 = 9_990_001

// How often each kind of listener heard a main-hand melee ability, counted by the neck's wearer.
type tally struct {
	castResults        int // Every cast result, landed or not.
	weaponProc         int // A landed hit, as a weapon proc hears it.
	hitListener        int // A landed hit, as any other proc hears it.
	castResultListener int // A landed cast result, as any other proc hears it.
}

var heard tally

func init() {
	retribution.RegisterRetributionPaladin()
	common.RegisterAllEffects()

	core.AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{{
		Id: listenerNeck, Name: "Listener Neck", Type: proto.ItemType_ItemTypeNeck,
		ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {}},
	}}})
	core.NewItemEffect(listenerNeck, func(agent core.Agent) {
		listen := func(name string, count *int, trigger core.ProcTrigger) {
			trigger.Name = name
			trigger.ProcMask = core.ProcMaskMeleeMHSpecial
			trigger.TriggerImmediately = true
			trigger.Handler = func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) { *count++ }
			agent.GetCharacter().MakeProcTriggerAura(trigger)
		}
		listen("Every Cast Result", &heard.castResults, core.ProcTrigger{Callback: core.CallbackOnCastResult})
		listen("Weapon Proc Listener", &heard.weaponProc, core.ProcTrigger{Callback: core.CallbackOnSpellHitDealt, Outcome: core.OutcomeLanded, IsWeaponProc: true})
		listen("Hit Listener", &heard.hitListener, core.ProcTrigger{Callback: core.CallbackOnSpellHitDealt, Outcome: core.OutcomeLanded})
		listen("Cast Result Listener", &heard.castResultListener, core.ProcTrigger{Callback: core.CallbackOnCastResult, Outcome: core.OutcomeLanded})
	})
}

// A Holy build with Holy Shock.
var holyShockTalents = "55320015022101251-503020005001"

// The Retribution suite's Unsealed Wrath build.
var retributionTalents = "050250002-501-05233011201301351"

// A Retribution paladin who wears the listener neck and nothing else, with no rotation and no auto
// attacks, on one target.
func listeningPaladin(t *testing.T) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	t.Helper()
	sim, pal, target := paladinWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotNeck: listenerNeck})
	heard = tally{}
	return sim, pal, target
}

// A Retribution paladin who wears the items and nothing else, with no rotation and no auto attacks,
// on one target.
func paladinWearing(t *testing.T, worn map[proto.ItemSlot]int32) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	t.Helper()
	return paladinWearingAgainst(t, worn, core.MakeSingleTargetEncounter(0), proto.Race_RaceHuman)
}

// The same paladin of the race against the encounter's targets.
func paladinWearingAgainst(t *testing.T, worn map[proto.ItemSlot]int32, encounter *proto.Encounter, race proto.Race) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	t.Helper()
	return paladinUnder(t, worn, encounter, race, &proto.Debuffs{})
}

// The same paladin with the raid's debuffs on the target.
func paladinUnder(t *testing.T, worn map[proto.ItemSlot]int32, encounter *proto.Encounter, race proto.Race, debuffs *proto.Debuffs) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	t.Helper()
	return paladinTalented(t, retributionTalents, worn, encounter, race, debuffs)
}

// The same paladin with the talents.
func paladinTalented(t *testing.T, talents string, worn map[proto.ItemSlot]int32, encounter *proto.Encounter, race proto.Race, debuffs *proto.Debuffs) (*core.Simulation, *paladin.Paladin, *core.Unit) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for slot := range items {
		items[slot] = &proto.ItemSpec{Id: worn[proto.ItemSlot(slot)]}
	}
	player := &proto.Player{
		Name:          "Paladin",
		Race:          race,
		Class:         proto.Class_ClassPaladin,
		Equipment:     &proto.EquipmentSpec{Items: items},
		TalentsString: talents,
		Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
			Options: &proto.RetributionPaladin_Options{ClassOptions: &proto.PaladinOptions{}},
		}},
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}
	sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs), encounter)
	pal := sim.Raid.Parties[0].Players[0].(paladin.PaladinAgent).GetPaladin()
	pal.AutoAttacks.CancelAutoSwing(sim)
	return sim, pal, pal.CurrentTarget
}

// Proc rolls in EV-0155, EV-0156.
func TestJudgementOfCommandRollsAWeaponProcOnce(t *testing.T) {
	const casts = 50
	for _, c := range []struct {
		name  string
		lands bool
		want  tally
	}{
		{"a judgement that lands", true, tally{castResults: casts, weaponProc: casts, hitListener: casts, castResultListener: casts}},
		{"a judgement that misses", false, tally{castResults: casts}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, pal, target := listeningPaladin(t)
			seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfCommandRankMap.Highest().ID})
			if seal == nil {
				t.Fatal("the paladin has no Seal of Command")
			}
			seal.SkipCastAndApplyEffects(sim, target)

			if c.lands {
				pal.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
			} else {
				for _, spell := range pal.Spellbook {
					if spell.Matches(paladin.SpellMaskJudgementOfCommand) {
						pal.AttackTables[target.UnitIndex].Hand(spell).BaseMissChance = 2
					}
				}
			}
			for range casts {
				pal.Judgement.SkipCastAndApplyEffects(sim, target)
			}

			// The dummy's landing is no cast result to an aura proc, so each cast shows once there.
			if heard != c.want {
				t.Errorf("%d Judgement casts were heard as %+v, want %+v", casts, heard, c.want)
			}
		})
	}
}

// The paladin's top-rank Judgement of Wisdom or Light rolls in place of the raid's copy, which rolls again once it is gone.
func TestPaladinsJudgementDoesNotStackWithTheRaids(t *testing.T) {
	const strikes = 300

	cases := []struct {
		name  string
		seal  *spelldata.Spell
		count func(pal *paladin.Paladin) int32
	}{
		{"Judgement of Wisdom", paladin.SealOfWisdomRankMap.Highest(), func(pal *paladin.Paladin) int32 {
			if pal.JowManaMetrics == nil {
				return 0
			}
			return pal.JowManaMetrics.Events
		}},
		{"Judgement of Light", paladin.SealOfLightRankMap.Highest(), func(pal *paladin.Paladin) int32 {
			var casts int32
			for _, m := range pal.GetSpell(core.ActionID{SpellID: buffs.JudgementOfLightMaxRank.HealID}).SpellMetrics {
				casts += m.Casts
			}
			return casts
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sim, pal, target := paladinUnder(t, nil, core.MakeSingleTargetEncounter(0), proto.Race_RaceHuman,
				&proto.Debuffs{JudgementOfWisdom: true, JudgementOfLight: true})

			pal.GetSpell(core.ActionID{SpellID: c.seal.ID}).SkipCastAndApplyEffects(sim, target)
			if !pal.Judgement.Cast(sim, target) {
				t.Fatal("Judgement did not cast")
			}
			judged := 0
			for _, aura := range target.GetAurasWithTag(buffs.JudgementAuraTag) {
				if aura.IsActive() {
					judged++
					if !aura.ExclusiveEffects[0].IsActive() {
						t.Errorf("the raid's copy rolls over the paladin's %s", aura.Label)
					}
				}
			}
			if judged != 1 {
				t.Fatalf("%d of the paladin's judgements are up on the target, want 1", judged)
			}

			strike := pal.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 100},
				SpellSchool:      core.SpellSchoolPhysical,
				DefenseType:      core.DefenseTypeMelee,
				ProcMask:         core.ProcMaskMeleeMHAuto,
				DamageMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 100, spell.OutcomeAlwaysHit)
				},
			})
			payouts := func(t *testing.T) {
				t.Helper()
				paid, twice := 0, 0
				for range strikes {
					before := c.count(pal)
					strike.SkipCastAndApplyEffects(sim, target)
					core.StepFor(t, sim, 2*core.SpellBatchWindow)
					switch c.count(pal) - before {
					case 0:
					case 1:
						paid++
					default:
						twice++
					}
				}
				if twice != 0 {
					t.Errorf("%d of %d strikes paid more than once", twice, strikes)
				}
				if paid == 0 {
					t.Errorf("none of %d strikes paid", strikes)
				}
			}
			payouts(t)

			// The raid's copy pays again once the paladin's judgement is gone.
			for _, aura := range target.GetAurasWithTag(buffs.JudgementAuraTag) {
				aura.Deactivate(sim)
			}
			payouts(t)
		})
	}
}

// A judgement takes the paladin's earlier one off the target and leaves the raid's Judgement of the Crusader up.
func TestJudgingAnotherSealRemovesThePaladinsPreviousJudgement(t *testing.T) {
	for _, c := range []struct {
		name   string
		raidJC proto.TristateEffect
	}{
		{"with no raid judgements", proto.TristateEffect_TristateEffectMissing},
		{"under the raid's Judgement of the Crusader", proto.TristateEffect_TristateEffectRegular},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, pal, target := paladinUnder(t, nil, core.MakeSingleTargetEncounter(0), proto.Race_RaceHuman,
				&proto.Debuffs{JudgementOfTheCrusader: c.raidJC})
			holyBonus := func() float64 { return target.PseudoStats.SchoolBonusSpellDamage[stats.SchoolIndexHoly] }
			activeJudgements := func() (active []string) {
				for _, auras := range pal.JudgementAuras {
					if aura := auras.Get(target); aura.IsActive() {
						active = append(active, aura.Label)
					}
				}
				return active
			}
			judge := func(seal *spelldata.Spell) {
				pal.GetSpell(core.ActionID{SpellID: seal.ID}).SkipCastAndApplyEffects(sim, target)
				pal.Judgement.SkipCastAndApplyEffects(sim, target)
			}
			before := holyBonus()

			judge(paladin.SealOfTheCrusaderRankMap.Highest())
			crusader := activeJudgements()
			if len(crusader) != 1 {
				t.Fatalf("Judgement of the Crusader left %d of the paladin's judgements on the target, want 1", len(crusader))
			}
			// The paladin's top rank ties the raid's copy, so the bonus does not rise under it.
			if c.raidJC == proto.TristateEffect_TristateEffectMissing && holyBonus() <= before {
				t.Fatalf("Judgement of the Crusader left the target's Holy bonus at %v", holyBonus())
			}

			judge(paladin.SealOfWisdomRankMap.Highest())
			if active := activeJudgements(); len(active) != 1 || active[0] == crusader[0] {
				t.Errorf("after Judgement of Wisdom the paladin has %q up on the target, want Judgement of Wisdom alone", active)
			}
			if holyBonus() != before {
				t.Errorf("the target's Holy bonus is %v after Judgement of Wisdom, want %v", holyBonus(), before)
			}
			if c.raidJC != proto.TristateEffect_TristateEffectMissing && !target.GetAura("Judgement of the Crusader").IsActive() {
				t.Error("the paladin's Judgement of Wisdom took off the raid's Judgement of the Crusader")
			}
		})
	}
}

// Battlegear of Eternal Justice's 3-piece bonus restores the mana of its spell 26975 on its
// share of Judgement casts, once a cast at most.
func TestBattlegearOfEternalJusticeRestoresManaOnJudgement(t *testing.T) {
	gain := spelldata.MustFind(26975).EnergizeEffect().BaseValue()
	chance := spelldata.MustFind(26135).StatedChance()
	if gain <= 0 || chance <= 0 {
		t.Fatalf("the set restores %v mana at a chance of %v, want both above 0", gain, chance)
	}
	const casts = 1000

	// How many Judgement casts restored the mana once, and how many more than once.
	restores := func(t *testing.T, worn map[proto.ItemSlot]int32) (once, more int) {
		t.Helper()
		sim, pal, target := paladinWearing(t, worn)
		seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfCommandRankMap.Highest().ID})
		if seal == nil {
			t.Fatal("the paladin has no Seal of Command")
		}
		metrics := pal.NewManaMetrics(core.ActionID{SpellID: 1})
		for range casts {
			seal.SkipCastAndApplyEffects(sim, target)
			pal.SpendMana(sim, pal.CurrentMana(), metrics)
			pal.AddMana(sim, pal.MaxMana()/2, metrics)
			pal.Judgement.CD.Reset()
			pal.SetGCDTimer(sim, sim.CurrentTime)
			if !pal.Judgement.Cast(sim, target) {
				t.Fatal("Judgement did not cast")
			}
			before := pal.CurrentMana()
			core.StepFor(t, sim, 5*core.SpellBatchWindow)
			switch regained := pal.CurrentMana() - before; {
			case regained >= 2*gain-1e-6:
				more++
			case regained >= gain-1e-6:
				once++
			}
		}
		return once, more
	}

	once, more := restores(t, map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotBack:     21397,
		proto.ItemSlot_ItemSlotFinger1:  21396,
		proto.ItemSlot_ItemSlotMainHand: 21395,
	})
	if got := float64(once) / casts; math.Abs(got-chance) > 0.05 {
		t.Errorf("with the set, %v of Judgement casts restored the mana, want about %v", got, chance)
	}
	if more != 0 {
		t.Errorf("with the set, %d Judgement casts restored the mana more than once, want none", more)
	}
	if once, more := restores(t, nil); once+more != 0 {
		t.Errorf("without the set, %d Judgement casts restored the mana, want none", once+more)
	}
}

// Stack timing in EV-0224.
func TestSealOfRighteousnessHitIsPricedOnVengeanceBeforeTheCrit(t *testing.T) {
	// The damage of the Seal of Righteousness hit a white swing procs under Vengeance at the stacks
	// given. The seal's hit never crits, so it adds no stack of its own and the amounts compare.
	sealHit := func(t *testing.T, stacks int32, crit bool) float64 {
		t.Helper()
		sim, pal, target := paladinWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 21395})
		vengeance := pal.GetAuraByID(core.ActionID{SpellID: 20050})
		if vengeance == nil {
			t.Fatal("the paladin has no Vengeance")
		}
		seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfRighteousnessRankMap.Highest().ID})
		if seal == nil {
			t.Fatal("the paladin has no Seal of Righteousness")
		}
		seal.SkipCastAndApplyEffects(sim, target)

		var sealHits []*core.Spell
		for _, spell := range pal.Spellbook {
			if spell.Matches(paladin.SpellMaskSealOfRighteousnessProc) && spell.ActionID.Tag == 0 {
				spell.BonusCritPercent = -1000
				sealHits = append(sealHits, spell)
			}
		}
		dealt := func() (total float64) {
			for _, spell := range sealHits {
				total += spell.SpellMetrics[target.UnitIndex].TotalDamage
			}
			return total
		}

		pal.AddStatDynamic(sim, stats.PhysicalHitPercent, 100)
		if crit {
			pal.AddStatDynamic(sim, stats.PhysicalCritPercent, 100)
		} else {
			pal.AddStatDynamic(sim, stats.PhysicalCritPercent, -100)
		}

		swing := pal.AutoAttacks.MHAuto()
		for range 100 {
			vengeance.Deactivate(sim)
			if stacks > 0 {
				vengeance.Activate(sim)
				vengeance.SetStacks(sim, stacks)
			}
			before, crits := dealt(), swing.SpellMetrics[target.UnitIndex].Crits
			if !swing.Cast(sim, target) {
				t.Fatal("the white swing did not cast")
			}
			core.StepFor(t, sim, 5*core.SpellBatchWindow)

			hit := dealt() - before
			critted := swing.SpellMetrics[target.UnitIndex].Crits > crits
			if hit <= 0 || critted != crit {
				continue
			}
			if crit && vengeance.GetStacks() != stacks+1 {
				t.Fatalf("a crit from %d Vengeance stacks left %d, want %d", stacks, vengeance.GetStacks(), stacks+1)
			}
			return hit
		}
		t.Fatalf("no white swing in 100 procced a Seal of Righteousness hit with crit %v", crit)
		return 0
	}

	for _, stacks := range []int32{0, 3} {
		atStacks := sealHit(t, stacks, false)
		if above := sealHit(t, stacks+1, false); above <= atStacks {
			t.Fatalf("a Seal of Righteousness hit at %d Vengeance stacks deals %.3f, at %d %.3f, want more with the stack", stacks+1, above, stacks, atStacks)
		}
		if fromCrit := sealHit(t, stacks, true); math.Abs(fromCrit-atStacks) > 1e-6 {
			t.Errorf("a crit from %d Vengeance stacks procs a Seal of Righteousness hit of %.3f, want %.3f, the hit at %d stacks", stacks, fromCrit, atStacks, stacks)
		}
	}
}

// Rolls per enemy in EV-0115.
func TestConsecrationCastRollsDraconicInfusedEmblemPerEnemy(t *testing.T) {
	const casts, enemies = 2000, 5
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = casts * 9
	for range enemies - 1 {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	sim, pal, target := paladinWearingAgainst(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 22268}, encounter, proto.Race_RaceHuman)
	buff := pal.GetAuraByID(core.ActionID{SpellID: 1318930})
	if buff == nil {
		t.Fatal("22268 registers no 1318930")
	}
	consecration := pal.GetSpell(core.ActionID{SpellID: paladin.ConsecrationRankMap.Highest().ID})
	if consecration == nil {
		t.Fatal("the paladin has no Consecration")
	}
	pal.AddStatDynamic(sim, stats.SpellHitPercent, 100)

	// The proc is deferred by the spell batch window, one pending action each, so each step deals at most
	// one, and the buff comes down before the next roll can refresh it.
	var atCast, onTicks int
	for range casts {
		start := sim.CurrentTime
		consecration.SkipCastAndApplyEffects(sim, target)
		for consecration.AOEDot().IsActive() || sim.CurrentTime < start+100*time.Millisecond {
			if sim.Step() {
				t.Fatal("the encounter ended before the casts did")
			}
			if buff.IsActive() {
				if sim.CurrentTime < start+100*time.Millisecond {
					atCast++
				} else {
					onTicks++
				}
				buff.Deactivate(sim)
			}
		}
	}

	chance := spelldata.MustFind(1318931).StatedChance()
	if chance <= 0 || chance >= 1 {
		t.Fatalf("1318931 states a chance of %v, want one between none and certain", chance)
	}
	rolls := float64(casts * enemies)
	if mean, deviation := chance*rolls, math.Sqrt(chance*(1-chance)*rolls); math.Abs(float64(atCast)-mean) > 4*deviation {
		t.Errorf("%d Consecration casts on %d enemies procced it %d times at the cast, want about %.0f", casts, enemies, atCast, mean)
	}
	if onTicks != 0 {
		t.Errorf("Consecration ticks procced it %d times, want none", onTicks)
	}
}

// A Judgement rolls Left Tusk of Umbrinoth 278990 once, and the seal's judgement never does (EV-0094).
func TestJudgementRollsLeftTuskOfUmbrinothOnceUnderEachSeal(t *testing.T) {
	const casts = 1000
	chance := core.CastTimePPMChance(float64(spelldata.MustFind(1309320).RPPM), 0)
	mean, deviation := chance*casts, math.Sqrt(chance*(1-chance)*casts)
	for _, c := range []struct {
		name   string
		seal   *spelldata.Spell
		misses int64 // The seal's judgement that misses, 0 where it lands.
		swift  bool
	}{
		{"Fury", paladin.SealOfFuryRankMap.Highest(), 0, false},
		{"Righteousness", paladin.SealOfRighteousnessRankMap.Highest(), 0, false},
		{"Righteousness, by a Swift Judgement", paladin.SealOfRighteousnessRankMap.Highest(), 0, true},
		{"Righteousness, whose judgement misses", paladin.SealOfRighteousnessRankMap.Highest(), paladin.SpellMaskJudgementOfRighteousness, false},
		{"Command", paladin.SealOfCommandRankMap.Highest(), 0, false},
		{"Wisdom", paladin.SealOfWisdomRankMap.Highest(), 0, false},
		{"The Crusader", paladin.SealOfTheCrusaderRankMap.Highest(), 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			encounter := core.MakeSingleTargetEncounter(0)
			encounter.Duration = casts
			encounter.Targets[0].MobType = proto.MobType_MobTypeDemon
			talents := retributionTalents
			if c.swift {
				talents = "-0000000001"
			}
			sim, pal, target := paladinTalented(t, talents, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 278990}, encounter, proto.Race_RaceHuman, &proto.Debuffs{})
			judgement := pal.Judgement
			if c.swift {
				judgement = pal.GetSpell(core.ActionID{SpellID: 1310994})
			}
			damage := pal.GetSpell(core.ActionID{SpellID: 1309321})
			seal := pal.GetSpell(core.ActionID{SpellID: c.seal.ID})
			for _, spell := range pal.Spellbook {
				if spell.Matches(c.misses) {
					pal.AttackTables[target.UnitIndex].Hand(spell).BaseMissChance = 2
				}
			}
			for range casts {
				seal.SkipCastAndApplyEffects(sim, target)
				judgement.SkipCastAndApplyEffects(sim, target)
				core.StepFor(t, sim, spelldata.MustFind(1309320).ICD()+core.SpellBatchWindow)
			}
			if got := float64(damage.SpellMetrics[target.UnitIndex].Casts); math.Abs(got-mean) > 4*deviation {
				t.Errorf("%d Judgements cast 1309321 %v times, want about %.0f", casts, got, mean)
			}
		})
	}
}

// Seal of Fury's shield is worth the seal's hit less the health the target's level adds.
func TestSealOfFuryShieldLosesTheHealthOfTheTargetsLevel(t *testing.T) {
	sim, pal, target := paladinWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotOffHand: 13083}) // Garrett Family Crest
	seal := paladin.SealOfFuryRankMap.Highest()
	var hit *core.Spell
	for _, spell := range pal.Spellbook {
		if spell.Matches(paladin.SpellMaskSealOfFuryProc) && spell.Tag == 0 {
			hit = spell
		}
	}
	shield := pal.GetAuraByID(core.ActionID{SpellID: seal.ID}.WithTag(1))
	if hit == nil || shield == nil {
		t.Fatalf("the paladin has the seal's hit %v and its shield %v, want both", hit != nil, shield != nil)
	}
	taken := func() float64 { return hit.CalcAndDealDamage(sim, &pal.Unit, 100, hit.OutcomeAlwaysHit).Damage }
	bare := taken()

	hit.SkipCastAndApplyEffects(sim, target)
	core.StepFor(t, sim, 2*core.SpellBatchWindow)
	dealt := hit.SpellMetrics[target.UnitIndex].TotalDamage
	absorbed := bare - taken()
	if want := dealt * target.LevelBasedDamageMultiplier(); dealt == 0 || math.Abs(absorbed-want) > 1e-6 {
		t.Errorf("a hit of %.3f raised a shield of %.3f, want %.3f", dealt, absorbed, want)
	}
}

// Landing procs in EV-0115.
func TestConsecrationCastSetsOffNoTouchOfTheGrave(t *testing.T) {
	const casts = 100
	for _, enemies := range []int{1, 5} {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Duration = casts
		for range enemies - 1 {
			encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
		}
		sim, pal, target := paladinWearingAgainst(t, nil, encounter, proto.Race_RaceUndead)
		drain := pal.GetSpell(core.ActionID{SpellID: 1260198})
		if drain == nil {
			t.Fatal("the Undead paladin has no Touch of the Grave drain")
		}
		consecration := pal.GetSpell(core.ActionID{SpellID: paladin.ConsecrationRankMap.Highest().ID})
		if consecration == nil {
			t.Fatal("the paladin has no Consecration")
		}
		pal.AddStatDynamic(sim, stats.SpellHitPercent, 100)

		// The ground is taken away half a second after each cast, before its first tick, so only the
		// cast's landings could set off the drain.
		for range casts {
			consecration.SkipCastAndApplyEffects(sim, target)
			sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{
				DoAt:     sim.CurrentTime + 500*time.Millisecond,
				OnAction: consecration.AOEDot().Deactivate,
			}))
			for consecration.AOEDot().IsActive() {
				if sim.Step() {
					t.Fatal("the encounter ended before the casts did")
				}
			}
		}

		drains := 0
		for _, metrics := range drain.SpellMetrics {
			drains += int(metrics.Casts)
		}
		if drains != 0 {
			t.Errorf("on %d enemies at a time, %d Consecration casts drained %d times, want none", enemies, casts, drains)
		}
	}
}

// Proc listeners in EV-0226.
func TestConsecrationSetsOffNoBoltsChargedEyeball(t *testing.T) {
	const casts, swings, enemies = 500, 400, 3
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = casts*13 + swings*4
	for range enemies - 1 {
		encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
	}
	sim, pal, target := paladinWearingAgainst(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotTrinket1: 280032}, encounter, proto.Race_RaceHuman)
	shock := pal.GetSpell(core.ActionID{SpellID: 1315996})
	if shock == nil {
		t.Fatal("280032 registers no 1315996")
	}
	consecration := pal.GetSpell(core.ActionID{SpellID: paladin.ConsecrationRankMap.Highest().ID})
	if consecration == nil {
		t.Fatal("the paladin has no Consecration")
	}
	pal.AddStatDynamic(sim, stats.SpellHitPercent, 100)
	shocks := func() int {
		n := 0
		for _, metrics := range shock.SpellMetrics {
			n += int(metrics.Casts)
		}
		return n
	}
	for range casts {
		consecration.SkipCastAndApplyEffects(sim, target)
		for consecration.AOEDot().IsActive() {
			if sim.Step() {
				t.Fatal("the encounter ended before the casts did")
			}
		}
		core.StepFor(t, sim, 4*time.Second) // past the trinket's 3 s cooldown, so every landing and tick could roll
	}
	if got := shocks(); got != 0 {
		t.Errorf("%d Consecration casts on %d enemies cast %d shocks, want none", casts, enemies, got)
	}

	swing := pal.AutoAttacks.MHAuto()
	for range swings {
		pal.OnSpellHitDealt(sim, swing, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 1})
		core.StepFor(t, sim, 4*time.Second) // past the trinket's 3 s cooldown
	}
	if shocks() == 0 {
		t.Errorf("%d landed white hits cast no shock, want some", swings)
	}
}

// Crits that give stacks in EV-0226.
func TestConsecrationCritGivesNoVengeance(t *testing.T) {
	sim, pal, target := paladinWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 21395})
	vengeance := pal.GetAuraByID(core.ActionID{SpellID: 20050})
	consecration := pal.GetSpell(core.ActionID{SpellID: paladin.ConsecrationRankMap.Highest().ID})
	if vengeance == nil || consecration == nil || consecration.RelatedDotSpell == nil {
		t.Fatal("the paladin has no Vengeance or no Consecration ticks")
	}
	pal.AddStatDynamic(sim, stats.SpellHitPercent, 100)
	pal.AddStatDynamic(sim, stats.SpellCritPercent, 100)

	consecration.SkipCastAndApplyEffects(sim, target)
	for consecration.AOEDot().IsActive() {
		if sim.Step() {
			t.Fatal("the encounter ended before the ticks did")
		}
		if vengeance.IsActive() {
			t.Fatal("a Consecration tick that crit gave Vengeance, want none")
		}
	}
	if consecration.RelatedDotSpell.SpellMetrics[target.UnitIndex].CritTicks == 0 {
		t.Fatal("no Consecration tick crit, so the check proves nothing")
	}

	pal.OnSpellHitDealt(sim, pal.AutoAttacks.MHAuto(), &core.SpellResult{Target: target, Outcome: core.OutcomeCrit, Damage: 1})
	core.StepFor(t, sim, 5*core.SpellBatchWindow)
	if !vengeance.IsActive() {
		t.Error("a white swing that crit gave no Vengeance")
	}
}

// Libram of the Wild Sky 278278: a Judgement cast at a Beast takes 1306786's time off the cooldown every
// rank of Holy Strike shares.
func TestLibramOfTheWildSkyCutsHolyStrike(t *testing.T) {
	sim, pal, target := paladinWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: 278278})
	cut := spelldata.MustFind(1306786).EffectN(1).TimeValue()
	if cut >= 0 {
		t.Fatalf("1306786 states %v, want a cut", cut)
	}
	seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfRighteousnessRankMap.Highest().ID})
	var strikes []*core.Spell
	for _, spell := range pal.Spellbook {
		if spell.Matches(paladin.SpellMaskHolyStrike) {
			strikes = append(strikes, spell)
		}
	}
	if len(strikes) < 2 {
		t.Fatalf("the paladin has %d ranks of Holy Strike, want several", len(strikes))
	}
	for _, tc := range []struct {
		mobType proto.MobType
		want    time.Duration
	}{{proto.MobType_MobTypeUndead, 0}, {proto.MobType_MobTypeBeast, cut}} {
		target.MobType = tc.mobType
		seal.SkipCastAndApplyEffects(sim, &pal.Unit)
		ready := sim.CurrentTime + time.Hour
		strikes[0].CD.Set(ready)
		pal.Judgement.SkipCastAndApplyEffects(sim, target)
		core.StepFor(t, sim, core.SpellBatchWindow)
		for _, strike := range strikes {
			if got := strike.CD.ReadyAt() - ready; got != tc.want {
				t.Errorf("Judgement at %v moved %v by %v, want %v", tc.mobType, strike.ActionID, got, tc.want)
			}
		}
	}
}

// The metrics of two paladins, the first of whom casts the spell whenever it can, at the target the JSON names.
func paladinsCasting(t *testing.T, spellID int32, target string) []*proto.UnitMetrics {
	t.Helper()
	player := func(priorityList string) *proto.Player {
		return &proto.Player{
			Class:         proto.Class_ClassPaladin,
			Race:          proto.Race_RaceHuman,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: holyShockTalents,
			Spec: &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{
				Options: &proto.RetributionPaladin_Options{ClassOptions: &proto.PaladinOptions{}},
			}},
			Rotation: core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": [` + priorityList + `]}`),
		}
	}
	raid := core.SinglePlayerRaidProto(player(fmt.Sprintf(`{"action": {"castSpell": {"spellId": {"spellId": %d}%s}}}`, spellID, target)), nil, nil, nil)
	raid.Parties[0].Players = []*proto.Player{raid.Parties[0].Players[0], player("")}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	return result.RaidMetrics.Parties[0].Players
}

// A Cast Spell with no target aims at the enemy. A heal then goes to the paladin, its casts and presses included.
func TestHealsAimedAtTheEnemyHealThePaladin(t *testing.T) {
	for name, id := range map[string]int32{
		"Holy Light":     paladin.HolyLightRankMap.Highest().ID,
		"Flash of Light": paladin.FlashOfLightRankMap.Highest().ID,
		"Holy Shock":     paladin.HolyShockRankMap.Highest().Refs()[1].ID,
		"Lay on Hands":   paladin.LayOnHandsRankMap.Highest().ID,
	} {
		caster := paladinsCasting(t, id, "")[0]
		healing := 0.0
		for _, action := range caster.Actions {
			if action.Id.GetSpellId() != id {
				continue
			}
			for _, target := range action.Targets {
				if target.UnitIndex == caster.UnitIndex {
					healing += target.Healing
				} else if target.Healing != 0 || target.Casts != 0 || target.ManualCasts != 0 {
					t.Errorf("%s: %d casts, %d presses and %v healing on unit %d, want all of it on the paladin, unit %d",
						name, target.Casts, target.ManualCasts, target.Healing, target.UnitIndex, caster.UnitIndex)
				}
			}
		}
		if healing == 0 {
			t.Errorf("%s healed the paladin for nothing", name)
		}
	}
}

// With no target Oath of Light and Light's Vigil go on the paladin, and with one they go only on the unit it names.
func TestAllyBuffsAimedAtTheEnemyBuffThePaladin(t *testing.T) {
	for _, spell := range []struct {
		name         string
		castID, aura int32
	}{
		{"Oath of Light", 1328548, 1328548},
		{"Light's Vigil", paladin.LightsVigilRankMap.Highest().ID, paladin.LightsVigilRankMap.Highest().Refs()[0].ID},
	} {
		hasBuff := func(unit *proto.UnitMetrics) bool {
			return slices.ContainsFunc(unit.Auras, func(aura *proto.AuraMetrics) bool {
				return aura.Id.GetSpellId() == spell.aura && aura.UptimeSecondsAvg > 0
			})
		}
		for _, target := range []struct {
			json   string
			buffed int
		}{
			{"", 0},
			{`, "target": {"type": "Self"}`, 0},
			{`, "target": {"type": "Player", "index": 1}`, 1},
		} {
			for i, player := range paladinsCasting(t, spell.castID, target.json) {
				if got, want := hasBuff(player), i == target.buffed; got != want {
					t.Errorf("%s cast with target %q: on player %d %v, want %v", spell.name, target.json, i, got, want)
				}
			}
		}
	}
}

// The mana of Lay on Hands counts for the paladin who gets it. The caster's own entry holds the mana the cast drains.
func TestLayOnHandsManaCountsForItsTarget(t *testing.T) {
	rank := paladin.LayOnHandsRankMap.Highest()
	mana := rank.EnergizeEffect().Average()
	if mana == 0 {
		t.Fatalf("Lay on Hands (%d) states no mana", rank.ID)
	}
	players := paladinsCasting(t, rank.ID, `, "target": {"type": "Player", "index": 1}`)
	entry := func(player *proto.UnitMetrics) (events int32, gain float64) {
		for _, resource := range player.Resources {
			if resource.Id.GetSpellId() == rank.ID && resource.Type == proto.ResourceType_ResourceTypeMana {
				events += resource.Events
				gain += resource.Gain
			}
		}
		return events, gain
	}
	if events, gain := entry(players[0]); events != 1 || gain >= 0 {
		t.Errorf("the caster has %d mana events for %v, want the drain alone", events, gain)
	}
	if events, gain := entry(players[1]); events != 1 || gain != mana {
		t.Errorf("the target has %d mana events for %v, want one for %v", events, gain, mana)
	}
}

// Runs the sim for d, failing the test if the encounter ends first.

// Libram of Divinity 23201: a Judgement heals the paladin, also when its seal's judgement misses, and a Swift
// Judgement does not.
func TestLibramOfDivinityHealsOnJudgementAlone(t *testing.T) {
	sim, pal, target := paladinTalented(t, "-0000000001", map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: 23201},
		core.MakeSingleTargetEncounter(0), proto.Race_RaceHuman, &proto.Debuffs{})
	seal := pal.GetSpell(core.ActionID{SpellID: paladin.SealOfRighteousnessRankMap.Highest().ID})
	unleashed := pal.GetSpell(core.ActionID{SpellID: 20286})
	swift := pal.GetSpell(core.ActionID{SpellID: 1310994})
	heal := pal.GetSpell(core.ActionID{SpellID: 1302540})
	if seal == nil || unleashed == nil || swift == nil || heal == nil {
		t.Fatalf("seal %v, its judgement %v, Swift Judgement %v, heal %v; want all registered", seal, unleashed, swift, heal)
	}

	strike, healing := &unleashed.SpellMetrics[target.UnitIndex], &heal.SpellMetrics[pal.UnitIndex]
	for _, tc := range []struct {
		name                 string
		judgement            *core.Spell
		missChance           float64
		wantMisses, wantHeal int32
	}{
		{"a Judgement that lands", pal.Judgement, 0, 0, 1},
		{"a Judgement whose seal's judgement misses", pal.Judgement, 1, 1, 1},
		{"a Swift Judgement", swift, 0, 0, 0},
	} {
		pal.AttackTables[target.UnitIndex].Hand(unleashed).BaseMissChance = tc.missChance
		seal.SkipCastAndApplyEffects(sim, &pal.Unit)
		tc.judgement.CD.Reset()
		misses, heals := strike.Misses, healing.Hits+healing.Crits
		if !tc.judgement.Cast(sim, target) {
			t.Fatalf("%s could not be cast", tc.name)
		}
		core.StepFor(t, sim, 2*time.Second)
		if got := strike.Misses - misses; got != tc.wantMisses {
			t.Fatalf("%s: the seal's judgement missed %d times, want %d", tc.name, got, tc.wantMisses)
		}
		if got := healing.Hits + healing.Crits - heals; got != tc.wantHeal {
			t.Errorf("%s heals the paladin %d times, want %d", tc.name, got, tc.wantHeal)
		}
	}
}
