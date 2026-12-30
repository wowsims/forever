package shared

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

const alchemistsStoneID int32 = 13503

func init() {
	registerConsumableTester(proto.Player_Warlock{}, proto.Spec_SpecWarlock, func(c *testCaster) {
		c.EnableManaBar()
	})
	registerConsumableTester(proto.Player_ProtectionWarrior{}, proto.Spec_SpecProtectionWarrior, func(c *testCaster) {
		c.EnableRageBar(core.RageBarOptions{MaxRage: 100, BaseRageMultiplier: 1})
	})
	registerConsumableTester(proto.Player_FeralCatDruid{}, proto.Spec_SpecFeralCatDruid, func(c *testCaster) {
		c.EnableEnergyBar(core.EnergyBarOptions{MaxEnergy: 100, MaxComboPoints: 5, UnitClass: proto.Class_ClassDruid})
	})
}

func registerConsumableTester(options any, spec proto.Spec, enable func(*testCaster)) {
	core.RegisterAgentFactory(options, spec, func(character *core.Character, _ *proto.Player, _ *proto.Raid) core.Agent {
		c := &testCaster{Character: *character}
		enable(c)
		return c
	})
}

func manaUser() *proto.Player {
	return &proto.Player{Class: proto.Class_ClassWarlock, Race: proto.Race_RaceHuman, Spec: &proto.Player_Warlock{}}
}

func rageUser() *proto.Player {
	return &proto.Player{Class: proto.Class_ClassWarrior, Race: proto.Race_RaceHuman, Spec: &proto.Player_ProtectionWarrior{}}
}

func energyUser() *proto.Player {
	return &proto.Player{Class: proto.Class_ClassDruid, Race: proto.Race_RaceNightElf, Spec: &proto.Player_FeralCatDruid{}}
}

type testConsumable struct {
	id             int32
	consumableType proto.ConsumableType
	effect         *proto.ItemEffect
}

const (
	potion   = proto.ConsumableType_ConsumableTypePotion
	conjured = proto.ConsumableType_ConsumableTypeConjured
	other    = proto.ConsumableType_ConsumableTypeOther
)

// The player with the consumables in its spec, registered through the potion builder.
func newConsumableSim(t *testing.T, player *proto.Player, consumes *proto.ConsumesSpec, trinket int32, consumables ...testConsumable) (*core.Simulation, *testCaster) {
	t.Helper()
	return newConsumableSimAgainst(t, player, consumes, trinket, 1, consumables...)
}

// The same against the given number of targets.
func newConsumableSimAgainst(t *testing.T, player *proto.Player, consumes *proto.ConsumesSpec, trinket int32, targetCount int, consumables ...testConsumable) (*core.Simulation, *testCaster) {
	t.Helper()
	targets := make([]*proto.Target, targetCount)
	for i := range targets {
		targets[i] = &proto.Target{Name: "target", Level: 60}
	}
	return newConsumableSimIn(t, player, consumes, trinket, &proto.Encounter{Targets: targets, Duration: 600}, consumables...)
}

// The same in the encounter.
func newConsumableSimIn(t *testing.T, player *proto.Player, consumes *proto.ConsumesSpec, trinket int32, encounter *proto.Encounter, consumables ...testConsumable) (*core.Simulation, *testCaster) {
	t.Helper()
	for _, c := range consumables {
		core.AddToDatabase(&proto.SimDatabase{Consumables: []*proto.Consumable{{Id: c.id, Name: "Test Consumable",
			Type: c.consumableType, ItemEffects: []*proto.ItemEffect{c.effect}}}})
		NewSpellDataOnUseConsumable(c.id)
	}

	items := core.EmptyItemSpecs()
	if trinket != 0 {
		core.AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{{Id: trinket, Name: "Test Trinket",
			Type: proto.ItemType_ItemTypeTrinket, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {}}}}})
		items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{Id: trinket}
	}

	player.Name = "Drinker"
	player.Buffs = &proto.IndividualBuffs{}
	player.Equipment = &proto.EquipmentSpec{Items: items}
	player.Consumables = consumes
	player.Profession1 = proto.Profession_Alchemy
	player.Rotation = &proto.APLRotation{}

	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{
		Players: []*proto.Player{player},
		Buffs:   &proto.PartyBuffs{},
	}}}, encounter)

	caster := sim.Raid.Parties[0].Players[0].(*testCaster)
	caster.AddStatsDynamic(sim, stats.Stats{
		stats.SpellHitPercent:  100,
		stats.SpellCritPercent: -caster.GetStat(stats.SpellCritPercent),
	})
	caster.RemoveHealth(sim, caster.MaxHealth()/2)
	return sim, caster
}

func consumableSpell(t *testing.T, caster *testCaster, itemID int32) *core.Spell {
	t.Helper()
	spell := caster.GetSpell(core.ActionID{ItemID: itemID})
	if spell == nil {
		t.Fatalf("consumable %d registered no spell", itemID)
	}
	return spell
}

func gainedBy(caster *testCaster, itemID int32) float64 {
	for _, r := range caster.Metrics.ToProto().Resources {
		if r.Id.GetItemId() == itemID {
			return r.ActualGain
		}
	}
	return 0
}

// Major Mana Potion 13444 casts 17531. The spec's resource potion is a major cooldown the manager holds
// until the whole gain fits. Another potion the spec lists is only a spell.
func TestPotionRestoresManaOnThePotionCategory(t *testing.T) {
	const resourceID, otherID int32 = 992001, 992002
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ResourcePotId: resourceID, Potions: []int32{otherID}}, 0,
		testConsumable{resourceID, potion, testOnUse(17531, 0, 4, 120000)},
		testConsumable{otherID, potion, testOnUse(17531, 0, 4, 120000)})
	potion, other := consumableSpell(t, drinker, resourceID), consumableSpell(t, drinker, otherID)

	mcd := drinker.GetInitialMajorCooldown(potion.ActionID)
	if mcd.Spell != potion || !mcd.Type.Matches(core.CooldownTypeMana) {
		t.Fatalf("the resource potion is not a mana major cooldown: %v", mcd.Type)
	}
	if !potion.Flags.Matches(core.SpellFlagPotion) {
		t.Errorf("flags: resource potion %v", potion.Flags)
	}
	if drinker.GetInitialMajorCooldown(other.ActionID).Spell != nil {
		t.Errorf("the other potion is a major cooldown")
	}
	if mcd.ShouldActivate(sim, &drinker.Character) {
		t.Errorf("the potion would be drunk on a full bar")
	}

	drinker.SpendMana(sim, drinker.CurrentMana()-100, drinker.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
	if !mcd.ShouldActivate(sim, &drinker.Character) {
		t.Errorf("the potion would not be drunk at 100 mana")
	}
	potion.Cast(sim, &drinker.Unit)
	start := sim.CurrentTime
	gain := spelldata.MustFind(17531).ProcEnergizeEffect()
	needAmount(t, "17531's mana", gain.Max())
	if got := drinker.CurrentMana() - 100; got < gain.Min() || got > gain.Max() {
		t.Errorf("the potion restored %v, want %v to %v", got, gain.Min(), gain.Max())
	}
	if offCooldown(sim, other) {
		t.Errorf("the other potion is usable while category 4 runs")
	}
	stepPast(t, sim, start+120*time.Second)
	if !offCooldown(sim, other) || !offCooldown(sim, potion) {
		t.Errorf("the potions are not usable once category 4's 120 s ran out")
	}
}

