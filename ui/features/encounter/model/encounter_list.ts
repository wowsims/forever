import { Encounter, EncounterPlan, type HealingModel } from '@generated/proto/common';
import type { SavedEncounter } from '@generated/proto/ui';
import i18n from '@i18n/config';
import type { PresetEncounter } from '@sim/presets/types';
import type { IndividualSimHost } from '@sim/sim_host';
import { keyedOnce } from '@sim/utils/collections';

import { fightClock } from './encounter_card';

export interface PickableEncounter {
	name: string;
	preset: boolean;
	/** An entry of My encounters, which loading marks as one. */
	myEncounter?: boolean;
	encounter: Encounter;
	tooltip?: string;
	/** The healing a preset's tank receives, which loading the preset gives a tank. */
	healingModel?: HealingModel;
}

type EncounterSummaryFields = Pick<Encounter, 'duration' | 'durationVariation' | 'targets'>;

// "m:ss ±Ns", or "m:ss" alone when the variation is null.
export const formatEncounterDuration = ({ duration, durationVariation }: { duration: number; durationVariation: number | null }): string =>
	durationVariation === null ? fightClock(duration) : `${fightClock(duration)} ±${durationVariation}s`;

// "3:00 ±5s · 1 target". An encounter with no target still runs one.
export const formatEncounterSummary = (encounter: EncounterSummaryFields): string =>
	`${formatEncounterDuration(encounter)} · ${i18n.t('settings_tab.encounter.summary_targets', { count: Math.max(1, encounter.targets.length) })}`;

export const presetEncounters = (presets: readonly PresetEncounter[] | undefined): PickableEncounter[] =>
	(presets ?? []).flatMap(({ name, encounter, tooltip, healingModel }) => (encounter ? [{ name, preset: true, encounter, tooltip, healingModel }] : []));

// Presets first, then My encounters as the planner lists them, then the user's saved encounters, in the order the Saved
// Encounters panel lists them. One with no encounter is left out, and so is one with no target, which the sim runs
// against a blank stand-in target.
export const pickableEncounters = (
	presets: readonly PresetEncounter[] | undefined,
	mine: ReadonlyArray<{ name: string; data: Encounter }>,
	saved: ReadonlyArray<{ name: string; data: SavedEncounter }>,
): PickableEncounter[] =>
	[
		...presetEncounters(presets),
		...mine.map(({ name, data }) => ({ name, preset: false, myEncounter: true, encounter: data })),
		...saved.flatMap(({ name, data }) => (data.encounter ? [{ name, preset: false, encounter: data.encounter }] : [])),
	].filter(({ encounter }) => encounter.targets.length > 0);

// Two encounters with the same key sim the same: the proto version, the name given in the encounter planner, the My
// encounters mark and the target names change nothing the sim reads. Neither does an empty encounter plan, which the
// live encounter holds where a saved one has none.
export const encounterContentKey = keyedOnce((encounter: Encounter) =>
	Encounter.toJsonString({
		...encounter,
		apiVersion: 0,
		name: '',
		myEncounter: false,
		plan: EncounterPlan.equals(encounter.plan, EncounterPlan.create()) ? undefined : encounter.plan,
		targets: encounter.targets.map(target => ({ ...target, name: '' })),
	}),
);

// Whether `encounter` is the one loaded: the sidebar picker names it and the Saved Encounters panel marks it.
export const isLoadedEncounter = (encounter: Encounter, live: Encounter): boolean => encounterContentKey(encounter) === encounterContentKey(live);

// A preset's healing model goes to a tank with it, as a database preset's does in the encounter picker.
export const giveTankHealing = ({ player }: IndividualSimHost<any>, healingModel: HealingModel | undefined) => {
	if (healingModel && player.playerSpec.isTankSpec) player.setHealingModel(healingModel);
};

export const loadEncounter = (
	host: IndividualSimHost<any>,
	{ encounter, healingModel, myEncounter }: Pick<PickableEncounter, 'encounter' | 'healingModel' | 'myEncounter'>,
) => {
	host.sim.encounter.fromProto(myEncounter ? { ...encounter, myEncounter } : encounter);
	giveTankHealing(host, healingModel);
};
