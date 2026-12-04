import { Encounter } from '@generated/proto/common';
import type { SavedEncounter } from '@generated/proto/ui';
import i18n from '@i18n/config';
import type { PresetEncounter } from '@sim/presets/types';
import { formatDurationSeconds } from '@sim/utils/format';

export interface PickableEncounter {
	name: string;
	preset: boolean;
	encounter: Encounter;
}

type EncounterSummaryFields = Pick<Encounter, 'duration' | 'durationVariation' | 'targets'>;

// "m:ss ±Ns", or "m:ss" alone when the variation is null.
export const formatEncounterDuration = ({ duration, durationVariation }: { duration: number; durationVariation: number | null }): string => {
	const length = formatDurationSeconds(duration, { separatorStyle: 'colon', minimumUnit: 'minutes' });
	return durationVariation === null ? length : `${length} ±${durationVariation}s`;
};

// "3:00 ±5s · 1 target". An encounter with no target still runs one.
export const formatEncounterSummary = (encounter: EncounterSummaryFields): string =>
	`${formatEncounterDuration(encounter)} · ${i18n.t('settings_tab.encounter.summary_targets', { count: Math.max(1, encounter.targets.length) })}`;

const pickable = (name: string, preset: boolean, encounter: Encounter | undefined): PickableEncounter[] =>
	encounter && encounter.targets.length > 0 ? [{ name, preset, encounter }] : [];

// Presets first, then the user's saved encounters, in the order the Saved Encounters panel lists them. One with no
// encounter or no target cannot run and is left out.
export const pickableEncounters = (
	presets: readonly PresetEncounter[] | undefined,
	saved: ReadonlyArray<{ name: string; data: SavedEncounter }>,
): PickableEncounter[] => [
	...(presets ?? []).flatMap(({ name, encounter }) => pickable(name, true, encounter)),
	...saved.flatMap(({ name, data }) => pickable(name, false, data.encounter)),
];

// Two encounters with the same content sim the same: the proto version, the zone the areas came from and the target
// names change nothing the sim reads.
export const encounterContent = (encounter: Encounter): string =>
	Encounter.toJsonString({ ...encounter, apiVersion: 0, zoneId: 0, targets: encounter.targets.map(target => ({ ...target, name: '' })) });
