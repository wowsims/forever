package core

import (
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func TestAreaTypeSetDropsUnknownAndDuplicates(t *testing.T) {
	got := areaTypeSet([]proto.AreaType{
		proto.AreaType_AreaTypeUnknown,
		proto.AreaType_AreaTypeForestGrassland,
		proto.AreaType_AreaTypeMountainous,
		proto.AreaType_AreaTypeForestGrassland,
	})
	want := []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous}
	if len(got) != len(want) {
		t.Fatalf("areaTypeSet = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("areaTypeSet = %v, want %v", got, want)
		}
	}

	encounter := Encounter{AreaTypes: got}
	if !encounter.InArea(proto.AreaType_AreaTypeMountainous) || encounter.InArea(proto.AreaType_AreaTypeDesert) {
		t.Fatalf("InArea reads the wrong set: %v", got)
	}
}

// The time of day, the season and the water are fields of their own that count as areas beside the terrain.
func TestEncounterCountsItsTimeSeasonAndWaterAsAreas(t *testing.T) {
	encounter := NewEncounter(&proto.Encounter{
		AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeDesert},
		TimeOfDay: proto.AreaType_AreaTypeNight,
		Season:    proto.AreaType_AreaTypeAutumn,
		InWater:   true,
	})
	want := []proto.AreaType{proto.AreaType_AreaTypeDesert, proto.AreaType_AreaTypeNight, proto.AreaType_AreaTypeAutumn, proto.AreaType_AreaTypeWater}
	if !slices.Equal(encounter.AreaTypes, want) {
		t.Errorf("the encounter is in %v, want %v", encounter.AreaTypes, want)
	}

	if unset := NewEncounter(&proto.Encounter{}); len(unset.AreaTypes) != 0 {
		t.Errorf("an encounter with nothing set is in %v, want no area", unset.AreaTypes)
	}
}
