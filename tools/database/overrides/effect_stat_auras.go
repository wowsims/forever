package overrides

// The stacking aura that holds an item's stats where the item's use spell is a dummy and no effect or $<id> token
// links the two, by item. The effect stats walk it with the item's spells.
var EffectStatAuras = map[int32]int32{
	19948: 24575, // Zandalarian Hero Badge: Brittle Armor 24574 holds no armor, the stacks of 24575 do.
	19949: 24662, // Zandalarian Hero Medallion: Restless Strength 24661 is a dummy, the stacks of 24662 hold the damage.
	19950: 24659, // Zandalarian Hero Charm: Unstable Power 24658 is a dummy, the stacks of 24659 hold the spell power.
	21685: 26464, // Petrified Scarab: Mercurial Shield 26463 holds no resistance, the stacks of 26464 do.
}
