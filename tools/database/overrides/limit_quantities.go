package overrides

// The most items of a limit category a player may wear, by category, where an unlock in game raises the game files'
// Quantity. The sim cannot tell whether a player has the unlock, so these take it as unlocked (owner decision). A row is
// stale once the game files' Quantity reaches it.
var LimitCategoryQuantities = map[int]int{
	708: 2, // Artisan's Tier: ItemLimitCategoryCondition 121 adds 1 once unlocked.
}
