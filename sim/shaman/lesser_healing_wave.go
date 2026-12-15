package shaman

import (
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) RegisterLesserHealingWave() {
	spellData.LesserHealingWave.Each(shaman.registerLesserHealingWave)
}

func (shaman *Shaman) registerLesserHealingWave(_ int32, row *spelldata.Spell) {
	shaman.RegisterSpell(shaman.directHealSpellConfig(row))
}
