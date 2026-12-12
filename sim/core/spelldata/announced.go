package spelldata

import "fmt"

// Announced panics unless the game files still state was for spell id. A value Forever has announced
// for a later hotfix is applied by hand next to this check, so the regeneration that brings the new
// row fails here until the hand value is removed and the row is read as it is.
func Announced(id int32, stated, was float64) {
	if stated != was {
		panic(fmt.Sprintf("spelldata: spell %d now states %v where the announced change expected %v; remove the hand-applied value and read the row",
			id, stated, was))
	}
}
