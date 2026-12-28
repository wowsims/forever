//go:build with_db

package forever_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/wowsims/forever/sim/common/classic" // registers Thunderfury and Enchant Weapon - Crusader.
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/core/testagent"
	"github.com/wowsims/forever/sim/druid"
	"github.com/wowsims/forever/sim/priest"
)

// The caster stand-in's spells: a 2 s cast and an instant, both on the global cooldown.
const (
	castTimeSpellID = 403
	instantSpellID  = 8042
)

// The seal caster stand-in's spells.
const (
	sealSpellID      = 21084
	otherSealSpellID = 20375
	noSealSpellID    = 25780
)

func init() {
	testagent.Register(proto.Player_ElementalShaman{}, proto.Spec_SpecElementalShaman, func(agent *testagent.Agent) {
		agent.EnableMelee()
		for _, spell := range []struct {
			id       int32
			castTime time.Duration
		}{{castTimeSpellID, 2 * time.Second}, {instantSpellID, 0}} {
			agent.RegisterSpell(core.SpellConfig{
				ActionID:    core.ActionID{SpellID: spell.id},
				SpellSchool: core.SpellSchoolNature,
				DefenseType: core.DefenseTypeMagic,
				ProcMask:    core.ProcMaskSpellDamage,
				Cast: core.CastConfig{
					DefaultCast: core.Cast{GCD: core.GCDDefault, CastTime: spell.castTime},
				},
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 100, spell.OutcomeMagicHitAndCrit)
				},
			})
		}
	})
	testagent.Register(proto.Player_Rogue{}, proto.Spec_SpecRogue, func(agent *testagent.Agent) {
		agent.EnableAutoAttacks(agent, core.AutoAttackOptions{Ranged: agent.WeaponFromRanged(), AutoSwingRanged: true})
	})
	// The pet owner and seal caster stand-in: a mana bar, a pet out from the start with a mana bar of its own,
	// and the seals.
	core.RegisterAgentFactory(proto.Player_ProtectionPaladin{}, proto.Spec_SpecProtectionPaladin, func(character *core.Character, _ *proto.Player, _ *proto.Raid) core.Agent {
		agent := &sealCaster{Agent: testagent.Agent{Character: *character}}
		agent.EnableMelee()
		agent.EnableManaBar()
		pet := &clawPet{Pet: core.NewPet(core.PetConfig{
			Name: "Mana Pet", Owner: &agent.Character, EnabledOnStart: true,
			BaseStats:       stats.Stats{stats.Health: 1000, stats.Mana: 1000},
			StatInheritance: func(stats.Stats) stats.Stats { return stats.Stats{} },
		})}
		pet.EnableManaBar()
		agent.AddPet(pet)
		return agent
	})
}

// A paladin's stand-in: two seals, each a spell and the aura it puts up, and a spell whose aura is no
// seal. It registers them after the item effects, as a class registers its own.
type sealCaster struct{ testagent.Agent }

func (agent *sealCaster) Initialize() {
	for _, id := range []int32{sealSpellID, otherSealSpellID, noSealSpellID} {
		aura := agent.RegisterAura(core.Aura{
			Label:    fmt.Sprintf("Self Buff %d", id),
			ActionID: core.ActionID{SpellID: id},
			Duration: 30 * time.Second,
		})
		if id != noSealSpellID {
			aura.NewExclusiveEffect(buffs.SealCategory, true, core.ExclusiveEffect{})
		}
		agent.RegisterSpell(core.SpellConfig{
			ActionID:        core.ActionID{SpellID: id},
			RelatedSelfBuff: aura,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				spell.RelatedSelfBuff.Activate(sim)
			},
		})
	}
}

// A character swinging one weapon in the main hand against level 60 targets with no armor: the
// warrior stand-in, with a shaman or a druid the caster stand-in, or with a paladin the seal caster stand-in.
func weaponWearer(t *testing.T, class proto.Class, itemID int32, targets int) (*core.Simulation, *core.Character) {
	t.Helper()
	return weaponWearerFor(t, class, itemID, targets, 180)
}

// weaponWearer's character in an encounter of the given seconds.
func weaponWearerFor(t *testing.T, class proto.Class, itemID int32, targets int, duration float64) (*core.Simulation, *core.Character) {
	t.Helper()
	player := &proto.Player{
		Name: "Wearer", Class: class, Race: proto.Race_RaceTauren,
		Equipment:   setPieces(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: itemID}),
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
	}
	switch class {
	case proto.Class_ClassShaman, proto.Class_ClassDruid:
		core.WithSpec(player, &proto.Player_ElementalShaman{ElementalShaman: &proto.ElementalShaman{}})
	case proto.Class_ClassPaladin:
		core.WithSpec(player, &proto.Player_ProtectionPaladin{ProtectionPaladin: &proto.ProtectionPaladin{}})
	default:
		core.WithSpec(player, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}})
	}
	encounter := &proto.Encounter{Duration: duration}
	for range targets {
		encounter.Targets = append(encounter.Targets, &proto.Target{Name: "target", Level: 60})
	}
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}}, encounter)
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// The procs per minute the item's chance-on-hit entry states for the spell.
func itemEntryPPM(t *testing.T, itemID int32, spellID int32) float64 {
	t.Helper()
	for _, effect := range core.GetItemByID(itemID).ItemEffects {
		if effect.BuffId == spellID && effect.GetProc().GetPpm() > 0 {
			return effect.GetProc().GetPpm()
		}
	}
	t.Fatalf("%d's entry states no procs per minute for %d", itemID, spellID)
	return 0
}

// Sets the procs per minute on the item's chance-on-hit entry for the spell for the length of the test.
func withEntryPPM(t *testing.T, itemID int32, spellID int32, ppm float64) {
	t.Helper()
	for _, effect := range core.GetItemByID(itemID).ItemEffects {
		if proc := effect.GetProc(); effect.BuffId == spellID && proc != nil {
			committed := proc.ProcRate
			t.Cleanup(func() { proc.ProcRate = committed })
			proc.ProcRate = nil
			if ppm > 0 {
				proc.ProcRate = &proto.ProcEffect_Ppm{Ppm: ppm}
			}
			return
		}
	}
	t.Fatalf("%d has no chance-on-hit entry for %d", itemID, spellID)
}

// Checks the proc rolls the item entry's procs per minute on the weapon's speed.
func expectWeaponRate(t *testing.T, sim *core.Simulation, proc *core.Aura, mask core.ProcMask, itemID, spellID int32) {
	t.Helper()
	want := itemEntryPPM(t, itemID, spellID) * core.GetItemByID(itemID).SwingSpeed / 60
	if got := proc.Dpm.Chance(mask, sim); want <= 0 || want >= 1 || math.Abs(got-want) > 1e-9 {
		t.Errorf("%d's proc rolls %v on a hit, want the entry's procs per minute on the weapon's speed, %v", itemID, got, want)
	}
}

// The ticks a damage over time runs for, as the spell's duration over its period.
func rowTickCount(row *spelldata.Spell, tick *spelldata.Effect) int32 {
	return int32(row.Duration() / tick.Period())
}

// The Green Tower 1204 carries both its generated effects, composed into the one registration core
// takes per item: 1325228's damage shield and the stat proc 17154.
func TestTheGreenTowerCarriesItsShieldAndItsProc(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotOffHand, 1204)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100, stats.SpellCritPercent: -character.GetStat(stats.SpellCritPercent)})
	enemy := sim.Encounter.ActiveTargetUnits[0]

	shield, shieldDamage := damageShield(t, character, 1325228)
	if character.GetAura("The Green Tower Proc") == nil {
		t.Fatal("1204 registers no stat proc beside its shield")
	}
	takeHit(t, sim, character, meleeSwing(enemy))
	if got := shield.SpellMetrics[enemy.UnitIndex]; got.Casts != 1 || got.TotalDamage != shieldDamage {
		t.Errorf("a melee hit taken cast the shield %d times for %v, want once for the row's %v", got.Casts, got.TotalDamage, shieldDamage)
	}
}

// Ravager 7717 procs Bladestorm 9632, a channel that every period strikes each enemy with 9633. The
// strikes do not proc Bladestorm.
func TestRavagerChannelsBladestormOverEveryEnemy(t *testing.T) {
	t.Skip("Ravager 7717 is not in the live game files; this runs again once they hold it")
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 7717, 3)

	proc := character.GetAura("Ravager")
	if proc == nil || proc.Dpm == nil {
		t.Fatal("7717 registers no Bladestorm proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 7717, 9632)
	// Every melee hit that may proc Bladestorm now does.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)

	targets := sim.Encounter.ActiveTargetUnits
	for _, target := range targets {
		target.PseudoStats.InFrontOfTarget = false
	}
	bladestorm := character.GetSpell(core.ActionID{SpellID: 9632})
	strike := character.GetSpell(core.ActionID{SpellID: 9633})
	if bladestorm == nil || strike == nil {
		t.Fatal("7717 registers no Bladestorm or no strike")
	}
	row := spelldata.MustFind(9632)
	period := row.EffectN(1).Period()
	ticks := rowTickCount(row, row.EffectN(1))
	mh := character.AutoAttacks.MH()
	extra := spelldata.MustFind(9633).DamageEffect().Average() + strike.MeleeAttackPower(targets[0])*mh.SwingSpeed/mh.AttackPowerPerDPS
	casts := func(spell *core.Spell) (total int32) {
		for _, target := range targets {
			total += spell.SpellMetrics[target.UnitIndex].Casts
		}
		return total
	}
	character.AutoAttacks.EnableAutoSwing(sim)
	swings := casts(character.AutoAttacks.MHAuto())

	start := sim.CurrentTime
	bladestorm.Cast(sim, targets[0])
	dot := bladestorm.AOEDot()
	if dot.Unit != &character.Unit || ticks < 2 || dot.BaseTickCount != ticks || dot.BaseTickLength != period {
		t.Errorf("Bladestorm ticks %d times every %v on %s, want the row's %d every %v on the wearer",
			dot.BaseTickCount, dot.BaseTickLength, dot.Unit.Label, ticks, period)
	}
	stepTo(t, sim, start+(row.Duration()-period)+time.Millisecond)
	if !character.IsChanneling() {
		t.Error("the wearer is not channeling Bladestorm before its last strike")
	}
	if got := casts(bladestorm); got != 1 {
		t.Errorf("the strikes cast Bladestorm %d times in all, want once", got)
	}
	if got := casts(character.AutoAttacks.MHAuto()) - swings; got != 0 {
		t.Errorf("the wearer swung %d times during Bladestorm, want none", got)
	}
	// The first swing after the channel would cast it again.
	proc.Deactivate(sim)

	stepTo(t, sim, start+row.Duration()+time.Millisecond)
	if dot.IsActive() || character.IsChanneling() {
		t.Errorf("Bladestorm is still up after the row's %v", row.Duration())
	}

	for _, target := range targets {
		metrics := strike.SpellMetrics[target.UnitIndex]
		if outcomes := metrics.Hits + metrics.Crits + metrics.Misses + metrics.Dodges; outcomes != ticks {
			t.Errorf("%s took %d strikes, want %d", target.Label, outcomes, ticks)
		}
		hitDamage := metrics.TotalDamage - metrics.TotalCritDamage
		if low, high := float64(metrics.Hits)*(mh.BaseDamageMin+extra), float64(metrics.Hits)*(mh.BaseDamageMax+extra); metrics.Hits == 0 || hitDamage < low || hitDamage > high {
			t.Errorf("%s took %v from %d strikes that hit, want %v to %v", target.Label, hitDamage, metrics.Hits, low, high)
		}
	}

	character.AutoAttacks.CancelAutoSwing(sim)
	proc.Activate(sim)
	strike.Cast(sim, targets[0])
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := casts(bladestorm); got != 1 {
		t.Errorf("a strike outside the channel cast Bladestorm %d times in all, want once still", got)
	}

	sim, character = weaponWearer(t, proto.Class_ClassShaman, 7717, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	enemy := sim.Encounter.ActiveTargetUnits[0]
	castTime := character.GetSpell(core.ActionID{SpellID: castTimeSpellID})
	castTime.Cast(sim, enemy)
	character.GetSpell(core.ActionID{SpellID: 9632}).Cast(sim, enemy)
	stepTo(t, sim, sim.CurrentTime+castTime.DefaultCast.CastTime+time.Millisecond)
	if got := castTime.SpellMetrics[enemy.UnitIndex].Casts; got != 0 {
		t.Errorf("the cast Bladestorm started on completed %d times, want none", got)
	}
}

// Heartseeking Crossbow 13040's 29626 strikes the target with Shadowbolt 29640 for its spell's roll.
func TestHeartseekingCrossbowStrikesWithAShadowbolt(t *testing.T) {
	if core.GetItemByID(13040) == nil {
		t.Skip("item 13040 is not in the live game files; this runs again once they hold it")
	}
	sim, character := itemWearer(t, proto.Class_ClassRogue, proto.ItemSlot_ItemSlotRanged, 13040)
	enemy := sim.Encounter.ActiveTargetUnits[0]
	proc := character.GetAura("Heartseeking Crossbow")
	shadowbolt := character.GetSpell(core.ActionID{SpellID: 29640})
	if proc == nil || proc.Dpm == nil || shadowbolt == nil {
		t.Fatal("13040 registers no Shadowbolt or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskRangedAuto, 13040, 29640)
	// Every ranged hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskRanged)
	character.AddStatsDynamic(sim, stats.Stats{stats.PhysicalHitPercent: 100, stats.PhysicalCritPercent: -character.GetStat(stats.PhysicalCritPercent)})

	damage := spelldata.MustFind(29640).DamageEffect()
	shot := rangedShot(&character.Unit)
	dealHit(t, sim, character, shot)
	metrics := shadowbolt.SpellMetrics[enemy.UnitIndex]
	if metrics.Casts != 1 || metrics.Hits != 1 || metrics.TotalDamage < damage.Min() || metrics.TotalDamage > damage.Max() {
		t.Errorf("a ranged hit cast the Shadowbolt %d times for %v from %d hits, want one hit for the row's %v to %v",
			metrics.Casts, metrics.TotalDamage, metrics.Hits, damage.Min(), damage.Max())
	}
}

// Naga Heartpiercer 3078's 1292647 procs off the cast result of a ranged shot that lands, and the
// shot's hit, dealt later, rolls no second one.
func TestNagaHeartpiercerStrikesOffLandedShots(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassRogue, proto.ItemSlot_ItemSlotRanged, 3078)
	enemy := sim.Encounter.ActiveTargetUnits[0]
	proc := character.GetAura("Naga Heartpiercer")
	pierceHeart := character.GetSpell(core.ActionID{SpellID: 1292647})
	if proc == nil || proc.Dpm == nil || pierceHeart == nil {
		t.Fatal("3078 registers no Pierce Heart or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskRangedAuto, 3078, 1292647)
	// Every ranged hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskRanged)
	casts := func() int32 { return pierceHeart.SpellMetrics[enemy.UnitIndex].Casts }

	shot := rangedShot(&character.Unit)
	character.OnCastResult(sim, shot, &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	if got := casts(); got != 0 {
		t.Errorf("a missed shot cast Pierce Heart %d times, want none", got)
	}
	landed := &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100}
	character.OnCastResult(sim, shot, landed)
	if got := casts(); got != 1 {
		t.Errorf("a landed shot's cast result cast Pierce Heart %d times, want once then", got)
	}
	character.OnSpellHitDealt(sim, shot, landed)
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := casts(); got != 1 {
		t.Errorf("the landed shot's hit brought Pierce Heart to %d casts, want it left at one", got)
	}
}

// Skullforge Reaver 13361 casts 17484 off landed main-hand swings and specials. The brand drains the
// target and heals the wearer every period, and a second proc refreshes it.
func TestSkullforgeReaverBrandsOnMainHandHitsAndHealsTheWearer(t *testing.T) {
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(13361, 0)})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Skullforge Reaver")
	brand := character.GetSpell(core.ActionID{SpellID: 17484})
	transfer := character.GetSpell(core.ActionID{SpellID: 17484, Tag: 1})
	if proc == nil || proc.Dpm == nil || brand == nil || transfer == nil {
		t.Fatal("13361 registers no brand, no heal or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 13361, 17484)
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHSpecial, 13361, 17484)
	for _, mask := range []core.ProcMask{core.ProcMaskMeleeOHAuto, core.ProcMaskMeleeOHSpecial, core.ProcMaskRangedAuto} {
		if got := proc.Dpm.Chance(mask, sim); got != 0 {
			t.Errorf("a hit of mask %v rolls %v, want no roll off the main hand", mask, got)
		}
	}

	// Every main-hand hit now procs it, and every brand lands.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	character.RemoveHealth(sim, character.MaxHealth()/2)
	row := spelldata.MustFind(17484)
	drain := row.PeriodicDamageEffect()
	heal := row.FirstAura(dbcenums.A_PERIODIC_HEAL)
	ticks := rowTickCount(row, drain)
	if ticks < 2 || rowTickCount(row, heal) != ticks || drain.Min() <= 0 || heal.Min() <= 0 {
		t.Fatalf("17484 drains %v %d times and heals %v %d times, want an amount each at least twice, as many heals as drains",
			drain.Min(), ticks, heal.Min(), rowTickCount(row, heal))
	}
	enemy := character.CurrentTarget

	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	if got := brand.SpellMetrics[enemy.UnitIndex].Casts; got != 0 {
		t.Errorf("a missed swing cast %d brands, want none", got)
	}
	start := sim.CurrentTime
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if !brand.Dot(enemy).IsActive() || !transfer.SelfHot().IsActive() {
		t.Fatal("a main-hand swing applied no brand to the target or no heal to the wearer")
	}
	stepTo(t, sim, start+row.Duration()+time.Millisecond)
	if brand.Dot(enemy).IsActive() || transfer.SelfHot().IsActive() {
		t.Errorf("the brand is still up after the row's %v", row.Duration())
	}
	drained := brand.SpellMetrics[enemy.UnitIndex]
	if drained.Casts != 1 || drained.Ticks != ticks || drained.TotalDamage < float64(ticks)*drain.Min() || drained.TotalDamage > float64(ticks)*drain.Max() {
		t.Errorf("one proc cast %d brands that drained %v over %d ticks, want one that drains %d ticks of the row's %v to %v",
			drained.Casts, drained.TotalDamage, drained.Ticks, ticks, drain.Min(), drain.Max())
	}
	healed := transfer.SpellMetrics[character.UnitIndex]
	if healed.Ticks != ticks || healed.TotalHealing < float64(ticks)*heal.Min() || healed.TotalHealing > float64(ticks)*heal.Max() {
		t.Errorf("the brand healed the wearer %v over %d ticks, want %d ticks of the row's %v to %v",
			healed.TotalHealing, healed.Ticks, ticks, heal.Min(), heal.Max())
	}

	dealHit(t, sim, character, &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee, Unit: &character.Unit})
	if got := brand.SpellMetrics[enemy.UnitIndex].Casts; got != 2 {
		t.Errorf("a main-hand special cast %d brands in all, want 2", got)
	}
	stepTo(t, sim, sim.CurrentTime+drain.Period())
	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
	if got := brand.Dot(enemy).RemainingDuration(sim); got != row.Duration() {
		t.Errorf("a proc on a branded target leaves the brand %v, want the row's full %v", got, row.Duration())
	}
}

// Demonfork 12621 casts 16603 off landed main-hand swings and specials, and a second proc refreshes
// the drain. The drain's ticks and heal are the shared leech drain's, which
// TestDemonForgedBreastplateDrainsTheAttacker covers.
func TestDemonforkDrainsTheTargetIntoTheWearer(t *testing.T) {
	withEntryPPM(t, 12621, 16603, 3)
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(12621, 0)})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Demonfork")
	drain := character.GetSpell(core.ActionID{SpellID: 16603})
	if proc == nil || proc.Dpm == nil || drain == nil {
		t.Fatal("12621 registers no drain or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 12621, 16603)
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHSpecial, 12621, 16603)

	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	row := spelldata.MustFind(16603)
	enemy := character.CurrentTarget

	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	if got := drain.SpellMetrics[enemy.UnitIndex].Casts; got != 0 {
		t.Errorf("a missed swing cast %d drains, want none", got)
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if !drain.Dot(enemy).IsActive() {
		t.Fatal("a main-hand swing put no drain on the target")
	}

	stepTo(t, sim, sim.CurrentTime+row.FirstAura(dbcenums.A_PERIODIC_LEECH).Period())
	special := &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee, Unit: &character.Unit}
	character.OnSpellHitDealt(sim, special, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
	if got := drain.Dot(enemy).RemainingDuration(sim); got != row.Duration() {
		t.Errorf("a proc on a drained target leaves the drain %v, want the row's full %v", got, row.Duration())
	}
}

// Barovian Family Sword 14541 casts Siphon Health 18652, and the drain goes on a target above the
// wearer's level with no hit roll. Each tick casts the heal the drain links to on the wearer, for
// the amount the drain states whatever the tick dealt.
func TestBarovianFamilySwordHealsTheWearerWithEveryTick(t *testing.T) {
	sim, character := itemWearerAgainst(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(14541, 0)},
		&proto.Target{Name: "target", Level: 63})
	character.AutoAttacks.CancelAutoSwing(sim)
	row := spelldata.MustFind(18652)
	drain := row.PeriodicDamageEffect()
	proc := character.GetAura("Barovian Family Sword")
	siphon := character.GetSpell(core.ActionID{SpellID: row.ID})
	if proc == nil || proc.Dpm == nil || siphon == nil {
		t.Fatal("14541 registers no drain or no proc on a procs per minute rate")
	}
	heal := character.GetSpell(core.ActionID{SpellID: row.Triggered()[0].ID})
	if heal == nil {
		t.Fatal("14541 registers no heal for the spell its drain links to")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 14541, 18652)
	ticks := rowTickCount(row, drain)
	amount := drain.Min()
	if ticks < 2 || amount <= 0 || amount != drain.Max() {
		t.Fatalf("18652 drains %v to %v %d times, want one amount at least twice", amount, drain.Max(), ticks)
	}

	// Every main-hand hit now procs it, nothing crits, and the target takes half of each tick.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: -character.GetStat(stats.SpellCritPercent)})
	character.RemoveHealth(sim, character.MaxHealth()/2)
	enemy := character.CurrentTarget
	enemy.PseudoStats.DamageTakenMultiplier *= 0.5

	dealHit(t, sim, character, meleeSwing(&character.Unit))
	stepTo(t, sim, sim.CurrentTime+row.Duration()+time.Millisecond)
	drained := siphon.SpellMetrics[enemy.UnitIndex]
	if drained.Ticks != ticks || drained.TotalDamage <= 0 || drained.TotalDamage > float64(ticks)*amount/2 {
		t.Fatalf("one proc drained %v over %d ticks, want %d ticks of at most half the row's %v", drained.TotalDamage, drained.Ticks, ticks, amount)
	}
	healed := heal.SpellMetrics[character.UnitIndex]
	if healed.Casts != ticks || healed.Crits != 0 || healed.TotalHealing != float64(ticks)*amount {
		t.Errorf("the drain healed the wearer %v over %d heals, %d of them crits, want %d heals of the row's %v with no crit",
			healed.TotalHealing, healed.Casts, healed.Crits, ticks, amount)
	}

	// The sim rolls the heal's crit on the wearer's spell crit.
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: 100})
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	stepTo(t, sim, sim.CurrentTime+row.Duration()+time.Millisecond)
	healed = heal.SpellMetrics[character.UnitIndex]
	if healed.Casts != 2*ticks || healed.Crits != ticks || healed.TotalHealing <= 2*float64(ticks)*amount {
		t.Errorf("with every spell a crit the second drain brought the heals to %d, %d of them crits, for %v, want %d more that all crit for more than the row's %v each",
			healed.Casts, healed.Crits, healed.TotalHealing, ticks, amount)
	}

	for range 200 {
		siphon.Cast(sim, enemy)
	}
	if cast := siphon.SpellMetrics[enemy.UnitIndex]; cast.Misses != 0 || cast.Hits != cast.Casts {
		t.Errorf("%d of %d drains missed a target above the wearer's level, want every one to land", cast.Misses, cast.Casts)
	}
}

