//go:build with_db

package forever_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	_ "github.com/wowsims/forever/sim/mage" // registers Atiesh, Greatstaff of the Guardian.
)

// The warrior stand-in of class class wearing one item, in a party with these party buffs.
func partyItemWearer(t *testing.T, seed int64, class proto.Class, slot proto.ItemSlot, itemID int32, party *proto.PartyBuffs) (*core.Simulation, *core.Character) {
	t.Helper()
	return partyItemSim(seed, partyItemRaid(class, slot, itemID, party))
}

func partyItemSim(seed int64, raid *proto.Raid) (*core.Simulation, *core.Character) {
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: seed},
		Raid:       raid,
		Encounter:  &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 60}}, Duration: 180},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// The character sheet's stats for partyItemWearer's stand-in.
func partyItemSheet(t *testing.T, class proto.Class, slot proto.ItemSlot, itemID int32, party *proto.PartyBuffs) *proto.UnitStats {
	t.Helper()
	result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: partyItemRaid(class, slot, itemID, party), SkipRotation: true})
	if result.ErrorResult != "" {
		t.Fatalf("ComputeStats: %s", result.ErrorResult)
	}
	return result.RaidStats.Parties[0].Players[0].FinalStats
}

func partyItemRaid(class proto.Class, slot proto.ItemSlot, itemID int32, party *proto.PartyBuffs) *proto.Raid {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[slot].Id = itemID
	player := &proto.Player{
		Name: "Wearer", Class: class, Race: proto.Race_RaceTroll,
		Equipment:   &proto.EquipmentSpec{Items: items},
		Consumables: &proto.ConsumesSpec{},
		Buffs:       &proto.IndividualBuffs{},
		Rotation:    &proto.APLRotation{},
	}
	core.WithSpec(player, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{}})
	return &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{player}, Buffs: party}}}
}

// Darkspear 12802's 1314143 grants 16939's crit on the chance 1314143 states, with its time between procs.
func TestDarkspearGrantsItsPartyCritOnItsChance(t *testing.T) {
	trigger, crit := spelldata.MustFind(1314143), spelldata.MustFind(16939)
	chance := trigger.StatedChance()
	if chance <= 0 || chance >= 1 {
		t.Fatalf("1314143 states a %v chance, want a roll", chance)
	}
	hitsToProc := func(sim *core.Simulation, character *core.Character, buff *core.Aura) int {
		t.Helper()
		limit := int(50 / chance)
		hits := 0
		for ; !buff.IsActive(); hits++ {
			if hits == limit {
				t.Fatalf("%d melee hits granted no Darkspear crit", limit)
			}
			dealHit(t, sim, character, meleeSwing(&character.Unit))
		}
		return hits
	}

	total := 0
	const wielders = 300
	for seed := range int64(wielders) {
		sim, character := partyItemWearer(t, seed+1, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotMainHand, 12802, &proto.PartyBuffs{})
		buff := character.GetAura("Darkspear (Player)")
		if buff == nil {
			t.Fatal("12802 registers no Darkspear crit")
		}
		total += hitsToProc(sim, character, buff)
	}
	// The hits to the first proc are geometric: mean 1/p, spread sqrt(1-p)/p, over the wielders.
	want := 1 / chance
	band := 4 * math.Sqrt(1-chance) / chance / math.Sqrt(wielders)
	if mean := float64(total) / wielders; math.Abs(mean-want) > band {
		t.Errorf("the first proc took %v hits on average, want %v within %v", mean, want, band)
	}

	sim, character := partyItemWearer(t, 1, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotMainHand, 12802, &proto.PartyBuffs{})
	buff := character.GetAura("Darkspear (Player)")
	before := character.GetStats()
	hitsToProc(sim, character, buff)
	raised := sim.CurrentTime
	for _, stat := range []stats.Stat{stats.PhysicalCritPercent, stats.SpellCritPercent} {
		if got, want := character.GetStat(stat)-before[stat], crit.EffectN(1).Average(); got != want {
			t.Errorf("the buff adds %v %v, want %v", got, stat, want)
		}
	}
	if buff.Duration != crit.Duration() {
		t.Errorf("the buff lasts %v, want %v", buff.Duration, crit.Duration())
	}

	stepTo(t, sim, raised+crit.Duration()+time.Millisecond)
	for range int(10 / chance) {
		dealHit(t, sim, character, meleeSwing(&character.Unit))
	}
	if buff.IsActive() {
		t.Errorf("the buff came back within the %v between procs", trigger.ICD())
	}
	stepTo(t, sim, raised+trigger.ICD())
	hitsToProc(sim, character, buff)
}

