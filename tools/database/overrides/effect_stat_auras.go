package overrides

// The stacking aura that holds an item's stats where the item's spells reach no aura with them, by item. The server
// applies the stacks, and no effect or $<id> token names them.
var EffectStatAuras = map[int32]int32{
	19949: 24662, // Zandalarian Hero Medallion: Restless Strength 24661 is a dummy, the stacks of 24662 hold the damage.
	19950: 24659, // Zandalarian Hero Charm: Unstable Power 24658 is a dummy, the stacks of 24659 hold the spell power.
	21685: 26464, // Petrified Scarab: Mercurial Shield 26463 holds no resistance, the stacks of 26464 do.
}
