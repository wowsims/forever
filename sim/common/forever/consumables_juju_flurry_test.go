//go:build with_db

package forever_test

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Juju Flurry's 16322 speeds melee swings up and cuts weapon damage by the same factor until it ends.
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
			"average main-hand damage":                character.MHAverageWeaponDamage(attackPower),
			"normalized main-hand damage":             character.MHNormalizedWeaponDamage(sim, attackPower),
			"off-hand damage":                         character.OHWeaponDamage(sim, attackPower),
			"normalized off-hand damage":              character.OHNormalizedWeaponDamage(sim, attackPower),
			"main-hand attack power share":            character.MHWeaponDamagePerAttackPower(),
			"normalized main-hand attack power share": character.MHNormalizedWeaponDamagePerAttackPower(),
			"normalized off-hand attack power share":  character.OHNormalizedWeaponDamagePerAttackPower(),
			"melee swing time":                        1 / character.TotalMeleeHasteMultiplier(),
		}
	}
	check := func(when string, before, after map[string]float64, want float64) {
		t.Helper()
		for name, value := range before {
			if got := after[name] / value; math.Abs(got-want) > 1e-6 {
				t.Errorf("%s the %s is %v of what it was, want %v", when, name, got, want)
			}
		}
	}

	before, rangedHaste := read(), character.TotalRangedHasteMultiplier()
	spell := useTrinket(t, sim, character, 12450, core.CooldownTypeDPS,
		core.DurationFromMillis(core.GetConsumableByID(12450).OnUse().GetOnUse().CooldownMs), int32(row.Category), row.CategoryCooldown())
	check("under the buff", before, read(), 1/factor)
	if got := character.TotalRangedHasteMultiplier(); got != rangedHaste {
		t.Errorf("under the buff the ranged haste is %v, want %v", got, rangedHaste)
	}

	aura := character.GetAuraByID(spell.ActionID)
	if aura.Duration != row.Duration() {
		t.Errorf("the buff lasts %v, want %v", aura.Duration, row.Duration())
	}
	aura.Deactivate(sim)
	check("after the buff", before, read(), 1)
}