// Malown's Slam 13393 puts Surge of Strength 17499 on the wearer at the procs per minute of the item's
// entry for 17500, off landed main-hand swings and specials.
func TestMalownsSlamRaisesStrengthOnMainHandHits(t *testing.T) {
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(13393, 0)})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Malown's Slam")
	surge := character.GetAuraByID(core.ActionID{SpellID: 17499})
	if proc == nil || proc.Dpm == nil || surge == nil {
		t.Fatal("13393 registers no Surge of Strength or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 13393, 17500)
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHSpecial, 13393, 17500)

	// Every main-hand hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	row := spelldata.MustFind(17499)
	amount := row.FirstAura(dbcenums.A_MOD_STAT).Min()
	before := character.GetStats()

	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeMiss})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if surge.IsActive() {
		t.Error("a missed swing put up Surge of Strength")
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if !surge.IsActive() {
		t.Fatal("a main-hand swing put up no Surge of Strength")
	}
	if got := gained(character, before, stats.Strength); amount <= 0 || !statNear(got, amount) {
		t.Errorf("Surge of Strength adds %v Strength, want the row's %v", got, amount)
	}
	if got := surge.RemainingDuration(sim); got != row.Duration() {
		t.Errorf("Surge of Strength went up for %v, want the row's %v", got, row.Duration())
	}
}

// Felstriker 12590 puts up 16551 in the instant of the swing that procs it, after that swing's own roll
// (EV-0225). The Hand of Justice swing follows by the same order.
func TestFelstrikerCoversTheExtraHitsOfTheSwingThatProcsIt(t *testing.T) {
	for _, tc := range []struct {
		name    string
		trinket int32
		buffs   *proto.RaidBuffs
		proc    string
		extra   core.ActionID
	}{
		{"Windfury Totem", 0, &proto.RaidBuffs{WindfuryTotem: true}, "Windfury Totem Trigger", core.ActionID{SpellID: 10610}},
		{"Hand of Justice", 11815, &proto.RaidBuffs{}, "Hand of Justice",
			core.ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: spelldata.MustFind(15600).EffectN(1).Trigger().ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := weaponSlots(12590, 0)
			items[proto.ItemSlot_ItemSlotTrinket1].Id = tc.trinket
			player := &proto.Player{
				Name: "Wearer", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceHuman,
				Equipment:   &proto.EquipmentSpec{Items: items},
				Consumables: &proto.ConsumesSpec{},
				Buffs:       &proto.IndividualBuffs{},
				Rotation:    &proto.APLRotation{},
			}
			core.WithSpec(player, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}})
			sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}, Buffs: tc.buffs}, &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180})
			character := sim.Raid.Parties[0].Players[0].GetCharacter()
			character.AutoAttacks.CancelAutoSwing(sim)
			target := character.CurrentTarget

			felstriker, proc := character.GetAura("Felstriker"), character.GetAura(tc.proc)
			buff := character.GetAuraByID(core.ActionID{SpellID: 16551})
			mhAuto, extra := character.AutoAttacks.MHAuto(), character.GetSpell(tc.extra)
			if felstriker == nil || felstriker.Dpm == nil || proc == nil || proc.Icd == nil || buff == nil || extra == nil {
				t.Fatalf("12590 registers no proc or no 16551, or %s registers no proc with a cooldown or no extra hit", tc.name)
			}
			if want := spelldata.MustFind(16551).Duration() + core.SpellBatchWindow; buff.Duration != want {
				t.Errorf("16551 lasts %v, want its row's duration and one spell batch window, %v", buff.Duration, want)
			}
			*felstriker.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
			if proc.Dpm != nil {
				*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
			}

			swing, extraHits := &mhAuto.SpellMetrics[target.UnitIndex], &extra.SpellMetrics[target.UnitIndex]
			procs, procSwingHits := 0, int32(0)
			for i := 0; i < 2000 && procs < 100; i++ {
				buff.Deactivate(sim)
				proc.Icd.Reset()
				hits := swing.Hits
				mhAuto.Cast(sim, target)
				if proc.Icd.IsReady(sim) {
					continue
				}
				procs++
				procSwingHits += swing.Hits - hits
				stepTo(t, sim, sim.CurrentTime+1)
			}
			if procs < 100 {
				t.Fatalf("2000 main-hand autos procced %s %d times, want 100", tc.name, procs)
			}
			if extraHits.Casts < int32(procs) || extraHits.Crits == 0 || extraHits.Misses != 0 || extraHits.Hits != 0 {
				t.Errorf("%d procs cast %d extra hits with %d crits, %d misses and %d plain hits, want an extra hit per proc, crits, and no miss or plain hit",
					procs, extraHits.Casts, extraHits.Crits, extraHits.Misses, extraHits.Hits)
			}
			if procSwingHits == 0 {
				t.Errorf("none of the %d swings that procced it landed a plain hit, want the swing that procs 16551 to roll its own table", procs)
			}
		})
	}
}

// Ragehammer 10626 procs Enrage 12686, whose spell states attack power and melee attack speed. The item
// effect entry carries only the attack power, and the speed comes from the spell.
func TestRagehammerEnrageRaisesAttackPowerAndMeleeSpeed(t *testing.T) {
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(10626, 0)})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Ragehammer")
	enrage := character.GetAuraByID(core.ActionID{SpellID: 12686})
	if proc == nil || proc.Dpm == nil || enrage == nil {
		t.Fatal("10626 registers no Enrage or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 10626, 12686)

	// Every main-hand hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	row := spelldata.MustFind(12686)
	attackPower := row.FirstAura(dbcenums.A_MOD_ATTACK_POWER).Min()
	speed := row.FirstAura(dbcenums.A_MOD_MELEE_HASTE_3).Min()
	before := character.GetStats()
	haste := character.TotalMeleeHasteMultiplier()

	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if !enrage.IsActive() {
		t.Fatal("a main-hand swing put up no Enrage")
	}
	if got := gained(character, before, stats.AttackPower); attackPower <= 0 || !statNear(got, attackPower) {
		t.Errorf("Enrage adds %v attack power, want the row's %v", got, attackPower)
	}
	if got, want := character.TotalMeleeHasteMultiplier()/haste, core.SymmetricMultiplierFromPercent(speed); speed <= 0 || !statNear(got, want) {
		t.Errorf("Enrage raises melee haste %vx, want the row's %vx", got, want)
	}

	stepTo(t, sim, sim.CurrentTime+row.Duration()+time.Millisecond)
	if enrage.IsActive() || !statNear(character.TotalMeleeHasteMultiplier(), haste) {
		t.Errorf("Enrage left melee haste at %v after its %v, want %v", character.TotalMeleeHasteMultiplier(), row.Duration(), haste)
	}
}

// Quel'Shalla, the Perfect Darkness 276786 procs 1309318 on its own hand's hits. The buff gives more attack power against
// Demons.
func TestQuelShallaRaisesAttackPowerFurtherAgainstDemons(t *testing.T) {
	row := spelldata.MustFind(1309318)
	attackPower := row.FirstAura(dbcenums.A_MOD_ATTACK_POWER).Average()
	againstDemons := row.FirstAura(dbcenums.A_MOD_MELEE_ATTACK_POWER_VERSUS).Average()
	if attackPower <= 0 || againstDemons <= 0 {
		t.Fatal("1309318 states no attack power, or none against a creature type")
	}
	for _, tc := range []struct {
		mobType proto.MobType
		want    stats.Stats
	}{
		{proto.MobType_MobTypeDemon, stats.Stats{stats.AttackPower: againstDemons}},
		{proto.MobType_MobTypeUndead, stats.Stats{}},
	} {
		sim, character := itemWearerFacing(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(810, 276786)}, tc.mobType)
		character.AutoAttacks.CancelAutoSwing(sim)
		proc := character.GetAura("Quel'Shalla, the Perfect Darkness")
		buff := character.GetAuraByID(core.ActionID{SpellID: 1309318})
		if proc == nil || proc.Dpm == nil || buff == nil {
			t.Fatal("276786 registers no buff or no proc on a procs per minute rate")
		}
		expectWeaponRate(t, sim, proc, core.ProcMaskMeleeOHAuto, 276786, 1309318)
		if got := proc.Dpm.Chance(core.ProcMaskMeleeMHAuto, sim); got != 0 {
			t.Errorf("a main-hand swing rolls the off hand's weapon at %v, want no roll", got)
		}

		*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeOH)
		before := character.GetStats()
		dealHit(t, sim, character, &core.Spell{ProcMask: core.ProcMaskMeleeOHAuto, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit})
		if !buff.IsActive() || buff.Duration != row.Duration() {
			t.Fatalf("an off-hand swing left the buff up %v for %v, want it up for the spell's %v", buff.IsActive(), buff.Duration, row.Duration())
		}
		if got := gained(character, before, stats.AttackPower); !statNear(got, attackPower) {
			t.Errorf("the buff adds %v attack power, want the spell's %v", got, attackPower)
		}
		if got := bonusAgainstTarget(character); got != tc.want {
			t.Errorf("against %v the buff adds %v more, want %v", tc.mobType, got, tc.want)
		}
	}
}

// Hand of Edward the Odd 2243 procs Focus 18803. Focus makes the next spell with a cast time instant,
// on its whole global cooldown. An instant leaves it up.
func TestHandOfEdwardTheOddMakesTheNextCastInstant(t *testing.T) {
	if core.GetItemByID(2243) == nil {
		t.Skip("item 2243 is not in the live game files; this runs again once they hold it")
	}
	withEntryPPM(t, 2243, 18803, 1)
	sim, character := weaponWearer(t, proto.Class_ClassShaman, 2243, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	enemy := sim.Encounter.ActiveTargetUnits[0]

	proc := character.GetAura("Hand of Edward the Odd")
	if proc == nil || proc.Dpm == nil {
		t.Fatal("2243 registers no Focus proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 2243, 18803)

	duration := spelldata.MustFind(18803).Duration()
	focus := character.GetAura("Hand of Edward the Odd Focus")
	if focus == nil || focus.Duration != duration {
		t.Fatalf("2243 registers Focus as %v, want an aura of the row's %v", focus, duration)
	}
	castTime := character.GetSpell(core.ActionID{SpellID: castTimeSpellID})
	instant := character.GetSpell(core.ActionID{SpellID: instantSpellID})

	focus.Activate(sim)
	instant.Cast(sim, enemy)
	if !focus.IsActive() {
		t.Error("an instant spent Focus, want it kept")
	}

	stepTo(t, sim, character.GCD.ReadyAt())
	start := sim.CurrentTime
	castTime.Cast(sim, enemy)
	if got := castTime.SpellMetrics[enemy.UnitIndex].Casts; got != 1 {
		t.Errorf("the cast under Focus completed %d times at once, want once", got)
	}
	if focus.IsActive() {
		t.Error("the cast left Focus up, want it spent")
	}
	if got := character.GCD.ReadyAt() - start; got != core.GCDDefault {
		t.Errorf("the instant cast spent a %v global cooldown, want %v", got, core.GCDDefault)
	}

	stepTo(t, sim, character.GCD.ReadyAt())
	castTime.Cast(sim, enemy)
	if got, want := character.Hardcast.Expires-sim.CurrentTime, castTime.DefaultCast.CastTime; got != want {
		t.Errorf("the next cast after Focus is spent takes %v, want its %v", got, want)
	}

	stepTo(t, sim, character.Hardcast.Expires+time.Millisecond)
	focus.Activate(sim)
	stepTo(t, sim, sim.CurrentTime+duration+time.Millisecond)
	if focus.IsActive() {
		t.Errorf("Focus is still up after the row's %v unspent", duration)
	}
}

// The shortest cast time Blade of Eternal Darkness 17780, Moonshadow Stave 22458 and Kindling Stave
// 11750 price their chance on (EV-0025, EV-0115, EV-0219).
const castTimeFloor = 1500 * time.Millisecond

// The chance a trigger priced on cast time rolls on a hit whose cast took castTime. Highborne Research
// Tablet 260205 prices its spell hits this way too (EV-0131).
func castTimeChance(t *testing.T, rowID int32, castTime time.Duration) float64 {
	t.Helper()
	ppm := float64(spelldata.MustFind(rowID).RPPM)
	if ppm <= 0 {
		t.Fatalf("%d states no procs per minute, nothing to check", rowID)
	}
	return ppm * max(castTime, castTimeFloor).Seconds() / 60
}

// The caster stand-in wielding Blade of Eternal Darkness 17780 against the given enemies, with no auto
// attacks, and the spell its proc casts.
func boedWearer(t *testing.T, targets int) (*core.Simulation, *core.Character, *core.Spell) {
	t.Helper()
	sim, character := weaponWearerFor(t, proto.Class_ClassShaman, 17780, targets, 7200)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Blade of Eternal Darkness")
	shadows := character.GetSpell(core.ActionID{SpellID: 27860})
	if proc == nil || proc.Dpm != nil || shadows == nil {
		t.Fatal("17780 registers no 27860, or no proc that rolls its own chance")
	}
	return sim, character, shadows
}

// How many times the proc has cast its spell, at any enemy.
func procCasts(sim *core.Simulation, spell *core.Spell) int32 {
	var casts int32
	for _, enemy := range sim.Encounter.ActiveTargetUnits {
		casts += spell.SpellMetrics[enemy.UnitIndex].Casts
	}
	return casts
}

// One landing of a spell cast in castTime on every enemy at once, as an area spell's. Each result is
// dealt at the cast, and the hits land once the next cast, an instant, has started.
func landCastHits(t *testing.T, sim *core.Simulation, character *core.Character, spell *core.Spell, castTime time.Duration, rowID int32) {
	t.Helper()
	enemies := sim.Encounter.ActiveTargetUnits
	results := make([]*core.SpellResult, len(enemies))
	spell.CurCast.CastTime = castTime
	for i, enemy := range enemies {
		results[i] = &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100}
		character.OnCastResult(sim, spell, results[i])
	}
	spell.CurCast.CastTime = 0
	for _, result := range results {
		character.OnSpellHitDealt(sim, spell, result)
	}
	stepTo(t, sim, sim.CurrentTime+spelldata.MustFind(rowID).ICD())
}

// Lands 6000 hits of an instant cast and 6000 of a cast twice castTimeFloor long and checks the procs
// counted against castTimeChance for the spell.
func checkCastTimeRate(t *testing.T, sim *core.Simulation, character *core.Character, rowID int32, procs func() int32) {
	t.Helper()
	spell := fireSpell(&character.Unit)
	const landings = 6000
	for _, castTime := range []time.Duration{0, 2 * castTimeFloor} {
		before := procs()
		for range landings {
			landCastHits(t, sim, character, spell, castTime, rowID)
		}
		want := castTimeChance(t, rowID, castTime)
		mean, deviation := want*landings, math.Sqrt(want*(1-want)*landings)
		if got := float64(procs() - before); math.Abs(got-mean) > 4*deviation {
			t.Errorf("%d hits of a %v cast procced it %v times, want about %.0f", landings, castTime, got, mean)
		}
	}
}

// Blade of Eternal Darkness 17780 rolls each landed spell hit at 21978's procs per minute on the cast
// time of the hit's cast. A missile keeps the time of the cast that launched it after the next cast
// has started.
func TestBladeOfEternalDarknessPricesEachHitOnItsCastTime(t *testing.T) {
	sim, character, shadows := boedWearer(t, 1)
	checkCastTimeRate(t, sim, character, 21978, func() int32 { return procCasts(sim, shadows) })
}

// A long cast made instant, as Presence of Mind makes one, rolls Blade of Eternal Darkness 17780 on the
// floor's chance, and the same cast as a hardcast on its own time.
func TestBladeOfEternalDarknessPricesAnInstantLongCastOnTheFloor(t *testing.T) {
	sim, character, shadows := boedWearer(t, 1)
	enemy := sim.Encounter.ActiveTargetUnits[0]
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	castTime := character.GetSpell(core.ActionID{SpellID: castTimeSpellID})
	// Long enough that a hardcast procs on every hit.
	castTime.DefaultCast.CastTime = time.Minute
	if castTimeChance(t, 21978, castTime.DefaultCast.CastTime) < 1 {
		t.Fatalf("a %v cast rolls %v, want a certain proc", castTime.DefaultCast.CastTime, castTimeChance(t, 21978, castTime.DefaultCast.CastTime))
	}

	castTime.Cast(sim, enemy)
	stepTo(t, sim, character.Hardcast.Expires+time.Millisecond)
	if got := procCasts(sim, shadows); got != 1 {
		t.Errorf("a hardcast hit procced it %d times, want once", got)
	}

	instant := character.AddDynamicMod(core.SpellModConfig{Kind: core.SpellMod_CastTime_Pct, FloatValue: -1})
	instant.Activate()
	const casts = 300
	for range casts {
		stepTo(t, sim, max(character.GCD.ReadyAt(), sim.CurrentTime+spelldata.MustFind(21978).ICD()))
		castTime.Cast(sim, enemy)
	}
	want := castTimeChance(t, 21978, 0)
	mean, deviation := want*casts, math.Sqrt(want*(1-want)*casts)
	if got := float64(procCasts(sim, shadows) - 1); math.Abs(got-mean) > 4*deviation {
		t.Errorf("%d instant hits of the long cast procced it %v times, want about %.0f", casts, got, mean)
	}
}

// Each enemy an area spell lands on rolls Blade of Eternal Darkness 17780, and the spell's cooldown lets
// one landing proc it once.
func TestBladeOfEternalDarknessRollsEachEnemyOfALandingOnce(t *testing.T) {
	const enemies = 5
	sim, character, shadows := boedWearer(t, enemies)
	spell := fireSpell(&character.Unit)

	const certain = 50
	for range certain {
		landCastHits(t, sim, character, spell, time.Hour, 21978)
	}
	if got := procCasts(sim, shadows); got != certain {
		t.Errorf("%d landings on %d enemies at a certain chance procced it %d times, want once a landing", certain, enemies, got)
	}

	const landings = 3000
	for range landings {
		landCastHits(t, sim, character, spell, 0, 21978)
	}
	want := 1 - math.Pow(1-castTimeChance(t, 21978, 0), enemies)
	mean, deviation := want*landings, math.Sqrt(want*(1-want)*landings)
	if got := float64(procCasts(sim, shadows) - certain); math.Abs(got-mean) > 4*deviation {
		t.Errorf("%d landings on %d enemies procced it %v times, want about %.0f", landings, enemies, got, mean)
	}
}

// Engulfing Shadows, the spell Blade of Eternal Darkness 17780 casts, takes no Spell Piercing bonus
// beyond a target's Shadow resistance, and no partial resist on a landed hit.
func TestEngulfingShadowsTakesNoSpellPiercingBonus(t *testing.T) {
	sim, character, shadows := boedWearer(t, 1)
	target := sim.Encounter.ActiveTargetUnits[0]
	metrics := &shadows.SpellMetrics[target.UnitIndex]
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellPiercing: 100})

	const casts = 1000
	castAll := func() (landed, missed int32) {
		hits, misses := metrics.Hits+metrics.Crits, metrics.Misses
		for range casts {
			shadows.Cast(sim, target)
			stepTo(t, sim, sim.CurrentTime+time.Second)
		}
		return metrics.Hits + metrics.Crits - hits, metrics.Misses - misses
	}

	landedBare, missedBare := castAll()
	if landedBare == 0 {
		t.Fatal("no Engulfing Shadows landed")
	}
	if pierced := metrics.PiercedHits + metrics.PiercedCrits; pierced != 0 {
		t.Errorf("%d of %d Engulfing Shadows took a Spell Piercing bonus, want none", pierced, landedBare)
	}

	target.AddStatsDynamic(sim, stats.Stats{stats.ShadowResistance: 300})
	landed, missed := castAll()
	if missed <= missedBare+casts/10 {
		t.Errorf("Shadow resistance above the piercing resisted %d of %d Engulfing Shadows whole, against %d misses with none", missed, casts, missedBare)
	}
	if resisted := metrics.ResistedHits + metrics.ResistedCrits; resisted != 0 {
		t.Errorf("%d of %d landed Engulfing Shadows took a partial resist, want none", resisted, landed)
	}
}

