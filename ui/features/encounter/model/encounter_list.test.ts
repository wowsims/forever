import { Encounter, Target } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { CUSTOM_ENCOUNTER, encounterPick, formatEncounterDuration, formatEncounterSummary, type PickableEncounter } from './encounter_list';

vi.mock('@i18n/config', () => ({
	default: {
		t: (key: string, options?: { count?: number; name?: string }) =>
			options?.name !== undefined ? `${key}:${options.name}` : options?.count === undefined ? key : `${key}:${options.count}`,
	},
}));

const encounter = (duration: number, durationVariation = 5, targets = 1) =>
	Encounter.create({ duration, durationVariation, targets: Array.from({ length: targets }, () => Target.create()) });

describe('formatEncounterDuration', () => {
	it.each([
		[{ duration: 90, durationVariation: 10 }, '1:30 ±10s'],
		[{ duration: 300, durationVariation: null }, '5:00'],
	])('formats %#', (length, label) => {
		expect(formatEncounterDuration(length)).toBe(label);
	});
});

describe('formatEncounterSummary', () => {
	it.each([
		[encounter(180), '3:00 ±5s · settings_tab.encounter.summary_targets:1'],
		[encounter(90, 10, 3), '1:30 ±10s · settings_tab.encounter.summary_targets:3'],
		[encounter(600, 30, 0), '10:00 ±30s · settings_tab.encounter.summary_targets:1'],
	])('formats %#', (proto, summary) => {
		expect(formatEncounterSummary(proto)).toBe(summary);
	});
});

describe('encounterPick', () => {
	const PATCHWERK = encounter(300);
	const LIST: PickableEncounter[] = [
		{ name: 'Patchwerk', preset: true, encounter: PATCHWERK },
		{ name: 'Mine', preset: false, myEncounter: true, encounter: { ...PATCHWERK, name: 'Mine' } },
		{ name: 'Council', preset: false, encounter: { ...encounter(90), name: 'Mine' } },
		{ name: 'Solo', preset: false, myEncounter: true, encounter: { ...encounter(200), name: 'Solo' } },
	];
	const live = (proto: Encounter, fields: Partial<Encounter> = {}) => Encounter.create({ ...proto, ...fields });

	it.each([
		['a marked encounter, as the entry of its name over a preset it equals', live(PATCHWERK, { name: 'Mine', myEncounter: true }), { value: 1 }],
		['an entry stored at another proto version, as unedited', live(PATCHWERK, { name: 'Mine', myEncounter: true, apiVersion: 99 }), { value: 1 }],
		[
			'a marked encounter that differs from its entry, as edited',
			live(PATCHWERK, { name: 'Mine', myEncounter: true, duration: 200 }),
			{ value: 1, shown: 'settings_tab.encounter.encounter_preset.edited:Mine' },
		],
		['an unmarked encounter, as the first preset or saved encounter it equals', live(encounter(90), { name: 'Mine' }), { value: 2 }],
		['an unmarked encounter equal to an entry of My encounters alone, as Custom', live(encounter(200)), { value: CUSTOM_ENCOUNTER }],
		[
			'an unmarked encounter under the name of an entry, as imported',
			live(encounter(60), { name: 'Mine' }),
			{ value: -2, shown: 'settings_tab.encounter.encounter_preset.imported:Mine' },
		],
		['a named encounter no entry has, by its name', live(encounter(60), { name: 'Shared' }), { value: -2, shown: 'Shared' }],
	])('reads %s', (_case, current, pick) => {
		expect(encounterPick(current, LIST)).toEqual(pick);
	});
});
