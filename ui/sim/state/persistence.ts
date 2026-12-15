// Load order is a contract. Do not reorder:
//   defaults → saved localStorage settings → default player name → URL-hash
//   link held back → offer it, or clear the hash → subscribe autosave LAST
//   → stat-weight and stat sweep settings.
import { IndividualSimSettings } from '@generated/proto/ui';

import { SimSettingCategories } from '../constants/sim_settings';
import type { Player } from '../player/player';
import { fromJsonStringLenient } from '../proto/lenient_json';
import type { StatSweepSettings } from '../settings/stat_sweep_settings';
import type { StatWeightActionSettings } from '../settings/stat_weight_settings';
import { batch } from './batch';
import type { LinkImportPrompt, PendingLinkImport } from './link_import_prompt';
import { withViewerStatFilters } from './stat_filter_sharing';
import type { StoreSubscribe } from './subscriptions';

export const SETTINGS_STORAGE_SUFFIX = '__currentSettings__';
const AUTOSAVE_DEBOUNCE_MS = 300;
const REF_STAT_KINDS = ['dpsRefStat', 'healRefStat', 'tankRefStat'] as const;
// Saved encounters deliberately skip the per-spec prefix so they are shared
// across all sims.
export const SHARED_SAVED_ENCOUNTER_STORAGE_KEY = 'sharedData__savedEncounter__';

// The pieces of the sim UI the load sequence drives.
export interface IndividualSettingsHost {
	applyDefaults(): void;
	toProto(exportCategories?: Array<SimSettingCategories>): IndividualSimSettings;
	fromProto(settings: IndividualSimSettings, includeCategories?: Array<SimSettingCategories>): void;
}

export function loadIndividualSettings(
	host: IndividualSettingsHost,
	opts: {
		storageKey: string;
		player: Player<any>;
		// Store subscription whose fires trigger an autosave of the full envelope.
		autosaveSubscribe: StoreSubscribe;
		statWeightSettings: StatWeightActionSettings;
		statSweepSettings: StatSweepSettings;
		// Where a sim link waits for the user to pick what it imports.
		linkImport: LinkImportPrompt;
	},
) {
	const env = opts.player.sim.env;
	// Declared before the batch: its flush can already schedule a persist.
	let persistTimer: ReturnType<typeof setTimeout> | null = null;
	opts.player.sim.applyLoadedSettings(() =>
		batch(() => {
			// Also the fallback when the restore after the link trial fails.
			const loadSaved = () => {
				host.applyDefaults();

				const savedSettings = env.storage.getItem(opts.storageKey);
				if (savedSettings != null) {
					try {
						const settings = fromJsonStringLenient(IndividualSimSettings, savedSettings);
						host.fromProto(settings);
					} catch (e) {
						console.warn('Failed to parse saved settings: ' + e);
					}
				}

				// Set before the link is tried, and on the link too, so a sender's name never reads as a change.
				opts.player.setName('Player');
			};
			loadSaved();

			const changedCategories = (settings: IndividualSimSettings, linked: ReadonlyArray<SimSettingCategories>) => {
				const categories = [...new Set(linked)];
				// An empty category list would load everything, so a link naming none changes nothing.
				if (!categories.length) return [];
				const loaded = host.toProto();
				// Loading skips a ref stat the envelope leaves unset, so the restore below cannot clear one the trial set.
				const refStats = REF_STAT_KINDS.map(kind => [kind, opts.player.getRefStat(kind)] as const);
				const before = new Map(categories.map(cat => [cat, host.toProto([cat])]));
				let changed: SimSettingCategories[] = [];
				try {
					host.fromProto(settings, categories);
					changed = categories.filter(cat => !IndividualSimSettings.equals(before.get(cat)!, host.toProto([cat])));
				} finally {
					try {
						host.fromProto(loaded);
						for (const [kind, stat] of refStats) opts.player.setRefStat(kind, stat);
					} catch (e) {
						// Link state left in place would be saved at the end of the load.
						console.warn('Failed to restore settings after the link trial: ' + e);
						loadSaved();
					}
				}
				return changed.sort((a, b) => a - b);
			};

			// A link is held back until the user picks what it imports. It is tried after the saved settings,
			// so the categories it changes are measured against them. The saved stat filters stay, whatever
			// the link carries.
			let offered = false;
			try {
				const link = opts.player.sim.linkedSettings;
				if (link) {
					const settings = withViewerStatFilters(link.settings, opts.player.sim);
					if (settings.player) settings.player.name = 'Player';
					const changed = changedCategories(settings, link.categories);
					if (changed.length) {
						const offer: PendingLinkImport = {
							categories: changed,
							resolve: selected => {
								// An answered offer stays answered: a second call must not apply the link again.
								if (opts.linkImport.getPending() !== offer) return;
								try {
									if (selected?.length) host.fromProto(settings, [...selected]);
								} catch (e) {
									console.warn('Failed to apply link settings: ' + e);
								} finally {
									env.location.setHash('');
									opts.linkImport.clear();
								}
							},
						};
						opts.linkImport.offer(offer);
						offered = true;
					}
				}
			} catch (e) {
				console.warn('Failed to read link settings: ' + e);
			}
			// No link, a hash that does not decode, or a link that changes nothing.
			if (!offered) env.location.setHash('');

			// This needs to go last so it doesn't re-store things as they are initialized.
			// Debounced: serializing + storing the full settings on every keystroke
			// cost ~50 ms per APL edit.
			opts.autosaveSubscribe(schedulePersist);

			opts.statWeightSettings.load();
			opts.statSweepSettings.load();
		}),
	);

	// The subscription above only sees changes made after it was registered,
	// so write once explicitly here, at the end of the initial load.
	persist();

	function schedulePersist() {
		if (persistTimer != null) clearTimeout(persistTimer);
		persistTimer = setTimeout(flushPersist, AUTOSAVE_DEBOUNCE_MS);
	}
	function flushPersist() {
		if (persistTimer == null) return;
		clearTimeout(persistTimer);
		persistTimer = null;
		persist();
	}
	env.onPageHide(flushPersist);

	function persist() {
		const jsonStr = IndividualSimSettings.toJsonString(host.toProto());
		env.storage.setItem(opts.storageKey, jsonStr);
	}
}
