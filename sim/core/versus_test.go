package core

import (
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

// Every creature family but Aquatic, Serpentine, Swine and Winged, which give no mob type, counts as a mob type on a
// target with none of its own, so a family added to the enum needs its mob type.
func TestATargetOfAFamilyCountsAsTheFamilysMobType(t *testing.T) {
	spanning := map[proto.CreatureFamily]bool{
		proto.CreatureFamily_CreatureFamilyUnknown:    true,
		proto.CreatureFamily_CreatureFamilyAquatic:    true,
		proto.CreatureFamily_CreatureFamilySerpentine: true,
		proto.CreatureFamily_CreatureFamilySwine:      true,
		proto.CreatureFamily_CreatureFamilyWinged:     true,
	}
	for value, name := range proto.CreatureFamily_name {
		family := proto.CreatureFamily(value)
		got := NewTarget(&proto.Target{CreatureFamily: family}, 0).MobType
		if spanning[family] != (got == proto.MobType_MobTypeUnknown) {
			t.Errorf("a %s target with no mob type counts as %v", name, got)
		}
	}
	if got := NewTarget(&proto.Target{MobType: proto.MobType_MobTypeUndead, CreatureFamily: proto.CreatureFamily_CreatureFamilyTroll}, 0).MobType; got != proto.MobType_MobTypeUndead {
		t.Errorf("an Undead Troll counts as %v, want Undead alone", got)
	}
}

// A Fire Elemental with no mob type takes every bonus against Elementals: a target match and the
// Skyborne's Elemental Insight on the attack table.
func TestAFireElementalTakesTheBonusesAgainstElementals(t *testing.T) {
	sim, fw := setupRacialSimAgainst(proto.Race_RaceHighOrderSkyborne,
		&proto.Target{Name: "target", Level: 63, CreatureFamily: proto.CreatureFamily_CreatureFamilyFireElemental})
	target := sim.Encounter.ActiveTargetUnits[0]

	if !(VersusTargets{MobTypes: []proto.MobType{proto.MobType_MobTypeElemental}}).Matches(target) {
		t.Error("a Fire Elemental with no mob type is no Elemental to a versus check")
	}
	if got := fw.AttackTables[target.UnitIndex].DamageDealtMultiplier; !WithinToleranceFloat64(1.05, got, 0.0001) {
		t.Errorf("Elemental Insight deals x%0.4f to a Fire Elemental with no mob type, want x1.05", got)
	}
}

// A bonus against mounted targets reads the target's own setting, whatever its mob type, and a bonus that names only
// mob types leaves a mounted target of another type alone.
func TestAMountedTargetTakesTheBonusesThatNameIt(t *testing.T) {
	giants := []proto.MobType{proto.MobType_MobTypeGiant}
	namesMounted := &VersusBonus{MobTypes: giants, Mounted: true, Multiplier: 2}
	namesGiants := &VersusBonus{MobTypes: giants, Multiplier: 2}
	for _, c := range []struct {
		name   string
		target *proto.Target
		bonus  *VersusBonus
		want   float64
	}{
		{"mounted Humanoid", &proto.Target{MobType: proto.MobType_MobTypeHumanoid, Mounted: true}, namesMounted, 2},
		{"Humanoid on foot", &proto.Target{MobType: proto.MobType_MobTypeHumanoid}, namesMounted, 1},
		{"mounted Giant, once", &proto.Target{MobType: proto.MobType_MobTypeGiant, Mounted: true}, namesMounted, 2},
		{"mounted Humanoid, no mounted bonus", &proto.Target{MobType: proto.MobType_MobTypeHumanoid, Mounted: true}, namesGiants, 1},
	} {
		if got := c.bonus.Against(&NewTarget(c.target, 0).Unit); got != c.want {
			t.Errorf("%s: x%v, want x%v", c.name, got, c.want)
		}
	}
}
