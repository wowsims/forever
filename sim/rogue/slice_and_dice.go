package rogue

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var sliceAndDiceRank = spellData.SliceAndDice.Highest()

func (rogue *Rogue) registerSliceAndDice() {
	config := spelldata.SpellConfig(&rogue.Unit, sliceAndDiceRank, spelldata.Melee(core.ProcMaskEmpty))
	rogue.finisher(&config)
	talentModifier := spellData.ImprovedSliceAndDice.MultiplierAt(rogue.Talents.ImprovedSliceAndDice)

	sndAura := spelldata.RegisterBuff(&rogue.Character, sliceAndDiceRank)

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim) // This was true in Vanilla, but needs to be tested as future expansions may change this behavior.
		baseDuration := sliceAndDiceRank.Duration().Seconds()
		pointDuration := 3.0 * float64(rogue.ComboPoints(target))
		fullDuration := (baseDuration + pointDuration) * talentModifier
		sndAura.Duration = time.Duration(fullDuration*1000) * time.Millisecond
		rogue.ApplyFinisher(sim, target, spell)
		sndAura.Activate(sim)
	}

	rogue.SliceAndDice = rogue.RegisterSpell(config)
}
