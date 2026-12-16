package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
)

// The Onyxia Whelpling 269862 that Matron's Call's 1305718 summons. Fireball timing, and its damage on a target with no
// fire debuff, in EV-0307.
// The logs do not measure its health, armor or mana. Its health and armor stay unset, as the Arcane Elemental's do,
// and it casts free. Its rare swings are left out, so it stays at Fireball's range.
var onyxiaWhelpling = shared.GuardianCreature{
	Name: "Onyxia Whelpling",
	Casts: []shared.GuardianCast{{
		FirstMin:   89 * time.Millisecond,
		FirstMax:   1498 * time.Millisecond,
		WaitMin:    231 * time.Millisecond,
		WaitMax:    1041 * time.Millisecond,
		FirstLabel: "Whelpling First Fireball",
		WaitLabel:  "Whelpling Fireball Wait",
		Config:     creatureDpsBolt(1305748),
	}},
}
