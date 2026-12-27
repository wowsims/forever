//go:build with_db

package forever_test

import (
	"maps"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/core/testagent"
	"github.com/wowsims/forever/sim/druid"
	"github.com/wowsims/forever/sim/druid/feralbear"
	_ "github.com/wowsims/forever/sim/hunter" // registers the hunter's item effects.
	"github.com/wowsims/forever/sim/priest"
	"github.com/wowsims/forever/sim/priest/healer"
	"github.com/wowsims/forever/sim/shaman"
	"github.com/wowsims/forever/sim/shaman/enhancement"
	_ "github.com/wowsims/forever/sim/warrior" // registers the warrior's item effects.
)

// The stand-ins' spells, under the class flags of the spells the items name.
var (
	stubHamstring  = core.ActionID{SpellID: 993101}
	stubArcaneShot = core.ActionID{SpellID: 993102}
	stubMultiShot  = core.ActionID{SpellID: 993103}
	stubPetClaw    = core.ActionID{SpellID: 993104}
)

func init() {
	feralbear.RegisterFeralBearDruid()
	enhancement.RegisterEnhancementShaman()
	priest.RegisterPriest()
	healer.RegisterHealerPriest()

	// The warrior stand-in: a rage bar, which the game files' tenths of rage are read against.
	testagent.Register(proto.Player_ProtectionWarrior{}, proto.Spec_SpecProtectionWarrior, func(player *proto.Player, spec any) {
		player.Spec = spec.(*proto.Player_ProtectionWarrior)
	}, func(agent *testagent.Agent) {
		agent.EnableRageBar(core.RageBarOptions{MaxRage: 100, BaseRageMultiplier: 1})
		hamstring := flatHit(stubHamstring, core.SpellSchoolPhysical, core.ProcMaskMeleeMHSpecial, 4, 1)
		hamstring.RageCost = core.RageCostOptions{Cost: 10}
		agent.RegisterSpell(hamstring)
	})

	// The hunter stand-in, on the warlock's spec because the hunter's is taken by the shot stand-in.
	testagent.Register(proto.Player_Warlock{}, proto.Spec_SpecWarlock, func(player *proto.Player, spec any) {
		player.Spec = spec.(*proto.Player_Warlock)
	}, func(agent *testagent.Agent) {
		agent.EnableManaBar()
		arcaneShot := flatHit(stubArcaneShot, core.SpellSchoolArcane, core.ProcMaskRangedSpecial, 9, 11)
		arcaneShot.ManaCost = core.ManaCostOptions{FlatCost: 100}
		agent.RegisterSpell(arcaneShot)
		agent.RegisterSpell(flatHit(stubMultiShot, core.SpellSchoolPhysical, core.ProcMaskRangedSpecial, 9, 12))
		agent.AddPet(&clawPet{Pet: core.NewPet(core.PetConfig{
			Name: "Claw Pet", Owner: &agent.Character, EnabledOnStart: true,
			BaseStats:       stats.Stats{stats.Health: 1000},
			StatInheritance: func(stats.Stats) stats.Stats { return stats.Stats{} },
		})})
	})
}

// A pet whose claw deals 100 physical damage.
type clawPet struct {
	core.Pet
}

func (p *clawPet) GetPet() *core.Pet                        { return &p.Pet }
func (p *clawPet) ApplyTalents()                            {}
func (p *clawPet) Reset(_ *core.Simulation)                 {}
func (p *clawPet) OnEncounterStart(_ *core.Simulation)      {}
func (p *clawPet) ExecuteCustomRotation(_ *core.Simulation) {}

func (p *clawPet) Initialize() {
	p.Pet.Initialize()
	p.RegisterSpell(flatHit(stubPetClaw, core.SpellSchoolPhysical, core.ProcMaskMeleeMHSpecial, 0, 0))
}

// A spell under the family's bit that always hits for 100 no resistance or armor reduces.
func flatHit(id core.ActionID, school core.SpellSchool, mask core.ProcMask, family int32, bit uint) core.SpellConfig {
	config := core.SpellConfig{
		ActionID:         id,
		SpellSchool:      school,
		ProcMask:         mask,
		Flags:            core.SpellFlagIgnoreResists,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, 100, spell.OutcomeAlwaysHit)
		},
	}
	if family != 0 {
		config.ClassFlags = core.ClassFlags{Family: family, Mask: [4]uint32{1 << bit}}
	}
	return config
}

// The class's stand-in wearing one item, or nothing for item 0, against a level 60 target.
func modWearer(t *testing.T, class proto.Class, slot proto.ItemSlot, itemID int32) (*core.Simulation, *core.Character) {
	t.Helper()
	var spec any = &proto.Player_Warlock{Warlock: &proto.Warlock{}}
	if class == proto.Class_ClassWarrior {
		spec = &proto.Player_ProtectionWarrior{ProtectionWarrior: &proto.ProtectionWarrior{}}
	}
	return wearing(t, class, spec, map[proto.ItemSlot]int32{slot: itemID})
}

// The class on the spec's stand-in wearing the items, against a level 60 target.
func wearing(t *testing.T, class proto.Class, spec any, worn map[proto.ItemSlot]int32) (*core.Simulation, *core.Character) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{Id: worn[proto.ItemSlot(i)]}
	}
	player := &proto.Player{
		Name: "Wearer", Class: class, Race: proto.Race_RaceOrc,
		Equipment:   &proto.EquipmentSpec{Items: items},
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
	}
	core.WithSpec(player, spec)
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}},
		Encounter:  &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

func dealtBy(sim *core.Simulation, unit *core.Unit, id core.ActionID) float64 {
	spell := unit.GetSpell(id)
	target := sim.Encounter.ActiveTargetUnits[0]
	before := spell.SpellMetrics[target.UnitIndex].TotalDamage
	spell.SkipCastAndApplyEffects(sim, target)
	return spell.SpellMetrics[target.UnitIndex].TotalDamage - before
}

// The stub hunter with one trinket, against two level 60 targets.
func hunterTrinketWearer(t *testing.T, trinketID int32) (*core.Simulation, *testHunter) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotTrinket2+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotTrinket1].Id = trinketID
	player := &proto.Player{
		Name: "Wearer", Class: proto.Class_ClassHunter, Race: proto.Race_RaceOrc,
		Equipment: &proto.EquipmentSpec{Items: items},
		Buffs:     &proto.IndividualBuffs{},
		Rotation:  &proto.APLRotation{},
	}
	core.WithSpec(player, &proto.Player_Hunter{Hunter: &proto.Hunter{}})

	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid: &proto.Raid{Parties: []*proto.Party{{
			Players: []*proto.Player{player},
			Buffs:   &proto.PartyBuffs{},
		}}},
		Encounter: &proto.Encounter{Duration: 180, Targets: []*proto.Target{
			{Name: "target", Level: 60}, {Name: "second", Level: 60}}},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*testHunter)
}

// Casts the shot until one lands.
func landShot(t *testing.T, sim *core.Simulation, hunter *testHunter, shot *core.Spell) {
	t.Helper()
	for casts := 0; ; casts++ {
		if casts > 50 {
			t.Fatalf("50 casts of %v and none landed", shot.ActionID)
		}
		shot.SkipCastAndApplyEffects(sim, hunter.CurrentTarget)
		if hunter.last.Landed() {
			return
		}
	}
}

