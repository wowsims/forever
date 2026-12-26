//go:build with_db

package holy

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/paladin"
)

// Matron's Call 278551 on the paladin's heals and helpful spells (EV-0307). The test's copies of 1305732 and 1305718
// proc on every roll and rest for no cooldown.
func TestMatronsCallRollsThePaladinsHelpfulSpells(t *testing.T) {
	proc, summon := spelldata.MustFind(1305732), spelldata.MustFind(1305718)
	originalProc, originalSummon := *proc, *summon
	t.Cleanup(func() { *proc, *summon = originalProc, originalSummon })
	proc.RPPM, proc.ICDMs, summon.CategoryCooldownMs = 3600, 0, 0

	gear := core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet
	gear.Items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 278551}
	sim, pally := holyPaladin(gear, &proto.Debuffs{})

	refs := paladin.HolyShockRankMap.Highest().Refs()
	spell := func(id int32) *core.Spell {
		found := pally.GetSpell(core.ActionID{SpellID: id})
		if found == nil {
			t.Fatalf("the paladin knows no %d", id)
		}
		return found
	}
	damage, heal := spell(refs[0].ID), spell(refs[1].ID)
	flashOfLight, vigil := spell(paladin.FlashOfLightRankMap.Highest().ID), spell(paladin.LightsVigilRankMap.Highest().ID)
	seal := spell(paladin.SealOfWisdomRankMap.Highest().ID)
	strike := pally.GetSpell(core.ActionID{SpellID: paladin.RetributionAuraRankMap.Highest().ID, Tag: 2})
	if strike == nil {
		t.Fatal("the paladin has no Retribution Aura strike")
	}
	whelp, enemy := spell(1305718), sim.Encounter.ActiveTargetUnits[0]

	for _, tc := range []struct {
		name   string
		spell  *core.Spell
		target *core.Unit
		vigil  bool
		want   int32
	}{
		{"Holy Shock's heal", heal, &pally.Unit, false, 2},
		{"Holy Shock's heal on a target with Light's Vigil", heal, &pally.Unit, true, 3},
		{"Holy Shock's damage", damage, enemy, false, 0},
		{"Flash of Light", flashOfLight, &pally.Unit, false, 1},
		{"Light's Vigil's cast", vigil, &pally.Unit, false, 1},
		{"Seal of Wisdom", seal, &pally.Unit, false, 1},
		{"Retribution Aura's strike at an attacker", strike, enemy, false, 0},
	} {
		if tc.vigil {
			vigil.SkipCastAndApplyEffects(sim, tc.target)
		}
		before := whelp.SpellMetrics[enemy.UnitIndex].Casts
		if tc.spell.CD.Timer != nil {
			tc.spell.CD.Reset()
		}
		pally.GCD.Set(sim.CurrentTime)
		if !tc.spell.Cast(sim, tc.target) {
			t.Fatalf("%s did not cast", tc.name)
		}
		stepPastBatch(sim, max(sim.CurrentTime, pally.Hardcast.Expires))
		if got := whelp.SpellMetrics[enemy.UnitIndex].Casts - before; got != tc.want {
			t.Errorf("%s summoned %d whelplings, want %d", tc.name, got, tc.want)
		}
	}
}
