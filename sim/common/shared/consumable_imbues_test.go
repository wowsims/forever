package shared

import (
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// Test imbues shaped like four of the game's: an oil like Brilliant Wizard Oil 20749, a stone like
// Dense Sharpening Stone 12404, a firestone like Firestone 13699 and a spellstone like Major
// Spellstone 13603. The main set wears two test one-handers, and the item swap set two others.
const (
	swapTestOil int32 = 991531 + iota
	swapTestStone
	swapTestFirestone
	swapTestMainHand
	swapTestOffHand
	swapTestSwapMainHand
	swapTestSwapOffHand
	swapTestSpellstone
)

var registerSwapTestImbues = sync.OnceFunc(func() {
	core.AddToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{testOneHander(swapTestMainHand), testOneHander(swapTestOffHand),
			testOneHander(swapTestSwapMainHand), testOneHander(swapTestSwapOffHand)},
		Consumables: []*proto.Consumable{
			{Id: swapTestOil, Name: "Test Oil", Type: proto.ConsumableType_ConsumableTypeImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 991541,
					UnitStats: &proto.UnitStats{Stats: stats.Stats{stats.HealingPower: 36, stats.SpellDamage: 36}.ToProtoArray(),
						PseudoStats: pseudoStats(proto.PseudoStat_PseudoStatSpellCritPercent, 1)}}},
			{Id: swapTestStone, Name: "Test Stone", Type: proto.ConsumableType_ConsumableTypeImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 991542, WeaponDamage: 8}},
			{Id: swapTestFirestone, Name: "Test Firestone", Type: proto.ConsumableType_ConsumableTypeWeaponImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 991543, UnitStats: &proto.UnitStats{Stats: stats.Stats{stats.FireDamage: 14}.ToProtoArray()}}},
			{Id: swapTestSpellstone, Name: "Test Spellstone", Type: proto.ConsumableType_ConsumableTypeWeaponImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 991544,
					UnitStats: &proto.UnitStats{Stats: stats.Stats{stats.FireDamage: 21, stats.ShadowDamage: 21}.ToProtoArray(),
						PseudoStats: pseudoStats(proto.PseudoStat_PseudoStatSpellHastePercent, 2)}}},
		},
	})
	for _, id := range []int32{swapTestOil, swapTestStone, swapTestFirestone, swapTestSpellstone} {
		NewSpellDataTemporaryEnchant(id, SchoolPiercing{})
	}
})

// A mage wearing the main set, with the item swap set when swap is true.
func newImbueSwapSim(t *testing.T, consumes *proto.ConsumesSpec, swap bool) (*core.Simulation, *core.Character) {
	t.Helper()
	return newImbueSwapSimOf(imbueSwapPlayer(consumes, swap))
}

func newImbueSwapSimOf(player *proto.Player) (*core.Simulation, *core.Character) {
	sim := core.NewTestSim(imbueSwapRaid(player), imbueSwapEncounter)
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

var imbueSwapEncounter = &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 600}

func imbueSwapRaid(player *proto.Player) *proto.Raid {
	return &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}}
}

func imbueSwapPlayer(consumes *proto.ConsumesSpec, swap bool) *proto.Player {
	registerSwapTestImbues()

	player := testMage()
	player.Name = "Wearer"
	player.Buffs = &proto.IndividualBuffs{}
	player.Equipment = &proto.EquipmentSpec{Items: testHands(&proto.ItemSpec{Id: swapTestMainHand}, &proto.ItemSpec{Id: swapTestOffHand})}
	player.Consumables = consumes
	player.Rotation = &proto.APLRotation{}
	if swap {
		player.EnableItemSwap = true
		player.ItemSwap = &proto.ItemSwap{Items: testHands(&proto.ItemSpec{Id: swapTestSwapMainHand}, &proto.ItemSpec{Id: swapTestSwapOffHand})}
	}
	return player
}

// What the consumable's enchant puts on the item: its stats and its percent pseudo-stats.
func temporaryEnchantStats(t *testing.T, consumableID int32) stats.Stats {
	t.Helper()
	enchant := core.GetConsumableByID(consumableID).TemporaryEnchant
	if enchant == nil {
		t.Fatalf("consumable %d states no temporary enchant", consumableID)
	}
	return enchant.Stats.Add(stats.FromPseudoStatsProto(enchant.PseudoStats))
}