// The cooldown, category and category cooldown the on-use effect in the item's db entry states.
func classItemOnUse(t *testing.T, itemID int32) (time.Duration, int32, time.Duration) {
	t.Helper()
	for _, effect := range core.GetItemByID(itemID).ItemEffects {
		if onUse := effect.GetOnUse(); onUse != nil {
			return core.DurationFromMillis(onUse.CooldownMs), onUse.CategoryId, core.DurationFromMillis(onUse.CategoryCooldownMs)
		}
	}
	t.Fatalf("%d states no on-use effect", itemID)
	return 0, 0, 0
}

// An Enhancement shaman with Maelstrom Weapon, no weapon and one totem, against a level 63 target.
func enhancementShamanWithTotem(t *testing.T, totemID int32) (*core.Simulation, *shaman.Shaman) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotRanged].Id = totemID
	player := &proto.Player{
		Name: "Shaman", Class: proto.Class_ClassShaman, Race: proto.Race_RaceOrc,
		Equipment:     &proto.EquipmentSpec{Items: items},
		Consumables:   &proto.ConsumesSpec{},
		Buffs:         &proto.IndividualBuffs{},
		Rotation:      &proto.APLRotation{},
		TalentsString: "050533102-053030310051012251",
		Spec: &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
			Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}},
		Encounter:  &proto.Encounter{Duration: 25000, Targets: []*proto.Target{{Name: "target", Level: 63}}},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent).GetShaman()
}

// An untalented Shadow priest wearing the items, against an Undead target and a Humanoid one.
func priestWearing(t *testing.T, worn map[proto.ItemSlot]int32) (*core.Simulation, *priest.Priest) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{Id: worn[proto.ItemSlot(i)]}
	}
	player := &proto.Player{
		Name: "Priest", Class: proto.Class_ClassPriest, Race: proto.Race_RaceTroll,
		Equipment:   &proto.EquipmentSpec{Items: items},
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
		Spec: &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{
			Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}},
		Encounter: &proto.Encounter{Duration: 180, Targets: []*proto.Target{
			{Name: "undead", Level: 60, MobType: proto.MobType_MobTypeUndead},
			{Name: "humanoid", Level: 60, MobType: proto.MobType_MobTypeHumanoid}}},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(priest.PriestAgent).GetPriest()
}

// Finery of Infinite Wisdom's 3-piece bonus 26172 raises Shadow Word: Pain's ticks and leaves Mind Blast alone.
func TestFineryOfInfiniteWisdomRaisesShadowWordPain(t *testing.T) {
	sim, wearer := priestWearing(t, map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotMainHand: 21410,
		proto.ItemSlot_ItemSlotFinger1:  21411,
		proto.ItemSlot_ItemSlotBack:     21412,
	})
	target := sim.Encounter.ActiveTargetUnits[1]
	pain := wearer.GetSpell(core.ActionID{SpellID: priest.ShadowWordPainRankMap.Highest().ID})
	blast := wearer.GetSpell(core.ActionID{SpellID: priest.MindBlastRankMap.Highest().ID})
	bonus := wearer.GetAura("Finery of Infinite Wisdom 3P")
	if pain == nil || blast == nil || bonus == nil || !bonus.IsActive() {
		t.Fatalf("Shadow Word: Pain %v, Mind Blast %v, the 3-piece bonus %v: want all three, the bonus up", pain, blast, bonus)
	}

	painWith, blastWith := pain.ExpectedTickDamage(sim, target), blast.ExpectedInitialDamage(sim, target)
	bonus.Deactivate(sim)
	want := pain.ExpectedTickDamage(sim, target) * (1 + spelldata.MustFind(26172).EffectN(1).Percent())
	if !core.WithinToleranceFloat64(want, painWith, 1e-6) {
		t.Errorf("with the 3-piece bonus, Shadow Word: Pain ticks for %v, want %v", painWith, want)
	}
	if blastWithout := blast.ExpectedInitialDamage(sim, target); !core.WithinToleranceFloat64(blastWithout, blastWith, 1e-6) {
		t.Errorf("with the 3-piece bonus, Mind Blast hits for %v, want %v as without it", blastWith, blastWithout)
	}
}

// Raiments of Conviction's 4-piece bonus 1301087 adds spell damage against Undead and nothing against
// a Humanoid.
func TestRaimentsOfConvictionAddSpellDamageAgainstUndead(t *testing.T) {
	versus := func(wearer *priest.Priest, target *core.Unit) float64 {
		return wearer.AttackTables[target.UnitIndex].VersusStats[stats.SpellDamage]
	}
	worn := map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotShoulder: 273922,
		proto.ItemSlot_ItemSlotHands:    273921,
		proto.ItemSlot_ItemSlotLegs:     273920,
	}

	sim, three := priestWearing(t, worn)
	if got := versus(three, sim.Encounter.ActiveTargetUnits[0]); got != 0 {
		t.Errorf("with three pieces, the priest has %v spell damage against Undead, want 0", got)
	}

	worn[proto.ItemSlot_ItemSlotFeet] = 273923
	sim, four := priestWearing(t, worn)
	undead, humanoid := sim.Encounter.ActiveTargetUnits[0], sim.Encounter.ActiveTargetUnits[1]
	if got, want := versus(four, undead), spelldata.MustFind(1301087).EffectN(1).BaseValue(); got != want {
		t.Errorf("with four pieces, the priest has %v spell damage against Undead, want %v", got, want)
	}
	if got := versus(four, humanoid); got != 0 {
		t.Errorf("with four pieces, the priest has %v spell damage against a Humanoid, want 0", got)
	}
}

// A caster tier 1 set's 4-piece bonus adds spell damage against its creature type and no physical
// damage: Manaflare Regalia's 1301079 and The Spiritcaller's Storm's 1301092, both against Elementals.
func TestCasterTierOneFourPieceAddsOnlySpellDamageAgainstElementals(t *testing.T) {
	for _, set := range []struct {
		name  string
		class proto.Class
		bonus int32
		worn  map[proto.ItemSlot]int32
	}{
		{"Manaflare Regalia", proto.Class_ClassMage, 1301079, map[proto.ItemSlot]int32{
			proto.ItemSlot_ItemSlotShoulder: 273906, proto.ItemSlot_ItemSlotHands: 273905,
			proto.ItemSlot_ItemSlotLegs: 273904, proto.ItemSlot_ItemSlotFeet: 273907}},
		{"The Spiritcaller's Storm", proto.Class_ClassShaman, 1301092, map[proto.ItemSlot]int32{
			proto.ItemSlot_ItemSlotShoulder: 276540, proto.ItemSlot_ItemSlotHands: 276539,
			proto.ItemSlot_ItemSlotLegs: 276538, proto.ItemSlot_ItemSlotFeet: 276541}},
	} {
		sim, wearer := itemWearerAgainst(t, set.class, setPieces(set.worn),
			&proto.Target{Name: "elemental", Level: 60, MobType: proto.MobType_MobTypeElemental})
		versus := wearer.AttackTables[sim.Encounter.ActiveTargetUnits[0].UnitIndex].VersusStats
		want := spelldata.MustFind(set.bonus).EffectN(1).BaseValue()
		if got := versus[stats.SpellDamage]; want == 0 || got != want {
			t.Errorf("%s: with four pieces, %v spell damage against an Elemental, want %v", set.name, got, want)
		}
		if got := versus[stats.PhysicalDamage]; got != 0 {
			t.Errorf("%s: with four pieces, %v physical damage against an Elemental, want 0", set.name, got)
		}
	}
}

