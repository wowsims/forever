package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
)

// The Onyxia Whelpling 269862 that Matron's Call's 1305718 summons. Fireball timing, and its damage on a target with no
// fire debuff, in EV-0307.
// Every summon casts at the fight's target, though a third of the logged summons cast nothing (EV-0307).
// The logs measure no health or armor, so both stay unset. Its rare swings are left out, so it stays at Fireball's range.
var onyxiaWhelpling = shared.GuardianCreature{
	Name: "Onyxia Whelpling",
	Casts: []shared.GuardianCast{{
		FirstMax:   3070 * time.Millisecond,
		WaitMin:    192 * time.Millisecond,
		WaitMax:    1210 * time.Millisecond,
		FirstLabel: "Whelpling First Fireball",
		WaitLabel:  "Whelpling Fireball Wait",
		Config:     creatureDpsBolt(1305748),
	}},
}
