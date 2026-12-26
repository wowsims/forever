//go:build with_db

package holy

import (
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/paladin"
)

// Matron's Call 278551 rolls twice on Holy Shock's heal, once on each Light's Vigil heal, on Flash of Light and on the
// casts of Light's Vigil and a seal, which heal nothing, and never on Holy Shock's damage or Retribution Aura's strike
// at an attacker. The test's copies of 1305732 and 1305718 proc on every roll and rest for no cooldown. Counts in
// EV-0307.
func TestMatronsCallRollsThePaladinsHelpfulSpells(t *testing.T) {
	proc, summon := spelldata.MustFind(1305732), spelldata.MustFind(1305718)
	originalProc, originalSummon := *proc, *summon
	t.Cleanup(func() { *proc, *summon = originalProc, originalSummon })
	proc.RPPM, proc.ICDMs, summon.CategoryCooldownMs = 3600, 0, 0

	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 278551}
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassPaladin,
		Race:          proto.Race_RaceHuman,
		Equipment:     &proto.EquipmentSpec{Items: items},
		TalentsString: StandardTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}, PlayerOptions)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	pally := sim.Raid.Parties[0].Players[0].GetCharacter()
	pally.AutoAttacks.CancelAutoSwing(sim)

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
	seal := spell(20357) // Seal of Wisdom
	retribution := paladin.RetributionAuraRankMap.Highest().ID
	strikes := slices.IndexFunc(pally.Spellbook, func(s *core.Spell) bool {
		return s.SpellID == retribution && s.Flags.Matches(core.SpellFlagPassiveSpell)
	})
	if strikes < 0 {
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
		{"Retribution Aura's strike at an attacker", pally.Spellbook[strikes], enemy, false, 0},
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
		for end := max(sim.CurrentTime, pally.Hardcast.Expires) + 2*core.SpellBatchWindow; sim.CurrentTime < end; {
			sim.Step()
		}
		if got := whelp.SpellMetrics[enemy.UnitIndex].Casts - before; got != tc.want {
			t.Errorf("%s summoned %d whelplings, want %d", tc.name, got, tc.want)
		}
	}
}