// Arcane Infused Gem 19336 grants Arcane Infused 23721. A landed Aimed Shot leaves it. The next landed
// Arcane Shot fires Arcane Detonation 23722 at every target and uses it.
func TestArcaneInfusedGemDetonatesOnTheNextArcaneShot(t *testing.T) {
	const gem = 19336
	infused, damage := spelldata.MustFind(23721), spelldata.MustFind(23722).DamageEffect()
	sim, hunter := hunterTrinketWearer(t, gem)
	character := &hunter.Character

	cooldown, category, categoryCooldown := classItemOnUse(t, gem)
	useTrinket(t, sim, character, gem, core.CooldownTypeDPS, cooldown, category, categoryCooldown)
	buff := character.GetAuraByID(core.ActionID{SpellID: infused.ID})
	if buff == nil || !buff.IsActive() || buff.Duration != infused.Duration() {
		t.Fatalf("the gem's buff is %v, want %d up for %v", buff, infused.ID, infused.Duration())
	}
	detonation := character.GetSpell(core.ActionID{SpellID: damage.SpellID})
	if detonation == nil {
		t.Fatalf("the gem registers no Arcane Detonation %d", damage.SpellID)
	}
	results := func(target *core.Unit) int32 {
		m := detonation.SpellMetrics[target.UnitIndex]
		return m.Misses + m.Hits + m.ResistedHits + m.Crits + m.ResistedCrits
	}

	landShot(t, sim, hunter, hunter.aimedShot)
	if !buff.IsActive() || results(character.CurrentTarget) != 0 {
		t.Errorf("a landed Aimed Shot detonated the buff")
	}

	landShot(t, sim, hunter, hunter.arcaneShot)
	if buff.IsActive() {
		t.Errorf("the buff is still up after the Arcane Shot")
	}
	low, high := damage.Min(), damage.Max()
	for _, target := range sim.Encounter.ActiveTargetUnits {
		if got := results(target); got != 1 {
			t.Errorf("the detonation reached %s %d times, want once", target.Label, got)
		}
		if m := detonation.SpellMetrics[target.UnitIndex]; m.Hits == 1 && (m.TotalDamage < low || m.TotalDamage > high) {
			t.Errorf("the detonation hit %s for %v, want %v to %v", target.Label, m.TotalDamage, low, high)
		}
	}
}

// Renataki's Charm of Beasts 19953 resets the shots' cooldowns, and is only worth using while a shot
// is cooling down.
func TestRenatakisCharmOfBeastsResetsTheShots(t *testing.T) {
	const charm = 19953
	sim, hunter := hunterTrinketWearer(t, charm)
	character := &hunter.Character
	hunter.aimedShot.CD = core.Cooldown{Timer: new(core.Timer), Duration: 6 * time.Second}
	hunter.aimedShot.CD.Reset()

	mcd := character.GetMajorCooldown(core.ActionID{ItemID: charm})
	if mcd == nil || mcd.ShouldActivate(sim, character) {
		t.Fatalf("the charm's major cooldown %v would be used with every shot ready", mcd)
	}

	hunter.aimedShot.CD.Use(sim)
	if !mcd.ShouldActivate(sim, character) {
		t.Errorf("the charm would not be used with Aimed Shot cooling down")
	}
	cooldown, category, categoryCooldown := classItemOnUse(t, charm)
	useTrinket(t, sim, character, charm, core.CooldownTypeDPS, cooldown, category, categoryCooldown)
	if !hunter.aimedShot.IsReady(sim) {
		t.Errorf("Aimed Shot is ready in %v after the charm, want now", hunter.aimedShot.TimeToReady(sim))
	}
}

// Old Guard Retaliator 208222's 418509 hears a killing blow, and the next attack gets the crit chance
// its dummy effect states.
func TestOldGuardRetaliatorCritsTheAttackAfterAKill(t *testing.T) {
	sim, warrior := modWearer(t, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotMainHand, 208222)
	target := sim.Encounter.AllTargets[0]
	bonus := spelldata.MustFind(418509).EffectN(1).BaseValue()
	buff := warrior.GetAuraByID(core.ActionID{SpellID: 418509})
	if buff == nil || bonus <= 0 {
		t.Fatalf("208222 registers no buff, or the row states a crit chance of %v", bonus)
	}
	base := warrior.GetStat(stats.PhysicalCritPercent)

	target.Die(sim, 0)
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if buff.IsActive() {
		t.Error("a death with no kill credit put up the buff")
	}

	target.Enable(sim)
	target.Die(sim, 1)
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if got := warrior.GetStat(stats.PhysicalCritPercent) - base; !buff.IsActive() || got != bonus {
		t.Errorf("after a killing blow the buff is up %v and adds %v crit, want up and %v", buff.IsActive(), got, bonus)
	}

	target.Enable(sim)
	dealHit(t, sim, warrior, meleeSwing(&warrior.Unit))
	if got := warrior.GetStat(stats.PhysicalCritPercent); buff.IsActive() || got != base {
		t.Errorf("after the next attack the buff is up %v at %v crit, want gone and %v", buff.IsActive(), got, base)
	}
}

// The PvP plate gloves' 22778 and Rage of Mugamba's 24428 state a flat modifier on Hamstring's cost
// in tenths of rage, which comes off a warrior's Hamstring as whole rage.
func TestPlateGlovesAndRageOfMugambaCutHamstringsRage(t *testing.T) {
	plate := spelldata.MustFind(22778).EffectN(1).Tenths()
	mugamba := spelldata.MustFind(24428).EffectN(1).Tenths()
	_, bare := modWearer(t, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotHands, 0)
	base := bare.GetSpell(stubHamstring).Cost.GetCurrentCost()

	for _, c := range []struct {
		name string
		slot proto.ItemSlot
		item int32
		cut  float64
	}{
		{"Knight-Lieutenant's Plate Gauntlets", proto.ItemSlot_ItemSlotHands, 16406, plate},
		{"Premier Plate Gauntlets", proto.ItemSlot_ItemSlotHands, 272717, plate},
		{"Rage of Mugamba", proto.ItemSlot_ItemSlotNeck, 19577, mugamba},
	} {
		_, warrior := modWearer(t, proto.Class_ClassWarrior, c.slot, c.item)
		if got, want := warrior.GetSpell(stubHamstring).Cost.GetCurrentCost(), base+c.cut; got != want {
			t.Errorf("wearing %s, Hamstring costs %v rage, want %v", c.name, got, want)
		}
	}
}

