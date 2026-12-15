//go:build restoration_tuning_preview

package spelldata

import (
	"maps"
	"math"
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
)

const RestorationTuningPreview = true

// The preview reads the announced tuning without replacing the generated game data.
func previewRestorationTuning(rows []Spell, curves map[int32][][]float64) ([]Spell, map[int32][][]float64) {
	rows = slices.Clone(rows)
	curves = maps.Clone(curves)
	for i := range rows {
		spell := &rows[i]
		switch spell.ID {
		case 408521, 1239242, 1239243:
			spell.CategoryCooldownMs = 8000
			spell.Effects = slices.Clone(spell.Effects)
			spell.EffectN(2).SPCoef = 0.20
			spell.EffectN(3).BasePoints = 50
		case 16178:
			if len(spell.Effects) != 2 {
				panic("preview Purification requires the pre-tuning spell")
			}
			spell.Effects = append(slices.Clone(spell.Effects), Effect{
				SpellID: spell.ID, Index: 2,
				Type: dbcenums.E_APPLY_AURA, Aura: dbcenums.A_ADD_FLAT_MODIFIER,
				BasePoints: -500, BaseLevel: spell.BaseLevel, PvpMult: 1,
				Misc:       int32(dbcenums.SPELLMOD_CASTING_TIME),
				ClassFlags: core.ClassFlags{Family: spell.ClassFlags.Family, Mask: [4]uint32{0: 64 | 256}},
			})
			curves[spell.ID] = append(slices.Clone(curves[spell.ID]), []float64{-100, -200, -300, -400, -500})
		case 16179:
			spell.Effects = slices.Clone(spell.Effects)
			spell.EffectN(1).BasePoints = -10
			curves[spell.ID] = slices.Clone(curves[spell.ID])
			curves[spell.ID][0] = []float64{-2, -4, -6, -8, -10}
		case 16191, 17355, 17360, 1325257:
			spell.Effects = slices.Clone(spell.Effects)
			effect := spell.EffectN(1)
			effect.BasePoints = math.Round(effect.BasePoints * 1.25)
		}
	}
	return rows, curves
}
