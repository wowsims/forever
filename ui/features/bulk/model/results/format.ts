import type { PrecisionMetric } from '@generated/proto/api';
import type { ItemRandomSuffix } from '@generated/proto/common';
import type { UIItem } from '@generated/proto/ui';
import { translateProtoStatName } from '@i18n/localization';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { isInPoints, lowerIsBetter } from '@sim/settings/display_metrics';
import { type DeltaText, formatDeltaText, formatToNumber } from '@sim/utils/format';

// Always two decimals, so "776.30" lines up with "797.41" in a column of results.
export const formatBulkDps = (dps: number): string => formatToNumber(dps, { minimumFractionDigits: 2, maximumFractionDigits: 2 });

// A margin with two significant digits, and a spread in whole numbers from 10 on, as TMI's is small.
export const formatBulkMargin = (margin: number): string => formatToNumber(margin, { maximumSignificantDigits: 2 });
export const formatBulkSpread = (spread: number): string => formatToNumber(spread, { maximumFractionDigits: spread < 10 ? 2 : 0 });

// `gainPct` of a metric, signed and with two decimals: "+3.40%", or "+3.40 pp" for one in percentage points.
export const formatBulkPct = (pct: number, metric: PrecisionMetric): string =>
	`${formatToNumber(pct, { minimumFractionDigits: 2, maximumFractionDigits: 2, signDisplay: 'exceptZero' })}${isInPoints(metric) ? ' pp' : '%'}`;

/** A row's value over the baseline's: "+12.30 (2.45%)", or "-1.20 pp" for a metric in percentage points. */
export const formatBulkDelta = (baseline: number, diff: number, metric: PrecisionMetric, noColor: boolean): DeltaText => {
	const { text, tone } = formatDeltaText(baseline, baseline + diff, 2, lowerIsBetter(metric), noColor, !isInPoints(metric));
	return { text: isInPoints(metric) ? `${text} pp` : text, tone };
};

// "Item Suffix", as the gear tab names an item with its random suffix.
export const formatBulkItemName = (item: UIItem, randomSuffix: ItemRandomSuffix | null | undefined): string =>
	randomSuffix ? `${item.name} ${translateProtoStatName(randomSuffix.name)}` : item.name;

// "Item Suffix (Enchant)", as the result rows name it.
export const formatBulkItemLabel = (equipped: EquippedItem): string =>
	`${formatBulkItemName(equipped.item, equipped.randomSuffix)}${equipped.enchant ? ` (${equipped.enchant.name})` : ''}`;