// The PvP chain gloves' 23157 states a flat modifier on Arcane Shot's mana cost. The Premier chain
// gloves' 28539 raises Multi-Shot's direct damage by its percentage and leaves Arcane Shot alone.
func TestChainGlovesModifyTheirShot(t *testing.T) {
	bareSim, bare := modWearer(t, proto.Class_ClassHunter, proto.ItemSlot_ItemSlotHands, 0)
	baseCost := bare.GetSpell(stubArcaneShot).Cost.GetCurrentCost()
	baseMultiShot := dealtBy(bareSim, &bare.Unit, stubMultiShot)
	baseArcaneShot := dealtBy(bareSim, &bare.Unit, stubArcaneShot)

	_, cheap := modWearer(t, proto.Class_ClassHunter, proto.ItemSlot_ItemSlotHands, 16403)
	if got, want := cheap.GetSpell(stubArcaneShot).Cost.GetCurrentCost(), baseCost+spelldata.MustFind(23157).EffectN(1).Average(); got != want {
		t.Errorf("wearing Knight-Lieutenant's Chain Gauntlets, Arcane Shot costs %v mana, want %v", got, want)
	}

	sim, hunter := modWearer(t, proto.Class_ClassHunter, proto.ItemSlot_ItemSlotHands, 272495)
	want := baseMultiShot * (1 + spelldata.MustFind(28539).EffectN(1).Percent())
	if got := dealtBy(sim, &hunter.Unit, stubMultiShot); !core.WithinToleranceFloat64(want, got, 1e-6) {
		t.Errorf("wearing Premier Chain Gauntlets, Multi-Shot dealt %v, want %v", got, want)
	}
	if got := dealtBy(sim, &hunter.Unit, stubArcaneShot); !core.WithinToleranceFloat64(baseArcaneShot, got, 1e-6) {
		t.Errorf("wearing Premier Chain Gauntlets, Arcane Shot dealt %v, want %v", got, baseArcaneShot)
	}
}

// Ferra's Collar's 22854 adds its amount to Tamed Pet Passive's damage done, which is 0 on its own:
// the pet deals that many percent more, less than the tooltip states.
func TestFerrasCollarRaisesThePetsDamage(t *testing.T) {
	bareSim, bare := modWearer(t, proto.Class_ClassHunter, proto.ItemSlot_ItemSlotTrinket1, 0)
	base := dealtBy(bareSim, &bare.Pets[0].Unit, stubPetClaw)

	sim, hunter := modWearer(t, proto.Class_ClassHunter, proto.ItemSlot_ItemSlotTrinket1, 18355)
	want := base * (1 + spelldata.MustFind(22854).EffectN(1).Percent())
	if got := dealtBy(sim, &hunter.Pets[0].Unit, stubPetClaw); !core.WithinToleranceFloat64(want, got, 1e-6) {
		t.Errorf("wearing Ferra's Collar, the pet's claw dealt %v, want %v", got, want)
	}
}

// Cryptstalker Armor's 4-piece bonus gives the hunter and the pet Stalker's Ally 28758's attack power
// and ranged attack power while the pet is out.
func TestCryptstalkerArmorGivesAttackPowerWhileThePetIsOut(t *testing.T) {
	const stalkersAlly = 28758
	row := spelldata.MustFind(stalkersAlly)
	want := stats.Stats{stats.AttackPower: row.EffectN(1).BaseValue(), stats.RangedAttackPower: row.EffectN(2).BaseValue()}
	if want[stats.AttackPower] == 0 || want[stats.RangedAttackPower] == 0 {
		t.Fatalf("Stalker's Ally states attack power %v and ranged attack power %v, want both above 0",
			want[stats.AttackPower], want[stats.RangedAttackPower])
	}
	attackPowers := func(unit *core.Character) stats.Stats {
		return stats.Stats{stats.AttackPower: unit.GetStat(stats.AttackPower), stats.RangedAttackPower: unit.GetStat(stats.RangedAttackPower)}
	}
	threePieces := map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotHead:     22438,
		proto.ItemSlot_ItemSlotShoulder: 22439,
		proto.ItemSlot_ItemSlotChest:    22436,
	}
	fourPieces := maps.Clone(threePieces)
	fourPieces[proto.ItemSlot_ItemSlotLegs] = 22437
	withPet := &proto.Player_Warlock{Warlock: &proto.Warlock{}}

	// What the hunter and the pet lose when the pet is dismissed, and gain when it is summoned again.
	dismissAndSummon := func(sim *core.Simulation, hunter *core.Character) (lost, gained [2]stats.Stats) {
		pet := hunter.Pets[0]
		if !pet.IsEnabled() {
			t.Fatalf("the pet is not out at the start")
		}
		out := [2]stats.Stats{attackPowers(hunter), attackPowers(&pet.Character)}
		pet.Disable(sim)
		dismissed := [2]stats.Stats{attackPowers(hunter), attackPowers(&pet.Character)}
		pet.Enable(sim, hunter.PetAgents[0])
		back := [2]stats.Stats{attackPowers(hunter), attackPowers(&pet.Character)}
		for i := range out {
			lost[i], gained[i] = out[i].Subtract(dismissed[i]), back[i].Subtract(dismissed[i])
		}
		return lost, gained
	}

	sim, four := wearing(t, proto.Class_ClassHunter, withPet, fourPieces)
	lost, gained := dismissAndSummon(sim, four)
	for i, unit := range []string{"hunter", "pet"} {
		if lost[i] != want {
			t.Errorf("with four pieces, the %s loses %v when the pet is dismissed, want %v", unit, lost[i], want)
		}
		if gained[i] != want {
			t.Errorf("with four pieces, the %s gains %v when the pet returns, want %v", unit, gained[i], want)
		}
	}

	sim, three := wearing(t, proto.Class_ClassHunter, withPet, threePieces)
	lost, _ = dismissAndSummon(sim, three)
	for i, unit := range []string{"hunter", "pet"} {
		if lost[i] != (stats.Stats{}) {
			t.Errorf("with three pieces, the %s loses %v when the pet is dismissed, want nothing", unit, lost[i])
		}
	}

	_, petless := wearing(t, proto.Class_ClassHunter, &proto.Player_Hunter{Hunter: &proto.Hunter{}}, fourPieces)
	if aura := petless.GetAuraByID(core.ActionID{SpellID: stalkersAlly}); aura != nil && aura.IsActive() {
		t.Errorf("with four pieces and no pet, the hunter has Stalker's Ally")
	}
}

// Burning Totem 272433's equip spell 1291077 states a flat duration on Flame Shock: every rank's dot
// lasts that much longer.
func TestBurningTotemExtendsFlameShock(t *testing.T) {
	_, without := enhancementShamanWithTotem(t, 0)
	_, with := enhancementShamanWithTotem(t, 272433)
	if len(without.FlameShock) == 0 {
		t.Fatal("the shaman registers no Flame Shock")
	}

	extension := spelldata.MustFind(1291077).EffectN(1).TimeValue()
	for i, spell := range with.FlameShock {
		base := without.FlameShock[i].Dot(without.CurrentTarget).BaseDuration()
		if got, want := spell.Dot(with.CurrentTarget).BaseDuration(), base+extension; got != want {
			t.Errorf("Flame Shock %v lasts %v with the totem, want %v", spell.ActionID, got, want)
		}
	}
}