// A landed harmful spell rolls Blade of Eternal Darkness 17780 whether or not it deals damage. Each
// test event is dealt at an hour-long cast, a chance that cannot fail, as core deals a cast's result
// before its hit.
func TestBladeOfEternalDarknessRollsLandedHarmfulSpellsOnly(t *testing.T) {
	for _, event := range []struct {
		name string
		want int32
		deal func(*core.Simulation, *core.Character, *core.Spell, *core.SpellResult)
	}{
		{"spell landing that deals no damage", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"magic spell with no proc mask", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"damage over time tick", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			result.Damage = 100
			character.OnPeriodicDamageDealt(sim, spell, result)
		}},
		{"wand shot", 0, func(sim *core.Simulation, character *core.Character, _ *core.Spell, result *core.SpellResult) {
			shot := rangedShot(&character.Unit)
			shot.DefenseType = core.DefenseTypeMagic
			shot.CurCast.CastTime = time.Hour
			character.OnCastResult(sim, shot, result)
			character.OnSpellHitDealt(sim, shot, result)
		}},
		{"miss", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			result.Outcome = core.OutcomeMiss
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"melee ability with no proc mask", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			spell.DefenseType = core.DefenseTypeMelee
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"Physical taunt with no proc mask", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			spell.SpellSchool = core.SpellSchoolPhysical
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"spell fired as a proc with no proc mask", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			spell.Flags |= core.SpellFlagPassiveSpell
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"spell an item casts with no proc mask", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			spell.ActionID = core.ActionID{ItemID: 10646}
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"landing on the wearer", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			result.Target = &character.Unit
			character.OnSpellHitDealt(sim, spell, result)
		}},
	} {
		t.Run(event.name, func(t *testing.T) {
			sim, character, shadows := boedWearer(t, 1)
			spell := fireSpell(&character.Unit)
			result := &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit}
			spell.CurCast.CastTime = time.Hour
			character.OnCastResult(sim, spell, result)
			event.deal(sim, character, spell, result)
			if got := procCasts(sim, shadows); got != event.want {
				t.Errorf("a %s procced it %d times, want %d", event.name, got, event.want)
			}
		})
	}
}

// An untalented Troll priest wielding Blade of Eternal Darkness 17780, its spells free and certain to
// land, and the spell the proc casts.
func boedPriest(t *testing.T) (*core.Simulation, *priest.Priest, *core.Spell) {
	t.Helper()
	sim, wearer := priestWielding(t, 17780, &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{
		Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}})
	shadows := wearer.GetSpell(core.ActionID{SpellID: 27860})
	if shadows == nil {
		t.Fatal("17780 registers no 27860")
	}
	return sim, wearer, shadows
}

// An untalented Troll priest of the spec wielding the item in the main hand, its spells free and certain to land,
// who never swings.
func priestWielding(t *testing.T, itemID int32, spec any) (*core.Simulation, *priest.Priest) {
	t.Helper()
	return priestInParty(t, equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: itemID}), "", spec)
}

// The same priest in the given equipment and talents, with the allies in the party.
func priestInParty(t *testing.T, equipment *proto.EquipmentSpec, talents string, spec any, allies ...*proto.Player) (*core.Simulation, *priest.Priest) {
	t.Helper()
	player := &proto.Player{
		Name: "Priest", Class: proto.Class_ClassPriest, Race: proto.Race_RaceTroll,
		Equipment:     equipment,
		Consumables:   &proto.ConsumesSpec{},
		Buffs:         &proto.IndividualBuffs{},
		Rotation:      &proto.APLRotation{},
		TalentsString: talents,
	}
	core.WithSpec(player, spec)
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{Players: append([]*proto.Player{player}, allies...), Buffs: &proto.PartyBuffs{}}}}, &proto.Encounter{Duration: 7200, Targets: []*proto.Target{{Name: "target", Level: 60}}})
	wearer := sim.Raid.Parties[0].Players[0].(priest.PriestAgent).GetPriest()
	wearer.AutoAttacks.CancelAutoSwing(sim)
	wearer.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	wearer.AddDynamicMod(core.SpellModConfig{Kind: core.SpellMod_PowerCost_Pct, FloatValue: -1}).Activate()
	return sim, wearer
}

// Hex of Weakness 9035, Shadow Word: Pain 589 and Holy Fire 14914 each roll Blade of Eternal Darkness
// 17780 once a landing at the chance of their cast time. The ticks never roll it.
func TestBladeOfEternalDarknessRollsEachLandingOfAHexOrDamageOverTimeOnce(t *testing.T) {
	for _, id := range []int32{9035, 589, 14914} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			sim, wearer, shadows := boedPriest(t)
			enemy := sim.Encounter.ActiveTargetUnits[0]
			spell := wearer.GetSpell(core.ActionID{SpellID: id})
			if spell == nil {
				t.Fatalf("the priest registers no %d", id)
			}

			const casts = 1500
			for range casts {
				stepTo(t, sim, max(wearer.GCD.ReadyAt(), wearer.Hardcast.Expires+time.Millisecond, sim.CurrentTime+spelldata.MustFind(21978).ICD()))
				spell.Cast(sim, enemy)
			}
			stepTo(t, sim, wearer.Hardcast.Expires+time.Millisecond)
			if got := spell.SpellMetrics[enemy.UnitIndex].Casts; got != casts {
				t.Fatalf("%d casts completed, want %d", got, casts)
			}
			want := castTimeChance(t, 21978, spell.DefaultCast.CastTime)
			mean, deviation := want*casts, math.Sqrt(want*(1-want)*casts)
			if got := float64(procCasts(sim, shadows)); math.Abs(got-mean) > 4*deviation {
				t.Errorf("%d landings of a %v cast procced it %v times, want about %.0f", casts, spell.DefaultCast.CastTime, got, mean)
			}
		})
	}
}

// Each Blade of Eternal Darkness 17780 proc restores 27860's mana to the wearer.
func TestBladeOfEternalDarknessRestoresManaWithEachProc(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotMainHand, 17780)
	want := spelldata.MustFind(27860).EnergizeEffect().Average()
	if want <= 0 {
		t.Fatal("27860 restores no mana, nothing to check")
	}
	character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{SpellID: instantSpellID}))

	const procs = 3
	for range procs {
		landCastHits(t, sim, character, fireSpell(&character.Unit), time.Hour, 21978)
	}
	var gain float64
	var events int32
	for _, r := range character.Metrics.ToProto().Resources {
		if r.Id.GetSpellId() == 27860 {
			gain, events = r.Gain, r.Events
		}
	}
	if events != procs || math.Abs(gain-procs*want) > 1e-6 {
		t.Errorf("%d procs restored %v mana over %d gains, want %v each", procs, gain, events, want)
	}
}

// Moonshadow Stave 22458 rolls 1300435 on each landed harmful spell at 1300435's procs per minute on the
// cast time of that spell's cast. Each proc casts Shadow 1300437 or Arcane 1300438, one in two each.
func TestMoonshadowStaveRollsLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	const hurricaneTick, flamestrikeTick = 1278759, 1279990
	if !spelldata.MustFind(hurricaneTick).IsAProc() || spelldata.MustFind(flamestrikeTick).IsAProc() {
		t.Fatalf("want %d's row a proc and %d's not one", hurricaneTick, flamestrikeTick)
	}
	wearer := func(t *testing.T) (*core.Simulation, *core.Character, [2]*core.Spell) {
		t.Helper()
		sim, character := weaponWearerFor(t, proto.Class_ClassDruid, 22458, 1, 7200)
		character.AutoAttacks.CancelAutoSwing(sim)
		proc := character.GetAura("Moonshadow Stave")
		bolts := [2]*core.Spell{character.GetSpell(core.ActionID{SpellID: 1300437}), character.GetSpell(core.ActionID{SpellID: 1300438})}
		if proc == nil || proc.Dpm != nil || bolts[0] == nil || bolts[1] == nil {
			t.Fatal("22458 registers no 1300437 or 1300438, or no proc that rolls its own chance")
		}
		return sim, character, bolts
	}
	procs := func(sim *core.Simulation, bolts [2]*core.Spell) int32 {
		return procCasts(sim, bolts[0]) + procCasts(sim, bolts[1])
	}

	t.Run("cast time", func(t *testing.T) {
		sim, character, bolts := wearer(t)
		checkCastTimeRate(t, sim, character, 1300435, func() int32 { return procs(sim, bolts) })
	})

	// An area channel's cast prices its landing on each enemy on 1 s (EV-0115).
	t.Run("area channel's cast landing", func(t *testing.T) {
		sim, character, bolts := wearer(t)
		spell := fireSpell(&character.Unit)
		spell.Flags |= core.SpellFlagAreaCastLanding
		const landings = 6000
		for range landings {
			landCastHits(t, sim, character, spell, 0, 1300435)
		}
		want := float64(spelldata.MustFind(1300435).RPPM) * time.Second.Minutes()
		mean, deviation := want*landings, math.Sqrt(want*(1-want)*landings)
		if got := float64(procs(sim, bolts)); math.Abs(got-mean) > 4*deviation {
			t.Errorf("%d landings of an area channel's cast procced it %v times, want about %.0f", landings, got, mean)
		}
	})

	t.Run("school", func(t *testing.T) {
		sim, character, bolts := wearer(t)
		const certain = 400
		for range certain {
			landCastHits(t, sim, character, fireSpell(&character.Unit), time.Hour, 1300435)
		}
		shadow, arcane := procCasts(sim, bolts[0]), procCasts(sim, bolts[1])
		if shadow+arcane != certain || math.Abs(float64(shadow)-certain/2) > 4*math.Sqrt(certain/4) {
			t.Errorf("%d certain procs cast 1300437 %d times and 1300438 %d times, want about half each", certain, shadow, arcane)
		}
	})

	// Each result is dealt at an hour-long cast, a chance that cannot fail, as core deals a cast's result
	// before its hit.
	for _, event := range []struct {
		name string
		want int32
		deal func(*core.Simulation, *core.Character, *core.Spell, *core.SpellResult)
	}{
		{"debuff application that deals no damage", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"magic spell with no proc mask", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.ProcMask = core.ProcMaskEmpty
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"miss", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			result.Outcome = core.OutcomeMiss
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"damage over time tick", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			result.Damage = 100
			character.OnPeriodicDamageDealt(sim, spell, result)
		}},
		{"spell fired as a proc whose row is one", 0, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.Flags |= core.SpellFlagPassiveSpell | core.SpellFlagProc
			spell.ActionID = core.ActionID{SpellID: hurricaneTick}
			character.OnSpellHitDealt(sim, spell, result)
		}},
		{"spell fired as a proc whose row is not one", 1, func(sim *core.Simulation, character *core.Character, spell *core.Spell, result *core.SpellResult) {
			spell.Flags |= core.SpellFlagPassiveSpell
			spell.ActionID = core.ActionID{SpellID: flamestrikeTick}
			character.OnSpellHitDealt(sim, spell, result)
		}},
	} {
		t.Run(event.name, func(t *testing.T) {
			sim, character, bolts := wearer(t)
			spell := fireSpell(&character.Unit)
			result := &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit}
			spell.CurCast.CastTime = time.Hour
			character.OnCastResult(sim, spell, result)
			event.deal(sim, character, spell, result)
			if got := procs(sim, bolts); got != event.want {
				t.Errorf("a %s procced it %d times, want %d", event.name, got, event.want)
			}
		})
	}
}

// Kindling Stave 11750 rolls 1300781 on each landed harmful spell at 1300781's procs per minute, priced
// on the cast time of the landing spell's cast, whether or not the spell has a defense type. Each proc
// casts 1300782 at the enemy hit.
func TestKindlingStaveRollsLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	const hurricaneTick, flamestrikeTick, flamestrikeCast = 1278759, 1279990, 10216
	if !spelldata.MustFind(flamestrikeCast).IsAProc() {
		t.Fatalf("want %d's row a proc", flamestrikeCast)
	}
	firedAsAProc := func(id core.ActionID, rowIsAProc bool) func(*core.Spell) {
		return func(spell *core.Spell) {
			spell.Flags |= core.SpellFlagPassiveSpell
			if rowIsAProc {
				spell.Flags |= core.SpellFlagProc
			}
			spell.ActionID = id
		}
	}
	wearer := func(t *testing.T) (*core.Simulation, *core.Character, *core.Spell) {
		t.Helper()
		sim, character := weaponWearerFor(t, proto.Class_ClassDruid, 11750, 1, 7200)
		character.AutoAttacks.CancelAutoSwing(sim)
		proc := character.GetAura("Kindling Stave")
		fire := character.GetSpell(core.ActionID{SpellID: 1300782})
		if proc == nil || proc.Dpm != nil || fire == nil {
			t.Fatal("11750 registers no 1300782, or no proc that rolls its own chance")
		}
		return sim, character, fire
	}

	t.Run("cast time", func(t *testing.T) {
		sim, character, fire := wearer(t)
		checkCastTimeRate(t, sim, character, 1300781, func() int32 { return procCasts(sim, fire) })
	})

	// Each hit is dealt at an hour-long cast, a chance that cannot fail.
	for _, event := range []struct {
		name    string
		prepare func(*core.Spell)
		want    int32
	}{
		{"spell", func(*core.Spell) {}, 1},
		{"magic spell with no proc mask", func(spell *core.Spell) { spell.ProcMask = core.ProcMaskEmpty }, 1},
		{"Physical spell with no proc mask", func(spell *core.Spell) {
			spell.ProcMask = core.ProcMaskEmpty
			spell.SpellSchool = core.SpellSchoolPhysical
		}, 0},
		{"spell fired as a proc whose row is one", firedAsAProc(core.ActionID{SpellID: hurricaneTick}, true), 0},
		{"spell fired as a proc whose row is not one", firedAsAProc(core.ActionID{SpellID: flamestrikeTick}, false), 1},
		{"Flamestrike pulse under its cast's id", firedAsAProc(core.ActionID{SpellID: flamestrikeCast, Tag: 1}, false), 1},
		{"spell whose row states no defense type", func(spell *core.Spell) { spell.DefenseType = core.DefenseTypeNone }, 1},
	} {
		t.Run(event.name, func(t *testing.T) {
			sim, character, fire := wearer(t)
			spell := fireSpell(&character.Unit)
			event.prepare(spell)
			target := character.CurrentTarget
			result := &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100}
			spell.CurCast.CastTime = time.Hour
			character.OnCastResult(sim, spell, result)
			character.OnSpellHitDealt(sim, spell, result)
			if got := fire.SpellMetrics[target.UnitIndex].Casts; got != event.want {
				t.Errorf("a %s cast 1300782 at the enemy hit %d times, want %d", event.name, got, event.want)
			}
		})
	}
}

// Lord Sakrasis' Scepter 5028 rolls 1326019's rate on each landed harmful spell's cast time, and never on a
// white swing.
func TestLordSakrasisScepterRollsLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	sim, character := weaponWearerFor(t, proto.Class_ClassDruid, 5028, 1, 7200)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Lord Sakrasis' Scepter")
	smite := character.GetSpell(core.ActionID{SpellID: 1312330})
	if proc == nil || proc.Dpm != nil || smite == nil {
		t.Fatal("5028 registers no 1312330, or no proc that rolls its own chance")
	}
	checkCastTimeRate(t, sim, character, 1326019, func() int32 { return procCasts(sim, smite) })

	before := procCasts(sim, smite)
	swing := meleeSwing(&character.Unit)
	swing.CurCast.CastTime = time.Hour
	for range 100 {
		dealHit(t, sim, character, swing)
	}
	if got := procCasts(sim, smite) - before; got != 0 {
		t.Errorf("100 white swings cast 1312330 %d times, want none", got)
	}
}

// Kindling Stave 11750's 1300782 deals its spell's factor at its second effect times as much to a Plant,
// and the wearer's stats sheet lists the factor against Plants.
func TestKindlingStaveDealsItsFactorToPlants(t *testing.T) {
	factor := spelldata.MustFind(1300782).EffectAtIndex(1).BaseValue()
	if factor <= 1 {
		t.Fatalf("1300782 states a factor of %v, want one above 1 to tell the targets apart", factor)
	}
	deal := func(family proto.CreatureFamily) (float64, []*proto.VersusEffect) {
		sim, character := weaponWearer(t, proto.Class_ClassDruid, 11750, 1)
		character.AutoAttacks.CancelAutoSwing(sim)
		target := sim.Encounter.ActiveTargetUnits[0]
		target.CreatureFamily = family
		fire := character.GetSpell(core.ActionID{SpellID: 1300782})
		if fire == nil {
			t.Fatal("11750 registers no 1300782")
		}
		for range 20 {
			fire.Cast(sim, target)
		}
		playerStats := &proto.PlayerStats{}
		character.FillPlayerStats(playerStats)
		return fire.SpellMetrics[target.UnitIndex].TotalDamage, playerStats.VersusEffects
	}

	plant, sheet := deal(proto.CreatureFamily_CreatureFamilyPlant)
	other, _ := deal(proto.CreatureFamily_CreatureFamilyUnknown)
	if other <= 0 {
		t.Fatalf("1300782 dealt %v to a target of no family, want some damage", other)
	}
	if !core.WithinToleranceFloat64(plant, factor*other, 1e-6) {
		t.Errorf("1300782 dealt %v to a Plant, want %v times the %v it dealt to a target of no family", plant, factor, other)
	}
	if len(sheet) != 1 || sheet[0].ItemId != 11750 || sheet[0].Multiplier != factor ||
		!slices.Equal(sheet[0].CreatureFamilies, []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilyPlant}) {
		t.Errorf("the stats sheet lists %v, want 11750's factor of %v against Plants", sheet, factor)
	}
}

// Soulrip Staff 278229 rolls 1307315 on each landed harmful spell at 1307315's procs per minute, priced on
// the cast time of the landing spell's cast. Each proc casts 1307288 at the enemy hit.
func TestSoulripStaffRollsLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	sim, character := weaponWearerFor(t, proto.Class_ClassDruid, 278229, 1, 14400)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Soulrip Staff")
	soulrip := character.GetSpell(core.ActionID{SpellID: 1307288})
	if proc == nil || proc.Dpm != nil || soulrip == nil {
		t.Fatal("278229 registers no 1307288, or no proc that rolls its own chance")
	}
	checkCastTimeRate(t, sim, character, 1307315, func() int32 { return procCasts(sim, soulrip) })
}

// Soulrip Staff 278229's 1307288 deals its spell's factor at its second effect times as much to an
// Undead, and the wearer's stats sheet lists the factor against the Undead.
func TestSoulripStaffDealsItsFactorToUndead(t *testing.T) {
	factor := spelldata.MustFind(1307288).EffectAtIndex(1).BaseValue()
	if factor <= 1 {
		t.Fatalf("1307288 states a factor of %v, want one above 1 to tell the targets apart", factor)
	}
	deal := func(mobType proto.MobType) (float64, []*proto.VersusEffect) {
		sim, character := weaponWearer(t, proto.Class_ClassDruid, 278229, 1)
		character.AutoAttacks.CancelAutoSwing(sim)
		target := sim.Encounter.ActiveTargetUnits[0]
		target.MobType = mobType
		soulrip := character.GetSpell(core.ActionID{SpellID: 1307288})
		if soulrip == nil {
			t.Fatal("278229 registers no 1307288")
		}
		for range 20 {
			soulrip.Cast(sim, target)
		}
		stepTo(t, sim, sim.CurrentTime+soulrip.TravelTime()+core.SpellBatchWindow)
		playerStats := &proto.PlayerStats{}
		character.FillPlayerStats(playerStats)
		return soulrip.SpellMetrics[target.UnitIndex].TotalDamage, playerStats.VersusEffects
	}

	undead, sheet := deal(proto.MobType_MobTypeUndead)
	other, _ := deal(proto.MobType_MobTypeUnknown)
	if other <= 0 {
		t.Fatalf("1307288 dealt %v to a target of no mob type, want some damage", other)
	}
	if !core.WithinToleranceFloat64(undead, factor*other, 1e-6) {
		t.Errorf("1307288 dealt %v to an Undead, want %v times the %v it dealt to a target of no mob type", undead, factor, other)
	}
	if len(sheet) != 1 || sheet[0].ItemId != 278229 || sheet[0].Multiplier != factor ||
		!slices.Equal(sheet[0].MobTypes, []proto.MobType{proto.MobType_MobTypeUndead}) {
		t.Errorf("the stats sheet lists %v, want 278229's factor of %v against the Undead", sheet, factor)
	}
}

// Riftbite 278665's 1309191 deals its second effect's factor times as much to a target in the middle of a
// hardcast, and its plain damage to a target that is not casting.
func TestRiftbiteDealsItsFactorToACastingTarget(t *testing.T) {
	factor := spelldata.MustFind(1309191).EffectAtIndex(1).BaseValue()
	if factor <= 1 {
		t.Fatalf("1309191 states a factor of %v, want one above 1 to tell the targets apart", factor)
	}
	deal := func(casting bool) float64 {
		sim, character := weaponWearer(t, proto.Class_ClassWarrior, 278665, 1)
		character.AutoAttacks.CancelAutoSwing(sim)
		target := sim.Encounter.ActiveTargetUnits[0]
		if casting {
			target.Hardcast.Expires = sim.CurrentTime + time.Minute
		}
		riftbite := character.GetSpell(core.ActionID{SpellID: 1309191})
		if riftbite == nil {
			t.Fatal("278665 registers no 1309191")
		}
		for range 20 {
			riftbite.Cast(sim, target)
		}
		return riftbite.SpellMetrics[target.UnitIndex].TotalDamage
	}

	casting, idle := deal(true), deal(false)
	if idle <= 0 {
		t.Fatalf("1309191 dealt %v to a target that is not casting, want some damage", idle)
	}
	if !core.WithinToleranceFloat64(casting, factor*idle, 1e-6) {
		t.Errorf("1309191 dealt %v to a casting target, want %v times the %v it dealt to one that is not casting",
			casting, factor, idle)
	}
}

// Each Soulrip Staff 278229 bolt that lands on a Paladin-class target gives the wearer 1307288's drain in
// mana, and one that lands on a Warrior-class target gives nothing.
func TestSoulripStaffDrainsManaFromPaladinClassTargets(t *testing.T) {
	drain := spelldata.MustFind(1307288).FindEffect(dbcenums.E_POWER_DRAIN, 0, 0).Average()
	if drain <= 0 {
		t.Fatal("1307288 drains no mana, nothing to check")
	}
	gained := func(class proto.Class) (float64, int32) {
		sim, character := itemWearerAgainst(t, proto.Class_ClassPaladin, equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 278229}),
			&proto.Target{Name: "target", Level: 60, UnitClass: class})
		character.AutoAttacks.CancelAutoSwing(sim)
		target := sim.Encounter.ActiveTargetUnits[0]
		soulrip := character.GetSpell(core.ActionID{SpellID: 1307288})
		if soulrip == nil {
			t.Fatal("278229 registers no 1307288")
		}
		character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}))
		for range 20 {
			soulrip.Cast(sim, target)
		}
		stepTo(t, sim, sim.CurrentTime+soulrip.TravelTime()+core.SpellBatchWindow)
		metrics := soulrip.SpellMetrics[target.UnitIndex]
		return character.CurrentMana(), metrics.Hits + metrics.Crits
	}

	paladin, landed := gained(proto.Class_ClassPaladin)
	if landed == 0 {
		t.Fatal("no 1307288 landed on the Paladin-class target")
	}
	if !core.WithinToleranceFloat64(paladin, drain*float64(landed), 1e-6) {
		t.Errorf("the wearer gained %v mana from %v bolts on a Paladin-class target, want %v each", paladin, landed, drain)
	}
	if warrior, _ := gained(proto.Class_ClassWarrior); warrior != 0 {
		t.Errorf("the wearer gained %v mana from bolts on a Warrior-class target, want none", warrior)
	}
}

