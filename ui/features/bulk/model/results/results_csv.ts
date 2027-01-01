import { PrecisionMetric } from '@generated/proto/api';
import type { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateSlotName } from '@i18n/localization';
import type { BulkEncounterResults } from '@sim/bulk/types';
import { ActionId } from '@sim/proto/action_id';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { metricKeyOf } from '@sim/settings/display_metrics';
import { csvText, type CsvValue, toCsv } from '@sim/utils/csv';

import { encounterLabel } from '../builds/encounters';
import { gearSetupLabel } from '../builds/gear_setups';
import { rotationLabel } from '../builds/rotations';
import { settingsLabel } from '../builds/settings_entries';
import { talentsLabel } from '../builds/talents';
import { changedEnchantLabels } from './compare';
import { formatBulkItemLabel } from './format';
import { bulkRowMetrics, byGain, gainPct, isInPoints, otherRowMetrics } from './row_metrics';

export const BULK_RESULTS_CSV_FILE_NAME = 'wowsims-upgrades-results.csv';

// The typed name with ".csv" added once; a blank name, or one that is only the extension, takes the default name.
export const bulkResultsCsvFileName = (typed: string): string => {
	const stem = typed
		.trim()
		.replace(/\.csv$/i, '')
		.trim();
	return stem ? `${stem}.csv` : BULK_RESULTS_CSV_FILE_NAME;
};

const columns = (metric: PrecisionMetric, otherMetrics: readonly PrecisionMetric[]) => [
	'encounter',
	'duration',
	'variation',
	'rank',
	'current_gear',
	metricKeyOf(metric),
	`${metricKeyOf(metric)}_margin_95`,
	'diff',
	'diff_pct',
	...otherMetrics.map(metricKeyOf).flatMap(key => [key, `${key}_margin_95`, `${key}_diff`, `${key}_diff_pct`]),
	'talents',
	'talents_string',
	'gear_set',
	'changed_enchants',
	'rotation',
	'settings',
	'bundle',
];

const slotHeaders = (slot: ItemSlot): string[] => {
	const name = translateSlotName(slot);
	return [name, `${name} wowhead`, `${name} item id`, `${name} enchant id`];
};

// Per slot: "Item Suffix (Enchant)" as the result rows name it, the item's wowhead link as the gear tab builds it (suffix
// as its bonus), the item id and the enchant id the gear spec stores. An empty slot leaves all four cells empty.
const slotCells = (equipped: EquippedItem | null): CsvValue[] => {
	if (!equipped) return ['', '', '', ''];
	return [formatBulkItemLabel(equipped), ActionId.makeItemUrl(equipped.id, equipped.randomSuffix?.id), equipped.id, equipped.enchant?.effectId ?? ''];
};

// One row per ranked set of every finished encounter, in the order the Results pane lists them, with the full gear set
// and each row's value, margin and diff as `bulkRowMetrics` gives them. The value columns name the metric the run ranked
// on. In Drops the rows run largest gain in that metric first and the current gear's row has no rank, as the pane shows
// it. `otherMetrics` are the metrics the pane lists under the ranked value, each with four columns, empty where a row does
// not show it.
export const bulkResultsCsv = (
	entries: readonly BulkEncounterResults[],
	{ drops = false, otherMetrics = [] }: { drops?: boolean; otherMetrics?: readonly PrecisionMetric[] },
): string => {
	const slots: ItemSlot[] = entries[0]?.results.originalGearResults.gear.getItemSlots() ?? [];
	const metric = entries[0]?.results.metric ?? PrecisionMetric.PrecisionMetricDps;
	const rows = entries.flatMap(entry => {
		let rank = 0;
		const { chains, originalGearResults: base, currentGear } = entry.results;
		const encounter = csvText(encounterLabel(entry));
		return (drops ? byGain(chains.flat(), base, metric) : chains.flat()).map((result): CsvValue[] => {
			const ranked = !drops || result !== base;
			if (ranked) rank += 1;
			const { avg, plusMinus, diff } = bulkRowMetrics(result, entry.results, { drops });
			// In percent of the reference's value, and empty where that value is 0, as the result rows show it. That of TMI
			// and the chance of death is in points.
			const diffPct = base.dpsMetrics.avg || isInPoints(metric) ? gainPct(diff, base.dpsMetrics.avg, metric) : '';
			return [
				encounter,
				entry.duration,
				entry.durationVariation ?? '',
				ranked ? rank : '',
				result.gear.equals(currentGear) ? 'yes' : '',
				avg,
				plusMinus,
				diff,
				diffPct,
				...otherMetrics.flatMap((metric): CsvValue[] => {
					const [other] = otherRowMetrics(result, entry.results, [metric], { drops });
					return other ? [other.avg, other.plusMinus, other.diff, gainPct(other.diff, other.baselineAvg, metric)] : ['', '', '', ''];
				}),
				csvText(talentsLabel(result.talents)),
				result.talents.talentsString,
				// The Builds reference row wears the current gear, which no gear setup stands for.
				result.gearSetup ? csvText(gearSetupLabel(result.gearSetup)) : result.settings ? i18n.t('bulk_tab.results.current_gear') : '',
				changedEnchantLabels(result).join('; '),
				csvText(rotationLabel(result.rotation)),
				result.settings ? csvText(settingsLabel(result.settings)) : '',
				// The name the user gave the row's bundle. The columns before it name its parts either way.
				csvText(result.gearSetup?.bundle ?? ''),
				...slots.flatMap(slot => slotCells(result.gear.getEquippedItem(slot))),
			];
		});
	});
	return toCsv([[...columns(metric, otherMetrics), ...slots.flatMap(slotHeaders)], ...rows]);
};