// Totem of Charged Flames 263412's equip spell 1270478 states a flat cut on the mana cost of Flame Shock and
// Lightning Bolt: every rank of both costs that much less, and no other spell's cost moves. The shaman is
// untalented, since a percent cost talent scales the cut.
func TestTotemOfChargedFlamesCheapensFlameShockAndLightningBolt(t *testing.T) {
	untalented := func(totem int32) *core.Character {
		spec := &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
			Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}
		_, wearer := wearing(t, proto.Class_ClassShaman, spec, map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotRanged: totem})
		return wearer
	}
	without, with := untalented(0), untalented(263412)
	flat := spelldata.MustFind(1270478).EffectN(1).BaseValue()
	if flat >= 0 {
		t.Fatalf("the totem's row states %v, want a cost cut", flat)
	}

	base := map[core.ActionID]float64{}
	for _, spell := range without.Spellbook {
		if spell.Cost != nil {
			base[spell.ActionID] = spell.Cost.GetCurrentCost()
		}
	}
	cheapened := 0
	for _, spell := range with.Spellbook {
		if spell.Cost == nil {
			continue
		}
		want := base[spell.ActionID]
		if spell.Matches(shaman.SpellMaskFlameShock | shaman.SpellMaskLightningBolt) {
			want += flat
			cheapened++
		}
		if got := spell.Cost.GetCurrentCost(); got != want {
			t.Errorf("%v costs %v with the totem, want %v", spell.ActionID, got, want)
		}
	}
	if cheapened == 0 {
		t.Fatal("the shaman registers no Flame Shock or Lightning Bolt with a cost")
	}
}

// Totem of the Maelstrom 272432 lets a landed Lightning Bolt grant a Maelstrom Weapon stack at the share of the talent's
// rate its dummy 1291078 states, priced on the bolt's own cast time, an instant on 1.5 s (EV-0344).
func TestTotemOfTheMaelstromLetsLightningBoltGrantMaelstromWeapon(t *testing.T) {
	sim, wearer := enhancementShamanWithTotem(t, 272432)
	if wearer.Talents.MaelstromWeapon == 0 {
		t.Fatal("the shaman has no Maelstrom Weapon")
	}
	wearer.AutoAttacks.CancelAutoSwing(sim)
	target := wearer.CurrentTarget

	maelstrom := wearer.GetAuraByID(core.ActionID{SpellID: 408505})
	if maelstrom == nil {
		t.Fatal("no Maelstrom Weapon buff 408505 on the shaman")
	}
	var bolt, chain, overload *core.Spell
	for _, spell := range wearer.Spellbook {
		switch {
		case spell.Matches(shaman.SpellMaskLightningBolt):
			bolt = spell
		case spell.Matches(shaman.SpellMaskChainLightning):
			chain = spell
		case spell.Matches(shaman.SpellMaskLightningBoltOverload):
			overload = spell
		}
	}

	// Counts the times n uses left the buff up.
	gains := func(n int, use func()) int {
		count := 0
		for range n {
			maelstrom.Deactivate(sim)
			use()
			if maelstrom.IsActive() {
				count++
			}
		}
		return count
	}
	cast := func(spell *core.Spell) func() {
		return func() {
			spell.SkipCastAndApplyEffects(sim, target)
			stepTo(t, sim, sim.CurrentTime+time.Second)
		}
	}

	if got := gains(200, cast(chain)) + gains(200, cast(overload)); got != 0 {
		t.Errorf("Chain Lightning and the overload granted Maelstrom Weapon %d times, want never", got)
	}

	ppm := float64(wearer.Talents.MaelstromWeapon) * spelldata.MustFind(408498).EffectN(2).BaseValue() * spelldata.MustFind(1291078).EffectN(1).Percent()
	for _, tc := range []struct {
		name             string
		castTime, priced time.Duration
	}{
		{"instant", 0, 1500 * time.Millisecond},
		{"below the GCD", 500 * time.Millisecond, 500 * time.Millisecond},
		{"above the GCD", 2500 * time.Millisecond, 2500 * time.Millisecond},
	} {
		// Against a level 63 target about one bolt in six misses, so a miss that rolled would show.
		m := &bolt.SpellMetrics[target.UnitIndex]
		landed := -(m.Hits + m.Crits)
		granted := gains(60000, func() {
			bolt.CurCast.CastTime = tc.castTime
			bolt.SkipCastAndApplyEffects(sim, target)
			// The next cast starts while the bolt is in flight.
			bolt.CurCast.CastTime = time.Hour
			stepTo(t, sim, sim.CurrentTime+100*time.Millisecond)
		})
		landed += m.Hits + m.Crits
		want := ppm * tc.priced.Minutes()
		if got := float64(granted) / float64(landed); math.Abs(got-want) > 0.006 {
			t.Errorf("%s: %d of %d landed Lightning Bolts granted a stack, %.3f a bolt, want %.3f", tc.name, granted, landed, got, want)
		}
	}
}

func bearItemRequest() *proto.RaidSimRequest {
	return &proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1, Iterations: 1, IsTest: true},
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name: "Bear", Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf,
			TalentsString: "000000-0000000000010000001",
			Equipment:     &proto.EquipmentSpec{Items: bearItemSlots()},
			Consumables:   &proto.ConsumesSpec{}, Buffs: &proto.IndividualBuffs{}, Rotation: &proto.APLRotation{},
			Spec: &proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{Options: &proto.FeralBearDruid_Options{}}},
		}, &proto.PartyBuffs{}, nil, nil),
		Encounter: &proto.Encounter{Duration: 60, Targets: []*proto.Target{{Name: "target", Level: 60}}},
	}
}

func equippedBear(t *testing.T, items []*proto.ItemSpec) (*core.Simulation, *druid.Druid) {
	t.Helper()
	req := bearItemRequest()
	req.Raid.Parties[0].Players[0].Equipment.Items = items
	return bearFromRequest(t, req)
}

// The request's bear, which swings only when a test deals its hit.
func bearFromRequest(t *testing.T, req *proto.RaidSimRequest) (*core.Simulation, *druid.Druid) {
	t.Helper()
	sim := core.NewSim(req, simsignals.CreateSignals())
	sim.Reset()
	bear := sim.Raid.Parties[0].Players[0].(druid.DruidAgent).GetDruid()
	bear.AutoAttacks.CancelAutoSwing(sim)
	return sim, bear
}

func bearItemSlots() []*proto.ItemSpec {
	items := make([]*proto.ItemSpec, 17)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand].Id = 21188
	return items
}