// Mighty Rage Potion 13442 casts 17528: E_ENERGIZE into rage, stated in tenths, and A_MOD_STAT Strength.
func TestPotionGivesRageAndItsStrength(t *testing.T) {
	const potionID int32 = 992003
	sim, drinker := newConsumableSim(t, rageUser(), &proto.ConsumesSpec{ResourcePotId: potionID}, 0,
		testConsumable{potionID, potion, testOnUse(17528, 0, 4, 120000)})
	potion := consumableSpell(t, drinker, potionID)
	strength := drinker.GetStat(stats.Strength)
	row := spelldata.MustFind(17528)
	rage, buff := row.ProcEnergizeEffect(), row.FirstAura(dbcenums.A_MOD_STAT).Mean()
	needAmount(t, "17528's rage", rage.Max())
	needAmount(t, "17528's Strength", buff)

	potion.Cast(sim, &drinker.Unit)
	if got, low, high := drinker.CurrentRage(), rage.Min()/10, rage.Max()/10; got < low || got > high {
		t.Errorf("rage after the potion is %v, want %v to %v, a tenth of the row's roll", got, low, high)
	}
	if got := drinker.GetStat(stats.Strength) - strength; got != buff {
		t.Errorf("the potion gave %v Strength, want %v", got, buff)
	}
	if potion.RelatedSelfBuff == nil || potion.RelatedSelfBuff.Duration != row.Duration() {
		t.Fatalf("the potion's buff is not the row's %v aura", row.Duration())
	}
	stepPast(t, sim, sim.CurrentTime+row.Duration()+time.Millisecond)
	if got := drinker.GetStat(stats.Strength); got != strength {
		t.Errorf("Strength after the buff ran out is %v, want %v", got, strength)
	}
}

// Demonic Rune 12662 casts 16666: E_ENERGIZE mana and E_SCHOOL_DAMAGE Shadow to the user.
func TestConjuredRuneRestoresManaAtTheCostOfLife(t *testing.T) {
	const runeID, otherID int32 = 992004, 992005
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ConjuredId: otherID, ConjuredItems: []int32{runeID, otherID}}, 0,
		testConsumable{runeID, conjured, testOnUse(16666, -1, 1153, 120000)},
		testConsumable{otherID, conjured, testOnUse(10058, 0, 1153, 120000)})
	rune, other := consumableSpell(t, drinker, runeID), consumableSpell(t, drinker, otherID)

	drinker.SpendMana(sim, drinker.CurrentMana()-100, drinker.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
	if mcd := drinker.GetInitialMajorCooldown(rune.ActionID); !mcd.DisableAutocast {
		t.Errorf("the rune would be used while another conjured item is the spec's")
	}
	if !rune.Flags.Matches(core.SpellFlagConjured) {
		t.Errorf("the rune is not flagged conjured")
	}

	gain, damage := spelldata.MustFind(16666).ProcEnergizeEffect(), spelldata.MustFind(16666).CasterDamageEffect()
	needAmount(t, "16666's mana", gain.Max())
	needAmount(t, "16666's damage to the user", damage.Max())
	health := drinker.CurrentHealth()
	rune.Cast(sim, &drinker.Unit)
	if got := drinker.CurrentMana() - 100; got < gain.Min() || got > gain.Max() {
		t.Errorf("the rune restored %v, want %v to %v", got, gain.Min(), gain.Max())
	}
	if lost := health - drinker.CurrentHealth(); lost < damage.Min() || lost > damage.Max() {
		t.Errorf("the rune cost %v health, want %v to %v", lost, damage.Min(), damage.Max())
	}
	if offCooldown(sim, other) {
		t.Errorf("the mana gem is usable while category 1153 runs")
	}
}

// 16666's damage to the user lands however poor the user's spell hit, and counts no cast of its own.
func TestConjuredRuneAlwaysHitsTheUser(t *testing.T) {
	const runeID int32 = 992031
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ConjuredId: runeID, ConjuredItems: []int32{runeID}}, 0,
		testConsumable{runeID, conjured, testOnUse(16666, -1, 1153, 120000)})
	drinker.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -1000})
	rune := consumableSpell(t, drinker, runeID)
	self := drinker.GetSpell(core.ActionID{ItemID: runeID}.WithTag(1))
	damage := spelldata.MustFind(16666).CasterDamageEffect()

	for range 20 {
		rune.SharedCD.Reset()
		health := drinker.CurrentHealth()
		rune.Cast(sim, &drinker.Unit)
		if lost := health - drinker.CurrentHealth(); lost < damage.Min() {
			t.Errorf("the rune cost %v health, want at least %v", lost, damage.Min())
		}
		drinker.GainHealth(sim, drinker.MaxHealth(), self.HealthMetrics(&drinker.Unit))
	}
	if casts := self.SpellMetrics[drinker.UnitIndex].Casts; casts != 0 {
		t.Errorf("the rune's hit on its user counted %d casts, want none", casts)
	}
}

// 16666 with no defense type: the user's Shadow resistance takes nothing off its damage to the user, and the user's
// Spell Piercing adds nothing to it.
func TestConjuredRuneMeetsNoResistanceWithNoDefenseType(t *testing.T) {
	const uses = 200
	for _, tc := range []struct {
		name   string
		runeID int32
		bonus  stats.Stats
	}{
		{"Shadow resistance", 992033, stats.Stats{stats.ShadowResistance: 200}},
		{"Spell Piercing", 992034, stats.Stats{stats.SpellPiercing: 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editRow(t, 16666, func(s *spelldata.Spell) { s.DefenseType = core.DefenseTypeNone })
			sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ConjuredId: tc.runeID, ConjuredItems: []int32{tc.runeID}}, 0,
				testConsumable{tc.runeID, conjured, testOnUse(16666, -1, 1153, 120000)})
			drinker.AddStatsDynamic(sim, tc.bonus)
			rune := consumableSpell(t, drinker, tc.runeID)
			self := drinker.GetSpell(core.ActionID{ItemID: tc.runeID}.WithTag(1))

			for range uses {
				rune.SharedCD.Reset()
				rune.Cast(sim, &drinker.Unit)
				drinker.GainHealth(sim, drinker.MaxHealth(), self.HealthMetrics(&drinker.Unit))
			}
			m := self.SpellMetrics[drinker.UnitIndex]
			if landed := m.Hits + m.Crits; landed != uses {
				t.Fatalf("%d of %d uses hit the user", landed, uses)
			}
			if moved := m.ResistedHits + m.ResistedCrits + m.PiercedHits + m.PiercedCrits; moved > 0 {
				t.Errorf("%d of %d hits on the user were resisted or pierced, want none", moved, uses)
			}
		})
	}
}

