package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
)

// The guardians item summons put up, by the creature id the summon's E_SUMMON names: what the game files do not
// state, measured in logs. A use item whose creature has no entry here keeps only its stats. A summon on a proc or a
// set bonus is wired by hand; its creature is listed here as well.
var GuardianCreatures = map[int32]shared.GuardianCreature{
	8776:   emeraldDragonWhelp, // Dragon's Call, EV-0021
	8836:   battleChicken,      // Gnomish Battle Chicken, EV-0241
	11200:  summonedSkeleton,   // Book of the Dead, EV-0217
	277729: arcaneElemental,    // Violet Sorcerer's Vestments, EV-0169
}

// Book of the Dead 13353: "Summons a Skeleton that will protect you for 1min."
// Health, armor and swing in EV-0217.
var summonedSkeleton = shared.GuardianCreature{
	Name:   "Summoned Skeleton",
	Health: 1.0,
	Armor:  1.0,
	Swing:  shared.GuardianSwing{Share: 1.0, Speed: 2.0, Variance: 0.14},
}

// Gnomish Battle Chicken 10725: "Creates a Battle Chicken that will fight for you for 1.50 min or until it is
// destroyed." Health, armor, swing and spell timing in EV-0241.
var battleChicken = shared.GuardianCreature{
	Name:         "Battle Chicken",
	SummonHealth: true,
	Armor:        1.0,
	Swing:        shared.GuardianSwing{Damage: 1, Speed: 2.0},
	Casts: []shared.GuardianCast{{
		FirstMax:   15 * time.Second,
		FirstLabel: "Battle Squawk First",
		Config:     shared.GuardianBuff(23060),
	}, {
		FirstMax:   30 * time.Second,
		WaitMin:    15 * time.Second,
		WaitMax:    30 * time.Second,
		FirstLabel: "Chicken Fury First",
		WaitLabel:  "Chicken Fury Wait",
		Config:     shared.GuardianBuff(13168),
	}},
}

func init() {
	// Gnomish Battle Chicken
	// https://www.wowhead.com/forever/item=10725/gnomish-battle-chicken
	//
	// Use: Creates a Battle Chicken that will fight for you for 1.50 min or until it is destroyed.
	//
	// The use 23133 is a dummy that summons 13166 by script, so the generator never reaches it.
	shared.NewGuardianOnUse(10725, 13166, GuardianCreatures)
}