func TestUrsendrisScalesOnlyItemArmorAcrossForms(t *testing.T) {
	items := bearItemSlots()
	items[proto.ItemSlot_ItemSlotChest].Id = 252484
	items[proto.ItemSlot_ItemSlotRanged].Id = 263435
	sim, bear := equippedBear(t, items)
	aura := bear.GetAuraByID(core.ActionID{SpellID: 1270490})
	if aura == nil || !aura.IsActive() {
		t.Fatal("armor idol is inactive")
	}
	for _, form := range []druid.DruidForm{druid.DireBear, druid.Cat, druid.Humanoid, druid.Bear} {
		bear.ClearForm(sim)
		switch form {
		case druid.DireBear:
			bear.DireBearFormAura.Activate(sim)
		case druid.Bear:
			bear.BearFormAura.Activate(sim)
		case druid.Cat:
			bear.CatFormAura.Activate(sim)
		}
		armor := bear.GetStat(stats.Armor)
		aura.Deactivate(sim)
		equip := bear.EquipStats()
		want := equip[stats.Armor]*spelldata.MustFind(1270490).EffectN(1).Percent() + equip[stats.BonusArmor]*spelldata.MustFind(1270490).EffectN(2).Percent()
		if got := armor - bear.GetStat(stats.Armor); math.Abs(got-want) > 1e-8 {
			t.Errorf("form %v armor delta %g, want %g", form, got, want)
		}
		aura.Activate(sim)
		if math.Abs(bear.GetStat(stats.Armor)-armor) > 1e-8 {
			t.Fatal("idol activation accumulated armor")
		}
	}
	sim.Cleanup()
	sim.Reset()
	if !aura.IsActive() {
		t.Fatal("idol did not reset")
	}
}

func TestUrsendrisReportedArmorMatchesCombat(t *testing.T) {
	req := bearItemRequest()
	player := req.Raid.Parties[0].Players[0]
	player.Equipment.Items[proto.ItemSlot_ItemSlotChest].Id = 252484
	player.Equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = 263435
	sheet := core.ComputeStats(&proto.ComputeStatsRequest{Raid: req.Raid, Encounter: req.Encounter})
	sim := core.NewSim(req, simsignals.CreateSignals())
	sim.Reset()
	bear := sim.Raid.Parties[0].Players[0].GetCharacter()
	want := bear.GetStats().FloorGameStats()[stats.Armor]
	got := sheet.RaidStats.Parties[0].Players[0].FinalStats.Stats[stats.Armor]
	if math.Abs(got-want) > 1e-8 {
		t.Errorf("reported armor %g, combat armor %g", got, want)
	}
}

// Idol of Shifting Tides takes its flat amount off the mana cost of every shapeshift.
func TestIdolOfShiftingTidesCheapensEveryShapeshift(t *testing.T) {
	costs := func(idol int32) []float64 {
		items := bearItemSlots()
		items[proto.ItemSlot_ItemSlotRanged].Id = idol
		_, bear := equippedBear(t, items)
		var formCosts []float64
		for _, form := range []*druid.DruidSpell{bear.CatForm, bear.BearForm, bear.DireBearForm} {
			formCosts = append(formCosts, form.Cost.GetCurrentCost())
		}
		return formCosts
	}
	flat := spelldata.MustFind(1270470).EffectN(1).BaseValue()
	if flat >= 0 {
		t.Fatalf("the idol's row states %v, want a cost cut", flat)
	}
	without, with := costs(0), costs(263411)
	for i := range without {
		if want := without[i] + flat; with[i] != want {
			t.Errorf("shapeshift %d costs %v with the idol, want %v", i, with[i], want)
		}
	}
}

func TestBearItemEffectsFollowEquipmentSwaps(t *testing.T) {
	req := bearItemRequest()
	player := req.Raid.Parties[0].Players[0]
	player.Equipment.Items[proto.ItemSlot_ItemSlotChest].Id = 252484
	player.Equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = 263435
	swapped := bearItemSlots()
	swapped[proto.ItemSlot_ItemSlotRanged].Id = 279251
	player.EnableItemSwap = true
	player.ItemSwap = &proto.ItemSwap{Items: swapped}
	sim := core.NewSim(req, simsignals.CreateSignals())
	sim.Reset()
	bear := sim.Raid.Parties[0].Players[0].(druid.DruidAgent).GetDruid()
	armor := bear.GetAuraByID(core.ActionID{SpellID: 1270490})
	reset := bear.GetAura(spelldata.MustFind(1306483).Name)
	if armor == nil || reset == nil {
		t.Fatal("an equipped or swap effect was not registered")
	}
	if !armor.IsActive() || reset.IsActive() {
		t.Fatal("main equipment activated the wrong effects")
	}
	initialArmor := bear.GetStat(stats.Armor)
	for range 3 {
		bear.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
		if armor.IsActive() || !reset.IsActive() {
			t.Fatal("swapped equipment activated the wrong effects")
		}
		if bear.GetStat(stats.Armor) >= initialArmor {
			t.Fatal("removing the armor idol did not reduce armor")
		}
		bear.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
		if !armor.IsActive() || reset.IsActive() {
			t.Fatal("restoring main equipment activated the wrong effects")
		}
		if math.Abs(bear.GetStat(stats.Armor)-initialArmor) > 1e-8 {
			t.Fatal("repeated swaps accumulated armor")
		}
	}
}

// Enraged Idol's 1291060 states its rage as a flat modifier on Enrage's first effect, in tenths of rage.
func TestEnragedIdolRaisesEveryEnrageTick(t *testing.T) {
	enrage := spelldata.MustFind(5229)
	ticks := float64(rowTickCount(enrage, enrage.PeriodicEffect()))
	gained := func(items []*proto.ItemSpec) float64 {
		sim, bear := equippedBear(t, items)
		before := bear.CurrentRage()
		if !bear.Enrage.Cast(sim, bear.CurrentTarget) {
			t.Fatal("Enrage did not cast")
		}
		stepTo(t, sim, sim.CurrentTime+enrage.Duration()+time.Second)
		return bear.CurrentRage() - before
	}
	bare := gained(bearItemSlots())
	items := bearItemSlots()
	items[proto.ItemSlot_ItemSlotRanged].Id = 272428
	want := ticks * spelldata.MustFind(1291060).EffectN(1).Tenths()
	if got := gained(items) - bare; math.Abs(got-want) > 1e-9 {
		t.Errorf("the idol adds %v rage to Enrage, want %v", got, want)
	}
}

// Feral Combat skill on gear stands in for the weapon's skill while the druid is in an animal form.
func TestFeralCombatSkillOnGearRaisesTheFormsSkill(t *testing.T) {
	skill := spelldata.MustFind(1320726).EffectN(1).BaseValue()
	items := bearItemSlots()
	items[proto.ItemSlot_ItemSlotChest].Id = 280016
	sim, bear := equippedBear(t, items)
	mh := bear.GetMHWeapon()
	if got := core.GetWeaponSkill(&bear.Unit, mh, proto.ItemSlot_ItemSlotMainHand); got != skill {
		t.Errorf("in Dire Bear Form the skill bonus is %v, want %v", got, skill)
	}
	bear.ClearForm(sim)
	if got := core.GetWeaponSkill(&bear.Unit, mh, proto.ItemSlot_ItemSlotMainHand); got != 0 {
		t.Errorf("out of form the skill bonus is %v, want the weapon's own 0", got)
	}
}

