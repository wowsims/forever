package bulk

import (
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// The ranking metric's per-iteration values of a block. DPS and HPS are the raid's, as the single sim reports them, and
// TPS, DTPS and TMI the first player's. rankingBlockOf in ui/sim/wasm/bulk_sim/index.ts reads the same for the browser.
func bulkRankingValues(result *proto.RaidSimResult, metric proto.PrecisionMetric) []float64 {
	switch metric {
	case proto.PrecisionMetric_PrecisionMetricDps:
		return result.RaidMetrics.Dps.AllValues
	case proto.PrecisionMetric_PrecisionMetricHps:
		return result.RaidMetrics.Hps.AllValues
	}
	return rounds.Metrics(result.RaidMetrics.Parties[0].Players[0])[rounds.MetricIndex(metric)].AllValues
}

// DTPS and TMI rank lower values first. Every order decision reads the direction through rank and lead.
func bulkRankingLowerIsBetter(metric proto.PrecisionMetric) bool {
	return metric == proto.PrecisionMetric_PrecisionMetricDtps || metric == proto.PrecisionMetric_PrecisionMetricTmi
}

func bulkRankingMetricName(metric proto.PrecisionMetric) string {
	return [...]string{"DPS", "HPS", "TPS", "DTPS", "TMI"}[rounds.MetricIndex(metric)]
}