// The party's Darkspear and the wielder's own bid in one category: the wielder has 16939's crit once.
func TestDarkspearAndThePartysDarkspearDoNotStack(t *testing.T) {
	sim, character := partyItemWearer(t, 1, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotMainHand, 12802, &proto.PartyBuffs{Darkspear: true})
	own, party := character.GetAura("Darkspear (Player)"), character.GetAura("Darkspear (External)")
	if own == nil || party == nil {
		t.Fatalf("the wielder carries %v and %v, want both copies", own, party)
	}
	own.Deactivate(sim)
	party.Deactivate(sim)
	before := character.GetStat(stats.PhysicalCritPercent)

	party.Activate(sim)
	own.Activate(sim)
	if got, want := character.GetStat(stats.PhysicalCritPercent)-before, spelldata.MustFind(16939).EffectN(1).Average(); got != want {
		t.Errorf("both copies up add %v crit, want %v", got, want)
	}
}

// The party items whose use puts the party buff's own copy on the wearer.
var partyItemUses = []struct {
	name           string
	itemID, buffID int32
	class          proto.Class
	slot           proto.ItemSlot
	cdType         core.CooldownType
	stat           stats.Stat
	party          *proto.PartyBuffs // The party buff the item's buff shares a category with.
}{
	{"Admiral's Hat", 10030, 12022, proto.Class_ClassWarrior, proto.ItemSlot_ItemSlotHead, core.CooldownTypeSurvival, stats.Stamina, &proto.PartyBuffs{AdmiralsHat: true}},
	{"Headmaster's Charge", 13937, 18264, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, core.CooldownTypeDPS, stats.Intellect, &proto.PartyBuffs{HeadmastersCharge: true}},
}

// Admiral's Hat 10030 and Headmaster's Charge 13937 in the main set start the iteration with the buff
// up for its full duration and the use on its cooldown. Beside the party's own buff they add nothing
// more, and a use once the cooldown is up refreshes the buff without adding to it.
func TestPartyItemUsesStartUpAndAddTheirStatOnce(t *testing.T) {
	for _, item := range partyItemUses {
		t.Run(item.name, func(t *testing.T) {
			buff := spelldata.MustFind(item.buffID)
			amount := buff.EffectN(1).Average()
			cooldown, category, categoryCooldown := classItemOnUse(t, item.itemID)
			_, bare := partyItemWearer(t, 1, item.class, item.slot, 0, &proto.PartyBuffs{})
			_, partyOnly := partyItemWearer(t, 1, item.class, item.slot, 0, item.party)
			if got := partyOnly.GetStat(item.stat) - bare.GetStat(item.stat); got != amount {
				t.Errorf("the party's buff adds %v %v, want %v", got, item.stat, amount)
			}

			for _, tc := range []struct {
				name  string
				party *proto.PartyBuffs
			}{
				{"alone", &proto.PartyBuffs{}},
				{"beside the party's", item.party},
			} {
				t.Run(tc.name, func(t *testing.T) {
					sim, character := partyItemWearer(t, 1, item.class, item.slot, item.itemID, tc.party)
					if got := character.GetStat(item.stat) - bare.GetStat(item.stat); got != amount {
						t.Errorf("the wearer starts with %v more %v than one without the item, want %v", got, item.stat.StatName(), amount)
					}
					use := character.GetSpell(core.ActionID{ItemID: item.itemID})
					if use == nil || use.CD.ReadyAt() != cooldown {
						t.Fatalf("the use is ready at %v, want %v", use.CD.ReadyAt(), cooldown)
					}
					aura := character.GetAura(item.name + " (Player)")
					if tc.party.AdmiralsHat || tc.party.HeadmastersCharge {
						return
					}
					if !aura.IsActive() || aura.ExpiresAt() != sim.CurrentTime+buff.Duration() {
						t.Errorf("the buff is active %v until %v, want active until %v", aura.IsActive(), aura.ExpiresAt(), sim.CurrentTime+buff.Duration())
					}

					use.CD.Reset()
					before := character.GetStats()
					useTrinket(t, sim, character, item.itemID, item.cdType, cooldown, category, categoryCooldown)
					if got := gained(character, before, item.stat); got != 0 {
						t.Errorf("a use on the buff adds %v %v, want none", got, item.stat.StatName())
					}
				})
			}
		})
	}
}