// The oil's stats count once for each hand carrying it, as part of the equipment's stats.
func TestTemporaryEnchantStatsApplyPerEnchantedHand(t *testing.T) {
	_, bare := newImbueSwapSim(t, &proto.ConsumesSpec{}, false)
	oil := temporaryEnchantStats(t, swapTestOil)
	for _, tc := range []struct {
		name     string
		consumes *proto.ConsumesSpec
		hands    float64
	}{
		{"main hand", &proto.ConsumesSpec{MhImbueId: swapTestOil}, 1},
		{"both hands", &proto.ConsumesSpec{MhImbueId: swapTestOil, OhImbueId: swapTestOil}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, oiled := newImbueSwapSim(t, tc.consumes, false)
			gained := oiled.GetStats().Subtract(bare.GetStats())
			for _, stat := range []stats.Stat{stats.HealingPower, stats.SpellDamage, stats.SpellCritPercent} {
				if want := oil[stat] * tc.hands; !core.WithinToleranceFloat64(want, gained[stat], 1e-9) {
					t.Errorf("%s: gained %v, want the oil's %v on each of %v hands", stat.StatName(), gained[stat], oil[stat], tc.hands)
				}
			}
		})
	}
}

// The spellstone's cast speed multiplies the wearer's spell haste while the weapon carrying it is
// worn, also when the swap weapon is a second copy of the main set's.
func TestTemporaryEnchantHasteFollowsTheEnchantedHand(t *testing.T) {
	_, bare := newImbueSwapSim(t, &proto.ConsumesSpec{}, false)
	for _, tc := range []struct {
		name     string
		consumes *proto.ConsumesSpec
		want     float64
	}{
		{"a spellstone", &proto.ConsumesSpec{MhWeaponImbueId: swapTestSpellstone}, 1.02},
		{"an oil", &proto.ConsumesSpec{MhImbueId: swapTestOil}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, imbued := newImbueSwapSim(t, tc.consumes, false)
			if got := imbued.TotalSpellHasteMultiplier() / bare.TotalSpellHasteMultiplier(); !core.WithinToleranceFloat64(tc.want, got, 1e-9) {
				t.Errorf("spell haste multiplied by %v, want %v", got, tc.want)
			}
		})
	}
	_, stoned := newImbueSwapSim(t, &proto.ConsumesSpec{MhWeaponImbueId: swapTestSpellstone}, false)
	if auraByLabel(stoned, "Weapon Imbue 991544 Speed (ItemSlotMainHand)") == nil {
		t.Error("the spellstone's cast speed has no speed aura on the main hand")
	}
	_, oiled := newImbueSwapSim(t, &proto.ConsumesSpec{MhImbueId: swapTestOil}, false)
	if auraByLabel(oiled, "Temporary Enchant 991541 Speed (ItemSlotMainHand)") != nil {
		t.Error("the oil, which states no speed, registered a speed aura")
	}

	sameWeapon := imbueSwapPlayer(&proto.ConsumesSpec{SwapMhWeaponImbueId: swapTestSpellstone}, true)
	sameWeapon.ItemSwap.Items = testHands(&proto.ItemSpec{Id: swapTestMainHand}, &proto.ItemSpec{Id: swapTestOffHand})
	for name, player := range map[string]*proto.Player{
		"another weapon":      imbueSwapPlayer(&proto.ConsumesSpec{SwapMhWeaponImbueId: swapTestSpellstone}, true),
		"a copy of the first": sameWeapon,
	} {
		t.Run("swapping to "+name, func(t *testing.T) {
			sim, character := newImbueSwapSimOf(player)
			mainSet := character.TotalSpellHasteMultiplier()
			character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			if got := character.TotalSpellHasteMultiplier() / mainSet; !core.WithinToleranceFloat64(1.02, got, 1e-9) {
				t.Errorf("swapping in the spellstone multiplied spell haste by %v, want 1.02", got)
			}
			character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
			if got := character.TotalSpellHasteMultiplier(); !core.WithinToleranceFloat64(mainSet, got, 1e-9) {
				t.Errorf("swapping back left spell haste at %v, want the main set's %v", got, mainSet)
			}
		})
	}
}

// On the hand from the start, the spellstone is a consumable on the character sheet.
func TestTemporaryEnchantShowsAsAConsumableOnTheSheet(t *testing.T) {
	sheet := func(consumes *proto.ConsumesSpec) *proto.PlayerStats {
		request := &proto.ComputeStatsRequest{Raid: imbueSwapRaid(imbueSwapPlayer(consumes, false)), Encounter: imbueSwapEncounter}
		return core.ComputeStats(request).RaidStats.Parties[0].Players[0]
	}
	bare, stoned := sheet(&proto.ConsumesSpec{}), sheet(&proto.ConsumesSpec{MhWeaponImbueId: swapTestSpellstone})

	for _, stat := range []stats.Stat{stats.FireDamage, stats.ShadowDamage} {
		if got := stoned.GearStats.Stats[stat] - bare.GearStats.Stats[stat]; got != 0 {
			t.Errorf("%s: the gear column gains %v, want none", stat.StatName(), got)
		}
		if got := stoned.ConsumesStats.Stats[stat] - bare.ConsumesStats.Stats[stat]; got != 21 {
			t.Errorf("%s: the consumes column gains %v, want the spellstone's 21", stat.StatName(), got)
		}
	}
	haste := proto.PseudoStat_PseudoStatSpellHastePercent
	if got, want := stoned.GearStats.PseudoStats[haste], bare.GearStats.PseudoStats[haste]; !core.WithinToleranceFloat64(want, got, 1e-9) {
		t.Errorf("the gear column shows %v%% spell haste, want the bare wearer's %v%%", got, want)
	}
	for column, sheets := range map[string][2]*proto.UnitStats{
		"consumes": {bare.ConsumesStats, stoned.ConsumesStats},
		"final":    {bare.FinalStats, stoned.FinalStats},
	} {
		want := ((1+sheets[0].PseudoStats[haste]/100)*1.02 - 1) * 100
		if got := sheets[1].PseudoStats[haste]; !core.WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("the %s column shows %v%% spell haste, want %v%%, the spellstone's 2%% on the bare wearer's", column, got, want)
		}
	}
}

