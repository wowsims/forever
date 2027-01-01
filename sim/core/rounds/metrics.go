package rounds

import "github.com/wowsims/forever/sim/core/proto"

// A player's DPS, HPS, TPS, DTPS and TMI, the order every five-metric array of the rules keeps.
func Metrics(player *proto.UnitMetrics) [5]*proto.DistributionMetrics {
	return [5]*proto.DistributionMetrics{player.Dps, player.Hps, player.Threat, player.Dtps, player.Tmi}
}

// The metric's index in Metrics, or DPS for a metric it does not name.
func MetricIndex(metric proto.PrecisionMetric) int {
	switch metric {
	case proto.PrecisionMetric_PrecisionMetricHps:
		return 1
	case proto.PrecisionMetric_PrecisionMetricTps:
		return 2
	case proto.PrecisionMetric_PrecisionMetricDtps:
		return 3
	case proto.PrecisionMetric_PrecisionMetricTmi:
		return 4
	}
	return 0
}

// A block's per-iteration values of the first player's five metrics, in Metrics order.
type MetricValues [5][]float64

func MetricValuesOf(result *proto.RaidSimResult) MetricValues {
	var values MetricValues
	for i, metric := range Metrics(result.RaidMetrics.Parties[0].Players[0]) {
		values[i] = metric.AllValues
	}
	return values
}

// Where the last of Metrics and the chance of death behind them are in RankedMetrics.
const (
	TmiIndex   = 4
	DeathIndex = 5
)

// Batch ranks on a player's metrics and the single sim stops on them: the five of Metrics, then the chance of death in
// percent, whose value is 100 for an iteration the player died in, else 0.
func RankedMetrics(player *proto.UnitMetrics) [6]*proto.DistributionMetrics {
	metrics := Metrics(player)
	death := &proto.DistributionMetrics{Avg: 100 * player.ChanceOfDeath, AllValues: make([]float64, len(player.Died))}
	for i, died := range player.Died {
		if died {
			death.AllValues[i] = 100
		}
	}
	if data := player.Dps.GetAggregatorData(); data != nil {
		death.AggregatorData = &proto.AggregatorData{N: data.N, SumSq: 100 * death.Avg * float64(data.N)}
	}
	return [6]*proto.DistributionMetrics{metrics[0], metrics[1], metrics[2], metrics[3], metrics[4], death}
}

// The metric's index in RankedMetrics, or DPS for a metric it does not name.
func RankedIndex(metric proto.PrecisionMetric) int {
	if metric == proto.PrecisionMetric_PrecisionMetricChanceOfDeath {
		return DeathIndex
	}
	return MetricIndex(metric)
}

// A block's per-iteration values of the first player's ranked metrics, in RankedMetrics order.
type RankedValues [6][]float64

func RankedValuesOf(result *proto.RaidSimResult) RankedValues {
	var values RankedValues
	for i, metric := range RankedMetrics(result.RaidMetrics.Parties[0].Players[0]) {
		values[i] = metric.AllValues
	}
	return values
}
