import { Debuffs, IndividualBuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, HealingModel, ItemSwap, Profession, Race } from '@generated/proto/common';
import { Hunter } from '@generated/proto/hunter';
import { SavedSettings } from '@generated/proto/ui';
import { fakeHost } from '@testing/sim/fake_host';
import { describe, expect, it } from 'vitest';

import { mergeSettings, savedGroupStorageKey, splitSettings } from './settings_groups';

const WHOLE = SavedSettings.create({
	race: Race.RaceOrc,
	professions: [Profession.Engineering],
	enableItemSwap: true,
	itemSwap: ItemSwap.create(),
	reactionTimeMs: 150,
	reactionTimeMaxMs: 350,
	channelClipDelayMs: 50,
	channelClipDelayMaxMs: 90,
	inFrontOfTarget: true,
	distanceFromTarget: 25,
	darkIntentUptime: 1,
	challengeMode: true,
	spec: { oneofKind: 'hunter', hunter: Hunter.create() },
	consumables: ConsumesSpec.create({ flaskId: 13510 }),
	raidBuffs: RaidBuffs.create(),
	partyBuffs: PartyBuffs.create(),
	playerBuffs: IndividualBuffs.create(),
	debuffs: Debuffs.create(),
	healingModel: HealingModel.create({ hps: 800 }),
});

describe('settings groups', () => {
	it('gives every field but the healing model to exactly one group', () => {
		const parts = splitSettings(WHOLE);
		const merged = mergeSettings(SavedSettings.create(), parts);

		expect(SavedSettings.toJson(merged)).toEqual(SavedSettings.toJson({ ...WHOLE, healingModel: undefined }));
		expect(SavedSettings.toJson(parts.consumables)).toEqual({ consumables: ConsumesSpec.toJson(WHOLE.consumables!) });
		expect(Object.keys(SavedSettings.toJson(parts.buffs) as object).sort()).toEqual(['debuffs', 'partyBuffs', 'playerBuffs', 'raidBuffs']);
		const keys = Object.values(parts).flatMap(part => Object.keys(SavedSettings.toJson(part) as object));
		expect(new Set(keys).size).toBe(keys.length);
	});

	it('keeps the live values of a group that is not given', () => {
		const live = SavedSettings.create({
			race: Race.RaceTroll,
			healingModel: HealingModel.create({ hps: 300 }),
			consumables: ConsumesSpec.create({ foodId: 1 }),
		});
		const merged = mergeSettings(live, { consumables: splitSettings(WHOLE).consumables });

		expect(merged.race).toBe(Race.RaceTroll);
		expect(merged.healingModel?.hps).toBe(300);
		expect(merged.consumables?.flaskId).toBe(13510);
		expect(merged.consumables?.foodId).toBe(0);
	});

	it('names a key per group under the spec', () => {
		const host = fakeHost({ getStorageKey: (keyPart: string) => `__spec__${keyPart}` });

		expect(savedGroupStorageKey(host, 'buffs')).toBe(host.getStorageKey('__savedBuffs__'));
	});
});
