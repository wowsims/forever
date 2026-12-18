//go:build with_db

package core

import (
	"reflect"
	"testing"

	"github.com/wowsims/forever/assets/database"
)

// Each random suffix loads with every field the database states, its reduced caster DPS included.
func TestDatabaseLoadKeepsRandomSuffixFields(t *testing.T) {
	for _, row := range database.Load().RandomSuffixes {
		if got, want := randomSuffixesByID[row.Id], RandomSuffixFromProto(row); !reflect.DeepEqual(got, want) {
			t.Errorf("random suffix %d loads as %+v, want %+v", row.Id, got, want)
		}
	}
}