// 16666 with no defense type and no spread: its damage to the user crits at the class base spell crit alone, for 200%.
func TestConjuredRuneCritsTheUserAtTheClassBaseSpellCrit(t *testing.T) {
	const runeID int32 = 992032
	const hits = 20000
	editRow(t, 16666, func(s *spelldata.Spell) {
		s.DefenseType = core.DefenseTypeNone
		for i := range s.Effects {
			s.Effects[i].Variance = 0
		}
	})
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ConjuredId: runeID, ConjuredItems: []int32{runeID}}, 0,
		testConsumable{runeID, conjured, testOnUse(16666, -1, 1153, 120000)})
	base := drinker.GetBaseStats()[stats.SpellCritPercent]
	if base <= 0 {
		t.Fatalf("the user's class has no base spell crit")
	}
	drinker.AddStatsDynamic(sim, stats.Stats{stats.SpellCritPercent: 40, stats.Intellect: 2000})
	self := drinker.GetSpell(core.ActionID{ItemID: runeID}.WithTag(1))

	for range hits {
		self.ApplyEffects(sim, &drinker.Unit, self)
		drinker.GainHealth(sim, drinker.MaxHealth(), self.HealthMetrics(&drinker.Unit))
	}
	metrics := self.SpellMetrics[drinker.UnitIndex]
	if rate := 100 * float64(metrics.Crits) / hits; math.Abs(rate-base) > 0.5 {
		t.Errorf("the hit crit %.2f%% of the time at %.2f%% spell crit, want the class base %.2f%%", rate, drinker.GetStat(stats.SpellCritPercent), base)
	}
	hit := (metrics.TotalDamage - metrics.TotalCritDamage) / float64(metrics.Hits)
	if crit := metrics.TotalCritDamage / float64(metrics.Crits); math.Abs(crit/hit-2) > 1e-9 {
		t.Errorf("a crit dealt %v× a hit, want 2×", crit/hit)
	}
}

// Thistle Tea 7676 casts 9512, E_ENERGIZE into energy, here a copy with no spread.
func TestConjuredTeaRestoresAFlatAmountOfEnergy(t *testing.T) {
	const teaID int32 = 992006
	withoutSpread(t, 9512)
	gain := spelldata.MustFind(9512).ProcEnergizeEffect().Average()
	needAmount(t, "9512's energy", gain)
	sim, drinker := newConsumableSim(t, energyUser(), &proto.ConsumesSpec{ConjuredId: teaID, ConjuredItems: []int32{teaID}}, 0,
		testConsumable{teaID, conjured, testOnUse(9512, 300000, 1153, 120000)})
	tea := consumableSpell(t, drinker, teaID)
	mcd := drinker.GetInitialMajorCooldown(tea.ActionID)

	drinker.SpendEnergy(sim, drinker.CurrentEnergy(), drinker.EnergyRefundMetrics)
	if !mcd.ShouldActivate(sim, &drinker.Character) || !mcd.Type.Matches(core.CooldownTypeDPS) {
		t.Errorf("the tea is not a DPS cooldown used on an empty bar: %v", mcd.Type)
	}
	tea.Cast(sim, &drinker.Unit)
	if got, want := drinker.CurrentEnergy(), min(gain, drinker.MaximumEnergy()); got != want {
		t.Errorf("energy after the tea is %v, want %v", got, want)
	}
	if got := tea.CD.ReadyAt(); got != sim.CurrentTime+300*time.Second {
		t.Errorf("the tea is ready again at %v, want 300 s on", got)
	}
}

// Razorlash Root 17747 casts 21955: A_PERIODIC_HEAL and A_PERIODIC_ENERGIZE mana.
func TestConjuredRootHealsAndRestoresManaOverTime(t *testing.T) {
	const rootID int32 = 992007
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ConjuredItems: []int32{rootID}}, 0,
		testConsumable{rootID, conjured, testOnUse(21955, 0, 1153, 120000)})
	root := consumableSpell(t, drinker, rootID)
	row := spelldata.MustFind(21955)
	overTime := func(e *spelldata.Effect) (float64, int) {
		if e.Period() <= 0 || row.Duration() < e.Period() || e.Average() == 0 {
			t.Fatalf("21955 ticks %v every %v for %v, nothing to check", e.Average(), e.Period(), row.Duration())
		}
		return e.Average(), int(row.Duration() / e.Period())
	}
	healPer, healTicks := overTime(row.FirstAura(dbcenums.A_PERIODIC_HEAL))
	manaPer, manaTicks := overTime(row.FirstAura(dbcenums.A_PERIODIC_ENERGIZE))

	drinker.SpendMana(sim, 2000, drinker.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
	root.Cast(sim, &drinker.Unit)
	stepPast(t, sim, sim.CurrentTime+row.Duration()+time.Millisecond)

	if got, want := gainedBy(drinker, rootID), manaPer*float64(manaTicks); got != want {
		t.Errorf("the root restored %v mana, want %d ticks of %v", got, manaTicks, manaPer)
	}
	if got, want := root.SpellMetrics[drinker.UnitIndex].TotalHealing, healPer*float64(healTicks); got != want {
		t.Errorf("the root healed %v, want %d ticks of %v", got, healTicks, healPer)
	}
}

// Restored Mana Potion 282013 casts 1312702, E_ENERGIZE_PCT: a share of the maximum.
func TestPotionRestoresAShareOfTheBar(t *testing.T) {
	const potionID int32 = 992008
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{Potions: []int32{potionID}}, 0,
		testConsumable{potionID, potion, testOnUse(1312702, 0, 4, 120000)})
	share := spelldata.MustFind(1312702).FindEffect(dbcenums.E_ENERGIZE_PCT, 0, int32(dbcenums.POWER_MANA)).Percent()

	drinker.SpendMana(sim, drinker.CurrentMana(), drinker.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
	consumableSpell(t, drinker, potionID).Cast(sim, &drinker.Unit)
	if got, want := drinker.CurrentMana(), drinker.MaxMana()*share; share <= 0 || math.Abs(got-want) > 1e-6 {
		t.Errorf("mana after the potion is %v, want %v, the row's %v of the maximum", got, want, share)
	}
}

// A test potion whose on-use states cooldown -1, category 0 and category cooldown -1, as Minor
// Spellblasting Potion 250932's does, runs on its spell's category.
func TestPotionDefersToItsSpellsCategory(t *testing.T) {
	const blastingID, manaID int32 = 992009, 992010
	editRow(t, 1251919, func(s *spelldata.Spell) { s.Category, s.CategoryCooldownMs = 4, 120000 })
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{Potions: []int32{blastingID, manaID}}, 0,
		testConsumable{blastingID, potion, testOnUse(1251919, -1, 0, -1)},
		testConsumable{manaID, potion, testOnUse(17531, 0, 4, 120000)})
	blasting, mana := consumableSpell(t, drinker, blastingID), consumableSpell(t, drinker, manaID)

	blasting.Cast(sim, &drinker.Unit)
	if !blasting.RelatedSelfBuff.IsActive() {
		t.Errorf("the potion's buff is not up")
	}
	if offCooldown(sim, mana) || offCooldown(sim, blasting) {
		t.Errorf("a potion is usable while the spell's category 4 runs")
	}
	categoryCooldown := spelldata.MustFind(1251919).CategoryCooldown()
	stepPast(t, sim, sim.CurrentTime+categoryCooldown)
	if !offCooldown(sim, mana) {
		t.Errorf("the mana potion is not usable once category 4's %v ran out", categoryCooldown)
	}
}