// An imbue the spec names for the item swap set goes on the swap weapon alone.
func TestSwapImbueFollowsTheSwapWeapon(t *testing.T) {
	for _, tc := range []struct {
		name       string
		consumes   *proto.ConsumesSpec
		consumable int32
		slot       proto.ItemSlot
		carries    func(core.Item) int32
	}{
		{"an oil on the swap main hand", &proto.ConsumesSpec{SwapMhImbueId: swapTestOil}, swapTestOil,
			proto.ItemSlot_ItemSlotMainHand, func(item core.Item) int32 { return item.TempEnchant }},
		{"a stone on the swap main hand", &proto.ConsumesSpec{SwapMhImbueId: swapTestStone}, swapTestStone,
			proto.ItemSlot_ItemSlotMainHand, func(item core.Item) int32 { return item.TempEnchant }},
		{"a firestone on the swap off hand", &proto.ConsumesSpec{SwapOhWeaponImbueId: swapTestFirestone}, swapTestFirestone,
			proto.ItemSlot_ItemSlotOffHand, func(item core.Item) int32 { return item.WeaponImbue }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, character := newImbueSwapSim(t, tc.consumes, true)
			enchant := core.GetConsumableByID(tc.consumable).TemporaryEnchant
			want := temporaryEnchantStats(t, tc.consumable)

			if got := tc.carries(character.Equipment[tc.slot]); got != 0 {
				t.Errorf("the main set's weapon carries enchant %d, want none", got)
			}
			if got := tc.carries(*character.ItemSwap.GetUnequippedItemBySlot(tc.slot)); got != enchant.EffectID {
				t.Fatalf("the swap weapon carries enchant %d, want %d", got, enchant.EffectID)
			}
			mainStats := character.GetStats()
			mainDamage := character.WeaponFromMainHand().BaseDamageMin

			character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
			if got := tc.carries(character.Equipment[tc.slot]); got != enchant.EffectID {
				t.Errorf("the equipped swap weapon carries enchant %d, want %d", got, enchant.EffectID)
			}
			if gained := character.GetStats().Subtract(mainStats); !gained.EqualsWithTolerance(want, 1e-9) {
				t.Errorf("swapping in gained %v, want the enchant's %v", gained, want)
			}
			if tc.slot == proto.ItemSlot_ItemSlotMainHand {
				if got := character.WeaponFromMainHand().BaseDamageMin - mainDamage; got != enchant.WeaponDamage {
					t.Errorf("the swap main hand deals %v more minimum damage than the main set's twin, want the enchant's %v", got, enchant.WeaponDamage)
				}
			}

			character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Main, false)
			if got := character.GetStats(); !got.EqualsWithTolerance(mainStats, 1e-9) {
				t.Errorf("swapping back left %v, want the main set's stats back", got.Subtract(mainStats))
			}
		})
	}
}

// Shadow Oil 3824, enchant 25: its combat spell 350026 is cast off the enchanted weapon's hits, with
// the 10 s ICD the override states.
func TestTemporaryEnchantCombatSpellRegistersAWeaponProc(t *testing.T) {
	shadowOil := core.Consumable{Id: 3824, Name: "Shadow Oil", TemporaryEnchant: &core.Enchant{
		EffectID:       25,
		EnchantEffects: []*proto.ItemEffect{{BuffId: 350026}},
	}}

	character := newTestAgent().character
	character.Equipment[proto.ItemSlot_ItemSlotMainHand] = core.Item{ID: 1, TempEnchant: 25}
	applyTemporaryEnchant(character, shadowOil)

	listener := auraByLabel(character, "Shadow Oil")
	if listener == nil {
		t.Fatal("no listener casts the oil's combat spell")
	}
	if listener.Icd == nil || listener.Icd.Duration != 10*time.Second {
		t.Errorf("the oil's listener has internal cooldown %v, want 10 s", listener.Icd)
	}
	if character.GetSpell(core.ActionID{SpellID: 350026}) == nil {
		t.Error("the combat spell 350026 was not registered")
	}
	if chance := spelldata.MustFind(350026).StatedChance(); chance <= 0 || chance >= 1 {
		t.Errorf("350026 rolls %v, want the share of a hit the store writes from enchant 25", chance)
	}
}

