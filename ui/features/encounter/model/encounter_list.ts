import { Encounter, EncounterPlan, type HealingModel } from '@generated/proto/common';
import type { SavedEncounter } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { resolvePresetEncounter } from '@sim/presets/resolve_encounter';
import type { PresetEncounter } from '@sim/presets/types';
import type { Sim } from '@sim/sim';
import type { IndividualSimHost } from '@sim/sim_host';
import { batch } from '@sim/state/batch';
import { keyedOnce } from '@sim/utils/collections';
import type { ChoiceEntry, ChoiceOption } from '@ui-kit/ChoiceField';

import { fightClock } from './encounter_card';
import { repairedEncounter, repairTargetInputs } from './target_inputs';

export interface PickableEncounter {
	name: string;
	preset: boolean;
	/** An entry of My encounters, which loading marks as one. */
	myEncounter?: boolean;
	encounter: Encounter;
	tooltip?: string;
	/** The healing the encounter's tank receives, which loading the encounter gives a tank. */
	healingModel?: HealingModel;
}

type EncounterSummaryFields = Pick<Encounter, 'duration' | 'durationVariation' | 'targets'>;

// "m:ss ±Ns", or "m:ss" alone when the variation is null.
export const formatEncounterDuration = ({ duration, durationVariation }: { duration: number; durationVariation: number | null }): string =>
	durationVariation === null ? fightClock(duration) : `${fightClock(duration)} ±${durationVariation}s`;

// "3:00 ±5s · 1 target". An encounter with no target still runs one.
export const formatEncounterSummary = (encounter: EncounterSummaryFields): string =>
	`${formatEncounterDuration(encounter)} · ${i18n.t('settings_tab.encounter.summary_targets', { count: Math.max(1, encounter.targets.length) })}`;

// A preset that names a database encounter takes its targets and healing model from there, and is left out while the
// database does not hold it.
export const presetEncounters = (presets: readonly PresetEncounter[] | undefined, sim: Sim): PickableEncounter[] =>
	(presets ?? []).flatMap(preset => {
		const resolved = resolvePresetEncounter(preset, sim);
		if (!resolved?.encounter) return [];
		const { name, encounter, tooltip, healingModel } = resolved;
		return [{ name, preset: true, encounter, tooltip, healingModel }];
	});

// Presets first, then My encounters as the planner lists them, then the user's saved encounters, in the order the Saved
// Encounters panel lists them. One with no encounter is left out, and so is one with no target, which the sim runs
// against a blank stand-in target.
export const pickableEncounters = (
	presets: readonly PresetEncounter[] | undefined,
	mine: ReadonlyArray<{ name: string; data: Encounter }>,
	saved: ReadonlyArray<{ name: string; data: SavedEncounter }>,
	sim: Sim,
): PickableEncounter[] =>
	[
		...presetEncounters(presets, sim),
		...mine.map(({ name, data }) => ({ name, preset: false, myEncounter: true, encounter: data })),
		...saved.flatMap(({ name, data }) => (data.encounter ? [{ name, preset: false, encounter: data.encounter, healingModel: data.healingModel }] : [])),
	]
		.filter(({ encounter }) => encounter.targets.length > 0)
		// As a load leaves them, so an entry with old target inputs still matches the live encounter.
		.map(entry => ({ ...entry, encounter: repairedEncounter(entry.encounter, sim.db) }));

// Without the proto version, the My encounters mark or an empty encounter plan, which the live encounter holds where a
// saved one has none.
const withoutBookkeeping = (encounter: Encounter): Encounter => ({
	...encounter,
	apiVersion: 0,
	myEncounter: false,
	plan: EncounterPlan.equals(encounter.plan, EncounterPlan.create()) ? undefined : encounter.plan,
});

// Two encounters with the same key sim the same: the name given in the encounter planner and the target names change
// nothing the sim reads, and neither does what withoutBookkeeping drops.
export const encounterContentKey = keyedOnce((encounter: Encounter) =>
	Encounter.toJsonString({
		...withoutBookkeeping(encounter),
		name: '',
		targets: encounter.targets.map(target => ({ ...target, name: '' })),
	}),
);