// Alchemists' Stone 13503's 17619 raises the healing and mana potions give, not a healthstone's heal.
func TestAlchemistsStoneRaisesHealingAndManaPotions(t *testing.T) {
	stone := spelldata.MustFind(alchemistsStoneSpellID).FirstAura(dbcenums.A_DUMMY).BasePoints / 100
	if stone <= 0 {
		t.Fatalf("17619 states %v, want a share that raises potions", stone)
	}

	gains := func(trinket int32, heal, mana, healthstone int32) (float64, float64, float64) {
		sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{Potions: []int32{heal, mana}, ConjuredItems: []int32{healthstone}}, trinket,
			testConsumable{heal, potion, testOnUse(17534, 0, 4, 120000)},
			testConsumable{mana, potion, testOnUse(17531, 0, 4, 120000)},
			testConsumable{healthstone, conjured, testOnUse(11732, 0, 1153, 120000)})
		drinker.AddStatsDynamic(sim, stats.Stats{stats.Mana: 10000, stats.Health: 10000})
		drinker.SpendMana(sim, drinker.CurrentMana(), drinker.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 99}))
		drinker.RemoveHealth(sim, drinker.CurrentHealth()-1)

		consumableSpell(t, drinker, heal).Cast(sim, &drinker.Unit)
		healed := consumableSpell(t, drinker, heal).SpellMetrics[drinker.UnitIndex].TotalHealing
		stepPast(t, sim, sim.CurrentTime+120*time.Second)
		consumableSpell(t, drinker, mana).Cast(sim, &drinker.Unit)
		drinker.RemoveHealth(sim, drinker.CurrentHealth()-1)
		consumableSpell(t, drinker, healthstone).Cast(sim, &drinker.Unit)
		return healed, gainedBy(drinker, mana), consumableSpell(t, drinker, healthstone).SpellMetrics[drinker.UnitIndex].TotalHealing
	}

	healed, restored, stoned := gains(0, 992011, 992012, 992013)
	healedWith, restoredWith, stonedWith := gains(alchemistsStoneID, 992014, 992015, 992016)
	if raised := 1 + stone; math.Abs(healedWith/healed-raised) > 1e-9 || math.Abs(restoredWith/restored-raised) > 1e-9 {
		t.Errorf("with the stone the potions gave %v and %v, want %v times %v and %v", healedWith, restoredWith, raised, healed, restored)
	}
	if stoned <= 0 || stonedWith != stoned {
		t.Errorf("the healthstone healed %v with the stone and %v without, want the same both", stonedWith, stoned)
	}
}

// Greater Fire Protection Potion 13457 casts 17543: A_SCHOOL_ABSORB of Fire on the drinker, which
// Alchemists' Stone does not raise.
func TestProtectionPotionShieldsAgainstItsSchool(t *testing.T) {
	const potionID int32 = 992021
	const fireProtection int32 = 17543
	withoutSpread(t, fireProtection)
	row := spelldata.MustFind(fireProtection)
	absorbed := row.AbsorbEffect().Average()
	needAmount(t, "17543's shield", absorbed)
	sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{DefensivePotId: potionID}, alchemistsStoneID,
		testConsumable{potionID, potion, testOnUse(fireProtection, 0, 4, 120000)})
	potion := consumableSpell(t, drinker, potionID)
	shield := absorbAura(t, drinker, fireProtection, potionID)

	if mcd := drinker.GetInitialMajorCooldown(potion.ActionID); mcd.Spell != potion || !mcd.Type.Matches(core.CooldownTypeSurvival) {
		t.Fatalf("the protection potion is not a survival major cooldown: %v", mcd.Type)
	}

	potion.Cast(sim, &drinker.Unit)
	if !shield.IsActive() || shield.Duration != row.Duration() {
		t.Fatalf("the potion put up no shield for the row's %v: active %v, duration %v", row.Duration(), shield.IsActive(), shield.Duration)
	}
	if got := takenAfterAbsorbs(sim, drinker, core.SpellSchoolFrost, 1000); got != 1000 {
		t.Errorf("a frost hit of 1000 landed for %v, want all of it", got)
	}
	if hit := absorbed + 400; takenAfterAbsorbs(sim, drinker, core.SpellSchoolFire, hit) != 400 {
		t.Errorf("a fire hit of %v did not land for the 400 past the %v shield", hit, absorbed)
	}
	if offCooldown(sim, potion) {
		t.Errorf("the potion is usable again while category 4 runs")
	}
}

// Flame Deflector 4376 casts 4057, A_SCHOOL_ABSORB Fire: a major cooldown whenever the spec names it,
// which the manager holds back for a player no tank slot lists.
func TestOnUseConsumableShieldsOnTheItemsCooldown(t *testing.T) {
	const deflectorID int32 = 992022
	sim, user := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{ExtraIds: []int32{deflectorID}}, 0,
		testConsumable{deflectorID, other, testOnUse(4057, 900000, 0, 0)})
	deflector := consumableSpell(t, user, deflectorID)

	mcd := user.GetInitialMajorCooldown(deflector.ActionID)
	if mcd.Spell != deflector || !mcd.Type.Matches(core.CooldownTypeSurvival) {
		t.Fatalf("the deflector is not a survival major cooldown: %v", mcd.Type)
	}
	if !mcd.DisableAutocast {
		t.Errorf("the manager uses the deflector for a player no tank slot lists")
	}
	if deflector.Flags.Matches(core.SpellFlagPotion) || deflector.Flags.Matches(core.SpellFlagConjured) {
		t.Errorf("the deflector is flagged a potion or a conjured item: %v", deflector.Flags)
	}

	deflector.Cast(sim, &user.Unit)
	absorb := spelldata.MustFind(4057).AbsorbEffect()
	needAmount(t, "4057's shield", absorb.Min())
	hit := absorb.Max() + 300
	if got, low, high := takenAfterAbsorbs(sim, user, core.SpellSchoolFire, hit), hit-absorb.Max(), hit-absorb.Min(); got < low || got > high {
		t.Errorf("a fire hit of %v landed for %v, want %v to %v past the shield", hit, got, low, high)
	}
	if deflector.CD.Duration != 900*time.Second || deflector.SharedCD.Timer != nil {
		t.Errorf("the deflector runs on a %v cooldown and shared timer %v, want its own 900 s alone",
			deflector.CD.Duration, deflector.SharedCD.Timer)
	}
}

