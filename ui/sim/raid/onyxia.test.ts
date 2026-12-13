import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { PresetEncounter } from '@generated/proto/common';
import { describe, expect, it } from 'vitest';

import { ONYXIA_HEALING_MODEL } from './onyxia';

const databaseOnyxia = (): PresetEncounter => {
	const db = JSON.parse(readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '../../../assets/database/db.json'), 'utf8'));
	return PresetEncounter.fromJson(db.encounters.find((encounter: { path: string }) => encounter.path === "Onyxia's Lair/Onyxia"));
};

describe('ONYXIA_HEALING_MODEL', () => {
	it("is the database's Onyxia preset's", () => {
		expect(ONYXIA_HEALING_MODEL).toEqual(databaseOnyxia().healingModel);
	});
});