// Scroll of Imbue Manablade's enchant 8715 names 1308913, which fires 1306613's mana gain. Scroll of
// Imbue Spark's 8707 names 1307644, which fires 1306610's reduction of one category's cooldown.
const (
	manabladeProc int32 = 1308913
	sparkProc     int32 = 1307644
)

// Whether procs out of rolls lie within four standard deviations of what the chance expects, with at
// least one landed for the checks that follow each proc.
func plausibleProcs(procs int32, rolls int, chance float64) bool {
	mean := float64(rolls) * chance
	return procs > 0 && math.Abs(float64(procs)-mean) <= 4*math.Sqrt(mean*(1-chance))
}

// The spell a proc spell fires.
func firedSpell(procRow int32) *spelldata.Spell {
	return spelldata.MustFind(procRow).FirstAura(dbcenums.A_PROC_TRIGGER_SPELL).Trigger()
}

// A player of the given class wearing two test one-handers, the main hand imbued with a test
// consumable carrying the enchant whose equip spell is the proc.
func newImbuedSim(t *testing.T, player *proto.Player, consumableID, enchantID, procSpellID int32) (*core.Simulation, *testCaster) {
	t.Helper()
	const mainHandID, offHandID int32 = 991501, 991502
	core.AddToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{testOneHander(mainHandID), testOneHander(offHandID)},
		Consumables: []*proto.Consumable{{Id: consumableID, Name: "Test Imbue", Type: proto.ConsumableType_ConsumableTypeImbue,
			TemporaryEnchant: &proto.SimEnchant{EffectId: enchantID}}},
	})
	NewSpellDataTemporaryEnchant(consumableID, SchoolPiercing{}, procSpellID)

	player.Name = "Wearer"
	player.Buffs = &proto.IndividualBuffs{}
	player.Equipment = &proto.EquipmentSpec{Items: testHands(&proto.ItemSpec{Id: mainHandID}, &proto.ItemSpec{Id: offHandID})}
	player.Consumables = &proto.ConsumesSpec{MhImbueId: consumableID}
	player.Rotation = &proto.APLRotation{}

	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}}, &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}, {Name: "other", Level: 60}}, Duration: 600})
	return sim, sim.Raid.Parties[0].Players[0].(*testCaster)
}

// A landed hit of 100 damage.
func dealHit(t *testing.T, sim *core.Simulation, caster *testCaster, mask core.ProcMask) {
	dealHitFor(t, sim, caster, mask, 100)
}