// The spell shapes the builder cannot run, with what stops it, and the shapes it runs.
func TestConsumableUnsupportedNamesWhatStopsIt(t *testing.T) {
	onUser := [2]dbcenums.ImplicitTarget{dbcenums.TARGET_UNIT_CASTER}
	mana, rage := int32(dbcenums.POWER_MANA), int32(dbcenums.POWER_RAGE)
	effect := func(typ dbcenums.SpellEffectType, misc int32) spelldata.Effect {
		return spelldata.Effect{Type: typ, Misc: misc, BasePoints: 100, Target: onUser}
	}
	aura := func(a dbcenums.EffectAuraType, misc int32, periodMs int32) spelldata.Effect {
		return spelldata.Effect{Type: dbcenums.E_APPLY_AURA, Aura: a, Misc: misc, BasePoints: 100, PeriodMs: periodMs, Target: onUser}
	}
	onEnemy := effect(dbcenums.E_ENERGIZE, mana)
	onEnemy.Target[0] = dbcenums.TARGET_UNIT_TARGET_ENEMY
	hitOnEnemy := effect(dbcenums.E_SCHOOL_DAMAGE, 0)
	hitOnEnemy.Target[0] = dbcenums.TARGET_UNIT_TARGET_ENEMY

	for _, tc := range []struct {
		name string
		row  spelldata.Spell
		want string
	}{
		{"a dummy effect", spelldata.Spell{Effects: []spelldata.Effect{effect(dbcenums.E_DUMMY, 0)}}, "E_DUMMY"},
		{"a gain beside damage to an enemy", spelldata.Spell{Effects: []spelldata.Effect{hitOnEnemy, effect(dbcenums.E_ENERGIZE, mana)}},
			"E_ENERGIZE lands on the user beside the damage"},
		{"an effect on an enemy", spelldata.Spell{Effects: []spelldata.Effect{onEnemy}}, "not the user"},
		{"a stun", spelldata.Spell{DurationMs: 5000, Effects: []spelldata.Effect{aura(dbcenums.A_MOD_STUN, 0, 0)}}, "A_MOD_STUN"},
		{"damage over time on the user", spelldata.Spell{DurationMs: 15000,
			Effects: []spelldata.Effect{aura(dbcenums.A_PERIODIC_DAMAGE, 0, 3000)}}, "A_PERIODIC_DAMAGE"},
		{"a triggered spell", spelldata.Spell{Effects: []spelldata.Effect{effect(dbcenums.E_TRIGGER_SPELL, 0)}}, "E_TRIGGER_SPELL"},
		// 0x40000 is the game files' interrupt-on-standing flag in AuraInterruptFlags_0.
		{"a gain only while seated", spelldata.Spell{AuraInterrupt: [2]uint32{0x40000},
			Effects: []spelldata.Effect{effect(dbcenums.E_ENERGIZE, mana)}}, "sits"},
	} {
		got := strings.Join(ConsumableUnsupported(&tc.row), "; ")
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: unsupported %q, want it to name %s", tc.name, got, tc.want)
		}
	}

	for _, tc := range []struct {
		name string
		row  spelldata.Spell
	}{
		{"a mana gain", spelldata.Spell{Effects: []spelldata.Effect{effect(dbcenums.E_ENERGIZE, mana)}}},
		{"rage and a stat for a while", spelldata.Spell{DurationMs: 20000,
			Effects: []spelldata.Effect{effect(dbcenums.E_ENERGIZE, rage), aura(dbcenums.A_MOD_STAT, 0, 0)}}},
		{"mana at the cost of life", spelldata.Spell{
			Effects: []spelldata.Effect{effect(dbcenums.E_ENERGIZE, mana), effect(dbcenums.E_SCHOOL_DAMAGE, 0)}}},
		{"a heal", spelldata.Spell{Effects: []spelldata.Effect{effect(dbcenums.E_HEAL, 0)}}},
		{"a heal and mana over time", spelldata.Spell{DurationMs: 10000,
			Effects: []spelldata.Effect{aura(dbcenums.A_PERIODIC_HEAL, 0, 1000), aura(dbcenums.A_PERIODIC_ENERGIZE, mana, 1000)}}},
		{"a share of the bar", spelldata.Spell{Effects: []spelldata.Effect{effect(dbcenums.E_ENERGIZE_PCT, mana)}}},
		{"a shield", spelldata.Spell{DurationMs: 60000, Effects: []spelldata.Effect{aura(dbcenums.A_SCHOOL_ABSORB, 4, 0)}}},
		{"damage to an enemy", spelldata.Spell{Effects: []spelldata.Effect{hitOnEnemy}}},
	} {
		if got := ConsumableUnsupported(&tc.row); got != nil {
			t.Errorf("%s: unsupported %v, want none", tc.name, got)
		}
	}
}

// A damage cloud, here Caustic Smog Potion's, has to state how long it lasts, and its damage has to
// state Always Hit, since the cloud rolls no hit.
func TestADamageCloudNamesWhatStopsIt(t *testing.T) {
	cloud, damage := DamageCloudOf(spelldata.MustFind(1252525))
	if cloud.ID != 1252526 || damage.ID != 1252543 {
		t.Fatalf("1252525 leaves cloud %d dealing %d, want 1252526 dealing 1252543", cloud.ID, damage.ID)
	}
	t.Run("a cloud that deals no damage", func(t *testing.T) {
		disorienting := spelldata.Find(1252544)
		if disorienting == spelldata.Nil {
			t.Skip("spell 1252544 is not in the store; this case runs again once the live game files hold it")
		}
		if ConsumableDamages(disorienting) {
			t.Errorf("Disorienting Smog Potion's 1252544 deals damage, want none")
		}
	})

	for _, tc := range []struct {
		name string
		id   int32
		edit func(*spelldata.Spell)
		want string
	}{
		{"a cloud of no duration", 1252526, func(s *spelldata.Spell) { s.DurationMs = 0 }, "states no duration"},
		{"damage that rolls a hit", 1252543, func(s *spelldata.Spell) { s.Attr[dbcenums.ATTR_INDEX_EX_3] &^= dbcenums.ATTR_EX_3_ALWAYS_HIT }, "rolls a hit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editRow(t, tc.id, tc.edit)
			if got := strings.Join(ConsumableUnsupported(spelldata.MustFind(1252525)), "; "); !strings.Contains(got, tc.want) {
				t.Errorf("unsupported %q, want it to name %s", got, tc.want)
			}
		})
	}
}