// A wearer of Admiral's Hat 10030 starts at full health, and one of Headmaster's Charge 13937 at full
// mana, at the maximum the buff raises.
func TestPartyItemUsesStartTheWearerFull(t *testing.T) {
	_, bare := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotHead, 0)
	_, hat := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotHead, 10030)
	if hat.MaxHealth() <= bare.MaxHealth() || hat.CurrentHealth() != hat.MaxHealth() {
		t.Errorf("the hat's wearer starts at %v of %v health, want full above %v", hat.CurrentHealth(), hat.MaxHealth(), bare.MaxHealth())
	}
	_, staff := itemWearer(t, proto.Class_ClassPaladin, proto.ItemSlot_ItemSlotMainHand, 13937)
	if staff.MaxMana() <= bare.MaxMana() || staff.CurrentMana() != staff.MaxMana() {
		t.Errorf("the staff's wearer starts at %v of %v mana, want full above %v", staff.CurrentMana(), staff.MaxMana(), bare.MaxMana())
	}
}

// With an item swap set on, Headmaster's Charge 13937 in the main set starts the iteration with its
// buff up, and the buff falls off when a swap takes the staff off. In the swap set alone it starts
// with no buff.
func TestHeadmastersChargeStartsUpOnlyFromTheMainSet(t *testing.T) {
	const staff = 13937
	// Night Watch Shortsword 935 is a one-hand weapon with no item effect.
	swapRaid := func(mainHand, swapped int32) *proto.Raid {
		raid := partyItemRaid(proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, mainHand, &proto.PartyBuffs{})
		player := raid.Parties[0].Players[0]
		player.EnableItemSwap = true
		player.ItemSwap = &proto.ItemSwap{Items: weaponSlots(swapped, 0)}
		return raid
	}

	sim, character := partyItemSim(1, swapRaid(staff, 935))
	buff := character.GetAura("Headmaster's Charge (Player)")
	if !buff.IsActive() {
		t.Fatal("the iteration starts with the staff's buff down")
	}
	before := character.GetStats()
	character.ItemSwap.SwapItems(sim, proto.APLActionItemSwap_Swap1, false)
	if buff.IsActive() {
		t.Error("the staff's buff stays up after the staff is swapped out")
	}
	if got := gained(character, before, stats.Intellect); got != -spelldata.MustFind(18264).EffectN(1).Average() {
		t.Errorf("swapping the staff out moves Intellect by %v, want the buff's taken off", got)
	}

	_, swapOnly := partyItemSim(1, swapRaid(935, staff))
	if aura := swapOnly.GetAura("Headmaster's Charge (Player)"); aura.IsActive() {
		t.Error("a staff in the swap set alone starts with its buff up")
	}
}

// Atiesh, Greatstaff of the Guardian 22589's party aura 28142 gives the mage wearing it 28142's
// spell crit, and the party buff's count adds the other members' staves on top.
func TestAtieshGreatstaffOfTheGuardianGivesItsWearerItsSpellCrit(t *testing.T) {
	_, bare := partyItemWearer(t, 1, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, 0, &proto.PartyBuffs{})
	_, wearer := partyItemWearer(t, 1, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, 22589, &proto.PartyBuffs{})
	_, counted := partyItemWearer(t, 1, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, 22589, &proto.PartyBuffs{AtieshMage: 1})
	staff := spelldata.MustFind(28142).EffectN(1).Average()

	spellCrit := func(character *core.Character) float64 { return character.GetStat(stats.SpellCritPercent) }
	if got := spellCrit(wearer) - spellCrit(bare); math.Abs(got-staff) > 1e-9 {
		t.Errorf("the staff adds %v spell crit, want %v", got, staff)
	}
	if got := spellCrit(counted) - spellCrit(bare); math.Abs(got-2*staff) > 1e-9 {
		t.Errorf("the staff and one more in the party add %v spell crit, want %v", got, 2*staff)
	}
	if got := wearer.GetStat(stats.PhysicalCritPercent) - bare.GetStat(stats.PhysicalCritPercent); got != 0 {
		t.Errorf("the staff adds %v physical crit, want none", got)
	}

	bareSheet := partyItemSheet(t, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, 0, &proto.PartyBuffs{})
	wearerSheet := partyItemSheet(t, proto.Class_ClassMage, proto.ItemSlot_ItemSlotMainHand, 22589, &proto.PartyBuffs{})
	sheetCrit := func(sheet *proto.UnitStats) float64 {
		return stats.PseudoStatValue(sheet.PseudoStats, proto.PseudoStat_PseudoStatSpellCritPercent)
	}
	if got := sheetCrit(wearerSheet) - sheetCrit(bareSheet); math.Abs(got-staff) > 1e-9 {
		t.Errorf("the character sheet shows the staff's spell crit as %v, want %v", got, staff)
	}
}