// Whether `encounter` is the one loaded: the encounter pickers name it. The Saved Encounters panel also compares a tank's
// healing model before it marks one (`isActiveEncounter`).
export const isLoadedEncounter = (encounter: Encounter, live: Encounter): boolean => encounterContentKey(encounter) === encounterContentKey(live);

// The form Save in the planner stores, names included, which the content key leaves out.
const storedForm = (encounter: Encounter) => Encounter.toJsonString(withoutBookkeeping(encounter));

export const CUSTOM_ENCOUNTER = -1;
// No option has it, so the picker shows the name the encounter goes by.
const UNLISTED_ENCOUNTER = -2;

interface EncounterPick {
	/** The index in the list of the entry the live encounter is, CUSTOM_ENCOUNTER or UNLISTED_ENCOUNTER. */
	value: number;
	/** The text the picker shows in place of the picked entry's name, or with no entry picked. */
	shown?: string;
}

const pickText = (key: 'edited' | 'imported', name: string) => i18n.t(`settings_tab.encounter.encounter_preset.${key}`, { name });

// An encounter marked as one of My encounters is the entry of its name, edited once it differs from what is stored.
// Any other is the first preset or saved encounter it sims the same as. Failing that, a named one goes by its name,
// "imported" when an entry has that name, and an unnamed one is Custom.
export const encounterPick = (live: Encounter, encounters: readonly PickableEncounter[]): EncounterPick => {
	const { name } = live;
	const entry = name ? encounters.findIndex(candidate => candidate.myEncounter && candidate.name === name) : -1;
	if (live.myEncounter && entry !== -1) {
		return { value: entry, shown: storedForm(encounters[entry].encounter) === storedForm(live) ? undefined : pickText('edited', name) };
	}
	const loaded = encounters.findIndex(candidate => !candidate.myEncounter && isLoadedEncounter(candidate.encounter, live));
	if (loaded !== -1) return { value: loaded };
	if (!name) return { value: CUSTOM_ENCOUNTER };
	return { value: UNLISTED_ENCOUNTER, shown: entry === -1 ? name : pickText('imported', name) };
};

const section = (key: string, options: Array<ChoiceOption<number>>): Array<ChoiceEntry<number>> =>
	options.length ? [{ label: i18n.t(`settings_tab.encounter.encounter_preset.${key}`), options }] : [];

// Custom, when listed, then the presets, My encounters and the saved encounters, each under its heading, so an entry of
// My encounters and a saved encounter of one name read apart.
export const encounterOptions = (
	encounters: ReadonlyArray<Pick<PickableEncounter, 'name' | 'preset' | 'myEncounter'>>,
	custom: boolean,
): Array<ChoiceEntry<number>> => {
	const where = (keep: (entry: (typeof encounters)[number]) => boolean | undefined) =>
		encounters.flatMap((entry, index) => (keep(entry) ? [{ value: index, label: entry.name }] : []));
	return [
		...(custom ? [{ value: CUSTOM_ENCOUNTER, label: i18n.t('common.custom') }] : []),
		...section(
			'presets',
			where(entry => entry.preset),
		),
		...section(
			'own',
			where(entry => entry.myEncounter),
		),
		...section(
			'saved',
			where(entry => !entry.preset && !entry.myEncounter),
		),
	];
};

// An encounter's healing model goes to a tank with it.
const giveTankHealing = ({ player }: IndividualSimHost<any>, healingModel: HealingModel | undefined) => {
	if (healingModel && player.playerSpec.isTankSpec) player.setHealingModel(healingModel);
};

export const loadEncounter = (
	host: IndividualSimHost<any>,
	{ encounter, healingModel, myEncounter }: Pick<PickableEncounter, 'encounter' | 'healingModel' | 'myEncounter'>,
) => {
	batch(() => {
		host.sim.encounter.fromProto({ ...encounter, myEncounter: !!myEncounter });
		repairTargetInputs(host.sim.encounter);
	});
	giveTankHealing(host, healingModel);
};