// A damage potion is never an explosive, and a DPS major cooldown only as the spec's offensive potion pick.
func TestADamagePotionIsAnOffensivePotion(t *testing.T) {
	for i, row := range []int32{1252525, 1252554} {
		pickedID, otherID := 993001+2*int32(i), 993002+2*int32(i)
		sim, drinker := newConsumableSim(t, manaUser(), &proto.ConsumesSpec{OffensivePotId: pickedID, Potions: []int32{otherID}}, 0,
			testConsumable{pickedID, potion, testOnUse(row, 0, 4, 120000)},
			testConsumable{otherID, potion, testOnUse(row, 0, 4, 120000)})
		picked, other := consumableSpell(t, drinker, pickedID), consumableSpell(t, drinker, otherID)

		for _, spell := range []*core.Spell{picked, other} {
			if !spell.Flags.Matches(core.SpellFlagPotion) || spell.Flags.Matches(core.SpellFlagExplosive) {
				t.Errorf("%d: flags %v, want a potion, not an explosive", row, spell.Flags)
			}
		}
		mcd := drinker.GetInitialMajorCooldown(picked.ActionID)
		if mcd.Spell != picked || !mcd.Type.Matches(core.CooldownTypeDPS) || mcd.Type.Matches(core.CooldownTypeExplosive) {
			t.Errorf("%d: the picked potion is a major cooldown of type %v, want a DPS one that is no explosive", row, mcd.Type)
		}
		if drinker.GetInitialMajorCooldown(other.ActionID).Spell != nil {
			t.Errorf("%d: a potion the spec does not pick is a major cooldown", row)
		}
		if !picked.Cast(sim, sim.Encounter.ActiveTargetUnits[0]) {
			t.Errorf("%d: the picked potion could not be used", row)
		}
	}
}

// Caustic Smog Potion's 1252525 flies at its Speed for no less than its MinDuration. 1252543 lands on
// each enemy even for a drinker who cannot hit anything, and every tick rolls its own amount.
func TestCausticSmogPotionPoisonsEveryEnemyInTheCloud(t *testing.T) {
	row := spelldata.MustFind(1252525)
	cloud, damage := DamageCloudOf(row)
	tick := damage.PeriodicDamageEffect()
	ticks := int(cloud.Duration() / tick.Period())

	for i, distance := range []float64{0, 5, float64(row.MaxRange)} {
		causticID, manaID := 993010+2*int32(i), 993011+2*int32(i)
		sim, drinker := newConsumableSimAgainst(t, manaUser(), &proto.ConsumesSpec{OffensivePotId: causticID, Potions: []int32{manaID}}, 0, 3,
			testConsumable{causticID, potion, testOnUse(row.ID, 0, 4, 120000)},
			testConsumable{manaID, potion, testOnUse(17531, 0, 4, 120000)})
		drinker.AddStatsDynamic(sim, stats.Stats{stats.SpellHitPercent: -1000})
		caustic, mana := consumableSpell(t, drinker, causticID), consumableSpell(t, drinker, manaID)
		poison := drinker.GetSpell(core.ActionID{ItemID: causticID}.WithTag(2))
		if poison == nil {
			t.Fatalf("the cloud's ticks are not booked under the potion %d, tagged 2", causticID)
		}
		targets := sim.Encounter.ActiveTargetUnits

		drinker.StandAt(sim, distance)
		start := sim.CurrentTime
		if !caustic.Cast(sim, targets[0]) {
			t.Fatalf("at %v yd: the potion could not be used", distance)
		}
		if offCooldown(sim, mana) {
			t.Errorf("at %v yd: the mana potion is usable while category 4 runs", distance)
		}
		flight := caustic.TravelTime()
		lands := start + flight
		stepPast(t, sim, lands-time.Millisecond)
		for i, target := range targets {
			if poison.Dot(target).IsActive() {
				t.Errorf("at %v yd: target %d is poisoned before the missile's %v flight ended", distance, i, flight)
			}
		}
		stepPast(t, sim, lands+time.Millisecond)
		for i, target := range targets {
			if !poison.Dot(target).IsActive() {
				t.Errorf("at %v yd: target %d is not poisoned once the missile landed after %v", distance, i, flight)
			}
		}

		var dealt []float64
		for n := 1; n <= ticks; n++ {
			dealt = append(dealt, dealtUntil(t, sim, poison, lands, time.Duration(n)*tick.Period()))
		}
		stepPast(t, sim, lands+cloud.Duration()+tick.Period())
		for i, d := range dealt {
			if d < tick.Min() || d > tick.Max() {
				t.Errorf("at %v yd: tick %d dealt %v, want a roll of %v to %v", distance, i+1, d, tick.Min(), tick.Max())
			}
		}
		if slices.Min(dealt) == slices.Max(dealt) {
			t.Errorf("at %v yd: every tick dealt %v, want a roll of its own each", distance, dealt[0])
		}
		for i, target := range targets {
			metrics := poison.SpellMetrics[target.UnitIndex]
			if metrics.Ticks != int32(ticks) || metrics.Misses != 0 {
				t.Errorf("at %v yd: target %d took %d ticks and %d misses, want the cloud's %d ticks", distance, i, metrics.Ticks, metrics.Misses, ticks)
			}
		}

		stepPast(t, sim, start+row.CategoryCooldown())
		if !offCooldown(sim, mana) {
			t.Errorf("at %v yd: the mana potion is not usable once category 4's %v ran out", distance, row.CategoryCooldown())
		}
	}
}

// An enemy that walks to the boss is poisoned by the cloud on him from the edge on, and one that walks out of the cloud is
// rid of the poison there.
func TestCausticSmogPotionPoisonsWhoWalksIntoTheCloud(t *testing.T) {
	row := spelldata.MustFind(1252525)
	move := func(index int32, yards float64) *proto.PlanEnemyMove {
		return &proto.PlanEnemyMove{Index: index, At: &proto.PlanTime{At: 0.1}, Yards: yards, Seconds: 2}
	}
	const id = 993070
	sim, drinker := newConsumableSimIn(t, manaUser(), &proto.ConsumesSpec{OffensivePotId: id}, 0,
		&proto.Encounter{Targets: []*proto.Target{{Name: "boss", Level: 60}, {Name: "far", Level: 60, StandsAt: 30}, {Name: "beside", Level: 60}}, Duration: 100,
			Plan: &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{move(1, 0), move(2, 40)}}},
		testConsumable{id, potion, testOnUse(row.ID, 0, 4, 120000)})
	caustic, poison := consumableSpell(t, drinker, id), drinker.GetSpell(core.ActionID{ItemID: id}.WithTag(2))
	targets := sim.Encounter.AllTargetUnits

	sim.PrePull()
	stepPast(t, sim, 5*time.Second)
	if !caustic.Cast(sim, targets[0]) {
		t.Fatal("the potion could not be used")
	}
	// Both set off at 10 s, the one at 15 yd a second and the other at 20.
	radius := float64(row.FindEffect(dbcenums.E_TRIGGER_MISSILE, dbcenums.A_NONE, 0).RadiusMax)
	in, out := 10*time.Second+core.DurationFromSeconds((30-radius)/15), 10*time.Second+core.DurationFromSeconds(radius/20)
	for _, look := range []struct {
		at       time.Duration
		poisoned [3]bool
	}{
		{out - time.Millisecond, [3]bool{true, false, true}},
		{out + time.Millisecond, [3]bool{true, false, false}},
		{in - time.Millisecond, [3]bool{true, false, false}},
		{in + time.Millisecond, [3]bool{true, true, false}},
		{12*time.Second + time.Millisecond, [3]bool{true, true, false}},
	} {
		stepPast(t, sim, look.at)
		for i, want := range look.poisoned {
			if got := poison.Dot(targets[i]).IsActive(); got != want {
				t.Errorf("at %v target %d is poisoned %t, want %t", look.at, i, got, want)
			}
		}
	}
}