func TestUrsineTwinsResetsOnlyFromLandedDirectLacerates(t *testing.T) {
	const lacerateHitID = 414647
	for _, kind := range []string{"hit", "zero", "miss", "periodic", "swipe"} {
		t.Run(kind, func(t *testing.T) {
			items := bearItemSlots()
			items[proto.ItemSlot_ItemSlotRanged].Id = 279251
			sim, bear := equippedBear(t, items)
			resets := 0
			const trials = 1000
			for range trials {
				bear.PrimalBite.CD.Set(sim.CurrentTime + time.Hour)
				result := &core.SpellResult{Target: bear.CurrentTarget, Outcome: core.OutcomeHit, Damage: 100}
				if kind == "miss" {
					result.Outcome = core.OutcomeMiss
					result.Damage = 0
				}
				if kind == "zero" {
					result.Damage = 0
				}
				switch kind {
				case "periodic":
					bear.Unit.OnPeriodicDamageDealt(sim, bear.Lacerate.Spell, result)
				case "swipe":
					bear.Unit.OnSpellHitDealt(sim, bear.Swipe.Spell, result)
				default:
					bear.Unit.OnSpellHitDealt(sim, bear.GetSpell(core.ActionID{SpellID: lacerateHitID}), result)
				}
				until := sim.CurrentTime + 2*core.SpellBatchWindow
				sim.AddPendingAction(&core.PendingAction{NextActionAt: until, OnAction: func(*core.Simulation) {}})
				for sim.CurrentTime < until {
					sim.Step()
				}
				if bear.PrimalBite.CD.IsReady(sim) {
					resets++
				}
			}
			if kind == "hit" || kind == "zero" {
				chance := float64(spelldata.MustFind(1306483).ProcChance) / 100
				want := trials * chance
				if math.Abs(float64(resets)-want) > 5*math.Sqrt(trials*chance*(1-chance)) {
					t.Errorf("Lacerate resets %d, expected around %g", resets, want)
				}
			} else if resets != 0 {
				t.Errorf("%s caused %d resets", kind, resets)
			}
		})
	}
}

func TestFeralCostIdolsFollowEquipment(t *testing.T) {
	_, unmodified := equippedBear(t, bearItemSlots())
	ids := []core.ActionID{
		{SpellID: 9850}, {SpellID: 9904}, {SpellID: 9881, Tag: 1}, {SpellID: 9908},
		{SpellID: 9830}, {SpellID: 9896}, {SpellID: 22829}, {SpellID: 1235827},
	}
	costs := make(map[core.ActionID]float64)
	for _, id := range ids {
		spell := unmodified.GetSpell(id)
		if spell == nil || spell.Cost == nil {
			t.Fatalf("spell %s has no resource cost", id)
		}
		costs[id] = spell.Cost.GetCurrentCost()
	}
	for _, item := range []int32{22397, 23198} {
		t.Run(core.ActionID{ItemID: item}.String(), func(t *testing.T) {
			req := bearItemRequest()
			player := req.Raid.Parties[0].Players[0]
			player.EnableItemSwap = true
			swapped := bearItemSlots()
			swapped[proto.ItemSlot_ItemSlotRanged].Id = item
			player.ItemSwap = &proto.ItemSwap{Items: swapped}
			sim := core.NewSim(req, simsignals.CreateSignals())
			sim.Reset()
			bear := sim.Raid.Parties[0].Players[0].GetCharacter()
			rowID := int32(27851)
			if item == 23198 {
				rowID = 28855
			}
			row := spelldata.MustFind(rowID)
			aura := bear.GetAuraByID(core.ActionID{SpellID: rowID})
			if aura == nil {
				t.Fatal("swap idol aura was not registered")
			}
			check := func(equipped bool) {
				t.Helper()
				if aura.IsActive() != equipped {
					t.Fatal("idol aura does not match equipment")
				}
				for _, id := range ids {
					spell := bear.GetSpell(id)
					want := costs[id]
					affected := item == 22397 && (id.SpellID == 9850 || id.SpellID == 9904) || item == 23198 && (id.SpellID == 9881 || id.SpellID == 9908)
					if equipped && affected {
						amount := row.EffectN(1).BasePoints
						if item == 23198 {
							amount /= 10
						}
						want += float64(amount)
					}
					if got := spell.Cost.GetCurrentCost(); math.Abs(got-want) > 1e-9 {
						t.Errorf("spell %s cost %g, want %g", id, got, want)
					}
				}
			}
			check(false)
			for range 3 {
				bear.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
				check(true)
				bear.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
				check(false)
			}
			bear.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			sim.Cleanup()
			sim.Reset()
			check(false)
		})
	}
}

// Totem of The Undergrove 278440: a Shock cast at an Undead target takes 1307208's time off Stormstrike's
// cooldown, whether it lands or not.
func TestTotemOfTheUndergroveCutsStormstrike(t *testing.T) {
	sim, wearer := enhancementShamanWithTotem(t, 278440)
	wearer.AutoAttacks.CancelAutoSwing(sim)
	cut := spelldata.MustFind(1307208).EffectN(1).TimeValue()
	if cut >= 0 || wearer.Stormstrike == nil {
		t.Fatalf("1307208 states %v, or the shaman has no Stormstrike", cut)
	}
	for mobType, want := range map[proto.MobType]time.Duration{proto.MobType_MobTypeUndead: cut, proto.MobType_MobTypeBeast: 0} {
		wearer.CurrentTarget.MobType = mobType
		for _, shocks := range [][]*core.Spell{wearer.EarthShock, wearer.FlameShock, wearer.FrostShock} {
			ready := sim.CurrentTime + time.Hour
			wearer.Stormstrike.CD.Set(ready)
			shocks[len(shocks)-1].SkipCastAndApplyEffects(sim, wearer.CurrentTarget)
			stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
			if got := wearer.Stormstrike.CD.ReadyAt() - ready; got != want {
				t.Errorf("%v at %v moved Stormstrike by %v, want %v", shocks[len(shocks)-1].ActionID, mobType, got, want)
			}
		}
	}
}

