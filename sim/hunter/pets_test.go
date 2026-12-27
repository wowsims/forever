package hunter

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
)

// The tallstrider's Dust Cloud bids in the slot the raid's Dust Cloud, Faerie Fire and Curse of
// Recklessness share.
func TestPetDustCloudSharesTheRaidsDustCloudSlot(t *testing.T) {
	for _, c := range []struct {
		name    string
		debuffs *proto.Debuffs
		other   string
		armor   float64
	}{
		{"beside Expose Armor", &proto.Debuffs{ExposeArmor: true}, "Expose Armor (External)", -505},
		{"against the raid's Dust Cloud", &proto.Debuffs{DustCloud: true}, "Dust Cloud (External)", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, pet, target := newPetSim(proto.HunterOptions_Tallstrider, c.debuffs)

			id := core.ActionID{SpellID: spellData.DustCloudTriggered.Highest().ID}
			spell, aura := pet.GetSpell(id), target.GetAuraByID(id)
			if spell == nil || aura == nil {
				t.Fatalf("spell %v, aura %v; the tallstrider has no Dust Cloud", spell, aura)
			}
			if !spell.ExtraCastCondition(sim, target) {
				t.Error("the pet cannot cast Dust Cloud, want it castable over the other debuff")
			}

			other := target.GetAura(c.other)
			before := target.GetStat(stats.Armor)
			spell.SkipCastAndApplyEffects(sim, target)
			if !aura.IsActive() || !other.IsActive() {
				t.Errorf("the pet's Dust Cloud active %v, %s active %v; want both on the target",
					aura.IsActive(), c.other, other.IsActive())
			}
			if got := target.GetStat(stats.Armor) - before; got != c.armor {
				t.Errorf("the pet's Dust Cloud moved armor by %v, want %v", got, c.armor)
			}

			other.Deactivate(sim)
			withPet := target.GetStat(stats.Armor)
			aura.Deactivate(sim)
			if got := withPet - target.GetStat(stats.Armor); got != -505 {
				t.Errorf("with %s off, the pet's Dust Cloud is worth %v, want -505", c.other, got)
			}
		})
	}
}

// The carrion bird's Demoralizing Screech bids in the slot the raid's Demoralizing Shout holds.
func TestPetDemoralizingScreechSharesTheRaidsDemoralizingSlot(t *testing.T) {
	sim, pet, target := newPetSim(proto.HunterOptions_CarrionBird, &proto.Debuffs{DemoralizingShout: true})

	id := core.ActionID{SpellID: spellData.DemoralizingScreechTriggered.Highest().ID}
	spell, aura := pet.GetSpell(id), target.GetAuraByID(id)
	shout := target.GetAura("Demoralizing Shout (External)")
	if spell == nil || aura == nil || shout == nil {
		t.Fatalf("spell %v, aura %v, the raid's shout %v; want all three", spell, aura, shout)
	}

	before := target.GetStat(stats.AttackPower)
	spell.SkipCastAndApplyEffects(sim, target)
	if !aura.IsActive() || !shout.IsActive() {
		t.Errorf("the screech active %v, the shout active %v; want both on the target", aura.IsActive(), shout.IsActive())
	}
	if got := target.GetStat(stats.AttackPower) - before; got != 0 {
		t.Errorf("the screech moved attack power by %v beside the shout, want 0", got)
	}

	shout.Deactivate(sim)
	if got := target.GetStat(stats.AttackPower) - before; got != 0 {
		t.Errorf("with the shout off, attack power moved by %v, want 0: the screech's -205 takes the shout's place", got)
	}
}

// A hunter with no gear and a pet of the family, up for the whole fight, against one target carrying
// the raid's debuffs.
func newPetSim(petType proto.HunterOptions_PetType, debuffs *proto.Debuffs) (*core.Simulation, *HunterPet, *core.Unit) {
	return newPetSimWithTalents(DefaultBMTalents, petType, debuffs)
}

func newPetSimWithTalents(talents string, petType proto.HunterOptions_PetType, debuffs *proto.Debuffs) (*core.Simulation, *HunterPet, *core.Unit) {
	return newPetSimWearing(talents, petType, debuffs, nil)
}

func newPetSimWearing(talents string, petType proto.HunterOptions_PetType, debuffs *proto.Debuffs, worn map[proto.ItemSlot]int32) (*core.Simulation, *HunterPet, *core.Unit) {
	equipment := &proto.EquipmentSpec{}
	if len(worn) > 0 {
		equipment.Items = make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range equipment.Items {
			equipment.Items[i] = &proto.ItemSpec{Id: worn[proto.ItemSlot(i)]}
		}
	}
	sim, hunter, targets := newHunterSim(&proto.Player{Equipment: equipment, TalentsString: talents}, petType, debuffs, core.MakeSingleTargetEncounter(0))
	return sim, hunter.Pet, targets[0]
}

