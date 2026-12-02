package shared

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// A spell built from the game files ticks through all, a tenth or none of the target's armor as its
// attributes say, except a bleed in no class family with the bits of a tenth, such as Gatorbite Axe's Rend,
// which ignores armor unless it is Hameya's Slayer's Rend or Bloodmail.
func TestPeriodicPhysicalRowsMeetTheArmorTheirAttributesName(t *testing.T) {
	sim := newAuraSim(shaman("Wearer", nil))
	character := auraTesterAt(sim, 0).GetCharacter()
	target := character.CurrentTarget
	target.AddStatsDynamic(sim, stats.Stats{stats.Armor: 3000 - target.Armor()})
	attackTable := character.AttackTables[target.UnitIndex]
	tenth := target.Armor() / 10
	if tenth <= 0 {
		t.Fatal("the target has no armor")
	}
	whole := attackTable.GetArmorDamageModifier(nil)

	for _, tc := range []struct {
		name                                         string
		id                                           int32
		ignoreBit, tenthBit, inAClassFamily, isBleed bool
		want                                         float64
	}{
		{"the warrior's Rend", 772, true, true, true, true, 1},
		{"the hunter's Lacerate", 24120, false, true, true, true, 1 - tenth/(tenth+400+85*float64(character.Level))},
		{"Hameya's Slayer's Rend", 16406, false, true, false, true, 1 - tenth/(tenth+400+85*float64(character.Level))},
		{"Gatorbite Axe's Rend", 21949, false, true, false, true, 1},
		{"Wound", 17407, false, false, false, false, whole},
		{"Bigger Rock to the Face", 1306816, false, false, false, true, whole},
	} {
		row := spelldata.MustFind(tc.id)
		if row.SpellSchool() != core.SpellSchoolPhysical || row.PeriodicDamageEffect() == spelldata.NilEffect ||
			row.HasAttr(dbcenums.ATTR_INDEX_EX_6, dbcenums.ATTR_EX_6_BIT_21) != tc.ignoreBit ||
			row.TicksMeetATenthOfArmor() != tc.tenthBit ||
			(row.ClassFlags.Family != 0) != tc.inAClassFamily ||
			row.AppliesBleed() != tc.isBleed {
			t.Fatalf("%s's row is no physical periodic damage with the attributes, class family and mechanic this case needs", tc.name)
		}
		spell := character.RegisterSpell(spelldata.SpellConfig(&character.Unit, row, spelldata.Melee(core.ProcMaskEmpty), spelldata.Proc()))
		if got, _ := spell.ResistanceMultiplier(sim, true, attackTable); !core.WithinToleranceFloat64(tc.want, got, 1e-9) {
			t.Errorf("%s's ticks keep %v of their damage against armor, want %v", tc.name, got, tc.want)
		}
	}
}