// Totem of Elders 278963: each landed Fire Nova hit moves the end of the Flame Shock on its target by 1308939's first
// effect, and by its second as well on a Beast. It leaves at most Flame Shock's own duration, Call of Flame's share aside.
func TestTotemOfEldersExtendsFlameShock(t *testing.T) {
	sim, wearer := enhancementShamanWithTotem(t, 278963)
	wearer.AutoAttacks.CancelAutoSwing(sim)
	base, beasts := extensionTimes(t, 1308939)
	target := wearer.CurrentTarget
	nova := wearer.GetSpell(wearer.FireNova.ActionID.WithTag(1))
	if nova == nil {
		t.Fatal("the shaman registers no Fire Nova hit")
	}
	for _, flameShock := range wearer.FlameShock {
		dot := flameShock.Dot(target)
		hit := func(outcome core.HitOutcome, damage float64) {
			wearer.Unit.OnSpellHitDealt(sim, nova, &core.SpellResult{Target: target, Outcome: outcome, Damage: damage})
			stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
		}
		own := spelldata.MustFind(flameShock.SpellID).Duration()
		// With room for two hits on a Beast under the cap.
		late := func() time.Duration {
			dot.Apply(sim)
			stepTo(t, sim, dot.ExpiresAt()-own+2*(base+beasts))
			return dot.ExpiresAt()
		}

		target.MobType = proto.MobType_MobTypeUnknown
		end := late()
		hit(core.OutcomeMiss, 0)
		if got := dot.ExpiresAt() - end; got != 0 {
			t.Errorf("a missed Fire Nova moved %v by %v, want nothing", flameShock.ActionID, got)
		}
		hit(core.OutcomeHit, 100)
		hit(core.OutcomeHit, 100)
		if got := dot.ExpiresAt() - end; got != 2*base {
			t.Errorf("two Fire Nova hits moved %v by %v, want %v", flameShock.ActionID, got, 2*base)
		}
		target.MobType = proto.MobType_MobTypeBeast
		end = late()
		hit(core.OutcomeHit, 100)
		if got := dot.ExpiresAt() - end; got != base+beasts {
			t.Errorf("a Fire Nova hit on a Beast moved %v by %v, want %v", flameShock.ActionID, got, base+beasts)
		}

		dot.Apply(sim)
		at := sim.CurrentTime
		hit(core.OutcomeHit, 100)
		if got := dot.ExpiresAt() - at; got < own || got > own+core.SpellBatchWindow {
			t.Errorf("a Fire Nova hit right after %v leaves %v of it, want its own %v", flameShock.ActionID, got, own)
		}
		dot.Deactivate(sim)
	}
}

// Idol of the Wild Court 278460: a Wrath crit moves the end of Insect Swarm and of its hit debuff on the
// target by 1307400's first effect, and by its second as well on a Beast, to at most the full duration left.
func TestIdolOfTheWildCourtExtendsInsectSwarm(t *testing.T) {
	sim, wearer := druidWithIdol(t, 278460, "5232220115201301--5053")
	if wearer.InsectSwarm == nil {
		t.Fatal("the druid has no Insect Swarm")
	}
	// The bear registers no Wrath, so its hit comes under rank 8's id.
	wrath := &core.Spell{ActionID: core.ActionID{SpellID: 9912}, ProcMask: core.ProcMaskSpellDamage, SpellSchool: core.SpellSchoolNature, Unit: &wearer.Unit}
	target := wearer.CurrentTarget
	dot := wearer.InsectSwarm.Dot(target)
	var debuff *core.Aura
	for _, debuffs := range wearer.InsectSwarm.RelatedAuraArrays {
		debuff = debuffs.Get(target)
	}
	apply := func() {
		dot.Apply(sim)
		debuff.Activate(sim)
	}
	base, versus := extensionTimes(t, 1307400)
	for _, tc := range []idolExtensionCase{
		{"a Wrath hit", wrath, core.OutcomeHit, proto.MobType_MobTypeBeast, 0},
		{"another spell's crit", wearer.InsectSwarm.Spell, core.OutcomeCrit, proto.MobType_MobTypeBeast, 0},
		{"a Wrath crit", wrath, core.OutcomeCrit, proto.MobType_MobTypeUnknown, base},
		{"a Wrath crit on a Beast", wrath, core.OutcomeCrit, proto.MobType_MobTypeBeast, base + versus},
	} {
		checkIdolExtension(t, sim, wearer, tc, apply, dot.Aura, debuff)
	}
}

// Idol of Primal Attraction 278969: each landed Shred moves the end of Rake on the target by 1309062's first effect,
// and by its second as well on a Demon, to at most the full duration left.
func TestIdolOfPrimalAttractionExtendsRake(t *testing.T) {
	sim, wearer := druidWithIdol(t, 278969, "")
	target := wearer.CurrentTarget
	dot := wearer.Rake.Dot(target)
	base, versus := extensionTimes(t, 1309062)
	for _, tc := range []idolExtensionCase{
		{"a missed Shred", wearer.Shred.Spell, core.OutcomeMiss, proto.MobType_MobTypeDemon, 0},
		{"a Claw", wearer.Claw.Spell, core.OutcomeHit, proto.MobType_MobTypeDemon, 0},
		{"a Shred", wearer.Shred.Spell, core.OutcomeHit, proto.MobType_MobTypeBeast, base},
		{"a Shred crit", wearer.Shred.Spell, core.OutcomeCrit, proto.MobType_MobTypeUnknown, base},
		{"a Shred on a Demon", wearer.Shred.Spell, core.OutcomeHit, proto.MobType_MobTypeDemon, base + versus},
	} {
		checkIdolExtension(t, sim, wearer, tc, func() { dot.Apply(sim) }, dot.Aura)
	}

	// A Shred puts up no Rake.
	dot.Deactivate(sim)
	wearer.Unit.OnSpellHitDealt(sim, wearer.Shred.Spell, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 100})
	stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	if dot.IsActive() {
		t.Error("a Shred put up a Rake that was not there")
	}
}

func druidWithIdol(t *testing.T, idol int32, talents string) (*core.Simulation, *druid.Druid) {
	t.Helper()
	req := bearItemRequest()
	player := req.Raid.Parties[0].Players[0]
	if talents != "" {
		player.TalentsString = talents
	}
	player.Equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = idol
	return bearFromRequest(t, req)
}

// The time a relic's equip spell adds, and the time it adds on top against the creatures it names.
func extensionTimes(t *testing.T, id int32) (base, versus time.Duration) {
	t.Helper()
	row := spelldata.MustFind(id)
	base, versus = row.EffectN(1).TimeValue(), row.EffectN(2).TimeValue()
	if base <= 0 || versus <= 0 {
		t.Fatalf("%d states %v and %v, want both", id, base, versus)
	}
	return base, versus
}

type idolExtensionCase struct {
	name    string
	spell   *core.Spell
	outcome core.HitOutcome
	mobType proto.MobType
	want    time.Duration
}

// Checks what a hit moves the end of each aura by, twice over with room under the full duration, and that the full
// duration is left after one right after the cast.
func checkIdolExtension(t *testing.T, sim *core.Simulation, wearer *druid.Druid, tc idolExtensionCase, apply func(), auras ...*core.Aura) {
	t.Helper()
	target := wearer.CurrentTarget
	target.MobType = tc.mobType
	hit := func() {
		wearer.Unit.OnSpellHitDealt(sim, tc.spell, &core.SpellResult{Target: target, Outcome: tc.outcome, Damage: 100})
		stepTo(t, sim, sim.CurrentTime+core.SpellBatchWindow)
	}
	ends := func() (at []time.Duration) {
		for _, aura := range auras {
			at = append(at, aura.ExpiresAt())
		}
		return at
	}

	apply()
	stepTo(t, sim, sim.CurrentTime+2*tc.want)
	before := ends()
	hit()
	hit()
	for i, end := range ends() {
		if got := end - before[i]; got != 2*tc.want {
			t.Errorf("%s twice moved %v by %v, want %v", tc.name, auras[i].ActionID, got, 2*tc.want)
		}
	}

	apply()
	before = ends()
	hit()
	for i, end := range ends() {
		if got := end - before[i]; got < 0 || got > core.SpellBatchWindow {
			t.Errorf("%s right after the cast moved %v by %v, want the full duration left", tc.name, auras[i].ActionID, got)
		}
	}
}