// A reset sim of the player as an orc hunter with no rotation and, unless PetNone, a pet of the family, up for the whole fight.
func newHunterSim(player *proto.Player, petType proto.HunterOptions_PetType, debuffs *proto.Debuffs, encounter *proto.Encounter) (*core.Simulation, *Hunter, []*core.Unit) {
	player.Name, player.Race, player.Class, player.Rotation = "Hunter", proto.Race_RaceOrc, proto.Class_ClassHunter, &proto.APLRotation{}
	player.Spec = &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
		ClassOptions: &proto.HunterOptions{PetType: petType, PetUptime: 1},
	}}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*Hunter), sim.Encounter.AllTargetUnits
}

// The generated family table and the options enum name the same families.
func TestPetFamiliesMatchTheOptions(t *testing.T) {
	for name := range petFamilies {
		if _, ok := proto.HunterOptions_PetType_value[name]; !ok {
			t.Errorf("pet family %q has no HunterOptions.PetType value", name)
		}
	}
	for name, value := range proto.HunterOptions_PetType_value {
		if value == 0 {
			continue
		}
		if _, ok := petFamilies[name]; !ok {
			t.Errorf("HunterOptions.PetType %s names no generated pet family", name)
		}
	}
	for name, value := range proto.HunterOptions_PetAttackSpeed_value {
		if value == 0 {
			continue
		}
		if _, ok := petAttackSpeeds[proto.HunterOptions_PetAttackSpeed(value)]; !ok {
			t.Errorf("HunterOptions.PetAttackSpeed %s names no passive", name)
		}
	}
}

// The options enum names every generated arrow and only generated arrows and bullets, and every
// value is its item's item id, which is what the UI lists them by.
func TestArrowsMatchTheOptions(t *testing.T) {
	for name, arrow := range arrows {
		if value, ok := proto.HunterOptions_Ammo_value[name]; !ok {
			t.Errorf("arrow %q has no HunterOptions.Ammo value", name)
		} else if value != arrow.ItemID {
			t.Errorf("HunterOptions.Ammo %s is %d, not the arrow's item id %d", name, value, arrow.ItemID)
		}
	}
	for name, value := range proto.HunterOptions_Ammo_value {
		if value == 0 {
			continue
		}
		if _, ok := arrows[name]; ok {
			continue
		}
		if bullet, ok := bullets[name]; !ok {
			t.Errorf("HunterOptions.Ammo %s names no generated arrow or bullet", name)
		} else if value != bullet.ItemID {
			t.Errorf("HunterOptions.Ammo %s is %d, not the bullet's item id %d", name, value, bullet.ItemID)
		}
	}
}

// The same for the quivers.
func TestQuiversMatchTheOptions(t *testing.T) {
	for name, quiver := range quivers {
		if value, ok := proto.HunterOptions_QuiverBonus_value[name]; !ok {
			t.Errorf("quiver %q has no HunterOptions.QuiverBonus value", name)
		} else if value != quiver.ItemID {
			t.Errorf("HunterOptions.QuiverBonus %s is %d, not the quiver's item id %d", name, value, quiver.ItemID)
		}
	}
	for name, value := range proto.HunterOptions_QuiverBonus_value {
		if value == 0 {
			continue
		}
		if _, ok := quivers[name]; !ok {
			t.Errorf("HunterOptions.QuiverBonus %s names no generated quiver", name)
		}
	}
}

// With a pet out, Lone Wolf divides the pet's damage by the talent's bonus and gives the hunter
// nothing. Without one, the hunter has the bonus.
func TestLoneWolfCutsThePetsDamage(t *testing.T) {
	bonus := spellData.LoneWolf.EffectAt(1).MultiplierAt(1)
	withoutLoneWolf := strings.Replace(DefaultMMTalents, "25115", "25015", 1)
	sim, pet, _ := newPetSimWithTalents(withoutLoneWolf, proto.HunterOptions_Cat, nil)
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)
	if hunter.Talents.LoneWolf {
		t.Fatalf("talents %s take Lone Wolf, want the Marksmanship set without it", withoutLoneWolf)
	}
	petBase := pet.PseudoStats.DamageDealtMultiplier
	hunterBase := hunter.PseudoStats.DamageDealtMultiplier

	sim, pet, _ = newPetSimWithTalents(DefaultMMTalents, proto.HunterOptions_Cat, nil)
	hunter = sim.Raid.Parties[0].Players[0].(*Hunter)
	if !hunter.Talents.LoneWolf {
		t.Fatalf("talents %s leave out Lone Wolf", DefaultMMTalents)
	}
	if got := pet.PseudoStats.DamageDealtMultiplier / petBase; math.Abs(got-1/bonus) > 1e-9 {
		t.Errorf("Lone Wolf multiplies the pet's damage by %v, want 1/%v", got, bonus)
	}
	if got := hunter.PseudoStats.DamageDealtMultiplier / hunterBase; got != 1 {
		t.Errorf("Lone Wolf with a pet out multiplies the hunter's damage by %v, want 1", got)
	}

	sim, _, _ = newPetSimWithTalents(DefaultMMTalents, proto.HunterOptions_PetNone, nil)
	hunter = sim.Raid.Parties[0].Players[0].(*Hunter)
	if got := hunter.PseudoStats.DamageDealtMultiplier / hunterBase; math.Abs(got-bonus) > 1e-9 {
		t.Errorf("Lone Wolf without a pet multiplies the hunter's damage by %v, want %v", got, bonus)
	}
}