// Energetic Rod 18321 rolls 1302190 on each landed harmful spell at 1302190's procs per minute, priced on
// the cast time of the landing spell's cast, a landing that deals no damage included. Each proc restores
// 1302191's mana to the wearer.
func TestEnergeticRodRestoresManaOnLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	mana := spelldata.MustFind(1302191).EffectN(1).BaseValue()
	if mana <= 0 {
		t.Fatal("1302191 restores no mana, nothing to check")
	}
	sim, character := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotMainHand, 18321)
	if proc := character.GetAura("Energetic Rod"); proc == nil || proc.Dpm != nil {
		t.Fatal("18321 registers no proc that rolls its own chance")
	}
	character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{SpellID: instantSpellID}))
	// The mana restored and the restores so far, once the procs a spell batch window out have landed.
	restores := func() (float64, int32) {
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
		for _, r := range character.Metrics.ToProto().Resources {
			if r.Id.GetItemId() == 18321 {
				return r.ActualGain, r.Events
			}
		}
		return 0, 0
	}

	// A landing that deals no damage, at an hour-long cast, a chance that cannot fail.
	spell := fireSpell(&character.Unit)
	spell.ProcMask = core.ProcMaskEmpty
	result := &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit}
	spell.CurCast.CastTime = time.Hour
	character.OnCastResult(sim, spell, result)
	character.OnSpellHitDealt(sim, spell, result)
	if gain, events := restores(); events != 1 || gain != mana {
		t.Errorf("a landing that deals no damage restored %v mana over %d restores, want 1 of %v", gain, events, mana)
	}

	checkCastTimeRate(t, sim, character, 1302190, func() int32 {
		_, events := restores()
		return events
	})
}

// A Judgement of Fury landing on an enemy rolls Energetic Rod 18321, which its ranged special attack
// mask would otherwise leave out. Judgement of Righteousness, on the same mask, rolls nothing.
func TestEnergeticRodRollsJudgementOfFuryAndNotJudgementOfRighteousness(t *testing.T) {
	mana := spelldata.MustFind(1302191).EffectN(1).BaseValue()
	restoresOf := func(t *testing.T, name string) (float64, int32) {
		t.Helper()
		ranks := spelldata.ByName(name)
		if len(ranks) == 0 {
			t.Fatalf("the game files carry no spell named %s", name)
		}
		sim, character := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotMainHand, 18321)
		character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{SpellID: instantSpellID}))
		spell := &core.Spell{
			ActionID: core.ActionID{SpellID: ranks[0].ID}, ProcMask: core.ProcMaskRangedSpecial, SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeRanged, Unit: &character.Unit,
		}
		result := &core.SpellResult{Target: character.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100}
		spell.CurCast.CastTime = time.Hour
		character.OnCastResult(sim, spell, result)
		character.OnSpellHitDealt(sim, spell, result)
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
		for _, r := range character.Metrics.ToProto().Resources {
			if r.Id.GetItemId() == 18321 {
				return r.ActualGain, r.Events
			}
		}
		return 0, 0
	}

	if gain, events := restoresOf(t, "Judgement of Fury"); events != 1 || gain != mana {
		t.Errorf("a Judgement of Fury landing restored %v mana over %d restores, want 1 of %v", gain, events, mana)
	}
	if gain, events := restoresOf(t, "Judgement of Righteousness"); events != 0 {
		t.Errorf("a Judgement of Righteousness landing restored %v mana over %d restores, want none", gain, events)
	}
}

// A hand-written proc that runs at its item entry's procs per minute registers nothing while the entry
// states none (Hand of Edward the Odd 2243).
func TestAnEntryRateProcRegistersNothingWhileTheEntryStatesNoRate(t *testing.T) {
	if core.GetItemByID(2243) == nil {
		t.Skip("item 2243 is not in the live game files; this runs again once they hold it")
	}
	withEntryPPM(t, 2243, 18803, 0)
	sim, character := weaponWearer(t, proto.Class_ClassShaman, 2243, 1)

	if got := character.Equipment[proto.ItemSlot_ItemSlotMainHand].ID; got != 2243 {
		t.Fatalf("the main hand holds %d, want 2243", got)
	}
	if character.GetAura("Hand of Edward the Odd") != nil {
		t.Error("2243 registers its Focus proc with no rate on its entry, want none")
	}
	if character.GetAura("Hand of Edward the Odd Focus") != nil {
		t.Error("2243 registers its Focus aura with no rate on its entry, want none")
	}
	stepTo(t, sim, 30*time.Second)
}

// Thunderfury, Blessed Blade of the Windseeker 19019 procs 21992 at the procs per minute of the item's
// chance-on-hit entry.
func TestThunderfuryProcsAtItsEntryRate(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 19019, 1)
	proc := character.GetAura("Thunderfury Proc")
	if proc == nil || proc.Dpm == nil {
		t.Fatal("19019 registers no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 19019, 21992)
}

// Dragon's Call 10847 casts 13049 off any landed main-hand hit, an application that deals no damage
// included, and no hit rolls during the spell's category cooldown, which starts at the proc.
func TestDragonsCallCastsOnLandedHitsOutsideItsCooldown(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 10847, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Dragon's Call")
	summon := character.GetSpell(core.ActionID{SpellID: 13049})
	if proc == nil || proc.Dpm == nil || summon == nil {
		t.Fatal("10847 registers no 13049 or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 10847, 13049)
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHSpecial, 10847, 13049)
	cooldown := spelldata.MustFind(13049).CategoryCooldown()
	if cooldown <= 0 {
		t.Fatalf("13049 states a category cooldown of %v, want one", cooldown)
	}

	// Every landed melee hit outside the cooldown now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)
	enemy := character.CurrentTarget
	casts := func() int32 { return summon.SpellMetrics[enemy.UnitIndex].Casts }
	hit := func(outcome core.HitOutcome, damage float64) {
		character.OnSpellHitDealt(sim, &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, DefenseType: core.DefenseTypeMelee, Unit: &character.Unit},
			&core.SpellResult{Target: enemy, Outcome: outcome, Damage: damage})
	}

	hit(core.OutcomeMiss, 0)
	if got := casts(); got != 0 {
		t.Errorf("a miss cast it %d times, want none", got)
	}
	start := sim.CurrentTime
	hit(core.OutcomeHit, 0)
	if got := casts(); got != 1 {
		t.Errorf("a landed application that dealt no damage cast it %d times, want once", got)
	}
	stepTo(t, sim, start+cooldown-time.Millisecond)
	hit(core.OutcomeHit, 100)
	if got := casts(); got != 1 {
		t.Errorf("a hit 1 ms before the cooldown ends cast it %d times in all, want once still", got)
	}
	stepTo(t, sim, start+cooldown)
	hit(core.OutcomeHit, 100)
	if got := casts(); got != 2 {
		t.Errorf("a hit as the cooldown ends cast it %d times in all, want twice", got)
	}
}

// The guardian of that name the character owns, or nil.
func ownedGuardian(character *core.Character, name string) *core.Pet {
	for _, pet := range character.Pets {
		if pet.Name == name {
			return pet
		}
	}
	return nil
}

// Dragon's Call's 13049 summons the Emerald Dragon Whelp on the enemy for the spell's duration, and the
// whelp swings and casts Acid Spit 9591 while it is up.
func TestDragonsCallSummonsTheWhelpForTheRowsDuration(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 10847, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	whelp := ownedGuardian(character, "Emerald Dragon Whelp")
	if whelp == nil {
		t.Fatal("the wearer of 10847 owns no Emerald Dragon Whelp")
	}
	enemy := character.CurrentTarget
	start := sim.CurrentTime
	character.GetSpell(core.ActionID{SpellID: 13049}).Cast(sim, enemy)
	duration := spelldata.MustFind(13049).Duration()
	stepTo(t, sim, start+duration-time.Millisecond)
	if !whelp.IsEnabled() {
		t.Fatalf("the whelp is gone 1 ms before the row's %v run out", duration)
	}
	if got := whelp.GetSpell(core.ActionID{SpellID: 9591}).SpellMetrics[enemy.UnitIndex].Casts; got == 0 {
		t.Error("the whelp cast no Acid Spit on the enemy")
	}
	if got := whelp.AutoAttacks.MHAuto().SpellMetrics[enemy.UnitIndex].Casts; got == 0 {
		t.Error("the whelp swung at the enemy no time")
	}
	stepTo(t, sim, start+duration)
	if whelp.IsEnabled() {
		t.Errorf("the whelp is still up as the row's %v run out", duration)
	}
}

// Acid Spit 9591 states its base points as a percent of the creature auto attack dps for the caster's
// level, the whelp's own 57. Its hits roll the spell's variance, so their mean sits at that amount.
func TestAcidSpitDealsItsPercentOfTheCreatureDpsAtTheWhelpsLevel(t *testing.T) {
	// Long enough for 100 summons a cooldown apart.
	sim, character := weaponWearerFor(t, proto.Class_ClassWarrior, 10847, 1, 5000)
	character.AutoAttacks.CancelAutoSwing(sim)
	whelp := ownedGuardian(character, "Emerald Dragon Whelp")
	enemy := character.CurrentTarget
	summon := character.GetSpell(core.ActionID{SpellID: 13049})
	for range 100 {
		stepTo(t, sim, summon.ReadyAt())
		summon.Cast(sim, enemy)
	}
	stepTo(t, sim, sim.CurrentTime+spelldata.MustFind(13049).Duration())

	metrics := whelp.GetSpell(core.ActionID{SpellID: 9591}).SpellMetrics[enemy.UnitIndex]
	want := spelldata.MustFind(9591).EffectN(1).BaseValue() / 100 * core.CreatureStatsByLevel[57].AutoAttackDps
	got := (metrics.TotalDamage - metrics.TotalCritDamage) / float64(metrics.Hits)
	if metrics.Hits < 200 || math.Abs(got-want) > 0.015*want {
		t.Errorf("Acid Spit's %d hits average %.1f, want the row's percent of the level 57 creature dps, %.1f",
			metrics.Hits, got, want)
	}
}

// A character carrying Dragon's Call only in its item swap set owns the whelp too, and the proc's cast
// summons it.
func TestDragonsCallInTheSwapSetOwnsTheWhelp(t *testing.T) {
	sim, character := stonedWarrior(t, &proto.ConsumesSpec{}, weaponSlots(10847, 0))
	whelp := ownedGuardian(character, "Emerald Dragon Whelp")
	if whelp == nil {
		t.Fatal("a swap set holding 10847 gives its owner no Emerald Dragon Whelp")
	}
	character.GetSpell(core.ActionID{SpellID: 13049}).Cast(sim, character.CurrentTarget)
	if !whelp.IsEnabled() {
		t.Error("13049 cast from the swap set summons no whelp")
	}

	_, without := stonedWarrior(t, &proto.ConsumesSpec{}, nil)
	if ownedGuardian(without, "Emerald Dragon Whelp") != nil {
		t.Error("a character with no 10847 owns an Emerald Dragon Whelp")
	}
}

// The spells Shahram can land for the wearer.
var shahramSpellIDs = []int32{16596, 16597, 16598, 16599, 16600, 16601}

// Blackblade of Shahram 12592 casts 16602 off main-hand hits. Each summon lands one of Shahram's
// spells, none of them before its hardcast has run.
func TestBlackbladeOfShahramLandsOneSpellPerSummonAfterItsHardcast(t *testing.T) {
	sim, character := weaponWearerFor(t, proto.Class_ClassShaman, 12592, 1, 6000)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Blackblade of Shahram")
	summon := character.GetSpell(core.ActionID{SpellID: 16602})
	if proc == nil || proc.Dpm == nil || summon == nil {
		t.Fatal("12592 registers no 16602 or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 12592, 16602)
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHSpecial, 12592, 16602)

	enemy := character.CurrentTarget
	hardcast := time.Duration(math.MaxInt64)
	casts := func(id int32) int32 {
		return character.GetSpell(core.ActionID{SpellID: id}).SpellMetrics[enemy.UnitIndex].Casts
	}
	landed := func() (n int32) {
		for _, id := range shahramSpellIDs {
			n += casts(id)
		}
		return n
	}
	for _, id := range shahramSpellIDs {
		hardcast = min(hardcast, spelldata.MustFind(id).CastTime())
	}
	if hardcast <= 0 {
		t.Fatalf("a Shahram spell states a hardcast of %v, want one", hardcast)
	}

	// Each summon gets longer than the longest of his spells to land and run out.
	const summons, apart = 200, 25 * time.Second
	for range summons {
		start, before := sim.CurrentTime, landed()
		summon.Cast(sim, enemy)
		stepTo(t, sim, start+hardcast)
		if got := landed(); got != before {
			t.Fatalf("a summon landed %d spells within the shortest hardcast, %v, want none yet", got-before, hardcast)
		}
		stepTo(t, sim, start+apart)
		if got := landed() - before; got != 1 {
			t.Fatalf("a summon landed %d spells, want one", got)
		}
	}
	for _, id := range shahramSpellIDs {
		if casts(id) == 0 {
			t.Errorf("%d summons never landed %d", summons, id)
		}
	}
}

// Flames of Shahram 16596 burns every enemy, rolling the wearer's spell hit and spell crit. It takes
// nothing from the wearer's damage modifiers and puts no threat on the wearer.
func TestFlamesOfShahramBurnsEveryEnemy(t *testing.T) {
	damage := spelldata.MustFind(16596).DamageEffect()
	if damage.Min() <= 0 || damage.Max() <= damage.Min() {
		t.Fatalf("16596 deals %v to %v, want a range", damage.Min(), damage.Max())
	}

	// Each enemy's metrics after the casts, and the crit multiplier on it, by a wearer with doubled
	// damage and the spell hit and crit given.
	const casts = 2000
	burn := func(bonus stats.Stats) ([]core.SpellMetrics, []float64) {
		sim, character := weaponWearer(t, proto.Class_ClassWarrior, 12592, 3)
		character.AutoAttacks.CancelAutoSwing(sim)
		character.PseudoStats.DamageDealtMultiplier *= 2
		character.AddStatsDynamic(sim, bonus)
		flames := character.GetSpell(core.ActionID{SpellID: 16596})
		for range casts {
			flames.Cast(sim, character.CurrentTarget)
		}
		metrics := make([]core.SpellMetrics, len(sim.Encounter.ActiveTargetUnits))
		multipliers := make([]float64, len(metrics))
		for i, enemy := range sim.Encounter.ActiveTargetUnits {
			metrics[i] = flames.SpellMetrics[enemy.UnitIndex]
			multipliers[i] = flames.CritDamageMultiplier(character.AttackTables[enemy.UnitIndex])
		}
		return metrics, multipliers
	}

	// With every spell hit and spell crit, each cast lands as a crit for the spell's crit multiplier.
	critting, multipliers := burn(stats.Stats{stats.SpellHitPercent: 100, stats.SpellCritPercent: 100})
	for i, metrics := range critting {
		if metrics.Crits != casts || metrics.Hits != 0 || metrics.Misses != 0 {
			t.Errorf("%d casts crit enemy %d %d times, hit it %d times and missed it %d times, want every cast to crit",
				casts, i, metrics.Crits, metrics.Hits, metrics.Misses)
		}
		low, high := multipliers[i]*damage.Min(), multipliers[i]*damage.Max()
		if crit := metrics.TotalCritDamage / float64(metrics.Crits); crit < low || crit > high {
			t.Errorf("the crits on enemy %d deal %.1f on average, want %v to %v", i, crit, low, high)
		}
		if metrics.TotalThreat != 0 {
			t.Errorf("the crits on enemy %d put %v threat on the wearer, want none", i, metrics.TotalThreat)
		}
	}

	// With no spell hit or spell crit, some casts miss and the rest hit within the spell's range.
	plain, _ := burn(stats.Stats{})
	for i, metrics := range plain {
		if metrics.Misses == 0 || metrics.Hits+metrics.Crits+metrics.Misses != casts {
			t.Errorf("%d casts missed enemy %d %d times, hit it %d times and crit it %d times, want some misses among them",
				casts, i, metrics.Misses, metrics.Hits, metrics.Crits)
		}
		hit := (metrics.TotalDamage - metrics.TotalCritDamage) / float64(metrics.Hits)
		if hit < damage.Min() || hit > damage.Max() {
			t.Errorf("the hits on enemy %d deal %.1f on average, want %v to %v", i, hit, damage.Min(), damage.Max())
		}
	}
}

// Fist of Shahram 16601 raises the wearer's melee attack speed by the spell's percent for the spell's
// duration. A second Fist while one is up adds no more speed and holds it until the second fades.
func TestFistOfShahramRaisesTheWearersMeleeSpeed(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 12592, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	fist := character.GetSpell(core.ActionID{SpellID: 16601})
	aura := character.GetAuraByID(core.ActionID{SpellID: 16601})
	if fist == nil || aura == nil {
		t.Fatal("12592 registers no 16601 or no aura of it on the wearer")
	}
	row := spelldata.MustFind(16601)
	speed := row.FirstAura(dbcenums.A_MOD_MELEE_HASTE_3).Min()
	duration := row.Duration()
	if speed <= 0 || duration <= 0 {
		t.Fatalf("16601 states %v%% melee speed for %v, want both", speed, duration)
	}
	haste := character.TotalMeleeHasteMultiplier()

	start := sim.CurrentTime
	fist.Cast(sim, character.CurrentTarget)
	if got, want := character.TotalMeleeHasteMultiplier()/haste, core.SymmetricMultiplierFromPercent(speed); !aura.IsActive() || !statNear(got, want) {
		t.Errorf("Fist raises melee haste %vx, active %v, want the row's %vx", got, aura.IsActive(), want)
	}
	stepTo(t, sim, start+duration/2)
	fist.Cast(sim, character.CurrentTarget)
	if got, want := character.TotalMeleeHasteMultiplier()/haste, core.SymmetricMultiplierFromPercent(speed); !statNear(got, want) {
		t.Errorf("a second Fist raises melee haste %vx, want the row's %vx once", got, want)
	}
	stepTo(t, sim, start+duration+time.Millisecond)
	if !aura.IsActive() {
		t.Error("past the first Fist's duration the aura is gone, want the second Fist to have refreshed it")
	}
	stepTo(t, sim, start+duration/2+duration+time.Millisecond)
	if aura.IsActive() || !statNear(character.TotalMeleeHasteMultiplier(), haste) {
		t.Errorf("past the second Fist's duration the aura is active %v with melee haste %v, want gone at %v", aura.IsActive(), character.TotalMeleeHasteMultiplier(), haste)
	}
}

// The Will of Shahram 16598 aura on a wearer whose auto attacks are off, and a check that its stacks,
// and the spell's stats once per stack, are what a moment of the test expects.
func willOfShahramWearer(t *testing.T) (*core.Simulation, *core.Character, *core.Spell, *core.Aura, func(string, int32)) {
	t.Helper()
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 12592, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	row := spelldata.MustFind(16598)
	amount := row.EffectN(1).Average()
	if amount <= 0 {
		t.Fatalf("16598 grants %v stats, want an amount", amount)
	}
	aura := character.GetAuraByID(core.ActionID{SpellID: 16598})
	if aura == nil {
		t.Fatal("the wearer has no aura of 16598")
	}
	base := character.GetStat(stats.Strength)
	expect := func(when string, stacks int32) {
		t.Helper()
		if got, want := character.GetStat(stats.Strength), base+float64(stacks)*amount; math.Abs(got-want) > 1e-6 {
			t.Errorf("%s the wearer's Strength is %v, want %v", when, got, want)
		}
		if aura.IsActive() != (stacks > 0) || aura.GetStacks() != stacks {
			t.Errorf("%s the aura is active %v with %d stacks, want %d", when, aura.IsActive(), aura.GetStacks(), stacks)
		}
	}
	return sim, character, character.GetSpell(core.ActionID{SpellID: 16598}), aura, expect
}

// Each Will of Shahram 16598 adds a stack worth the spell's stats to one aura. Each stack fades on its
// own timer, the aura stays up while any stack does, and its remaining time is the latest stack's.
func TestWillOfShahramStacksAndFadeOneByOne(t *testing.T) {
	sim, character, will, aura, expect := willOfShahramWearer(t)
	duration := spelldata.MustFind(16598).Duration()
	if duration <= 0 {
		t.Fatalf("16598 lasts %v, want a duration", duration)
	}

	start := sim.CurrentTime
	will.Cast(sim, character.CurrentTarget)
	expect("after one Will", 1)
	stepTo(t, sim, start+duration/2)
	will.Cast(sim, character.CurrentTarget)
	expect("after a second Will", 2)
	if got := aura.RemainingDuration(sim); got != duration {
		t.Errorf("after a second Will the aura has %v left, want the second Will's %v", got, duration)
	}
	stepTo(t, sim, start+duration+time.Millisecond)
	expect("past the first Will's duration", 1)
	stepTo(t, sim, start+duration/2+duration+time.Millisecond)
	expect("past the second Will's duration", 0)

	will.Cast(sim, character.CurrentTarget)
	expect("after a Will once every stack has faded", 1)
}

// Will of Shahram 16598 forgets its stacks when its aura ends, so a stack that lands afterwards fades
// on its own timer, and not on one of the stacks that ended with the aura.
func TestWillOfShahramForgetsItsStacksWhenTheAuraEnds(t *testing.T) {
	sim, character, will, aura, expect := willOfShahramWearer(t)
	duration := spelldata.MustFind(16598).Duration()
	if duration <= 0 {
		t.Fatalf("16598 lasts %v, want a duration", duration)
	}

	start := sim.CurrentTime
	will.Cast(sim, character.CurrentTarget)
	stepTo(t, sim, start+duration/2)
	will.Cast(sim, character.CurrentTarget)
	aura.Deactivate(sim)
	expect("after the aura ends", 0)
	will.Cast(sim, character.CurrentTarget)
	expect("after a Will once the aura has ended", 1)
	stepTo(t, sim, start+duration+time.Millisecond)
	expect("past the duration of the first Will before the aura ended", 1)
	stepTo(t, sim, start+duration/2+duration+time.Millisecond)
	expect("past the new Will's duration", 0)
}

// With every stack of Will of Shahram 16598 up, a new Will replaces the stack closest to fading, so the
// bonus stays at the most stacks the wearer can carry and the aura lasts until the new stack fades.
func TestWillOfShahramReplacesTheOldestStackWhenAllAreUp(t *testing.T) {
	sim, character, will, aura, expect := willOfShahramWearer(t)
	duration, full := spelldata.MustFind(16598).Duration(), aura.MaxStacks
	if full < 2 || duration <= time.Duration(full)*time.Second {
		t.Fatalf("16598 lasts %v and the aura holds %d stacks, want more than one stack, each lasting longer than a second per stack", duration, full)
	}

	start := sim.CurrentTime
	for i := range full {
		stepTo(t, sim, start+time.Duration(i)*time.Second)
		will.Cast(sim, character.CurrentTarget)
	}
	expect("with every stack up", full)
	stepTo(t, sim, start+time.Duration(full)*time.Second)
	will.Cast(sim, character.CurrentTarget)
	expect("after one Will more than the aura holds", full)
	if got := aura.RemainingDuration(sim); got != duration {
		t.Errorf("after one Will more than the aura holds it has %v left, want the new Will's %v", got, duration)
	}
	stepTo(t, sim, start+duration+500*time.Millisecond)
	expect("past the first stack's duration", full)
	stepTo(t, sim, start+duration+time.Second+500*time.Millisecond)
	expect("past the second stack's duration", full-1)
}

// Curse of Shahram 16597 slows the attacks of every enemy by the spell's share for the spell's duration.
func TestCurseOfShahramSlowsEveryEnemysAttacks(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 12592, 2)
	character.AutoAttacks.CancelAutoSwing(sim)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	row := spelldata.MustFind(16597)
	slowed := 1 / core.MultiplierFromPercent(-row.FirstAura(dbcenums.A_MOD_MELEE_HASTE_3).Average())
	if slowed >= 1 || row.Duration() <= 0 {
		t.Fatalf("16597 leaves attacks at %v of their speed for %v, want a slow", slowed, row.Duration())
	}
	enemies := sim.Encounter.ActiveTargetUnits
	expect := func(when string, want float64) {
		t.Helper()
		for _, enemy := range enemies {
			if got := enemy.TotalMeleeHasteMultiplier(); math.Abs(got-want) > 1e-9 {
				t.Errorf("%s %s attacks at %v of its speed, want %v", when, enemy.Label, got, want)
			}
		}
	}

	start := sim.CurrentTime
	character.GetSpell(core.ActionID{SpellID: 16597}).Cast(sim, character.CurrentTarget)
	expect("cursed,", slowed)
	stepTo(t, sim, start+row.Duration()+time.Millisecond)
	expect("past the row's duration", 1)
}

// Might of Shahram 16600 stuns every enemy for the spell's duration, and a stun-immune enemy not at all.
func TestMightOfShahramStunsEveryEnemyThatCanBeStunned(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 12592, 2)
	character.AutoAttacks.CancelAutoSwing(sim)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	row := spelldata.MustFind(16600)
	if row.Duration() <= 0 {
		t.Fatal("16600 states no duration")
	}
	stunnable, immune := sim.Encounter.ActiveTargetUnits[0], sim.Encounter.ActiveTargetUnits[1]
	immune.StunImmune = true

	start := sim.CurrentTime
	character.GetSpell(core.ActionID{SpellID: 16600}).Cast(sim, character.CurrentTarget)
	if !stunnable.PseudoStats.Stunned || immune.PseudoStats.Stunned {
		t.Errorf("after the cast %s is stunned: %v, the stun-immune %s: %v; want only the first",
			stunnable.Label, stunnable.PseudoStats.Stunned, immune.Label, immune.PseudoStats.Stunned)
	}
	stepTo(t, sim, start+row.Duration()+time.Millisecond)
	if stunnable.PseudoStats.Stunned {
		t.Errorf("%s is still stunned past the row's %v", stunnable.Label, row.Duration())
	}
}

