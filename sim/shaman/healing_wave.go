package shaman

import (
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) RegisterHealingWave() {
	spellData.HealingWave.Each(shaman.registerHealingWave)
}

func (shaman *Shaman) registerHealingWave(_ int32, row *spelldata.Spell) {
	shaman.RegisterSpell(shaman.directHealSpellConfig(row))
}
