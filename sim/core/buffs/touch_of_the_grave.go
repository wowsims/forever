package buffs

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func init() {
	core.RegisterTouchOfTheGrave(touchOfTheGrave)
}

func touchOfTheGrave(auraID int32) core.TouchOfTheGrave {
	aura := spelldata.MustFind(auraID)
	return core.TouchOfTheGrave{
		ProcChance:  aura.StatedChance(),
		ICD:         aura.ICD(),
		HealthShare: aura.EffectN(1).Percent(),
		HealShare:   float64(spelldata.MustFind(1260198).DamageEffect().Amplitude),
	}
}