// Blessing of Shahram 16599 restores the spell's mana each period for the spell's duration, and two
// Blessings tick side by side.
func TestBlessingOfShahramRestoresManaForEachBlessing(t *testing.T) {
	sim, character := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotMainHand, 12592)
	row := spelldata.MustFind(16599)
	mana := row.FirstAura(dbcenums.A_PERIODIC_ENERGIZE)
	ticks := int32(row.Duration() / mana.Period())
	if mana.Average() <= 0 || ticks < 2 {
		t.Fatalf("16599 restores %v mana over %d ticks, want an amount at least twice", mana.Average(), ticks)
	}
	character.SpendMana(sim, character.CurrentMana(), character.NewManaMetrics(core.ActionID{SpellID: instantSpellID}))

	blessing := character.GetSpell(core.ActionID{SpellID: 16599})
	start := sim.CurrentTime
	blessing.Cast(sim, character.CurrentTarget)
	stepTo(t, sim, start+mana.Period()/2)
	blessing.Cast(sim, character.CurrentTarget)
	stepTo(t, sim, start+mana.Period()/2+row.Duration()+time.Millisecond)

	var gain float64
	var events int32
	for _, r := range character.Metrics.ToProto().Resources {
		if r.Id.GetSpellId() == 16599 {
			gain, events = r.Gain, r.Events
		}
	}
	if events != 2*ticks || math.Abs(gain-float64(2*ticks)*mana.Average()) > 1e-6 {
		t.Errorf("two Blessings restored %v mana over %d ticks, want %d ticks of %v", gain, events, 2*ticks, mana.Average())
	}
}

// Blessing of Shahram 16599 restores mana to every player of the wearer's party with a mana bar, and
// never to a pet.
func TestBlessingOfShahramRestoresManaForPartyPlayers(t *testing.T) {
	items := setPieces(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 12592}).Items
	// The wearer on the holy paladin's stand-in, and a friend on the pet owner's stand-in.
	newPaladin := func(name string, equipment []*proto.ItemSpec, spec any) *proto.Player {
		player := &proto.Player{
			Name: name, Class: proto.Class_ClassPaladin, Race: proto.Race_RaceHuman,
			Equipment:   &proto.EquipmentSpec{Items: equipment},
			Consumables: &proto.ConsumesSpec{},
			Buffs:       &proto.IndividualBuffs{},
			Rotation:    &proto.APLRotation{},
		}
		core.WithSpec(player, spec)
		return player
	}
	bare := core.EmptyItemSpecs()
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{
		Players: []*proto.Player{
			newPaladin("Wearer", items, &proto.Player_HolyPaladin{HolyPaladin: &proto.HolyPaladin{}}),
			newPaladin("Friend", bare, &proto.Player_ProtectionPaladin{ProtectionPaladin: &proto.ProtectionPaladin{}}),
		},
		Buffs: &proto.PartyBuffs{},
	}}}, &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180})
	wearer := sim.Raid.Parties[0].Players[0].GetCharacter()
	friend := sim.Raid.Parties[0].Players[1].GetCharacter()
	pet := friend.Pets[0]
	if !pet.HasManaBar() || !pet.IsEnabled() {
		t.Fatalf("the friend's pet has a mana bar: %v, is out: %v; want both", pet.HasManaBar(), pet.IsEnabled())
	}

	row := spelldata.MustFind(16599)
	mana := row.FirstAura(dbcenums.A_PERIODIC_ENERGIZE)
	ticks := int32(row.Duration() / mana.Period())
	for _, member := range []*core.Character{wearer, friend, &pet.Character} {
		member.SpendMana(sim, member.CurrentMana(), member.NewManaMetrics(core.ActionID{SpellID: instantSpellID}))
	}

	start := sim.CurrentTime
	wearer.GetSpell(core.ActionID{SpellID: 16599}).Cast(sim, wearer.CurrentTarget)
	stepTo(t, sim, start+row.Duration()+time.Millisecond)

	restored := func(member *core.Character) (gain float64, events int32) {
		for _, r := range member.Metrics.ToProto().Resources {
			if r.Id.GetSpellId() == 16599 {
				gain, events = r.Gain, r.Events
			}
		}
		return gain, events
	}
	for _, member := range []*core.Character{wearer, friend} {
		if gain, events := restored(member); events != ticks || math.Abs(gain-float64(ticks)*mana.Average()) > 1e-6 {
			t.Errorf("%s gained %v mana over %d ticks, want %d ticks of %v", member.Name, gain, events, ticks, mana.Average())
		}
	}
	if gain, events := restored(&pet.Character); events != 0 {
		t.Errorf("the friend's pet gained %v mana over %d ticks, want none", gain, events)
	}
}

// Spinal Reaper 288901's 21185 hears a killing blow and fires 21186.
func TestSpinalReaperRestoresPowerOnAKillingBlow(t *testing.T) {
	const reaper = 288901
	if core.GetItemByID(reaper) == nil {
		t.Skip("item 288901 is not in the live game files; this runs again once they hold it")
	}
	cooldown := spelldata.MustFind(21185).ICD()
	gain := spelldata.MustFind(21186)
	for _, tc := range []struct {
		name  string
		class proto.Class
		bear  bool
		want  float64
	}{
		{"mana", proto.Class_ClassWarlock, false, gain.EffectN(1).BaseValue()},
		{"rage", proto.Class_ClassWarrior, false, gain.EffectN(2).Tenths()},
		{"rage in bear form", proto.Class_ClassDruid, true, gain.EffectN(2).Tenths()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sim *core.Simulation
			var character *core.Character
			if tc.bear {
				items := bearItemSlots()
				items[proto.ItemSlot_ItemSlotMainHand].Id = reaper
				var bear *druid.Druid
				sim, bear = equippedBear(t, items)
				bear.ClearForm(sim)
				bear.BearFormAura.Activate(sim)
				character = bear.GetCharacter()
			} else {
				sim, character = modWearer(t, tc.class, proto.ItemSlot_ItemSlotMainHand, reaper)
			}
			target := sim.Encounter.AllTargets[0]
			spent := character.NewManaMetrics(core.ActionID{SpellID: 993105})
			// The power the death gives. Mana is used first, which leaves room for the gain and holds
			// off the regen for the moment the gain is measured.
			gainOn := func(killShare float64) float64 {
				if character.HasManaBar() {
					character.SpendMana(sim, character.CurrentMana(), spent)
				}
				target.Enable(sim)
				before := character.CurrentMana() + character.CurrentRage()
				target.Die(sim, killShare)
				stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
				return character.CurrentMana() + character.CurrentRage() - before
			}

			if tc.want <= 0 || cooldown <= 0 {
				t.Fatalf("the rows state a gain of %v and a cooldown of %v, want both", tc.want, cooldown)
			}
			if got := gainOn(0); got != 0 {
				t.Errorf("a death with no kill credit gave %v, want nothing", got)
			}
			if got := gainOn(1); got != tc.want {
				t.Errorf("a killing blow gave %v, want %v", got, tc.want)
			}
			if got := gainOn(1); got != 0 {
				t.Errorf("a second killing blow inside the cooldown gave %v, want nothing", got)
			}
			stepTo(t, sim, sim.CurrentTime+cooldown)
			if got := gainOn(1); got != tc.want {
				t.Errorf("a killing blow after the cooldown gave %v, want %v", got, tc.want)
			}
		})
	}
}

// Ironfoe 11684 rolls 1301046's ProcChance on each landed melee hit on an Orc, and on any other target
// the column divided by its second effect's value (the rule registerExtraAttackVersus states).
func TestIronfoeIsLikelierAgainstOrcs(t *testing.T) {
	expectExtraAttackVersus(t, 11684, "Ironfoe", 1301046, proto.CreatureFamily_CreatureFamilyOrc)
}

// Blade of Hanna 2801 adds a stack of Improving Form 1325509 on each main-hand swing. Only the swing
// that brings the stacks to the count the spell names casts Perfected Form 1325508.
func TestBladeOfHannaPerfectsItsFormAtThirtyStacks(t *testing.T) {
	if core.GetItemByID(2801) == nil {
		t.Skip("item 2801 is not in the live game files; this runs again once they hold it")
	}
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 2801, 1)
	character.AddStatsDynamic(sim, stats.Stats{stats.PhysicalHitPercent: 100, stats.ExpertiseRating: 1000, stats.PhysicalCritPercent: -character.GetStat(stats.PhysicalCritPercent)})
	enemy := character.CurrentTarget

	stackRow, perfectedRow := spelldata.MustFind(1325509), spelldata.MustFind(1325508)
	threshold := stackRow.EffectN(2).Misc
	stacks := character.GetAuraByID(core.ActionID{SpellID: stackRow.ID})
	buff := character.GetAuraByID(core.ActionID{SpellID: perfectedRow.ID})
	perfect := character.GetSpell(core.ActionID{SpellID: perfectedRow.ID})
	if stacks == nil || buff == nil || perfect == nil || threshold != 30 {
		t.Fatalf("2801 registers no Improving Form, Perfected Form aura or spell, or the row names %d stacks, want 30", threshold)
	}

	for range threshold - 1 {
		dealHit(t, sim, character, meleeSwing(&character.Unit))
	}
	if got := stacks.GetStacks(); got != threshold-1 {
		t.Errorf("after %d swings Improving Form has %d stacks, want %d", threshold-1, got, threshold-1)
	}
	if got := perfect.SpellMetrics[enemy.UnitIndex].Casts; got != 0 {
		t.Errorf("before the %dth swing Perfected Form cast %d times, want none", threshold, got)
	}

	before := character.GetStats()
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := perfect.SpellMetrics[enemy.UnitIndex]; got.Casts != 1 || !damageInRange(got, perfectedRow.DamageEffect()) {
		t.Errorf("the %dth swing cast Perfected Form %d times for %v, want once for the row's %v", threshold, got.Casts, got.TotalDamage, perfectedRow.DamageEffect().Average())
	}
	if stacks.IsActive() {
		t.Errorf("Improving Form kept %d stacks after Perfected Form, want none", stacks.GetStacks())
	}
	if !buff.IsActive() || buff.Duration != perfectedRow.Duration() {
		t.Errorf("Perfected Form is up %v for %v, want up for the row's %v", buff.IsActive(), buff.Duration, perfectedRow.Duration())
	}
	for _, stat := range []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit} {
		if got := gained(character, before, stat); !statNear(got, 20) {
			t.Errorf("Perfected Form grants %v %s, want 20", got, stat.StatName())
		}
	}

	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if got := stacks.GetStacks(); got != 1 {
		t.Errorf("the swing after Perfected Form left Improving Form at %d stacks, want 1", got)
	}
	if got := perfect.SpellMetrics[enemy.UnitIndex].Casts; got != 1 {
		t.Errorf("Perfected Form cast %d times by the end, want once", got)
	}
}

// Claymore of Two Moons 280080 rolls 1309550 on white swings and melee specials alike. Each proc casts
// Waxing Moon 1319378 or puts up Waning Moon 1319382's Strength, and never both.
func TestClaymoreOfTwoMoonsWaxesOrWanesOnEachProc(t *testing.T) {
	if core.GetItemByID(280080) == nil {
		t.Skip("item 280080 is not in the live game files; this runs again once they hold it")
	}
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 280080, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	enemy := character.CurrentTarget

	waxRow, waneRow := spelldata.MustFind(1319378), spelldata.MustFind(1319382)
	proc := character.GetAura("Claymore of Two Moons")
	wax := character.GetSpell(core.ActionID{SpellID: waxRow.ID})
	wane := character.GetAuraByID(core.ActionID{SpellID: waneRow.ID})
	if proc == nil || proc.Dpm == nil || wax == nil || wane == nil {
		t.Fatal("280080 registers no proc on a procs per minute rate, no Waxing Moon spell or no Waning Moon aura")
	}
	want := float64(spelldata.MustFind(1309550).RPPM) * core.GetItemByID(280080).SwingSpeed / 60
	amount := waneRow.FirstAura(dbcenums.A_MOD_STAT).Min()
	if want <= 0 || want >= 1 || amount <= 0 || wane.Duration != waneRow.Duration() {
		t.Fatalf("1309550 rolls %v a hit and Waning Moon adds %v Strength for %v, want a chance, a gain and the row's %v", want, amount, wane.Duration, waneRow.Duration())
	}
	for _, mask := range []core.ProcMask{core.ProcMaskMeleeMHAuto, core.ProcMaskMeleeMHSpecial} {
		if got := proc.Dpm.Chance(mask, sim); math.Abs(got-want) > 1e-9 {
			t.Errorf("the proc rolls %v on a hit of mask %v, want the row's procs per minute on the weapon's speed, %v", got, mask, want)
		}
	}
	if wax.ProcMask != core.ProcMaskSpellDamage || wax.Flags&core.SpellFlagProc == 0 {
		t.Errorf("Waxing Moon has mask %v and proc flag %v, want a proc's spell hit", wax.ProcMask, wax.Flags&core.SpellFlagProc != 0)
	}

	// Every melee hit now procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMelee)
	const hits = 100
	var waxes, wanes int
	for range hits {
		wane.Deactivate(sim)
		casts := procCasts(sim, wax)
		before := character.GetStats()
		dealHit(t, sim, character, meleeSwing(&character.Unit))
		waxed, waned := procCasts(sim, wax) > casts, wane.IsActive()
		if waxed == waned {
			t.Fatalf("a proc cast Waxing Moon %v and put up Waning Moon %v, want exactly one", waxed, waned)
		}
		if waxed {
			waxes++
			continue
		}
		wanes++
		if got := gained(character, before, stats.Strength); !statNear(got, amount) {
			t.Fatalf("Waning Moon adds %v Strength, want the row's %v", got, amount)
		}
	}
	if waxes < hits/4 || wanes < hits/4 {
		t.Errorf("%d procs cast Waxing Moon %d times and Waning Moon %d times, want about one in two each", hits, waxes, wanes)
	}

	// Away from the target, a cast deals nothing until its flight ends. The first step lands the
	// casts still in flight from the hits above.
	character.DistanceFromTarget = 20
	stepTo(t, sim, sim.CurrentTime+wax.TravelTime())
	landed := wax.SpellMetrics[enemy.UnitIndex].TotalDamage
	for range 20 {
		wax.Cast(sim, enemy)
	}
	if got := wax.SpellMetrics[enemy.UnitIndex].TotalDamage; wax.TravelTime() <= 0 || got != landed {
		t.Errorf("Waxing Moon dealt %v damage at its cast, want none before its %v flight ends", got-landed, wax.TravelTime())
	}
	stepTo(t, sim, sim.CurrentTime+wax.TravelTime())
	if got := wax.SpellMetrics[enemy.UnitIndex].TotalDamage; got <= landed {
		t.Errorf("20 Waxing Moon casts dealt %v damage once landed, want the row's damage", got-landed)
	}
}

