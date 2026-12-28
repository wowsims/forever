package stats

import (
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func TestStatsProtoInSync(t *testing.T) {
	d := proto.Stat_StatStrength.Descriptor().Values()

	for i := 0; i < d.Len(); i++ {
		enum := d.Get(i)
		protoName := enum.Name()
		goName := Stat(enum.Number()).StatName()
		sanitizedGoName := strings.ReplaceAll(goName, " ", "")
		if string(protoName) != "Stat"+sanitizedGoName && !strings.Contains(string(protoName), "AllPhys") {
			t.Fatalf("Encountered stat enum %d in proto.Stats with name %s differs from Go enum name %s (ignoring Stat prefix)", enum.Number(), protoName, goName)
		} else if strings.Contains(string(protoName), "AllPhys") && string(protoName) != "StatAllPhys"+sanitizedGoName {
			t.Fatalf("Encountered stat enum %d in proto.Stats with name %s differs from Go enum name %s (ignoring AllPhys prefix)", enum.Number(), protoName, goName)
		}
	}
}

func TestFromUnitStatsProtoImportsDodgeAndParryPercent(t *testing.T) {
	pseudoStats := make([]float64, len(proto.PseudoStat_name))
	pseudoStats[proto.PseudoStat_PseudoStatDodgePercent] = 2
	pseudoStats[proto.PseudoStat_PseudoStatParryPercent] = 3

	got := FromUnitStatsProto(&proto.UnitStats{PseudoStats: pseudoStats})
	if got[DodgePercent] != 2 || got[ParryPercent] != 3 {
		t.Errorf("DodgePercent %v and ParryPercent %v, want 2 and 3", got[DodgePercent], got[ParryPercent])
	}
}

func TestFromUnitStatsProtoImportsBlockPercentInPercent(t *testing.T) {
	pseudoStats := make([]float64, len(proto.PseudoStat_name))
	pseudoStats[proto.PseudoStat_PseudoStatBlockPercent] = 5

	got := FromUnitStatsProto(&proto.UnitStats{PseudoStats: pseudoStats})
	if got[BlockPercent] != 5 {
		t.Errorf("BlockPercent %v, want 5", got[BlockPercent])
	}
	if want := FromPseudoStatsProto(pseudoStats)[BlockPercent]; got[BlockPercent] != want {
		t.Errorf("BlockPercent %v, want %v as FromPseudoStatsProto reads it", got[BlockPercent], want)
	}
}

func TestWeightsKeepPercentWeightsPerPercent(t *testing.T) {
	pseudoStats := make([]float64, PseudoStatsLen)
	pseudoStats[proto.PseudoStat_PseudoStatBlockPercent] = 5
	pseudoStats[proto.PseudoStat_PseudoStatMeleeHitPercent] = 2
	pseudoStats[proto.PseudoStat_PseudoStatRangedHitPercent] = 3

	got := WeightsFromUnitStatsProto(&proto.UnitStats{Stats: make([]float64, ProtoStatsLen), PseudoStats: pseudoStats})
	if got[BlockPercent] != 5 {
		t.Errorf("Block%% weight %v, want the 5 per percent the EP values state", got[BlockPercent])
	}
	if got[PhysicalHitPercent] != 2 || got[RangedHitPercent] != 3 {
		t.Errorf("hit weights %v melee and %v ranged, want 2 and 3", got[PhysicalHitPercent], got[RangedHitPercent])
	}
}

// ToUnitStatsProto and FromUnitStatsProto undo each other, and ranged crit keeps its melee share in the message.
func TestUnitStatsProtoRoundTrips(t *testing.T) {
	percents := map[Stat]bool{}
	for _, pair := range PercentPseudoStats {
		percents[pair.Stat] = true
	}
	var simStats Stats
	for stat := range simStats {
		if stat < int(ProtoStatsLen) || percents[Stat(stat)] {
			simStats[stat] = float64(stat + 1)
		}
	}
	encoded := simStats.ToUnitStatsProto()
	if got := FromUnitStatsProto(encoded); got != simStats {
		t.Errorf("decoded %v, want %v", got.FlatString(), simStats.FlatString())
	}
	if got := encoded.PseudoStats[proto.PseudoStat_PseudoStatRangedCritPercent]; got != simStats[RangedCritPercent]+simStats[PhysicalCritPercent] {
		t.Errorf("ranged crit encodes as %v, want the ranged and melee crit together", got)
	}

	legguards := make([]float64, proto.PseudoStat_PseudoStatRangedCritPercent+1)
	legguards[proto.PseudoStat_PseudoStatMeleeCritPercent] = 1
	legguards[proto.PseudoStat_PseudoStatRangedCritPercent] = 1
	legguards[proto.PseudoStat_PseudoStatSpellCritPercent] = 1
	decoded := FromUnitStatsProto(&proto.UnitStats{PseudoStats: legguards})
	if decoded[RangedCritPercent] != 0 || decoded[PhysicalCritPercent] != 1 || decoded[SpellCritPercent] != 1 {
		t.Errorf("an all-channel 1%% crit decodes as %v", decoded.FlatString())
	}
	if again := decoded.ToUnitStatsProto(); len(again.Stats) != 0 || !slices.Equal(again.PseudoStats, legguards) {
		t.Errorf("re-encoded as %v and %v, want no stats and %v", again.Stats, again.PseudoStats, legguards)
	}
	if FromUnitStatsProto(nil) != (Stats{}) {
		t.Error("an unset message decodes as stats")
	}
}
