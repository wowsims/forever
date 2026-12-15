//go:build !restoration_tuning_preview

package spelldata

const RestorationTuningPreview = false

func previewRestorationTuning(rows []Spell, curves map[int32][][]float64) ([]Spell, map[int32][][]float64) {
	return rows, curves
}
