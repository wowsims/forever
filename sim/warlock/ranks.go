package warlock

import (
	"fmt"

	"github.com/wowsims/forever/sim/core/spelldata"
)

// The ladder's ranks from rank 1 through top, the last rank the trainer teaches. The Grimoire book ranks
// above it are left out.
func trainerRanks(ladder spelldata.Ladder, top int32) []*spelldata.Spell {
	var ranks []*spelldata.Spell
	found := false
	ladder.Each(func(_ int32, rankedSpell *spelldata.Spell) {
		if !found {
			ranks = append(ranks, rankedSpell)
			found = rankedSpell.ID == top
		}
	})
	if !found {
		panic(fmt.Sprintf("warlock: spell %d is not on its ladder", top))
	}
	return ranks
}