// White Obsidian Wand 274425 rolls 1294058 on a caster's wand shots and on nothing else, and Shoot
// leaves it up. The next spell that pays mana, of a school 1294058 names, costs its amount less and
// uses the buff. A free cast keeps it.
func TestWhiteObsidianWandProcsOnLandedShotsAndCheapensTheNextSpell(t *testing.T) {
	sim, wearer := priestWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: 274425})
	character := &wearer.Character
	enemy := sim.Encounter.ActiveTargetUnits[0]
	proc := character.GetAura("White Obsidian Wand - Trigger")
	buff := character.GetAura("White Obsidian Wand")
	shoot := character.GetSpell(core.ActionID{SpellID: 5019})
	shot := character.GetSpell(core.ActionID{SpellID: 5019, Tag: 1})
	if character.AutoAttacks.AutoSwingMelee || character.AutoAttacks.AutoSwingRanged || proc == nil || proc.Dpm == nil || buff == nil || shoot == nil || shot == nil {
		t.Fatal("the priest swings an auto attack, or has no Shoot, or 274425 registers no buff or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskRangedAuto, 274425, 1294058)
	if got := proc.Dpm.Chance(core.ProcMaskSpellDamage, sim); got != 0 {
		t.Errorf("a spell hit rolls the proc at %v, want never", got)
	}
	row := spelldata.MustFind(1294058)
	effect := row.FirstAura(dbcenums.A_MOD_POWER_COST_SCHOOL)
	smite := character.GetSpell(core.ActionID{SpellID: priest.SmiteRankMap.Highest().ID})
	if effect == nil || effect.Average() >= 0 || smite == nil || smite.Cost == nil || !smite.SpellSchool.Matches(core.SpellSchool(effect.Misc)) {
		t.Fatal("1294058 states no cost reduction, or the priest has no Smite with a cost in a school it names")
	}

	// Every wand shot procs it.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskRangedAuto)
	character.AddStatsDynamic(sim, stats.Stats{stats.PhysicalHitPercent: 100})

	character.OnSpellHitDealt(sim, shot, &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if buff.IsActive() {
		t.Fatal("a missed shot put the buff up, want only a landed one")
	}

	if !shoot.Cast(sim, enemy) {
		t.Fatal("Shoot could not be cast")
	}
	stepTo(t, sim, sim.CurrentTime+3*time.Second)
	if got := shot.SpellMetrics[enemy.UnitIndex]; got.Hits+got.Crits != 1 || !buff.IsActive() {
		t.Fatalf("Shoot landed %d shots and the buff is up %v, want one landed shot and the buff up", got.Hits+got.Crits, buff.IsActive())
	}
	if buff.Duration != row.Duration() {
		t.Errorf("the buff lasts %v, want the row's %v", buff.Duration, row.Duration())
	}
	stepTo(t, sim, max(sim.CurrentTime, character.GCD.ReadyAt()))
	if !shoot.Cast(sim, enemy) || !buff.IsActive() {
		t.Fatal("Shoot could not be cast under the buff, or spent it, want the buff left up")
	}
	stepTo(t, sim, sim.CurrentTime+3*time.Second)

	manaSpent := smite.Cost.ResourceCostImpl.(*core.ManaCost).ResourceMetrics
	castSmite := func() float64 {
		t.Helper()
		stepTo(t, sim, max(sim.CurrentTime, character.GCD.ReadyAt()))
		before := manaSpent.Gain
		if !smite.Cast(sim, enemy) {
			t.Fatal("Smite could not be cast")
		}
		stepTo(t, sim, character.Hardcast.Expires+core.SpellBatchWindow)
		return before - manaSpent.Gain
	}
	free := character.AddDynamicMod(core.SpellModConfig{Kind: core.SpellMod_PowerCost_Pct, School: smite.SpellSchool, FloatValue: -1})
	free.Activate()
	if paid := castSmite(); paid != 0 || !buff.IsActive() {
		t.Fatalf("a free Smite paid %v and left the buff up %v, want it to pay nothing and leave the buff up", paid, buff.IsActive())
	}
	free.Deactivate()
	cheaper := castSmite()
	if buff.IsActive() {
		t.Error("the Smite after the proc left the buff up, want it spent")
	}
	if full := castSmite(); cheaper <= 0 || full-cheaper != -effect.Average() {
		t.Errorf("Smite cost %v under the buff and %v after it, want the row's %v less under it", cheaper, full, -effect.Average())
	}
}

// Iceblade Hacker 13952 carries both its procs: every landed main-hand swing casts 1298414 on the
// target, and 1298416 casts its Frostbolt. A landed main-hand special that deals no damage does
// not cast 1298414 (EV-0195).
func TestIcebladeHackerCarriesBothProcs(t *testing.T) {
	editSpellRow(t, 1298414, func(s *spelldata.Spell) { s.Attr[dbcenums.ATTR_INDEX_EX_3] |= dbcenums.ATTR_EX_3_ALWAYS_HIT })
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(13952, 0)})
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Iceblade Hacker - Frostbolt")
	chill := character.GetSpell(core.ActionID{SpellID: 1298414})
	frostbolt := character.GetSpell(core.ActionID{SpellID: 1298416})
	if character.GetAura("Iceblade Hacker") == nil || proc == nil || proc.Dpm == nil || chill == nil || frostbolt == nil {
		t.Fatal("13952 registers no swing damage, no Frostbolt or no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskMeleeMHAuto, 13952, 1298416)

	// Every main-hand hit now rolls a Frostbolt.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	enemy := character.CurrentTarget
	casts := func(spell *core.Spell) int32 { return spell.SpellMetrics[enemy.UnitIndex].Casts }
	character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if casts(chill) != 0 || casts(frostbolt) != 0 {
		t.Errorf("a missed swing cast the swing damage %d and the Frostbolt %d times, want neither", casts(chill), casts(frostbolt))
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if casts(chill) != 1 || casts(frostbolt) != 1 {
		t.Errorf("a landed swing cast the swing damage %d and the Frostbolt %d times, want each once", casts(chill), casts(frostbolt))
	}
	sunder := &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit}
	character.OnSpellHitDealt(sim, sunder, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if casts(chill) != 1 {
		t.Errorf("a landed special that deals no damage left the swing damage at %d casts in all, want 1", casts(chill))
	}
	for range 500 {
		chill.Cast(sim, enemy)
	}
	stepTo(t, sim, sim.CurrentTime+time.Second)
	if m := chill.SpellMetrics[enemy.UnitIndex]; m.Misses+m.Dodges+m.Parries+m.Blocks != 0 || m.Crits == 0 {
		t.Errorf("the swing damage missed %d, was dodged %d, parried %d, blocked %d and crit %d times; want it always landing and able to crit",
			m.Misses, m.Dodges, m.Parries, m.Blocks, m.Crits)
	}

	withEntryPPM(t, 13952, 1298416, 0)
	_, unrated := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(13952, 0)})
	if unrated.GetAura("Iceblade Hacker") == nil || unrated.GetAura("Iceblade Hacker - Frostbolt") != nil {
		t.Error("with no rate on the entry, want the swing damage registered and no Frostbolt")
	}
}

// Mana Channeling Wand 18483 rolls 1302348 on a caster's landed wand shots and on nothing else. Each
// proc restores the mana of 1302350, the spell 1302348 fires.
func TestManaChannelingWandRestoresManaOnLandedShots(t *testing.T) {
	sim, wearer := priestWearing(t, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: 18483})
	character := &wearer.Character
	enemy := sim.Encounter.ActiveTargetUnits[0]
	proc := character.GetAura("Mana Channeling Wand")
	shot := character.GetSpell(core.ActionID{SpellID: 5019, Tag: 1})
	if character.AutoAttacks.AutoSwingMelee || character.AutoAttacks.AutoSwingRanged || proc == nil || proc.Dpm == nil || shot == nil {
		t.Fatal("the priest swings an auto attack, or has no Shoot, or 18483 registers no proc on a procs per minute rate")
	}
	expectWeaponRate(t, sim, proc, core.ProcMaskRangedAuto, 18483, 1302350)
	if got := proc.Dpm.Chance(core.ProcMaskSpellDamage, sim); got != 0 {
		t.Errorf("a spell hit rolls the proc at %v, want never", got)
	}

	gain := spelldata.MustFind(1302350).EnergizeEffect().Average()
	restored := func() float64 {
		for _, r := range character.Metrics.ToProto().Resources {
			if r.Id.GetItemId() == 18483 {
				return r.Gain
			}
		}
		return 0
	}
	character.SpendMana(sim, 4*gain, character.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}))

	// Every wand shot now rolls a proc.
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskRangedAuto)
	character.OnSpellHitDealt(sim, shot, &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := restored(); got != 0 {
		t.Errorf("a missed shot restored %v mana, want none", got)
	}
	character.OnSpellHitDealt(sim, shot, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := restored(); gain <= 0 || got != gain {
		t.Errorf("a landed shot restored %v mana, want the row's %v", got, gain)
	}
}

// A warrior holding the item in the main hand against one target with no armor, which spends the
// execute35 and execute20 shares of the encounter's end below 35% and 20% health. Each player option changes
// the player before the sim is built.
func procWeaponWearer(t *testing.T, itemID int32, procName string, target *proto.Target, execute35, execute20 float64, playerOpts ...func(*proto.Player)) (*core.Simulation, *core.Character) {
	t.Helper()
	player := &proto.Player{
		Name: "Wearer", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceTauren,
		Equipment:   setPieces(map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: itemID}),
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
	}
	core.WithSpec(player, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}})
	for _, opt := range playerOpts {
		opt(player)
	}
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}}, &proto.Encounter{Duration: 180, ExecuteProportion_35: execute35, ExecuteProportion_20: execute20, Targets: []*proto.Target{target}})
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	character.AutoAttacks.CancelAutoSwing(sim)
	stepTo(t, sim, core.SpellBatchWindow)
	character.AddStatsDynamic(sim, stats.Stats{
		stats.PhysicalHitPercent: 100, stats.SpellHitPercent: 100,
		stats.PhysicalCritPercent: -character.GetStat(stats.PhysicalCritPercent) - 100,
		stats.SpellCritPercent:    -character.GetStat(stats.SpellCritPercent) - 100,
	})
	proc := character.GetAura(procName)
	if proc == nil || proc.Dpm == nil {
		t.Fatalf("%d registers no proc named %q on a procs per minute rate", itemID, procName)
	}
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)
	return sim, character
}

// Barman Shanker 12791's Rend 1300787, applied from behind the target, ticks for the multiple of its
// periodic damage its second effect states, with nothing taken off by the target's armor.
func TestBarmanShankerRendFromBehindIgnoresArmor(t *testing.T) {
	sim, character := procWeaponWearer(t, 12791, "Barman Shanker", &proto.Target{Name: "target", Level: 60, Stats: stats.Stats{stats.Armor: 3000}.ToProtoArray()}, 0, 0)
	if character.PseudoStats.InFrontOfTarget {
		t.Fatal("the wearer stands in front of the target")
	}
	enemy := character.CurrentTarget
	rend := character.GetSpell(core.ActionID{SpellID: 1300787})
	if rend == nil {
		t.Fatal("12791 registers no Rend")
	}
	row := spelldata.MustFind(1300787)
	multiple := row.EffectN(2).Average()
	want := row.EffectN(1).Average() * float64(rowTickCount(row, row.EffectN(1))) * multiple
	rend.Cast(sim, enemy)
	stepTo(t, sim, sim.CurrentTime+row.Duration()+time.Second)
	if got := rend.SpellMetrics[enemy.UnitIndex].TotalDamage; multiple <= 1 || math.Abs(got-want) > 0.5 {
		t.Errorf("a Rend from behind dealt %v against %v armor, want the spell's ticks × %v with no armor taken off, %v", got, enemy.Armor(), multiple, want)
	}
}

// Amalgamation Splitter 280207's Split 1308463 deals the multiple its second effect states when the
// wearer stands in front of the target, and its plain damage from behind.
func TestAmalgamationSplitterSplitFromTheFront(t *testing.T) {
	row := spelldata.MustFind(1308463)
	split := func(inFront bool) float64 {
		sim, character := procWeaponWearer(t, 280207, "Amalgamation Splitter", &proto.Target{Name: "target", Level: 60}, 0, 0,
			func(player *proto.Player) { player.InFrontOfTarget = inFront })
		spell := character.GetSpell(core.ActionID{SpellID: row.ID})
		if spell == nil {
			t.Fatal("280207 registers no Split")
		}
		enemy := character.CurrentTarget
		spell.Cast(sim, enemy)
		stepTo(t, sim, sim.CurrentTime+row.Duration()+time.Second)
		return spell.SpellMetrics[enemy.UnitIndex].TotalDamage
	}
	behind, front := split(false), split(true)
	if multiple := row.EffectN(2).Average(); multiple <= 1 || behind <= 0 || math.Abs(front-behind*multiple) > 0.5 {
		t.Errorf("Split dealt %v from the front and %v from behind, want the front %v times the damage from behind", front, behind, multiple)
	}
}

// Sul'thraze the Lasher 9372: a landed Rage of Sul'thraze 1294430 puts Shadow Lash 1294431 on the
// target, which deals its damage when its duration runs out. A Rage that lands while the Lash runs puts
// up no second one and leaves its time alone.
func TestSulthrazeTheLasherLashesOnceAfterItsDuration(t *testing.T) {
	sim, character := procWeaponWearer(t, 9372, "Sul'thraze the Lasher", &proto.Target{Name: "target", Level: 60}, 0, 0)
	enemy := character.CurrentTarget
	rage := character.GetSpell(core.ActionID{SpellID: 1294430})
	lash := character.GetSpell(core.ActionID{SpellID: 1294431})
	if rage == nil || lash == nil {
		t.Fatal("9372 registers no Rage of Sul'thraze or no Shadow Lash")
	}
	casts := func() int32 { return lash.SpellMetrics[enemy.UnitIndex].Casts }

	character.OnSpellHitDealt(sim, rage, &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	if casts() != 0 {
		t.Fatalf("a missed Rage put up %d Lashes, want none", casts())
	}
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	stepTo(t, sim, sim.CurrentTime+time.Second)
	dot := lash.Dot(enemy)
	if casts() != 1 || !dot.IsActive() {
		t.Fatalf("a landed Rage put up %d Lashes, the Lash running %v, want one running", casts(), dot.IsActive())
	}
	expires := dot.ExpiresAt()
	if want := spelldata.MustFind(1294431).Duration(); dot.ExpectedTickCount() != 1 || dot.TickPeriod() != want {
		t.Errorf("the Lash ticks %d times every %v, want once after the row's %v", dot.ExpectedTickCount(), dot.TickPeriod(), want)
	}

	dealHit(t, sim, character, meleeSwing(&character.Unit))
	stepTo(t, sim, sim.CurrentTime+time.Second)
	if casts() != 1 || dot.ExpiresAt() != expires {
		t.Errorf("a Rage landing on a running Lash cast %d Lashes and moved its end from %v to %v, want one Lash and the end kept", casts(), expires, dot.ExpiresAt())
	}
	stepTo(t, sim, expires+core.SpellBatchWindow)
	if dot.IsActive() || lash.SpellMetrics[enemy.UnitIndex].TotalDamage <= 0 {
		t.Errorf("at the Lash's end it is running %v and has dealt %v, want it done and its damage dealt", dot.IsActive(), lash.SpellMetrics[enemy.UnitIndex].TotalDamage)
	}
}

// Pendulum of Doom 9425's Fatal Wound 10373, Diabolic Skiver 9475's Fatal Wound 18206, Blackhand
// Doomsaw 12583's Fatal Wound 16549, Deathblow 10628's Fatal Wound 1300185, Vis'kag the Bloodletter 17075's
// Fatal Wound 1305394 and Gut Ripper 2164's Wound 18107 deal the percent their spell states more to a target
// below the health percent their spell states, from that phase's start.
func TestFatalWoundDealsMoreBelowTheExecuteHealth(t *testing.T) {
	for _, item := range []struct {
		itemID, spellID int32
		procName        string
	}{
		{9425, 10373, "Pendulum of Doom"},
		{9475, 18206, "Diabolic Skiver"},
		{2164, 18107, "Gut Ripper"},
		{12583, 16549, "Blackhand Doomsaw"},
		{10628, 1300185, "Deathblow"},
		{17075, 1305394, "Vis'kag the Bloodletter"},
	} {
		t.Run(item.procName, func(t *testing.T) {
			row := spelldata.MustFind(item.spellID)
			health := int32(row.EffectN(3).Average())
			if health != 25 {
				t.Fatalf("the row's threshold is %d%%, outside the case the test covers", health)
			}
			meanHit := func(execute35, execute20 float64, at time.Duration, below bool) float64 {
				sim, character := procWeaponWearer(t, item.itemID, item.procName, &proto.Target{Name: "target", Level: 60}, execute35, execute20)
				enemy := character.CurrentTarget
				stepTo(t, sim, at)
				if got := enemy.IsBelowExecuteHealth(health); got != below {
					t.Fatalf("at %v with %v and %v of the fight below 35%% and 20%%, the target below %d%% reads %v, want %v", at, execute35, execute20, health, got, below)
				}
				wound := character.GetSpell(core.ActionID{SpellID: item.spellID})
				if wound == nil {
					t.Fatalf("%d registers no Fatal Wound", item.itemID)
				}
				// A Fatal Wound is a main-hand special that rolls the proc again, so the proc stays off here.
				*character.GetAura(item.procName).Dpm = *character.NewFixedProcChanceManager(0, core.ProcMaskMeleeMH)
				var total float64
				var landed int
				for range 400 {
					if dealt := castDamage(sim, wound, enemy); dealt > 0 {
						total += dealt
						landed++
					}
				}
				if landed < 300 {
					t.Fatalf("%d of 400 Fatal Wounds dealt damage, want most", landed)
				}
				return total / float64(landed)
			}
			want := 1 + row.EffectN(2).Average()/100
			plain := meanHit(0, 0, time.Second, false)
			// Below 35% from the start and 20% only at the end: the target crosses 25% two thirds of the way.
			justBelow := meanHit(1, 0, 121*time.Second, true)
			if ratio := justBelow / plain; want <= 1 || math.Abs(ratio-want) > 0.05*want {
				t.Errorf("Fatal Wound averages %v just below %d%% and %v above it, a ratio of %v, want the row's %v", justBelow, health, plain, ratio, want)
			}
			aboveRow := meanHit(1, 0, 119*time.Second, false)
			if ratio := aboveRow / plain; math.Abs(ratio-1) > 0.05 {
				t.Errorf("Fatal Wound averages %v above %d%% but below 35%%, a ratio of %v to the plain hit, want 1", aboveRow, health, ratio)
			}
		})
	}
}

// Flame Wrath 11809's proc puts 16560 on the wearer, and a melee hit taken then casts the shield's
// damage at the attacker. A later proc refreshes it.
func TestFlameWrathPutsUpItsFireShield(t *testing.T) {
	sim, character := procWeaponWearer(t, 11809, "Flame Wrath", &proto.Target{Name: "target", Level: 60}, 0, 0)
	enemy := character.CurrentTarget
	row := spelldata.MustFind(16560)
	shieldAura := character.GetAura("Flame Wrath Fire Shield")
	resistance := row.FirstAura(dbcenums.A_MOD_RESISTANCE)
	if shieldAura == nil || resistance == nil {
		t.Fatal("11809 registers no fire shield, or 16560 states no resistance")
	}
	shield, _ := damageShield(t, character, 16560)

	before := character.GetStat(stats.FireResistance)
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if !shieldAura.IsActive() || shieldAura.Duration != row.Duration() {
		t.Fatalf("a proc left the shield up %v for %v, want it up for the row's %v", shieldAura.IsActive(), shieldAura.Duration, row.Duration())
	}
	if got := character.GetStat(stats.FireResistance) - before; got != resistance.Average() {
		t.Errorf("the shield raised Fire resistance by %v, want the row's %v", got, resistance.Average())
	}
	takeHit(t, sim, character, meleeSwing(enemy))
	if got := shield.SpellMetrics[enemy.UnitIndex].Casts; got != 1 {
		t.Errorf("a melee hit taken cast the shield's damage %d times, want once", got)
	}

	expires := shieldAura.ExpiresAt()
	stepTo(t, sim, sim.CurrentTime+5*time.Second)
	dealHit(t, sim, character, meleeSwing(&character.Unit))
	if shieldAura.ExpiresAt() <= expires {
		t.Errorf("a second proc left the shield's end at %v, want it later than %v", shieldAura.ExpiresAt(), expires)
	}
}

// The damage one cast of the spell deals to the target.
func castDamage(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	before := spell.SpellMetrics[target.UnitIndex].TotalDamage
	spell.Cast(sim, target)
	return spell.SpellMetrics[target.UnitIndex].TotalDamage - before
}

// The factor each item's spell states against its tooltip's creatures, read through the spell's versus
// bonus, and Sul'thraze the Lasher 9372's Shadow Lash 1294431 against Trolls, which its Rage of
// Sul'thraze 1294430 states and leaves its own hit without.
func TestProcSpellsDealTheirVersusFactor(t *testing.T) {
	for _, tc := range []struct {
		itemID         int32
		procName       string
		rowID, spellID int32
		family         proto.CreatureFamily
	}{
		{9467, "Gahz'rilla Fang - Gahz'rilla Fang", 3742, 3742, proto.CreatureFamily_CreatureFamilyAquatic},
		{9477, "The Chief's Enforcer", 1294339, 1294339, proto.CreatureFamily_CreatureFamilyTroll},
		{11816, "Angerforge's Battle Axe", 1300783, 1300783, proto.CreatureFamily_CreatureFamilyOrc},
		{9372, "Sul'thraze the Lasher", 1294430, 1294431, proto.CreatureFamily_CreatureFamilyTroll},
	} {
		bonus, ok := spelldata.MustFind(tc.rowID).VersusBonus()
		if !ok || bonus.Multiplier <= 1 || !slices.Contains(bonus.Families, tc.family) {
			t.Fatalf("%d states no factor above 1 against %v", tc.rowID, tc.family)
		}
		dealt := func(family proto.CreatureFamily) float64 {
			sim, character := procWeaponWearer(t, tc.itemID, tc.procName, &proto.Target{Name: "target", Level: 60, CreatureFamily: family}, 0, 0)
			*character.GetAura(tc.procName).Dpm = *character.NewFixedProcChanceManager(0, core.ProcMaskMeleeMH)
			spell := character.GetSpell(core.ActionID{SpellID: tc.spellID})
			if spell == nil {
				t.Fatalf("%d registers no %d", tc.itemID, tc.spellID)
			}
			if spell.Dot(character.CurrentTarget) == nil {
				// The first cast that is not dodged or parried.
				for range 50 {
					if damage := castDamage(sim, spell, character.CurrentTarget); damage > 0 {
						return damage
					}
				}
				t.Fatalf("50 casts of %d dealt no damage", tc.spellID)
			}
			spell.Cast(sim, character.CurrentTarget)
			stepTo(t, sim, spell.Dot(character.CurrentTarget).ExpiresAt()+core.SpellBatchWindow)
			return spell.SpellMetrics[character.CurrentTarget.UnitIndex].TotalDamage
		}
		plain, against := dealt(proto.CreatureFamily_CreatureFamilyUnknown), dealt(tc.family)
		if plain <= 0 || math.Abs(against/plain-bonus.Multiplier) > 1e-6 {
			t.Errorf("%d's %d deals %v against %v and %v against others, want the row's %v times", tc.itemID, tc.spellID, against, tc.family, plain, bonus.Multiplier)
		}
	}

	troll := &proto.Target{Name: "target", Level: 60, CreatureFamily: proto.CreatureFamily_CreatureFamilyTroll}
	_, character := procWeaponWearer(t, 9372, "Sul'thraze the Lasher", troll, 0, 0)
	if rage := character.GetSpell(core.ActionID{SpellID: 1294430}); rage == nil || rage.VersusBonus != nil {
		t.Error("Rage of Sul'thraze carries a versus bonus of its own, want the Lash alone to carry it")
	}

	// The Chief's Enforcer's stun lasts the strike's factor longer on a Troll, and the wearer's stats
	// sheet lists the factor for the damage and for the stun's duration.
	stun := spelldata.MustFind(1294340)
	factor, _ := spelldata.MustFind(1294339).VersusBonus()
	for _, family := range []proto.CreatureFamily{proto.CreatureFamily_CreatureFamilyUnknown, proto.CreatureFamily_CreatureFamilyTroll} {
		_, character := procWeaponWearer(t, 9477, "The Chief's Enforcer", &proto.Target{Name: "target", Level: 60, CreatureFamily: family}, 0, 0)
		want := stun.Duration()
		if family == proto.CreatureFamily_CreatureFamilyTroll {
			want = time.Duration(float64(want) * factor.Multiplier)
		}
		if aura := character.CurrentTarget.GetAura(fmt.Sprintf("%s %d", stun.Name, stun.ID)); aura == nil || aura.Duration != want {
			t.Errorf("against %v the stun is registered %v, want it lasting %v", family, aura, want)
		}
	}
	_, character = procWeaponWearer(t, 9477, "The Chief's Enforcer", troll, 0, 0)
	playerStats := &proto.PlayerStats{}
	character.FillPlayerStats(playerStats)
	var kinds []proto.VersusEffectKind
	for _, effect := range playerStats.VersusEffects {
		if core.ProtoToActionID(effect.Source) == (core.ActionID{ItemID: 9477}) && effect.Multiplier == factor.Multiplier &&
			slices.Equal(effect.CreatureFamilies, factor.Families) {
			kinds = append(kinds, effect.Kind)
		}
	}
	if !slices.Equal(kinds, []proto.VersusEffectKind{proto.VersusEffectKind_VersusEffectKindDamage, proto.VersusEffectKind_VersusEffectKindDuration}) {
		t.Errorf("the stats sheet lists %v, want 9477's factor of %v against Trolls for the damage and the stun's duration", playerStats.VersusEffects, factor.Multiplier)
	}
}

// Gahz'rilla Fang 9467's 3742 deals the percent Static Electricity 1294477 states more for each
// stack on the wearer, and uses all of them but one.
func TestGahzrillaFangGrowsWithStaticElectricity(t *testing.T) {
	sim, character := procWeaponWearer(t, 9467, "Gahz'rilla Fang - Gahz'rilla Fang", &proto.Target{Name: "target", Level: 60}, 0, 0)
	enemy := character.CurrentTarget
	fang := character.GetSpell(core.ActionID{SpellID: 3742})
	static := character.GetAuraByID(core.ActionID{SpellID: 1294477})
	if fang == nil || static == nil {
		t.Fatal("9467 registers no damage spell or no Static Electricity")
	}
	plain := castDamage(sim, fang, enemy)
	const stacks = 10
	static.Activate(sim)
	static.SetStacks(sim, stacks)
	charged := castDamage(sim, fang, enemy)
	want := 1 + stacks*spelldata.MustFind(1294477).EffectN(1).Average()/100
	if plain <= 0 || want <= 1 || math.Abs(charged/plain-want) > 1e-6 {
		t.Errorf("with %d stacks it dealt %v against %v with none, a ratio of %v, want %v", stacks, charged, plain, charged/plain, want)
	}
	if got := static.GetStacks(); got != 1 {
		t.Errorf("the proc left %d stacks, want 1", got)
	}
	castDamage(sim, fang, enemy)
	if got := static.GetStacks(); got != 1 {
		t.Errorf("a proc on 1 stack left %d, want 1", got)
	}
}

// The Chief's Enforcer 9477's proc casts 1294340 at the target with each strike, which stuns it for
// the spell's duration even when the strike misses. A stun-immune target takes no stun.
func TestTheChiefsEnforcerStunsWhetherOrNotTheStrikeLands(t *testing.T) {
	row := spelldata.MustFind(1294340)
	label := fmt.Sprintf("%s %d", row.Name, row.ID)
	for _, tc := range []struct {
		level   int32
		stunned bool
	}{
		{60, true},
		{63, false},
	} {
		sim, character := procWeaponWearer(t, 9477, "The Chief's Enforcer", &proto.Target{Name: "target", Level: tc.level}, 0, 0)
		enemy := character.CurrentTarget
		strike := character.GetSpell(core.ActionID{SpellID: 1294339})
		stunSpell := character.GetSpell(core.ActionID{SpellID: 1294340})
		if strike == nil || stunSpell == nil {
			t.Fatal("9477 registers no strike or no stun")
		}
		// The strike misses and is dodged at the plain rates again.
		character.AddStatsDynamic(sim, stats.Stats{stats.PhysicalHitPercent: -character.GetStat(stats.PhysicalHitPercent)})
		for range 100 {
			dealHit(t, sim, character, meleeSwing(&character.Unit))
		}
		metrics := strike.SpellMetrics[enemy.UnitIndex]
		if metrics.Hits+metrics.Crits >= metrics.Casts || stunSpell.SpellMetrics[enemy.UnitIndex].Casts != metrics.Casts {
			t.Fatalf("against level %d the proc cast %d strikes, landed %d and cast %d stuns, want some strikes missed and a stun with each",
				tc.level, metrics.Casts, metrics.Hits+metrics.Crits, stunSpell.SpellMetrics[enemy.UnitIndex].Casts)
		}
		stun := enemy.GetAura(label)
		if got := stun != nil && stun.IsActive(); got != tc.stunned {
			t.Errorf("against level %d the target is stunned %v, want %v", tc.level, got, tc.stunned)
		}
		if tc.stunned && (stun.Duration != row.Duration() || !enemy.PseudoStats.Stunned) {
			t.Errorf("the stun lasts %v and marks the target stunned %v, want the row's %v and stunned", stun.Duration, enemy.PseudoStats.Stunned, row.Duration())
		}
	}
}

// Rumination 278218 answers a white swing's miss of the hand it is in with that hand's own strike, and a
// missed ability with none. The test's copy of 1306682 always procs.
func TestRuminationStrikesAgainAfterItsHandMisses(t *testing.T) {
	const otherWeapon = 278220
	row := editSpellRow(t, 1306682, func(s *spelldata.Spell) { s.ProcChance = 100 })
	for _, tc := range []struct {
		name               string
		slot               proto.ItemSlot
		other              proto.ItemSlot
		own, special, away core.ProcMask
		strikeID, otherID  int32
	}{
		{"main hand", proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand, core.ProcMaskMeleeMHAuto, core.ProcMaskMeleeMHSpecial, core.ProcMaskMeleeOHAuto, 1306683, 1306684},
		{"off hand", proto.ItemSlot_ItemSlotOffHand, proto.ItemSlot_ItemSlotMainHand, core.ProcMaskMeleeOHAuto, core.ProcMaskMeleeOHSpecial, core.ProcMaskMeleeMHAuto, 1306684, 1306683},
	} {
		t.Run(tc.name, func(t *testing.T) {
			equipment := equipping(tc.slot, &proto.ItemSpec{Id: 278218})
			equipment.Items[tc.other] = &proto.ItemSpec{Id: otherWeapon}
			sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, equipment)
			character.AutoAttacks.CancelAutoSwing(sim)
			enemy := character.CurrentTarget
			metrics := func(spellID int32) core.SpellMetrics {
				return character.GetSpell(core.ActionID{SpellID: spellID}).SpellMetrics[enemy.UnitIndex]
			}
			swing := func(mask core.ProcMask, outcome core.HitOutcome) {
				character.OnSpellHitDealt(sim, &core.Spell{ProcMask: mask, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit},
					&core.SpellResult{Target: enemy, Outcome: outcome})
				stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
			}

			swing(tc.own, core.OutcomeHit)
			swing(tc.own, core.OutcomeDodge)
			swing(tc.special, core.OutcomeMiss)
			swing(tc.away, core.OutcomeMiss)
			if got := metrics(tc.strikeID).Casts + metrics(tc.otherID).Casts; got != 0 {
				t.Fatalf("a hit, a dodge, a missed ability and the other hand's miss cast %d strikes, want none", got)
			}

			const misses = 10
			for range misses {
				swing(tc.own, core.OutcomeMiss)
				stepTo(t, sim, sim.CurrentTime+row.ICD())
			}
			if strike := metrics(tc.strikeID); strike.Casts != misses || strike.TotalDamage <= 0 {
				t.Errorf("%d misses cast the hand's strike %d times for %v, want one each with damage", misses, strike.Casts, strike.TotalDamage)
			}
			if got := metrics(tc.otherID).Casts; got != 0 {
				t.Errorf("the misses cast the other hand's strike %d times, want none", got)
			}
		})
	}
}