// Trappings of the Unseen Path's 3-piece bonus raises the pet's damage done by its aura 29233's
// percentage while the pet is out.
func TestTrappingsOfTheUnseenPathRaiseThePetsDamage(t *testing.T) {
	want := 1 + spelldata.MustFind(29233).EffectN(1).Percent()
	if want <= 1 {
		t.Fatalf("Beast of the Unseen Path multiplies the pet's damage by %v, want more than 1", want)
	}
	_, bare, _ := newPetSimWithTalents(DefaultBMTalents, proto.HunterOptions_Cat, nil)
	base := bare.PseudoStats.DamageDealtMultiplier

	sim, pet, _ := newPetSimWearing(DefaultBMTalents, proto.HunterOptions_Cat, nil, map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotBack:     21403,
		proto.ItemSlot_ItemSlotFinger1:  21402,
		proto.ItemSlot_ItemSlotMainHand: 21401,
	})
	if !pet.IsEnabled() {
		t.Fatal("the pet is not out at the start")
	}
	if got := pet.PseudoStats.DamageDealtMultiplier / base; math.Abs(got-want) > 1e-9 {
		t.Errorf("with three pieces the pet's damage is multiplied by %v, want %v", got, want)
	}
	pet.Disable(sim)
	if got := pet.PseudoStats.DamageDealtMultiplier / base; math.Abs(got-1) > 1e-9 {
		t.Errorf("the dismissed pet's damage is multiplied by %v, want 1", got)
	}
	pet.Enable(sim, pet)
	if got := pet.PseudoStats.DamageDealtMultiplier / base; math.Abs(got-want) > 1e-9 {
		t.Errorf("the returned pet's damage is multiplied by %v, want %v", got, want)
	}
}

func stepFor(sim *core.Simulation, d time.Duration) {
	end := sim.CurrentTime + d
	sim.AddPendingAction(&core.PendingAction{NextActionAt: end, OnAction: func(*core.Simulation) {}})
	for sim.CurrentTime < end && !sim.Step() {
	}
}

// The hunter's haste rating reaches the tamed pet's swing, on top of the hunter's melee haste.
func TestPetTakesTheHuntersHasteRating(t *testing.T) {
	sim, hunter := newTalentSim("", proto.HunterOptions_Cat)
	pet := hunter.Pet
	bare := pet.TotalMeleeHasteMultiplier()
	hunter.AddStatDynamic(sim, stats.HasteRating, 1.5*core.HasteRatingPerHastePercent)
	hunter.MultiplyMeleeSpeed(sim, 1.1)
	stepFor(sim, core.PetUpdateInterval)
	if got, want := pet.TotalMeleeHasteMultiplier()/bare, 1.015*1.1; !core.WithinToleranceFloat64(want, got, 1e-9) {
		t.Errorf("under 1.5%% haste rating and 10%% melee haste the pet swings at x%v its speed, want x%v", got, want)
	}
}

// The pet takes the hunter's melee haste, but nothing of MultiplyWeaponSpeed, even when called under it.
func TestPetTakesNoneOfTheHuntersWeaponSpeed(t *testing.T) {
	sim, hunter := newTalentSim("", proto.HunterOptions_Cat)
	pet := hunter.Pet
	bare := pet.TotalMeleeHasteMultiplier()
	check := func(when string, want float64) {
		t.Helper()
		stepFor(sim, core.PetUpdateInterval)
		if got := pet.TotalMeleeHasteMultiplier() / bare; !core.WithinToleranceFloat64(want, got, 1e-9) {
			t.Errorf("%s the pet swings at x%v its speed, want x%v", when, got, want)
		}
	}

	hunter.MultiplyWeaponSpeed(sim, 1.5)
	check("under the hunter's weapon speed", 1)
	pet.Disable(sim)
	pet.Enable(sim, pet)
	check("called under the hunter's weapon speed", 1)
	hunter.MultiplyMeleeSpeed(sim, 1.2)
	check("under both", 1.2)
	hunter.MultiplyWeaponSpeed(sim, 1/1.5)
	check("after the weapon speed", 1.2)
}
