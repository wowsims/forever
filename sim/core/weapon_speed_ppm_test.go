package core

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core/stats"
)

// Under Seal of the Crusader's faster, lighter swings an aura's rate gives each white swing less of the chance and
// a special all of it. A weapon's own rate gives both all of it, and haste moves neither.
func TestWeaponSpeedCutsAnAurasRateOnWhiteSwings(t *testing.T) {
	const ppm = 5.0

	character := &Character{}
	character.PseudoStats = stats.NewPseudoStats()
	character.AutoAttacks.AutoSwingMelee = true
	character.AutoAttacks.mh.Weapon = Weapon{SwingSpeed: fakeMHSwingSpeed}
	character.AutoAttacks.oh.Weapon = Weapon{SwingSpeed: fakeOHSwingSpeed}

	spellHits := staticProc{chance: 0.5}
	aura := character.NewLegacyPPMManager(ppm, ProcMaskMelee)
	auraWithSpells := character.legacyPPMManagerWithSpells(ppm, ProcMaskMelee|ProcMaskSpellDamage, spellHits)
	weapon := character.newDynamicWeaponProcManager(ppm, 0, ProcMaskMelee)

	check := func(state string, cut float64) {
		t.Helper()
		for _, hit := range []struct {
			name  string
			mask  ProcMask
			full  float64
			white bool
		}{
			{"a main-hand swing", ProcMaskMeleeMHAuto, ppm * fakeMHSwingSpeed / 60, true},
			{"an off-hand swing", ProcMaskMeleeOHAuto, ppm * fakeOHSwingSpeed / 60, true},
			{"a main-hand special", ProcMaskMeleeMHSpecial, ppm * fakeMHSwingSpeed / 60, false},
			{"an off-hand special", ProcMaskMeleeOHSpecial, ppm * fakeOHSwingSpeed / 60, false},
		} {
			fromAura := hit.full
			if hit.white {
				fromAura /= cut
			}
			for _, manager := range []struct {
				name string
				dpm  *DynamicProcManager
				want float64
			}{
				{"an aura's rate", aura, fromAura},
				{"an aura's rate that hears spells", auraWithSpells, fromAura},
				{"a weapon's own rate", &weapon, hit.full},
			} {
				if got := manager.dpm.Chance(hit.mask, nil); math.Abs(got-manager.want) > 1e-12 {
					t.Errorf("%s: %s rolls %v on %s, want %v", state, manager.name, got, hit.name, manager.want)
				}
			}
		}
		if got := auraWithSpells.Chance(ProcMaskSpellDamage, nil); got != spellHits.chance {
			t.Errorf("%s: a spell hit rolls %v, want %v", state, got, spellHits.chance)
		}
	}

	check("with no speed aura", 1)

	character.MultiplyMeleeSpeed(nil, 1.3)
	check("under 30% haste", 1)

	character.MultiplyWeaponSpeed(nil, 1.4)
	check("under Seal of the Crusader", 1.4)

	character.MultiplyWeaponSpeed(nil, 1/1.4)
	check("after the seal drops", 1)
}
