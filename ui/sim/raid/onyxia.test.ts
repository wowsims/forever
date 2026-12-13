import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { PresetEncounter, Target } from '@generated/proto/common';
import { describe, expect, it } from 'vitest';

import { ONYXIA_HEALING_MODEL, onyxiaEncounterProto } from './onyxia';

const databaseOnyxia = (): PresetEncounter => {
	const db = JSON.parse(readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '../../../assets/database/db.json'), 'utf8'));
	return PresetEncounter.fromJson(db.encounters.find((encounter: { path: string }) => encounter.path === "Onyxia's Lair/Onyxia"));
};

describe('onyxiaEncounterProto', () => {
	it("is the database's Onyxia preset", () => {
		const preset = databaseOnyxia();

		expect(Target.toJson(onyxiaEncounterProto().targets[0]!)).toEqual(Target.toJson(preset.targets[0]!.target!));
		expect(ONYXIA_HEALING_MODEL).toEqual(preset.healingModel);
	});
});
