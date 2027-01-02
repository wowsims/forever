import { applySavedSettings } from '@features/settings/model/saved_settings';
import type { PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkGearSetup, BulkPlayerSettingsSetup, BulkRankedResult, BulkResults, BulkRotationSetup, BulkTalentSetup, TopGearResult } from '@sim/bulk/types';
import type { Gear } from '@sim/proto/gear';
import { gearIdentityKey } from '@sim/proto/items';
import { metricLead } from '@sim/settings/display_metrics';
import type { IndividualSimHost } from '@sim/sim_host';
import { batch } from '@sim/state/batch';
import { BULK_RANKING_TOP_RESULT_ITERATIONS } from '@sim/wasm/bulk_sim/constants_auto_gen';
import { toastManager, type ToastOptions } from '@ui-kit/Toast';

import { bonusStatsKey } from '../builds/gear_setups';
import { rotationKey } from '../builds/rotations';
import { settingsContentKey } from '../builds/settings_entries';
import type { CoreBulkSimResult } from '../run/core_sim';
import { buildTieChains } from './tie_chains';

export interface BulkFinishedRequest {
	/** Sims the live gear as its baseline: the Gear-mode request, and in Builds the ticked Current bundle's first request. */
	reference: boolean;
	talents: BulkTalentSetup;
	rotation: BulkRotationSetup;
	/** Null in Gear mode. */
	settings: BulkPlayerSettingsSetup | null;
	/** Null in Gear mode. In Builds, the sent gear setups by gear identity, and the one the baseline stands for, if any. */
	setups: { byGearKey: ReadonlyMap<string, BulkGearSetup>; baseline: BulkGearSetup | null } | null;
	result: CoreBulkSimResult;
}

type BulkEquipped = 'gear' | 'build';

// Empty for a Gear-mode row and for one under the current settings, which send none.
const settingsKey = ({ settings }: Pick<BulkRankedResult, 'settings'>): string => (settings?.settings ? settingsContentKey(settings.settings) : '');

export const bulkResultKey = (result: BulkRankedResult): string =>
	[
		gearIdentityKey(result.gear),
		result.gearSetup ? bonusStatsKey(result.gearSetup.bonusStats) : '',
		result.talents.talentsString,
		rotationKey(result.rotation),
		settingsKey(result),
	].join('|');

interface NamedRow {
	row: TopGearResult;
	gearSetup: BulkGearSetup | null;
}

// A reference request comes first, and its reference value is the current gear's row every delta is measured against. The
// backend's paired errors are against that request's own baseline, so rows from any other request keep only their gear,
// value and names, and their ties fall back to the unpaired test. With no reference request every row is such a row, and
// the best one is the reference. With gear setups, a row no setup stands for is dropped, and a row a setup stands for
// carries the gear the setup holds, so it keys, compares and equips alike under every encounter whatever ring enchants
// the request's professions sent. Any other request's baseline is a row only when a gear setup stands for it. The
// ranking keeps the `topResults` best rows besides the current gear's, every row at 0. Best is by `metric`, the one every
// request ranked on, so DTPS and the chance of death keep the lowest.
export const rankEncounterResults = (
	requests: readonly BulkFinishedRequest[],
	currentGear: Gear,
	topResults: number,
	metric: PrecisionMetric,
	scoreWeights?: ScoreWeights,
): BulkResults => {
	const currentKey = gearIdentityKey(currentGear);
	const [first] = requests;
	const current: BulkRankedResult | null = first.reference
		? {
				gear: currentGear,
				dpsMetrics: first.result.referenceDpsMetrics,
				otherMetrics: first.result.referenceOtherMetrics,
				talents: first.talents,
				rotation: first.rotation,
				gearSetup: null,
				settings: first.settings,
			}
		: null;
	const pool = requests.flatMap(({ reference, talents, rotation, settings, setups, result }): BulkRankedResult[] => {
		const candidates = result.topGearResults.flatMap((row): NamedRow[] => {
			const key = gearIdentityKey(row.gear);
			if (!setups) return key === currentKey ? [] : [{ row, gearSetup: null }];
			const gearSetup = setups.byGearKey.get(key);
			return gearSetup ? [{ row: { ...row, gear: gearSetup.ownGear ?? row.gear }, gearSetup }] : [];
		});
		if (reference) return candidates.map(({ row, gearSetup }) => ({ ...row, talents, rotation, gearSetup, settings }));
		const baselineSetup = setups?.baseline ?? null;
		const baseline: NamedRow[] = baselineSetup
			? [{ row: { gear: baselineSetup.ownGear ?? baselineSetup.gear, dpsMetrics: result.referenceDpsMetrics }, gearSetup: baselineSetup }]
			: [];
		return [...baseline, ...candidates].map(({ row, gearSetup }) => ({
			gear: row.gear,
			dpsMetrics: row.dpsMetrics,
			talents,
			rotation,
			gearSetup,
			settings,
		}));
	});
	const bestFirst = (a: BulkRankedResult, b: BulkRankedResult) => metricLead(b.dpsMetrics.avg - a.dpsMetrics.avg, metric);
	const best = pool.sort(bestFirst).slice(0, topResults || pool.length);
	const ranked = current ? [...best, current].sort(bestFirst) : best;
	const iterations = Math.max(1, Math.min(...requests.map(({ result }) => result.iterations || BULK_RANKING_TOP_RESULT_ITERATIONS)));
	return {
		metric,
		scoreWeights,
		chains: buildTieChains(ranked, current, iterations),
		originalGearResults: current ?? ranked[0],
		referenceIsCurrent: current !== null,
		currentGear,
		iterations,
	};
};

// A row no gear setup stands for applies the gear only: a Gear-mode row, and the Builds reference row, which is the live
// setup. Any other Builds row applies its talents, rotation and its gear setup's bonus stats too. A row run under the
// current settings leaves the settings alone.
const equipBulkResult = (host: IndividualSimHost<any>, result: BulkRankedResult): BulkEquipped => {
	const { player } = host;
	const { gearSetup, talents, settings } = result;
	if (!gearSetup) {
		player.setGear(result.gear);
		return 'gear';
	}
	batch(() => {
		player.setGear(result.gear);
		player.setTalentsString(talents.talentsString);
		player.setAplRotation(result.rotation.rotation);
		player.setBonusStats(gearSetup.bonusStats);
		if (settings?.settings) applySavedSettings(host, settings.settings);
	});
	return 'build';
};

const equippedToast = (equipped: BulkEquipped): string =>
	equipped === 'build' ? i18n.t('bulk_tab.results.build_equipped') : i18n.t('bulk_tab.results.gear_equipped');

// Applies the row and toasts what it applied, as `toast` builds the toast from that text when given.
export const equipAndToast = (host: IndividualSimHost<any>, result: BulkRankedResult, toast?: (text: string) => Omit<ToastOptions, 'variant'>): string => {
	const text = equippedToast(equipBulkResult(host, result));
	return toastManager.add({ variant: 'success', ...(toast ? toast(text) : { body: text }) });
};

// What Equip does on a Gear or Builds result row.
export const equipAndAnnounce = (host: IndividualSimHost<any>, result: BulkRankedResult, onActivateTab: (id: string) => void) => {
	onActivateTab('gear-tab');
	equipAndToast(host, result);
};