// Buriza-Do Spike 1309005 strikes a lone enemy once and never strikes the enemy it struck last. The test's copy
// of 1309005 strikes 3 times.
func TestBurizaDoSpikeStrikesAnEnemyOtherThanTheLast(t *testing.T) {
	strikes := int(editSpellRow(t, 1309005, func(s *spelldata.Spell) { s.DamageEffect().ChainTargets = 3 }).DamageEffect().ChainTargets)
	for enemies := 1; enemies <= 3; enemies++ {
		t.Run(fmt.Sprintf("%d enemies", enemies), func(t *testing.T) {
			targets := make([]*proto.Target, enemies)
			for i := range targets {
				targets[i] = &proto.Target{Name: "target", Level: 60}
			}
			sim, character := itemWearerAgainst(t, proto.Class_ClassRogue, equipping(proto.ItemSlot_ItemSlotRanged, &proto.ItemSpec{Id: 278957}), targets...)
			spike := character.GetSpell(core.ActionID{SpellID: 1309005})
			if spike == nil {
				t.Fatal("278957 registers no Buriza-Do Spike")
			}
			var struck []string
			sim.Log = func(message string, vals ...any) {
				if len(vals) > 1 && vals[1] == spike.ActionID && strings.Contains(message, "(SpellSchool: ") {
					struck = append(struck, vals[0].(string))
				}
			}

			var want []string
			if enemies == 1 {
				want = []string{sim.Encounter.ActiveTargetUnits[0].LogLabel()}
			} else {
				for i := range strikes {
					want = append(want, sim.Encounter.ActiveTargetUnits[i%enemies].LogLabel())
				}
			}
			spike.Cast(sim, sim.Encounter.ActiveTargetUnits[0])
			stepTo(t, sim, sim.CurrentTime+spike.TravelTime()+core.SpellBatchWindow)
			if !slices.Equal(struck, want) {
				t.Errorf("the spike struck %v, want %v", struck, want)
			}
		})
	}
}

// Buriza-Do Spike 1309005 misses as a spell less physical and ranged hit and crits at ranged crit for a spell crit, on
// every strike of its chain. The test's copy strikes 3 times for a fixed amount.
func TestBurizaDoSpikeRollsTheSpellMissAndRangedCrit(t *testing.T) {
	editSpellRow(t, 1309005, func(s *spelldata.Spell) {
		s.DamageEffect().ChainTargets = 3
		s.DamageEffect().Variance = 0
	})
	for _, level := range []int32{63, 62} {
		t.Run(fmt.Sprintf("level %d", level), func(t *testing.T) {
			sim, character := itemWearerAgainst(t, proto.Class_ClassRogue, equipping(proto.ItemSlot_ItemSlotRanged, &proto.ItemSpec{Id: 278957}),
				&proto.Target{Name: "target", Level: level}, &proto.Target{Name: "target", Level: level})
			spike := character.GetSpell(core.ActionID{SpellID: 1309005})
			if spike == nil {
				t.Fatal("278957 registers no Buriza-Do Spike")
			}
			// Hit that covers the level 62 miss only with its ranged part, spell hit that would cover the miss alone
			// and must not count, ranged crit far above melee crit, no spell crit.
			character.AddStatsDynamic(sim, stats.Stats{
				stats.PhysicalHitPercent: 4 - character.GetStat(stats.PhysicalHitPercent),
				stats.RangedHitPercent:   2 - character.GetStat(stats.RangedHitPercent),
				stats.SpellHitPercent:    5 - character.GetStat(stats.SpellHitPercent),
				stats.RangedCritPercent:  30 - character.GetStat(stats.RangedCritPercent),
				stats.SpellCritPercent:   -character.GetStat(stats.SpellCritPercent),
			})
			enemy := sim.Encounter.ActiveTargetUnits[0]
			table := character.AttackTables[enemy.UnitIndex]
			hit := (character.GetStat(stats.PhysicalHitPercent) + character.GetStat(stats.RangedHitPercent)) / 100
			wantMiss := max(0, table.BaseSpellMissChance-hit)
			wantCrit := (&core.Spell{Unit: &character.Unit, ProcMask: core.ProcMaskRangedSpecial}).PhysicalCritChance(table)
			const casts = 3000

			for range casts {
				spike.Cast(sim, enemy)
				stepTo(t, sim, sim.CurrentTime+spike.TravelTime()+core.SpellBatchWindow)
			}
			var metrics core.SpellMetrics
			for _, unit := range sim.Encounter.ActiveTargetUnits {
				m := spike.SpellMetrics[unit.UnitIndex]
				metrics.Misses += m.Misses
				metrics.Hits += m.Hits
				metrics.Crits += m.Crits
				metrics.TotalDamage += m.TotalDamage
				metrics.TotalCritDamage += m.TotalCritDamage
			}
			strikes := metrics.Misses + metrics.Hits + metrics.Crits
			if strikes != 3*casts {
				t.Fatalf("%d casts struck %d times, want 3 each", casts, strikes)
			}
			if metrics.Hits == 0 || metrics.Crits == 0 {
				t.Fatalf("the spike landed %d hits and %d crits, want both", metrics.Hits, metrics.Crits)
			}
			if missRate := float64(metrics.Misses) / float64(strikes); math.Abs(missRate-wantMiss) > 0.015 || wantMiss == 0 && metrics.Misses != 0 {
				t.Errorf("the spike missed %.2f%% of its strikes, want %.2f%%", missRate*100, wantMiss*100)
			}
			if critRate := float64(metrics.Crits) / float64(metrics.Hits+metrics.Crits); math.Abs(critRate-wantCrit) > 0.02 {
				t.Errorf("the spike crit on %.2f%% of its landed strikes, want the ranged crit chance %.2f%%", critRate*100, wantCrit*100)
			}
			hitDamage := (metrics.TotalDamage - metrics.TotalCritDamage) / float64(metrics.Hits)
			spellCrit := (&core.Spell{Unit: &character.Unit, DefenseType: core.DefenseTypeMagic, CritMultiplierPct: 1}).CritDamageMultiplier(table)
			if ratio := metrics.TotalCritDamage / float64(metrics.Crits) / hitDamage; math.Abs(ratio-spellCrit) > 1e-9 {
				t.Errorf("a crit dealt %.3f times a hit, want a spell crit's %.3f", ratio, spellCrit)
			}
		})
	}
}

// Matron's Call 278551 summons the Onyxia Whelpling off a landed Flash Heal 2061 and off Renew 139's application,
// never off Renew's ticks, and rests for 1305732's cooldown. The whelpling casts Fireball 1305748 until the summon
// ends. The test's copy of 1305732 procs on every heal.
func TestMatronsCallSummonsTheWhelplingOffHealsOutsideItsCooldown(t *testing.T) {
	cooldown := editSpellRow(t, 1305732, func(s *spelldata.Spell) { s.RPPM = 3600 }).ICD()
	sim, wearer := matronsCallPriest(t)
	enemy := wearer.CurrentTarget
	whelpling := ownedGuardian(&wearer.Character, "Onyxia Whelpling")
	summon := wearer.GetSpell(core.ActionID{SpellID: 1305718})
	flashHeal := wearer.GetSpell(core.ActionID{SpellID: 2061})
	renew := wearer.GetSpell(core.ActionID{SpellID: 139})
	if whelpling == nil || summon == nil || flashHeal == nil || renew == nil {
		t.Fatal("the wearer of 278551 owns no Onyxia Whelpling or 1305718, or knows no Flash Heal or Renew")
	}

	flashHeal.Cast(sim, &wearer.Unit)
	landed := sim.CurrentTime + flashHeal.DefaultCast.CastTime
	duration := spelldata.MustFind(1305718).Duration()
	stepTo(t, sim, landed+duration-time.Millisecond)
	if got := procCasts(sim, summon); got != 1 || !whelpling.IsEnabled() {
		t.Fatalf("a landed Flash Heal summoned %d whelplings, up %v 1 ms before the summon ends, want one up", got, whelpling.IsEnabled())
	}
	if got := whelpling.GetSpell(core.ActionID{SpellID: 1305748}).SpellMetrics[enemy.UnitIndex].Casts; got == 0 {
		t.Error("the whelpling cast no Fireball on the enemy")
	}
	stepTo(t, sim, landed+duration)
	if whelpling.IsEnabled() {
		t.Errorf("the whelpling is still up as the summon's %v run out", duration)
	}

	// Renew goes up and Flash Heal lands inside the cooldown, and Renew ticks on past its end.
	stepTo(t, sim, landed+cooldown-6*time.Second)
	renew.Cast(sim, &wearer.Unit)
	stepTo(t, sim, landed+cooldown-3*time.Second)
	flashHeal.Cast(sim, &wearer.Unit)
	stepTo(t, sim, landed+cooldown+8*time.Second)
	if got := procCasts(sim, summon); got != 1 {
		t.Fatalf("heals inside the cooldown and Renew's ticks after it summoned %d more whelplings, want none", got-1)
	}
	renew.Cast(sim, &wearer.Unit)
	if got := procCasts(sim, summon); got != 2 {
		t.Errorf("Renew's application after the cooldown summoned %d whelplings, want one", got-1)
	}
}

// A healer priest wielding Matron's Call 278551.
func matronsCallPriest(t *testing.T) (*core.Simulation, *priest.Priest) {
	t.Helper()
	return priestWielding(t, 278551, healerPriest())
}

func healerPriest() *proto.Player_HealerPriest {
	return &proto.Player_HealerPriest{HealerPriest: &proto.HealerPriest{
		Options: &proto.HealerPriest_Options{ClassOptions: &proto.PriestOptions{}}}}
}

// A healer priest in the equipment who knows Penance, and an ally in the party.
func penancePriest(t *testing.T, equipment *proto.EquipmentSpec) (*core.Simulation, *priest.Priest, *core.Unit) {
	t.Helper()
	ally := &proto.Player{
		Name: "Ally", Class: proto.Class_ClassPriest, Race: proto.Race_RaceTroll, Equipment: &proto.EquipmentSpec{},
		Consumables: &proto.ConsumesSpec{}, Buffs: &proto.IndividualBuffs{}, Rotation: &proto.APLRotation{},
	}
	core.WithSpec(ally, healerPriest())
	sim, wearer := priestInParty(t, equipment, "000000000000001", healerPriest(), ally)
	return sim, wearer, &sim.Raid.Parties[0].Players[1].GetCharacter().Unit
}

// Casts Penance 1316995 at the priest, at the ally and at the enemy, and checks the procs of an effect that procs on
// every roll: atStart of them as the heal's channel starts and one for each heal bolt as it lands, none off the damage.
func checkPenanceRolls(t *testing.T, sim *core.Simulation, wearer *priest.Priest, ally *core.Unit, atStart int32, procs func() int32) {
	t.Helper()
	heal := wearer.GetSpell(core.ActionID{SpellID: 1316991, Tag: 1})
	bolt := wearer.GetSpell(core.ActionID{SpellID: 1316991})
	harm := wearer.GetSpell(core.ActionID{SpellID: 1316995})
	if heal == nil || bolt == nil || harm == nil {
		t.Fatal("the priest knows no Penance")
	}
	wearer.DistanceFromTarget = 20
	flight, period, count := bolt.TravelTime(), heal.Hot(ally).BaseTickLength, 1+heal.Hot(ally).BaseTickCount
	if flight <= core.SpellBatchWindow || flight >= period-core.SpellBatchWindow {
		t.Fatalf("a bolt flies %v and the next leaves %v after it, want a landing between two launches", flight, period)
	}
	for _, tc := range []struct {
		name       string
		spell      *core.Spell
		target     *core.Unit
		flight     time.Duration
		start, hit int32
	}{
		{"its heal on the priest", heal, &wearer.Unit, 0, atStart, 1},
		{"its heal on an ally", heal, ally, flight, atStart, 1},
		{"its damage", harm, wearer.CurrentTarget, flight, 0, 0},
	} {
		tc.spell.CD.Reset()
		before, start := procs(), sim.CurrentTime
		if !tc.spell.Cast(sim, tc.target) {
			t.Fatalf("Penance did not cast for %s", tc.name)
		}
		if tc.flight > 0 {
			stepTo(t, sim, start+core.SpellBatchWindow)
			if got := procs() - before; got != tc.start {
				t.Errorf("%s procced it %d times before a bolt landed, want %d", tc.name, got, tc.start)
			}
		}
		for bolts := range count {
			stepTo(t, sim, start+time.Duration(bolts)*period+tc.flight+core.SpellBatchWindow)
			if got, want := procs()-before, tc.start+(bolts+1)*tc.hit; got != want {
				t.Errorf("%s procced it %d times once %d bolts landed, want %d", tc.name, got, bolts+1, want)
			}
		}
		stepTo(t, sim, start+time.Duration(count+2)*period)
		if got, want := procs()-before, tc.start+count*tc.hit; got != want {
			t.Errorf("%s procced it %d times in all, want %d", tc.name, got, want)
		}
	}
}

// Matron's Call 278551 rolls once as Penance's heal starts to channel and once for each heal bolt as it lands. The
// test's copies of 1305732 and 1305718 proc on every roll and rest for no cooldown.
func TestMatronsCallRollsPenancesChannelAndEachHealBolt(t *testing.T) {
	editSpellRow(t, 1305732, func(s *spelldata.Spell) { s.RPPM, s.ICDMs = 3600, 0 })
	editSpellRow(t, 1305718, func(s *spelldata.Spell) { s.CategoryCooldownMs = 0 })
	sim, wearer, ally := penancePriest(t, equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 278551}))
	summon := wearer.GetSpell(core.ActionID{SpellID: 1305718})
	if summon == nil {
		t.Fatal("the wearer of 278551 has no 1305718")
	}
	checkPenanceRolls(t, sim, wearer, ally, 1, func() int32 { return procCasts(sim, summon) })
}

// Matron's Call 278551 rolls once on a helpful spell that heals nothing, Power Word: Shield 10901, Fade 10942 and Inner
// Focus 14751, and never on Prayer of Mending 401859's cast or a harmful Smite 585. The test's copies of 1305732 and
// 1305718 proc on every roll and rest for no cooldown.
func TestMatronsCallRollsHelpfulSpellsThatHealNothing(t *testing.T) {
	editSpellRow(t, 1305732, func(s *spelldata.Spell) { s.RPPM, s.ICDMs = 3600, 0 })
	editSpellRow(t, 1305718, func(s *spelldata.Spell) { s.CategoryCooldownMs = 0 })
	sim, wearer := priestInParty(t, equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 278551}), "000000001-00000000000000001", healerPriest())
	summon := wearer.GetSpell(core.ActionID{SpellID: 1305718})
	if summon == nil {
		t.Fatal("the wearer of 278551 has no 1305718")
	}
	for _, tc := range []struct {
		id     int32
		target *core.Unit
		want   int32
	}{
		{10901, &wearer.Unit, 1},
		{10942, &wearer.Unit, 1},
		{401859, &wearer.Unit, 0},
		{585, wearer.CurrentTarget, 0},
		{14751, &wearer.Unit, 1},
	} {
		spell := wearer.GetSpell(core.ActionID{SpellID: tc.id})
		if spell == nil {
			t.Fatalf("the priest knows no %d", tc.id)
		}
		stepTo(t, sim, max(wearer.GCD.ReadyAt(), sim.CurrentTime+time.Millisecond))
		before := procCasts(sim, summon)
		if !spell.Cast(sim, tc.target) {
			t.Fatalf("%d did not cast", tc.id)
		}
		stepTo(t, sim, max(sim.CurrentTime, wearer.Hardcast.Expires)+core.SpellBatchWindow)
		if got := procCasts(sim, summon) - before; got != tc.want {
			t.Errorf("%d summoned %d whelplings, want %d", tc.id, got, tc.want)
		}
	}
}