// Caustic Smog Potion's cloud stays where it landed and puts 1252543 on an enemy that comes into it later, an add as it steps
// over the edge or a target back from a downtime, for the ticks left in the cloud's life.
func TestCausticSmogPotionPoisonsEnemiesThatComeIntoTheCloud(t *testing.T) {
	row := spelldata.MustFind(1252525)
	cloud, damage := DamageCloudOf(row)
	period := damage.PeriodicDamageEffect().Period()
	const fight = 160 * time.Second
	const back = fight / 16 // When the add spawns and the second target is back.
	lands := back - 2*period - period/2
	left := int32((lands + cloud.Duration() - back) / period)
	// An add that walks in is at the cloud's edge after inside seconds.
	radius := float64(row.FindEffect(dbcenums.E_TRIGGER_MISSILE, dbcenums.A_NONE, 0).RadiusMax)
	wave := func(inside, standsAt float64) *proto.EncounterPlan {
		return &proto.EncounterPlan{AddWaves: []*proto.AddWave{{
			Adds:  []*proto.Target{{Name: "add", Level: 60, StandsAt: standsAt}},
			Spawn: &proto.PlanTime{At: 1.0 / 16}, Lifetime: 0.5, WalkInYards: core.TernaryFloat64(inside > 0, 8*inside+radius, 0),
		}}}
	}
	for i, tc := range []struct {
		name  string
		plan  *proto.EncounterPlan
		ticks int32
	}{
		{"spawns in the cloud", wave(0, 0), left},
		{"walks into the cloud", wave(3*period.Seconds(), 0), left - 3},
		{"walks in after the cloud's end", wave(cloud.Duration().Seconds(), 0), 0},
		{"stands outside the cloud", wave(0, 30), 0},
		{"back from a downtime", &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{{
			TargetIndex: 2, Start: &proto.PlanTime{At: 1.0 / 64}, End: &proto.PlanTime{At: 1.0 / 16},
		}}}, left},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := 993060 + int32(i)
			sim, drinker := newConsumableSimIn(t, manaUser(), &proto.ConsumesSpec{OffensivePotId: id}, 0,
				&proto.Encounter{Targets: []*proto.Target{{Name: "boss", Level: 60}, {Name: "far", Level: 60, StandsAt: 40}, {Name: "second", Level: 60}}, Duration: fight.Seconds(), Plan: tc.plan},
				testConsumable{id, potion, testOnUse(row.ID, 0, 4, 120000)})
			caustic, poison := consumableSpell(t, drinker, id), drinker.GetSpell(core.ActionID{ItemID: id}.WithTag(2))
			boss, enemy := sim.Encounter.AllTargetUnits[0], sim.Encounter.AllTargetUnits[len(sim.Encounter.AllTargetUnits)-1]

			stepPast(t, sim, lands-caustic.TravelTime())
			if !caustic.Cast(sim, boss) {
				t.Fatal("the potion could not be used")
			}
			stepPast(t, sim, lands+time.Millisecond)
			drinker.MoveTo(drinker.CurrentTarget, 20, sim)
			stepPast(t, sim, back-time.Millisecond)
			if poison.Dot(enemy).IsActive() {
				t.Error("the enemy is poisoned before it is in the cloud")
			}
			stepPast(t, sim, lands+cloud.Duration()+period)
			if got := poison.SpellMetrics[enemy.UnitIndex].Ticks; got != tc.ticks {
				t.Errorf("the late enemy took %d ticks, want %d", got, tc.ticks)
			}
			if got, want := poison.SpellMetrics[boss.UnitIndex].Ticks, int32(cloud.Duration()/period); got != want {
				t.Errorf("the boss took %d ticks, want %d", got, want)
			}

			sim.Cleanup()
			sim.Reset()
			stepPast(t, sim, back+time.Millisecond)
			if poison.Dot(enemy).IsActive() {
				t.Error("the enemy is poisoned in an iteration without a use")
			}
		})
	}
}

// Dragonfire Potion's 1252554 reaches as far as the cone's radius. The game files state Fixed Travel Time,
// so the fire lands its Speed in seconds after use from any distance.
func TestDragonfirePotionBurnsEveryEnemyInItsCone(t *testing.T) {
	row := spelldata.MustFind(1252554)
	if !row.FixedTravelTime() {
		t.Fatalf("%d states no Fixed Travel Time, nothing to check", row.ID)
	}
	direct, burn := row.DamageEffect(), row.PeriodicDamageEffect()
	ticks := int(row.Duration() / burn.Period())
	flight := core.DurationFromSeconds(float64(row.Speed))

	for i, distance := range []float64{0, float64(direct.RadiusMax)} {
		dragonfireID := 993020 + int32(i)
		sim, drinker := newConsumableSimAgainst(t, manaUser(), &proto.ConsumesSpec{OffensivePotId: dragonfireID}, 0, 3,
			testConsumable{dragonfireID, potion, testOnUse(row.ID, 0, 4, 120000)})
		dragonfire := consumableSpell(t, drinker, dragonfireID)
		targets := sim.Encounter.ActiveTargetUnits

		drinker.StandAt(sim, float64(direct.RadiusMax)+1)
		if dragonfire.CanCast(sim, targets[0]) {
			t.Errorf("the potion can be used from %v yd, past its cone's %v", drinker.DistanceTo(drinker.CurrentTarget), direct.RadiusMax)
		}
		drinker.StandAt(sim, distance)
		if !dragonfire.CanCast(sim, targets[0]) {
			t.Fatalf("the potion cannot be used from %v yd, within its cone's %v", distance, direct.RadiusMax)
		}

		start := sim.CurrentTime
		dragonfire.Cast(sim, targets[0])
		lands := start + flight
		stepPast(t, sim, lands-time.Millisecond)
		for i, target := range targets {
			if got := dragonfire.SpellMetrics[target.UnitIndex].TotalDamage; got != 0 || dragonfire.Dot(target).IsActive() {
				t.Errorf("at %v yd: target %d took %v before the fire's %v flight ended", distance, i, got, flight)
			}
		}
		stepPast(t, sim, lands+time.Millisecond)
		for i, target := range targets {
			if dragonfire.SpellMetrics[target.UnitIndex].Hits != 1 || !dragonfire.Dot(target).IsActive() {
				t.Errorf("at %v yd: target %d is not burning once the fire landed after %v", distance, i, flight)
			}
		}

		stepPast(t, sim, lands+row.Duration()+time.Millisecond)
		for i, target := range targets {
			metrics := dragonfire.SpellMetrics[target.UnitIndex]
			if metrics.Hits != 1 || metrics.Misses != 0 || metrics.Ticks != int32(ticks) {
				t.Errorf("at %v yd: target %d took %d hits, %d misses and %d ticks; want the hit and %d ticks", distance, i, metrics.Hits, metrics.Misses, metrics.Ticks, ticks)
			}
			if metrics.TotalDamage <= metrics.TotalTickDamage {
				t.Errorf("at %v yd: target %d took no damage from the hit", distance, i)
			}
			if metrics.TotalTickDamage < float64(ticks)*burn.Min() || metrics.TotalTickDamage > float64(ticks)*burn.Max() {
				t.Errorf("at %v yd: target %d took %v over time, want %d ticks of %v to %v", distance, i, metrics.TotalTickDamage, ticks, burn.Min(), burn.Max())
			}
		}
	}
}

