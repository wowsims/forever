//go:build with_db

package forever_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Juju Flurry 12450 casts 16322: melee swings speed up and the weapon damage of swings and strikes falls by the same
// factor, until the buff ends.
func TestJujuFlurryTradesWeaponDamageForSwingSpeed(t *testing.T) {
	const viskagTheBloodletter int32 = 17075
	sim, character := warriorWithConsumes(t, &proto.ConsumesSpec{ExtraIds: []int32{12450}}, viskagTheBloodletter, proto.MobType_MobTypeUnknown)
	row := spelldata.MustFind(16322)
	factor := 1 + row.Effect(dbcenums.A_MOD_ATTACKSPEED, 0).Percent()
	if factor <= 1 {
		t.Fatal("16322 states no attack speed")
	}

	// No damage roll, and an off hand for the helpers to read.
	mainHand, offHand := character.AutoAttacks.MH(), character.AutoAttacks.OH()
	mainHand.BaseDamageMax = mainHand.BaseDamageMin
	*offHand = *mainHand

	const attackPower = 1000
	read := func() map[string]float64 {
		return map[string]float64{
			"main-hand damage":                        character.MHWeaponDamage(sim, attackPower),
			"normalized main-hand damage":             character.MHNormalizedWeaponDamage(sim, attackPower),
			"off-hand damage":                         character.OHWeaponDamage(sim, attackPower),
			"normalized off-hand damage":              character.OHNormalizedWeaponDamage(sim, attackPower),
			"main-hand attack power share":            character.MHWeaponDamagePerAttackPower(),
			"normalized main-hand attack power share": character.MHNormalizedWeaponDamagePerAttackPower(),
			"normalized off-hand attack power share":  character.OHNormalizedWeaponDamagePerAttackPower(),
			"melee swing time":                        1 / character.TotalMeleeHasteMultiplier(),
			"ranged haste":                            character.TotalRangedHasteMultiplier(),
		}
	}
	check := func(when string, before, after map[string]float64, want func(name string) float64) {
		t.Helper()
		for name, value := range before {
			if got := after[name] / value; math.Abs(got-want(name)) > 1e-6 {
				t.Errorf("%s the %s is %v of what it was, want %v", when, name, got, want(name))
			}
		}
	}

	before := read()
	spell := character.GetSpell(core.ActionID{ItemID: 12450})
	if spell == nil || character.GetInitialMajorCooldown(spell.ActionID).Spell != spell {
		t.Fatal("12450 is no major cooldown")
	}
	if !spell.Cast(sim, character.CurrentTarget) {
		t.Fatal("12450 did not cast")
	}
	check("under the buff", before, read(), func(name string) float64 {
		if name == "ranged haste" {
			return 1
		}
		return 1 / factor
	})

	aura := character.GetAuraByID(spell.ActionID)
	if aura.Duration != row.Duration() {
		t.Errorf("the buff lasts %v, want %v", aura.Duration, row.Duration())
	}
	aura.Deactivate(sim)
	check("after the buff", before, read(), func(string) float64 { return 1 })

	itemCooldown := time.Duration(core.GetConsumableByID(12450).OnUse().GetOnUse().CooldownMs) * time.Millisecond
	if spell.CD.Duration != itemCooldown {
		t.Errorf("the cooldown is %v, want the item's %v", spell.CD.Duration, itemCooldown)
	}
	if spell.SharedCD.Timer != character.GetOrInitSpellCategoryTimer(int32(row.Category)) || spell.SharedCD.Duration != row.CategoryCooldown() {
		t.Errorf("the shared cooldown is %v, want %v on category %d's timer", spell.SharedCD.Duration, row.CategoryCooldown(), row.Category)
	}
}