// Nature's Swiftness, the druid's 17116 and the shaman's 16188, rolls Matron's Call 278551 once and keeps its own buff.
func TestMatronsCallRollsNaturesSwiftness(t *testing.T) {
	editSpellRow(t, 1305732, func(s *spelldata.Spell) { s.RPPM, s.ICDMs = 3600, 0 })
	editSpellRow(t, 1305718, func(s *spelldata.Spell) { s.CategoryCooldownMs = 0 })
	for id, player := range map[int32]*proto.Player{
		17116: {Class: proto.Class_ClassDruid, Race: proto.Race_RaceTauren, TalentsString: "--000000000001",
			Spec: &proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{Options: &proto.FeralBearDruid_Options{}}}},
		16188: {Class: proto.Class_ClassShaman, Race: proto.Race_RaceOrc, TalentsString: "--00000000000001",
			Spec: &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
				Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}},
	} {
		player.Equipment = equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 278551})
		sim := core.NewTestSim(core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, nil, nil), core.MakeSingleTargetEncounter(0))
		agent := sim.Raid.Parties[0].Players[0]
		if bear, ok := agent.(druid.DruidAgent); ok {
			bear.GetDruid().ClearForm(sim)
		}
		wearer := agent.GetCharacter()
		swiftness, summon := wearer.GetSpell(core.ActionID{SpellID: id}), wearer.GetSpell(core.ActionID{SpellID: 1305718})
		if swiftness == nil || summon == nil {
			t.Fatalf("the wearer of 278551 knows no %d or has no 1305718", id)
		}
		if !swiftness.Cast(sim, &wearer.Unit) {
			t.Fatalf("%d did not cast", id)
		}
		if got := procCasts(sim, summon); got != 1 {
			t.Errorf("%d summoned %d whelplings, want 1", id, got)
		}
		if !swiftness.RelatedSelfBuff.IsActive() {
			t.Errorf("%d's own cast used up its buff", id)
		}
	}
}

// Matron's Call 278551 rolls 1305732's procs per minute on a heal's cast time, at least 1.5 s: a 3 s Greater Heal
// 2060 that lands as it takes effect and an instant Renew 139's application. A spell that heals at once and over time
// rolls once. A Greater Heal dealt after its spell took effect, as a Prayer of Mending bounce is, rolls nothing. The
// test's copies of 1305732 and 1305718 rest for no cooldown.
func TestMatronsCallPricesEachHealOnItsCastTime(t *testing.T) {
	editSpellRow(t, 1305732, func(s *spelldata.Spell) { s.ICDMs = 0 })
	editSpellRow(t, 1305718, func(s *spelldata.Spell) { s.CategoryCooldownMs = 0 })
	sim, wearer := matronsCallPriest(t)
	summon := wearer.GetSpell(core.ActionID{SpellID: 1305718})
	greaterHeal := wearer.GetSpell(core.ActionID{SpellID: 2060})
	renew := wearer.GetSpell(core.ActionID{SpellID: 139})
	if summon == nil || greaterHeal == nil || renew == nil {
		t.Fatal("the wearer of 278551 has no 1305718, or knows no Greater Heal or Renew")
	}
	heal := func(spell *core.Spell) {
		wearer.OnHealDealt(sim, spell, &core.SpellResult{Target: &wearer.Unit, Outcome: core.OutcomeHit, Damage: 100})
	}

	const landings = 6000
	for _, tc := range []struct {
		name     string
		castTime time.Duration
		want     float64
		land     func()
	}{
		{"a 3 s heal", 3 * time.Second, castTimeChance(t, 1305732, 3*time.Second), func() {
			wearer.OnApplyEffects(sim, &wearer.Unit, greaterHeal)
			heal(greaterHeal)
		}},
		{"an instant HoT", 0, castTimeChance(t, 1305732, 0), func() { wearer.OnCastComplete(sim, renew) }},
		{"a HoT that also heals at once", 0, castTimeChance(t, 1305732, 0), func() {
			wearer.OnApplyEffects(sim, &wearer.Unit, renew)
			heal(renew)
			wearer.OnCastComplete(sim, renew)
		}},
		{"a heal dealt after its spell took effect", 3 * time.Second, 0, func() {
			wearer.OnApplyEffects(sim, &wearer.Unit, greaterHeal)
			stepTo(t, sim, sim.CurrentTime+time.Millisecond)
			heal(greaterHeal)
		}},
	} {
		before := procCasts(sim, summon)
		for range landings {
			greaterHeal.CurCast.CastTime, renew.CurCast.CastTime = tc.castTime, tc.castTime
			tc.land()
		}
		mean, deviation := tc.want*landings, math.Sqrt(tc.want*(1-tc.want)*landings)
		if got := float64(procCasts(sim, summon) - before); math.Abs(got-mean) > 4*deviation {
			t.Errorf("%d landings of %s summoned %v whelplings, want about %.0f", landings, tc.name, got, mean)
		}
	}
}

// Yjn'raathma, Sword of the Still Wind 278224 casts 1306934's Fire with each 1306933 Frost in Snowy areas only,
// and the stats sheet lists the Fire against Snowy areas in either case.
func TestYjnraathmaAddsItsFireInSnowyAreas(t *testing.T) {
	for _, area := range []proto.AreaType{proto.AreaType_AreaTypeUnknown, proto.AreaType_AreaTypeSnowy} {
		sim, character := itemWearerIn(t, proto.Class_ClassWarrior, equipping(proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 278224}), area)
		character.AutoAttacks.CancelAutoSwing(sim)
		for range 400 {
			dealHit(t, sim, character, meleeSwing(&character.Unit))
		}
		frost := character.GetSpell(core.ActionID{SpellID: 1306933})
		if frost == nil || procCasts(sim, frost) == 0 {
			t.Fatalf("%v: 400 swings cast no 1306933", area)
		}
		var fireCasts int32
		if fire := character.GetSpell(core.ActionID{SpellID: 1306934}); fire != nil {
			fireCasts = procCasts(sim, fire)
		}
		if want := map[bool]int32{true: procCasts(sim, frost), false: 0}[area == proto.AreaType_AreaTypeSnowy]; fireCasts != want {
			t.Errorf("%v: 1306934 cast %d times beside %d Frost casts, want %d", area, fireCasts, procCasts(sim, frost), want)
		}

		playerStats := &proto.PlayerStats{}
		character.FillPlayerStats(playerStats)
		listed := slices.ContainsFunc(playerStats.VersusEffects, func(sheet *proto.VersusEffect) bool {
			return sheet.ItemId == 278224 && slices.Equal(sheet.AreaTypes, []proto.AreaType{proto.AreaType_AreaTypeSnowy})
		})
		if !listed {
			t.Errorf("%v: the stats sheet does not list 278224's Fire against Snowy areas", area)
		}
	}
}

// Pendulum of Doom 9425's swings alternate between its fast state 1293885 and its slow state 1293886: half
// and one and a half times the weapon's swing time. A main-hand special keeps the state, a Windfury Totem
// or Windfury Weapon hit turns it, and the first swing picks either state.
func TestPendulumOfDoomAlternatesItsSwingSpeed(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 9425, 1)
	enemy := character.CurrentTarget
	fast := character.GetAura("Pendulum of Doom - Fast")
	slow := character.GetAura("Pendulum of Doom - Slow")
	if fast == nil || slow == nil {
		t.Fatal("9425 registers no fast or no slow state")
	}
	speed := character.AutoAttacks.MH().SwingSpeed
	fastRow, slowRow := spelldata.MustFind(1293885), spelldata.MustFind(1293886)
	want := map[*core.Aura]time.Duration{
		fast: core.DurationFromSeconds(speed / core.MultiplierFromPercent(fastRow.EffectN(1).Average())),
		slow: core.DurationFromSeconds(speed * core.MultiplierFromPercent(slowRow.EffectN(1).Average())),
	}

	swing := character.AutoAttacks.MHAuto()
	character.AutoAttacks.EnableAutoSwing(sim)
	var swingAt []time.Duration
	var states []*core.Aura
	for range 7 {
		casts := swing.SpellMetrics[enemy.UnitIndex].Casts
		stepWhile(t, sim, func() bool { return swing.SpellMetrics[enemy.UnitIndex].Casts == casts })
		if fast.IsActive() == slow.IsActive() {
			t.Fatalf("after the swing at %v the fast state reads %v and the slow one %v, want one of them", sim.CurrentTime, fast.IsActive(), slow.IsActive())
		}
		swingAt = append(swingAt, sim.CurrentTime)
		states = append(states, core.Ternary(fast.IsActive(), fast, slow))
	}
	for i := 1; i < len(swingAt); i++ {
		if states[i] == states[i-1] {
			t.Errorf("swing %d keeps the %s state of the swing before it, want the other", i, states[i].Label)
		}
		if got := swingAt[i] - swingAt[i-1]; got != want[states[i-1]] {
			t.Errorf("swing %d comes %v after the one that put up %s, want %v", i, got, states[i-1].Label, want[states[i-1]])
		}
	}

	character.AutoAttacks.CancelAutoSwing(sim)
	before := core.Ternary(fast.IsActive(), fast, slow)
	special := &core.Spell{ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit}
	character.OnSpellHitDealt(sim, special, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit})
	if !before.IsActive() {
		t.Errorf("a main-hand special turned the %s state off, want it kept", before.Label)
	}
	totem := &core.Spell{ActionID: core.ActionID{SpellID: 10610}, ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit}
	character.OnSpellHitDealt(sim, totem, &core.SpellResult{Target: enemy, Outcome: core.OutcomeMiss})
	if before.IsActive() {
		t.Errorf("a missed Windfury Totem hit kept the %s state, want the other", before.Label)
	}
	after := core.Ternary(fast.IsActive(), fast, slow)
	weapon := &core.Spell{ActionID: core.ActionID{SpellID: 439440}, ProcMask: core.ProcMaskMeleeMHSpecial, SpellSchool: core.SpellSchoolPhysical, Unit: &character.Unit}
	character.OnSpellHitDealt(sim, weapon, &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit})
	if after.IsActive() {
		t.Errorf("a Windfury Weapon hit kept the %s state, want the other", after.Label)
	}

	firsts := map[string]int{}
	for range 40 {
		fast.Deactivate(sim)
		slow.Deactivate(sim)
		character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit})
		firsts[core.Ternary(fast.IsActive(), fast, slow).Label]++
	}
	if len(firsts) != 2 {
		t.Errorf("40 first swings put up %v, want both states", firsts)
	}
}

func TestPendulumOfDoomSealSetsItsSwingSpeedBack(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassPaladin, 9425, 1)
	enemy := character.CurrentTarget
	fast := character.GetAura("Pendulum of Doom - Fast")
	slow := character.GetAura("Pendulum of Doom - Slow")
	seal := character.GetSpell(core.ActionID{SpellID: sealSpellID})
	otherSeal := character.GetSpell(core.ActionID{SpellID: otherSealSpellID})
	noSeal := character.GetSpell(core.ActionID{SpellID: noSealSpellID})
	own := core.DurationFromSeconds(character.AutoAttacks.MH().SwingSpeed)
	character.AutoAttacks.EnableAutoSwing(sim)

	for _, step := range []struct {
		name string
		do   func()
		sets bool
	}{
		{"a seal cast with no seal up", func() { seal.Cast(sim, &character.Unit) }, true},
		{"the same seal cast again", func() { seal.Cast(sim, &character.Unit) }, true},
		{"a cast of the other seal", func() { otherSeal.Cast(sim, &character.Unit) }, true},
		{"a spell whose aura is no seal", func() { noSeal.Cast(sim, &character.Unit) }, false},
		{"that aura fading", func() { noSeal.RelatedSelfBuff.Deactivate(sim) }, false},
		{"the seal fading", func() { otherSeal.RelatedSelfBuff.Deactivate(sim) }, true},
	} {
		character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: enemy, Outcome: core.OutcomeHit})
		if fast.IsActive() == slow.IsActive() {
			t.Fatalf("before %s a swing left the fast state %v and the slow one %v, want one of them", step.name, fast.IsActive(), slow.IsActive())
		}
		step.do()
		if got := !fast.IsActive() && !slow.IsActive(); got != step.sets {
			t.Errorf("after %s the fast state reads %v and the slow one %v, want %s", step.name, fast.IsActive(), slow.IsActive(), core.Ternary(step.sets, "neither", "the state kept"))
		}
		if got := character.AutoAttacks.MainhandSwingSpeed(); (got == own) != step.sets {
			t.Errorf("after %s the main hand swings every %v, the weapon's own time is %v", step.name, got, own)
		}
	}
}

// Eluvi'tor 284042's Shen'dorei Spirit 1321504 adds Spirit and keeps its share of the Spirit health regen going in
// combat while it is up.
func TestEluvitorKeepsSpiritHealthRegenInCombat(t *testing.T) {
	row := spelldata.MustFind(1321504)
	spirit := row.FirstAura(dbcenums.A_MOD_STAT).Average()
	share := row.FirstAura(dbcenums.A_MOD_REGEN_DURING_COMBAT).Percent()
	if spirit <= 0 || share <= 0 {
		t.Fatalf("the buff's row states %v Spirit and a %v in-combat share, want both above 0", spirit, share)
	}
	sim, character := itemWearer(t, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotMainHand, 284042)
	before := character.GetStats()

	useTrinketAsEntryStates(t, sim, character, 284042, core.CooldownTypeMana)
	buff := character.GetAuraByID(core.ActionID{SpellID: 1321504})
	if buff == nil || !buff.IsActive() || buff.Duration != row.Duration() {
		t.Fatalf("the buff after the use: %v, want it up for the row's duration", buff)
	}
	if got := gained(character, before, stats.Spirit); got < spirit {
		t.Errorf("the buff grants %v Spirit, want at least the row's %v", got, spirit)
	}
	if got := character.PseudoStats.HealthRegenInCombatShare; !statNear(got, share) {
		t.Errorf("the in-combat share of Spirit health regen while the buff is up: %v, want the row's %v", got, share)
	}
	buff.Deactivate(sim)
	if got := character.PseudoStats.HealthRegenInCombatShare; got != 0 {
		t.Errorf("the in-combat share of Spirit health regen after the buff drops: %v, want 0", got)
	}
}

// Blade of Hanna 2801's 1325535 adds a stack of 1325509 for every main-hand white swing, a missed, dodged or
// parried one too.
func TestBladeOfHannaStacksOnEveryMainHandSwing(t *testing.T) {
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 2801, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	stacks := character.GetAuraByID(core.ActionID{SpellID: 1325509})
	if stacks == nil {
		t.Fatal("2801 registers no 1325509")
	}

	for i, outcome := range []core.HitOutcome{core.OutcomeMiss, core.OutcomeDodge, core.OutcomeParry, core.OutcomeHit} {
		character.OnSpellHitDealt(sim, meleeSwing(&character.Unit), &core.SpellResult{Target: character.CurrentTarget, Outcome: outcome})
		if got := stacks.GetStacks(); got != int32(i+1) {
			t.Errorf("after a swing with outcome %v: %d stacks, want %d", outcome, got, i+1)
		}
	}
}

// Torturing Poker 7682 casts 1293429 off its own hand's hits, and off a Shank only in the main hand.
func TestTorturingPokerHearsTheHandThatStruck(t *testing.T) {
	shanks := spelldata.ByName("Shank")
	if len(shanks) == 0 {
		t.Fatal("the spell store holds no Shank")
	}
	const plainSword = 2078
	for _, tc := range []struct {
		name   string
		slots  []*proto.ItemSpec
		struck core.ProcMask
		shank  bool
	}{
		{"main hand", weaponSlots(7682, plainSword), core.ProcMaskMeleeMH, true},
		{"off hand", weaponSlots(plainSword, 7682), core.ProcMaskMeleeOH, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: tc.slots})
			character.AutoAttacks.CancelAutoSwing(sim)
			spell := character.GetSpell(core.ActionID{SpellID: 1293429})
			if spell == nil {
				t.Fatal("7682 registers no 1293429")
			}
			enemy := character.CurrentTarget
			casts := func(mask core.ProcMask, spellID int32) int32 {
				before := spell.SpellMetrics[enemy.UnitIndex].Casts
				character.OnSpellHitDealt(sim, &core.Spell{ActionID: core.ActionID{SpellID: spellID}, ProcMask: mask, DefenseType: core.DefenseTypeMelee, Unit: &character.Unit},
					&core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
				return spell.SpellMetrics[enemy.UnitIndex].Casts - before
			}

			for _, mask := range []core.ProcMask{core.ProcMaskMeleeMHAuto, core.ProcMaskMeleeMHSpecial, core.ProcMaskMeleeOHAuto, core.ProcMaskMeleeOHSpecial} {
				if got, want := casts(mask, 0), core.Ternary[int32](mask.Matches(tc.struck), 1, 0); got != want {
					t.Errorf("a hit of mask %v cast 1293429 %d times, want %d", mask, got, want)
				}
			}
			for _, shank := range shanks {
				if got, want := casts(core.ProcMaskMeleeOHSpecial, shank.ID), core.Ternary[int32](tc.shank, 1, 0); got != want {
					t.Errorf("Shank %d cast 1293429 %d times, want %d", shank.ID, got, want)
				}
			}
		})
	}
}

// Each Torture 1293429 of Torturing Poker 7682 deals its damage plus effect 1 per Tortured 1293451 stack, up to the cap.
func TestTorturingPokerDamageGrowsWithItsStacks(t *testing.T) {
	torture, tortured := spelldata.MustFind(1293429), spelldata.MustFind(1293451)
	base, perStack, maxStacks := torture.DamageEffect().Average(), torture.EffectN(1).BaseValue(), int(tortured.MaxStack)
	if base <= 0 || perStack <= 0 || maxStacks < 2 {
		t.Fatalf("1293429 deals %v and adds %v for up to %d stacks, want all above 0 and 2 stacks at least",
			base, perStack, maxStacks)
	}

	const plainSword = 2078
	sim, character := itemWearerWithEquipment(t, proto.Class_ClassWarrior, &proto.EquipmentSpec{Items: weaponSlots(plainSword, 7682)})
	character.AutoAttacks.CancelAutoSwing(sim)
	character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: 100})
	spell := character.GetSpell(core.ActionID{SpellID: 1293429})
	if spell == nil {
		t.Fatal("7682 registers no 1293429")
	}
	enemy := character.CurrentTarget
	metrics := func() core.SpellMetrics { return spell.SpellMetrics[enemy.UnitIndex] }
	hit := func(mask core.ProcMask) {
		character.OnSpellHitDealt(sim, &core.Spell{ProcMask: mask, DefenseType: core.DefenseTypeMelee, Unit: &character.Unit},
			&core.SpellResult{Target: enemy, Outcome: core.OutcomeHit, Damage: 100})
	}

	for cast := 1; cast <= maxStacks+1; cast++ {
		before := metrics().TotalDamage
		hit(core.ProcMaskMeleeOHAuto)
		want := base + perStack*float64(min(cast-1, maxStacks))
		if got := metrics().TotalDamage - before; math.Abs(got-want) > 1e-9 {
			t.Errorf("cast %d dealt %v, want %v", cast, got, want)
		}
	}
}

// Each proc of Strike of the Hydra 6909 casts Corrosive Poison 1292657 and the two Hydra Strikes its tooltip
// names, once each.
func TestStrikeOfTheHydraCastsThePoisonAndBothHydraStrikes(t *testing.T) {
	strikes := spelldata.MustFind(1292657).RefIDs
	if len(strikes) == 0 {
		t.Fatal("1292657 names no spells, want the Hydra Strikes")
	}
	sim, character := weaponWearer(t, proto.Class_ClassWarrior, 6909, 1)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Strike of the Hydra")
	if proc == nil || proc.Dpm == nil {
		t.Fatal("6909 registers no proc on a procs per minute rate")
	}
	*proc.Dpm = *character.NewFixedProcChanceManager(1, core.ProcMaskMeleeMH)

	dealHit(t, sim, character, meleeSwing(&character.Unit))
	for _, id := range append([]int32{1292657}, strikes...) {
		spell := character.GetSpell(core.ActionID{SpellID: id})
		if spell == nil {
			t.Fatalf("6909 registers no %d", id)
		}
		if got := procCasts(sim, spell); got != 1 {
			t.Errorf("one proc cast %d %d times, want once", id, got)
		}
	}
}

// Spire of Hakkar 10844 rolls 1299948 on each landed harmful spell at its procs per minute, priced on the cast
// time of the landing spell's cast. Each proc puts 1299943's leech on the enemy hit.
func TestSpireOfHakkarLeechesOnLandedHarmfulSpellsOnTheirCastTime(t *testing.T) {
	sim, character := weaponWearerFor(t, proto.Class_ClassDruid, 10844, 1, 14400)
	character.AutoAttacks.CancelAutoSwing(sim)
	proc := character.GetAura("Spire of Hakkar")
	leech := character.GetSpell(core.ActionID{SpellID: 1299943})
	if proc == nil || proc.Dpm != nil || leech == nil {
		t.Fatal("10844 registers no 1299943, or no proc that rolls its own chance")
	}
	checkCastTimeRate(t, sim, character, 1299948, func() int32 { return procCasts(sim, leech) })
}

// Spire of Hakkar's 1299943 states no defense type and lands at no spell hit; Demonfork's 16603 rolls it (EV-0326).
func TestLeechDrainRollsHitOnlyWhereItsSpellStatesADefenseType(t *testing.T) {
	for _, c := range []struct {
		itemID, spellID int32
		misses          bool
	}{{10844, 1299943, false}, {12621, 16603, true}} {
		sim, character := itemWearerAgainst(t, proto.Class_ClassDruid, &proto.EquipmentSpec{Items: weaponSlots(c.itemID, 0)},
			&proto.Target{Name: "target", Level: 63})
		character.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -1000})
		drain := character.GetSpell(core.ActionID{SpellID: c.spellID})
		enemy := character.CurrentTarget
		for range 200 {
			drain.Cast(sim, enemy)
		}
		if misses := drain.SpellMetrics[enemy.UnitIndex].Misses; (misses > 0) != c.misses {
			t.Errorf("%d missed %d of 200 casts at no spell hit, want misses %v", c.spellID, misses, c.misses)
		}
	}
}