// A landed hit, and the spell batch window the proc it set off resolves after.
func dealHitFor(t *testing.T, sim *core.Simulation, caster *testCaster, mask core.ProcMask, damage float64) {
	caster.OnSpellHitDealt(sim, &core.Spell{ProcMask: mask, SpellSchool: core.SpellSchoolPhysical, Unit: &caster.Unit},
		&core.SpellResult{Target: sim.Encounter.ActiveTargetUnits[0], Outcome: core.OutcomeHit, Damage: damage})
	stepPast(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

func takeHit(t *testing.T, sim *core.Simulation, caster *testCaster) {
	caster.OnSpellHitTaken(sim, &core.Spell{ProcMask: core.ProcMaskMeleeMHAuto, SpellSchool: core.SpellSchoolPhysical, Unit: sim.Encounter.ActiveTargetUnits[0]},
		&core.SpellResult{Target: &caster.Unit, Outcome: core.OutcomeHit, Damage: 100})
	stepPast(t, sim, sim.CurrentTime+core.SpellBatchWindow)
}

// FiredSpellHandler builds a proc spell stating one A_PROC_TRIGGER_SPELL where the spell it fires restores
// mana to the wearer or changes one of the wearer's category cooldowns. One that does neither is refused.
func TestFiredSpellUnsupported(t *testing.T) {
	const gainID, cooldownID, damageID int32 = 1306613, 1306610, 1293421
	onWearer := [2]dbcenums.ImplicitTarget{dbcenums.TARGET_UNIT_CASTER}
	reshape := func(id int32, effect spelldata.Effect) {
		effect.SpellID = id
		editRow(t, id, func(s *spelldata.Spell) { s.Effects = []spelldata.Effect{effect} })
	}
	reshape(gainID, spelldata.Effect{Type: dbcenums.E_ENERGIZE, Misc: int32(dbcenums.POWER_MANA), BasePoints: 40, Target: onWearer})
	reshape(cooldownID, spelldata.Effect{Type: dbcenums.E_MODIFY_COOLDOWNS_BY_CATEGORY, Misc: 19, BasePoints: -100000, Target: onWearer})
	reshape(damageID, spelldata.Effect{Type: dbcenums.E_SCHOOL_DAMAGE, BasePoints: 100,
		Target: [2]dbcenums.ImplicitTarget{dbcenums.TARGET_UNIT_TARGET_ENEMY}})
	firing := func(fired int32) *spelldata.Spell {
		const procID int32 = 991520
		return &spelldata.Spell{ID: procID, Name: "Test Proc", Effects: []spelldata.Effect{{SpellID: procID,
			Type: dbcenums.E_APPLY_AURA, Aura: dbcenums.A_PROC_TRIGGER_SPELL, TriggerID: fired, Target: onWearer}}}
	}

	for _, fired := range []int32{gainID, cooldownID} {
		if got := FiredSpellUnsupported(firing(fired)); len(got) > 0 {
			t.Errorf("a proc firing %d is refused: %v", fired, got)
		}
	}
	got := FiredSpellUnsupported(firing(damageID))
	if !slices.ContainsFunc(got, func(reason string) bool { return strings.Contains(reason, "neither restores") }) {
		t.Errorf("a proc firing damage is refused for %v, want the spell it fires named", got)
	}
}

// Each main-hand hit outside the trigger's lockout rolls its chance for the mana the fired spell
// rolls, a hit inside it or off the other hand restores nothing, and a wearer with no mana bar gets
// no listener at all.
func TestManabladeRestoresManaOnTheImbuedHandsHits(t *testing.T) {
	const imbueID int32 = 991503
	editRow(t, manabladeProc, func(s *spelldata.Spell) { s.ICDMs = 3000 })
	trigger := spelldata.MustFind(manabladeProc)
	lockout, gain := trigger.ICD(), firedSpell(manabladeProc).EnergizeEffect()
	needAmount(t, "1306613's mana", gain.Max())
	sim, mage := newImbuedSim(t, testMage(), imbueID, 8715, manabladeProc)
	spent := mage.NewManaMetrics(core.ActionID{SpellID: 1})

	var procs int32
	for range 50 {
		stepPast(t, sim, sim.CurrentTime+lockout)
		mage.SpendMana(sim, mage.CurrentMana(), spent)
		before, _ := gainedFrom(mage, imbueID)
		dealHit(t, sim, mage, core.ProcMaskMeleeOHAuto)
		if got, _ := gainedFrom(mage, imbueID); got != before {
			t.Fatalf("an off-hand hit restored %v mana, want none", got-before)
		}
		dealHit(t, sim, mage, core.ProcMaskMeleeMHAuto)
		gained, events := gainedFrom(mage, imbueID)
		if events == procs {
			continue
		}
		procs = events
		if got := gained - before; got < gain.Min() || got > gain.Max() {
			t.Errorf("a proc restored %v mana, want %v to %v", got, gain.Min(), gain.Max())
		}
		mage.SpendMana(sim, mage.CurrentMana(), spent)
		for range 20 {
			dealHit(t, sim, mage, core.ProcMaskMeleeMHSpecial)
		}
		if _, got := gainedFrom(mage, imbueID); got != procs {
			t.Errorf("hits inside the %v lockout restored mana %d more times, want none", lockout, got-procs)
		}
	}
	if chance := trigger.StatedChance(); !plausibleProcs(procs, 50, chance) {
		t.Errorf("%d procs over 50 main-hand hits, want about %v at %v", procs, 50*chance, chance)
	}

	_, warrior := newImbuedSim(t, testWarrior(), 991504, 8715, manabladeProc)
	if auraByLabel(&warrior.Character, "Test Imbue") != nil {
		t.Error("a wearer with no mana bar gets a Manablade listener")
	}
}

// A melee hit the wearer takes rolls the chance that takes the fired spell's reduction off its
// category's cooldown, the one Fire Blast runs on. The wearer's own hits do not, and neither does a
// hit inside the trigger's lockout.
func TestSparkResetsItsCategoryOnHitsTaken(t *testing.T) {
	editRow(t, sparkProc, func(s *spelldata.Spell) { s.ICDMs = 4000 })
	editRow(t, firedSpell(sparkProc).ID, func(s *spelldata.Spell) {
		for i := range s.Effects {
			if s.Effects[i].Type == dbcenums.E_MODIFY_COOLDOWNS_BY_CATEGORY {
				s.Effects[i].BasePoints = -100000
			}
		}
	})
	trigger := spelldata.MustFind(sparkProc)
	cooldown := firedSpell(sparkProc).CategoryCooldownEffect()
	if cooldown == spelldata.NilEffect {
		t.Fatalf("%d fires no category cooldown change", sparkProc)
	}
	lockout, held := trigger.ICD(), -cooldown.TimeValue()
	sim, mage := newImbuedSim(t, testMage(), 991505, 8707, sparkProc)
	timer := mage.CategoryTimer(cooldown.Misc)

	timer.Set(sim.CurrentTime + held)
	for range 50 {
		dealHit(t, sim, mage, core.ProcMaskMeleeMHAuto)
	}
	if timer.IsReady(sim) {
		t.Fatalf("the wearer's own hits reset category %d", cooldown.Misc)
	}

	var procs int32
	for range 50 {
		stepPast(t, sim, sim.CurrentTime+lockout)
		timer.Set(sim.CurrentTime + held)
		takeHit(t, sim, mage)
		if !timer.IsReady(sim) {
			continue
		}
		procs++
		timer.Set(sim.CurrentTime + held)
		for range 20 {
			takeHit(t, sim, mage)
		}
		if timer.IsReady(sim) {
			t.Errorf("a hit taken inside the %v lockout reset category %d", lockout, cooldown.Misc)
		}
	}
	if chance := trigger.StatedChance(); !plausibleProcs(procs, 50, chance) {
		t.Errorf("%d procs over 50 hits taken, want about %v at %v", procs, 50*chance, chance)
	}
}

// Scroll of Imbue Striking's enchant 8708 names 1308935, which fires 1308937's Arcane damage. Scroll of
// Imbue Quickening's 8712 names 1309765, which fires 1309761's wand speed.
const (
	strikingProc   int32 = 1308935
	quickeningProc int32 = 1309765
)

// How often the wearer has cast the spell Imbue Striking's proc fires at the enemy.
func strikingCasts(t *testing.T, caster *testCaster, enemy *core.Unit) int32 {
	t.Helper()
	return mustGetSpell(t, caster, firedSpell(strikingProc).ID).SpellMetrics[enemy.UnitIndex].Casts
}

// The wearer starts an Arcane Missiles channel on the enemy.
func channelArcaneMissiles(sim *core.Simulation, caster *testCaster, enemy *core.Unit) {
	const arcaneMissiles int32 = 25345
	caster.OnApplyEffects(sim, enemy, &core.Spell{ActionID: core.ActionID{SpellID: arcaneMissiles}, Unit: &caster.Unit})
}

// Each spell hit outside the trigger's lockout rolls its chance to cast the missile, a landing with no
// damage among them. A hit inside it casts none, and neither does a swing or a wand shot.
func TestStrikingCastsItsMissileOnSpellHits(t *testing.T) {
	editRow(t, strikingProc, func(s *spelldata.Spell) { s.ICDMs = 5000 })
	trigger := spelldata.MustFind(strikingProc)
	sim, mage := newImbuedSim(t, testMage(), 991521, 8708, strikingProc)
	enemy := mage.CurrentTarget
	channelArcaneMissiles(sim, mage, enemy)

	for range 50 {
		for _, mask := range []core.ProcMask{core.ProcMaskMeleeMHAuto, core.ProcMaskMeleeOHAuto, core.ProcMaskRangedAuto} {
			dealHit(t, sim, mage, mask)
		}
	}
	if got := strikingCasts(t, mage, enemy); got != 0 {
		t.Fatalf("swings and shots cast the missile %d times, want none", got)
	}

	var procs int32
	for i := range 100 {
		stepPast(t, sim, sim.CurrentTime+trigger.ICD())
		dealHitFor(t, sim, mage, core.ProcMaskSpellDamage, float64(i%2*100))
		if strikingCasts(t, mage, enemy) == procs {
			continue
		}
		procs = strikingCasts(t, mage, enemy)
		for range 20 {
			dealHit(t, sim, mage, core.ProcMaskSpellDamage)
		}
		if got := strikingCasts(t, mage, enemy); got != procs {
			t.Fatalf("hits inside the %v lockout cast the missile %d more times, want none", trigger.ICD(), got-procs)
		}
	}
	if chance := trigger.StatedChance(); !plausibleProcs(procs, 100, chance) {
		t.Errorf("%d procs over 100 spell hits, want about %v at %v", procs, 100*chance, chance)
	}
}

// Every hit below lands on the first enemy. The missile flies at the enemy of the last Arcane Missiles
// channel, and a proc with no such enemy left casts nothing and still starts the ICD.
func TestStrikingFliesAtTheLastChannelsEnemy(t *testing.T) {
	everyHit(t, strikingProc)
	editRow(t, strikingProc, func(s *spelldata.Spell) { s.ICDMs = 5000 })
	icd := spelldata.MustFind(strikingProc).ICD()
	sim, mage := newImbuedSim(t, testMage(), 991525, 8708, strikingProc)
	struck, other := sim.Encounter.ActiveTargetUnits[0], sim.Encounter.ActiveTargetUnits[1]

	var onStruck, onOther int32
	hit := func(when string, wantStruck, wantOther int32) {
		t.Helper()
		dealHit(t, sim, mage, core.ProcMaskSpellDamage)
		gotStruck, gotOther := strikingCasts(t, mage, struck)-onStruck, strikingCasts(t, mage, other)-onOther
		if gotStruck != wantStruck || gotOther != wantOther {
			t.Errorf("%s: %d missiles at the enemy hit and %d at the other, want %d and %d", when, gotStruck, gotOther, wantStruck, wantOther)
		}
		onStruck, onOther = onStruck+gotStruck, onOther+gotOther
	}

	hit("before any channel", 0, 0)
	channelArcaneMissiles(sim, mage, other)
	hit("inside the ICD of the proc that had no enemy", 0, 0)
	stepPast(t, sim, sim.CurrentTime+icd)
	hit("after a channel on the other enemy", 0, 1)
	stepPast(t, sim, sim.CurrentTime+icd)
	channelArcaneMissiles(sim, mage, struck)
	hit("after a channel on the enemy hit", 1, 0)
	stepPast(t, sim, sim.CurrentTime+icd)
	channelArcaneMissiles(sim, mage, other)
	sim.Encounter.ActiveTargets[1].Die(sim, 0)
	hit("once the channel's enemy died", 0, 0)
	stepPast(t, sim, sim.CurrentTime+icd)
	sim.Encounter.AllTargets[1].Enable(sim)
	hit("once another enemy took its place", 0, 0)
	channelArcaneMissiles(sim, mage, struck)
	sim.Cleanup()
	sim.Reset()
	onStruck, onOther = strikingCasts(t, mage, struck), strikingCasts(t, mage, other)
	hit("before any channel of the next iteration", 0, 0)
}

// A spell comes from no weapon hand, so its hits roll while the imbued weapon is worn and stop once the
// swap set, which carries no imbue, takes its place.
func TestStrikingFollowsTheImbuedWeapon(t *testing.T) {
	const imbueID int32 = 991523
	everyHit(t, strikingProc)
	core.AddToDatabase(&proto.SimDatabase{Consumables: []*proto.Consumable{{Id: imbueID, Name: "Test Striking",
		Type: proto.ConsumableType_ConsumableTypeWeaponImbue, TemporaryEnchant: &proto.SimEnchant{EffectId: 8708}}}})
	NewSpellDataTemporaryEnchant(imbueID, SchoolPiercing{}, strikingProc)
	sim, character := newImbueSwapSim(t, &proto.ConsumesSpec{MhWeaponImbueId: imbueID}, true)
	mage := sim.Raid.Parties[0].Players[0].(*testCaster)
	enemy := mage.CurrentTarget
	channelArcaneMissiles(sim, mage, enemy)

	for _, tc := range []struct {
		set  proto.APLActionItemSwap_SwapSet
		want int32
	}{{proto.APLActionItemSwap_Main, 1}, {proto.APLActionItemSwap_Swap1, 0}, {proto.APLActionItemSwap_Main, 1}} {
		character.ItemSwap.SwapItems(sim, tc.set, false)
		stepPast(t, sim, sim.CurrentTime+spelldata.MustFind(strikingProc).ICD())
		before := strikingCasts(t, mage, enemy)
		dealHit(t, sim, mage, core.ProcMaskSpellDamage)
		if got := strikingCasts(t, mage, enemy) - before; got != tc.want {
			t.Errorf("a spell hit in the %v set cast the missile %d times, want %d", tc.set, got, tc.want)
		}
	}
}

// With the imbue on the main hand of one set and the off hand of the other, only the hand carrying it in
// the worn set rolls.
func TestImbueRollsOnTheHandCarryingItInTheWornSet(t *testing.T) {
	const imbueID int32 = 991524
	everyHit(t, manabladeProc)
	core.AddToDatabase(&proto.SimDatabase{Consumables: []*proto.Consumable{{Id: imbueID, Name: "Test Manablade",
		Type: proto.ConsumableType_ConsumableTypeWeaponImbue, TemporaryEnchant: &proto.SimEnchant{EffectId: 8715}}}})
	NewSpellDataTemporaryEnchant(imbueID, SchoolPiercing{}, manabladeProc)
	sim, character := newImbueSwapSim(t, &proto.ConsumesSpec{MhWeaponImbueId: imbueID, SwapOhWeaponImbueId: imbueID}, true)
	mage := sim.Raid.Parties[0].Players[0].(*testCaster)

	for _, tc := range []struct {
		set             proto.APLActionItemSwap_SwapSet
		silent, carries core.ProcMask
	}{
		{proto.APLActionItemSwap_Main, core.ProcMaskMeleeOHAuto, core.ProcMaskMeleeMHAuto},
		{proto.APLActionItemSwap_Swap1, core.ProcMaskMeleeMHAuto, core.ProcMaskMeleeOHAuto},
	} {
		character.ItemSwap.SwapItems(sim, tc.set, false)
		stepPast(t, sim, sim.CurrentTime+spelldata.MustFind(manabladeProc).ICD())
		_, before := gainedFrom(mage, imbueID)
		dealHit(t, sim, mage, tc.silent)
		if _, got := gainedFrom(mage, imbueID); got != before {
			t.Errorf("the hand without the imbue procs it in the %v set", tc.set)
		}
		dealHit(t, sim, mage, tc.carries)
		if _, got := gainedFrom(mage, imbueID); got != before+1 {
			t.Errorf("the hand with the imbue procs it %d times in the %v set, want once", got-before, tc.set)
		}
	}
}

// A spell hit puts up 1309761, whose ranged haste speeds up the wand.
func TestQuickeningSpeedsUpTheWand(t *testing.T) {
	everyHit(t, quickeningProc)
	sim, mage := newImbuedSim(t, testMage(), 991522, 8712, quickeningProc)
	before := mage.PseudoStats.RangedSpeedMultiplier

	dealHit(t, sim, mage, core.ProcMaskSpellDamage)
	if got := mage.PseudoStats.RangedSpeedMultiplier; got <= before {
		t.Errorf("a spell hit leaves the ranged speed multiplier at %v, want over %v", got, before)
	}
}

// An imbue's proc is built where the spell it fires deals damage at once or puts auras on the wearer, and
// refused where that spell puts one on an enemy.
func TestEnchantProcUnsupported(t *testing.T) {
	onWearer := [2]dbcenums.ImplicitTarget{dbcenums.TARGET_UNIT_CASTER}
	onEnemy := [2]dbcenums.ImplicitTarget{dbcenums.TARGET_UNIT_TARGET_ENEMY}
	fired := firedSpell(strikingProc).ID
	for _, tc := range []struct {
		name   string
		effect spelldata.Effect
		builds bool
	}{
		{"damage", spelldata.Effect{Type: dbcenums.E_SCHOOL_DAMAGE, BasePoints: 100, Target: onEnemy}, true},
		{"a buff", spelldata.Effect{Type: dbcenums.E_APPLY_AURA, Aura: dbcenums.A_MOD_RANGED_HASTE, BasePoints: 20, Target: onWearer}, true},
		{"a root", spelldata.Effect{Type: dbcenums.E_APPLY_AURA, Aura: dbcenums.A_MOD_ROOT, Target: onEnemy}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.effect.SpellID = fired
			editRow(t, fired, func(s *spelldata.Spell) { s.DurationMs, s.Effects = 10000, []spelldata.Effect{tc.effect} })
			if got := EnchantProcUnsupported(spelldata.MustFind(strikingProc)); (len(got) == 0) != tc.builds {
				t.Errorf("refused for %v, want it built: %v", got, tc.builds)
			}
		})
	}
}

// A stone shaped like Dense Sharpening Stone 12404 (Effect 54, enchant 1643's 8 weapon damage) and a
// poison shaped like Instant Poison VI 8928 (Effect 360, enchant 625's combat spell 11337): one hand
// carries both.
func TestStoneAndPoisonShareAHand(t *testing.T) {
	const stone, poison int32 = 991513, 991514
	const mainHandID, offHandID int32 = 991511, 991512
	core.AddToDatabase(&proto.SimDatabase{
		Items: []*proto.SimItem{testOneHander(mainHandID), testOneHander(offHandID)},
		Consumables: []*proto.Consumable{
			{Id: stone, Name: "Test Stone", Type: proto.ConsumableType_ConsumableTypeImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 1643, WeaponDamage: 8}},
			{Id: poison, Name: "Test Poison", Type: proto.ConsumableType_ConsumableTypeWeaponImbue,
				TemporaryEnchant: &proto.SimEnchant{EffectId: 625, EnchantEffects: []*proto.ItemEffect{{BuffId: 11337}}}},
		},
	})
	NewSpellDataTemporaryEnchant(stone, SchoolPiercing{})
	NewSpellDataTemporaryEnchant(poison, SchoolPiercing{})

	player := testMage()
	player.Name = "Wearer"
	player.Buffs = &proto.IndividualBuffs{}
	player.Equipment = &proto.EquipmentSpec{Items: testHands(&proto.ItemSpec{Id: mainHandID}, &proto.ItemSpec{Id: offHandID})}
	player.Consumables = &proto.ConsumesSpec{MhImbueId: stone, MhWeaponImbueId: poison}
	player.Rotation = &proto.APLRotation{}
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 1},
		Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: &proto.PartyBuffs{}}}},
		Encounter:  &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 600},
	}, simsignals.CreateSignals())
	character := sim.Raid.Parties[0].Players[0].GetCharacter()

	mainHand := character.Equipment[proto.ItemSlot_ItemSlotMainHand]
	if mainHand.TempEnchant != 1643 || mainHand.WeaponImbue != 625 {
		t.Fatalf("main hand carries enchant %d and imbue %d, want the stone's 1643 and the poison's 625", mainHand.TempEnchant, mainHand.WeaponImbue)
	}
	if got := character.WeaponFromMainHand().BaseDamageMin; got != 58 {
		t.Errorf("main hand deals %v minimum damage, want the sword's 50 and the stone's 8", got)
	}
	if auraByLabel(character, "Test Poison") == nil {
		t.Error("no listener casts the poison's combat spell beside the stone")
	}
}

func pseudoStats(stat proto.PseudoStat, value float64) []float64 {
	pseudo := make([]float64, stats.PseudoStatsLen)
	pseudo[stat] = value
	return pseudo
}