// Oil of Immolation's 11350 ticks 11351 on every enemy within 11351's radius, starts no potion timer, and is reused once its aura drops.
func TestOilOfImmolationBurnsEveryEnemyAroundItsUser(t *testing.T) {
	const oilID, manaID int32 = 993030, 993031
	const oilCategory, oilCategoryMs, potionCategory int32 = 79, 3000, 4
	row := spelldata.MustFind(11350)
	periodic := row.DamageTickAura()
	if periodic == spelldata.NilEffect {
		t.Fatalf("%d keeps no aura that ticks damage on the enemies", row.ID)
	}
	amount := spelldata.MustFind(periodic.TriggerID).DamageEffect()
	needAmount(t, "11351's damage", amount.Average())
	ticks := int(row.Duration() / periodic.Period())

	sim, user := newConsumableSimAgainst(t, manaUser(), &proto.ConsumesSpec{ExtraIds: []int32{oilID}, Potions: []int32{manaID}}, 0, 3,
		testConsumable{oilID, other, testOnUse(row.ID, 0, oilCategory, oilCategoryMs)},
		testConsumable{manaID, potion, testOnUse(17531, 0, potionCategory, 120000)})
	categoryCD := time.Duration(oilCategoryMs) * time.Millisecond
	oil, mana := consumableSpell(t, user, oilID), consumableSpell(t, user, manaID)
	damage := user.GetSpell(core.ActionID{SpellID: periodic.TriggerID})
	if damage == nil {
		t.Fatalf("the oil registered no spell for %d", periodic.TriggerID)
	}
	targets := sim.Encounter.ActiveTargetUnits

	mcd := user.GetInitialMajorCooldown(oil.ActionID)
	if mcd.Spell != oil || !mcd.Type.Matches(core.CooldownTypeDPS) || mcd.DisableAutocast || mcd.ShouldActivate == nil {
		t.Fatalf("the oil is not a DPS major cooldown the manager uses by a rule of its own: %v", mcd.Type)
	}
	if !mcd.ShouldActivate(sim, &user.Character) {
		t.Errorf("the manager holds the oil before its first use")
	}

	radius := float64(spelldata.MustFind(periodic.TriggerID).DamageEffect().RadiusMax)
	user.StandAt(sim, radius+1)
	if oil.CanCast(sim, targets[0]) {
		t.Errorf("the oil can be used from %v yd, past the %v yd its ticks reach, although %d states %v yd",
			user.DistanceTo(user.CurrentTarget), radius, row.ID, row.MaxRange)
	}
	user.StandAt(sim, radius)
	if !oil.CanCast(sim, targets[0]) {
		t.Fatalf("the oil cannot be used from %v yd, within the %v yd its ticks reach", radius, radius)
	}

	start := sim.CurrentTime
	if !oil.Cast(sim, targets[0]) {
		t.Fatalf("the oil could not be used")
	}
	if !offCooldown(sim, mana) {
		t.Errorf("the mana potion is not usable after the oil: the oil started the potion category")
	}
	stepPast(t, sim, start+categoryCD-time.Millisecond)
	if offCooldown(sim, oil) {
		t.Errorf("the oil is usable again before its category cooldown ran out")
	}
	stepPast(t, sim, start+categoryCD+time.Millisecond)
	if !offCooldown(sim, oil) {
		t.Errorf("the oil is not usable once its category cooldown ran out")
	}
	if mcd.ShouldActivate(sim, &user.Character) {
		t.Errorf("the manager uses the oil again while its aura is up")
	}

	stepPast(t, sim, start+row.Duration()+time.Millisecond)
	for i, target := range targets {
		metrics := damage.SpellMetrics[target.UnitIndex]
		if metrics.Hits != int32(ticks) || metrics.TotalDamage != float64(ticks)*amount.Average() {
			t.Errorf("target %d took %d hits for %v, want %d ticks of %v", i, metrics.Hits, metrics.TotalDamage, ticks, amount.Average())
		}
	}
	if !mcd.ShouldActivate(sim, &user.Character) {
		t.Errorf("the manager holds the oil once its aura dropped")
	}

	again := sim.CurrentTime
	if !oil.Cast(sim, targets[0]) {
		t.Fatalf("the oil could not be used again")
	}
	user.StandAt(sim, radius+1)
	stepPast(t, sim, again+row.Duration()+time.Millisecond)
	if hits := damage.SpellMetrics[targets[0].UnitIndex].Hits; hits != int32(ticks) {
		t.Errorf("the oil ticked %d times on a target the user stepped %v yd away from, want none", hits-int32(ticks), user.DistanceTo(user.CurrentTarget))
	}
}

// Using the Oil (11350) or a healing potion (17534) restarts the swing timer, and Greater Stoneshield (17540) leaves it running.
func TestConsumablesRestartTheSwingTimerAsTheirSpellsState(t *testing.T) {
	for _, c := range []struct {
		id, spellID int32
		resets      bool
	}{{993040, 11350, true}, {993041, 17534, true}, {993042, 17540, false}} {
		core.AddToDatabase(&proto.SimDatabase{Consumables: []*proto.Consumable{{Id: c.id, Name: "Test Consumable",
			Type: other, ItemEffects: []*proto.ItemEffect{testOnUse(c.spellID, 0, 4, 10000)}}}})
		NewSpellDataOnUseConsumable(c.id)
		player := shaman("Drinker", nil)
		player.Consumables = &proto.ConsumesSpec{ExtraIds: []int32{c.id}}
		sim := newAuraSim(player)
		user := auraTesterAt(sim, 0)

		user.AutoAttacks.EnableAutoSwing(sim)
		stepPast(t, sim, sim.CurrentTime+time.Second)
		want := user.AutoAttacks.MainhandSwingAt()
		if want <= sim.CurrentTime {
			t.Fatalf("no swing is underway at %v", sim.CurrentTime)
		}
		if c.resets {
			want = sim.CurrentTime + user.AutoAttacks.MainhandSwingSpeed()
		}
		spell := user.GetSpell(core.ActionID{ItemID: c.id})
		if spell == nil || !spell.Cast(sim, sim.Encounter.ActiveTargetUnits[0]) {
			t.Fatalf("the consumable casting %d could not be used", c.spellID)
		}
		if got := user.AutoAttacks.MainhandSwingAt(); got != want {
			t.Errorf("after %d the next swing is due at %v, want %v", c.spellID, got, want)
		}
	}
}
