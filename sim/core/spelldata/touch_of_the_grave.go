package spelldata

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
)

func init() {
	core.RegisterTouchOfTheGrave(touchOfTheGrave)
}

func touchOfTheGrave(auraID int32) core.TouchOfTheGrave {
	aura := MustFind(auraID)
	drain := MustFind(1260198).FindEffect(dbcenums.E_HEALTH_LEECH, 0, 0)
	return core.TouchOfTheGrave{
		ProcChance:  float64(aura.ProcChance) / 100,
		ICD:         aura.ICD(),
		HealthShare: drain.Percent(),
		HealShare:   float64(drain.Amplitude),
	}
}
