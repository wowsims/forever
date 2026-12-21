import { APLRotation } from '@generated/proto/apl';
import { Cooldowns, Spec } from '@generated/proto/common';
import { Rogue_Rotation } from '@generated/proto/rogue';
import type { Player } from '@sim/player/player';
import { rogueTalentsConfig } from '@sim/talents/rogue';
import { parseTalentsString, serializeTalentsString, withTalentPoints } from '@sim/talents/talents_string';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import * as Presets from './presets';
import spec from './spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const generateRotation = (simple: Partial<Rogue_Rotation>) =>
	spec.simpleRotation!({} as Player<Spec.SpecRogue>, Rogue_Rotation.create(simple), Cooldowns.create());
const generate = (simple: Partial<Rogue_Rotation>) => APLRotation.toJson(generateRotation(simple));
const talentsWithRank = (talentsString: string, fieldName: string, rank: number) => {
	const talentIndex = rogueTalentsConfig[0].talents.findIndex(talent => talent.fieldName === fieldName);
	if (talentIndex < 0) throw new Error(`Unknown Rogue talent field: ${fieldName}`);
	const points = parseTalentsString(rogueTalentsConfig, talentsString);
	return serializeTalentsString(withTalentPoints(points, 0, talentIndex, rank));
};

// Every spell id the rotation names.
const spellIds = (json: unknown): Array<number> => {
	if (Array.isArray(json)) return json.flatMap(spellIds);
	if (json === null || typeof json !== 'object') return [];
	const { spellId } = json as { spellId?: unknown };
	if (typeof spellId === 'number') return [spellId];
	return Object.values(json).flatMap(spellIds);
};

const count = (json: unknown, id: number) => spellIds(json).filter(spellId => spellId === id).length;

const backstabTrainer = 11281;
const backstabBook = 25300;
const eviscerateTrainer = 11300;
const eviscerateBook = 31016;

describe('Rogue simple rotation', () => {
	it('casts the trainer ranks by default', () => {
		const rotation = generate({});
		expect(count(rotation, backstabTrainer)).toBeGreaterThan(0);
		expect(count(rotation, eviscerateTrainer)).toBeGreaterThan(0);
		expect(count(rotation, backstabBook) + count(rotation, eviscerateBook)).toBe(0);
	});

	it('casts the class book ranks when both toggles are on', () => {
		const book = generate({ useBackstabRank9: true, useEviscerateRank9: true });
		expect(count(book, backstabBook)).toBeGreaterThan(0);
		expect(count(book, eviscerateBook)).toBeGreaterThan(0);
		expect(count(book, backstabTrainer) + count(book, eviscerateTrainer)).toBe(0);
	});

	it('sets the Start In Stealth variable from the configurable input', () => {
		const rotation = generateRotation({ startInStealth: true });
		expect(rotation.valueVariables.find(variable => variable.name === 'Start In Stealth')?.value?.value).toEqual({
			oneofKind: 'const',
			const: { val: 'true' },
		});
	});

	it('sets the Use Slice and Dice variable from the configurable input', () => {
		const rotation = generateRotation({ useSliceAndDice: true });
		expect(rotation.valueVariables.find(variable => variable.name === 'Use Slice and Dice')?.value?.value).toEqual({
			oneofKind: 'const',
			const: { val: 'true' },
		});
	});

	it('syncs Use Slice and Dice when Improved Slice and Dice changes rank', async () => {
		const { player: untypedPlayer, sim } = await makeIndividualSim({ spec: Spec.SpecRogue, config: spec });
		const player = untypedPlayer as unknown as Player<Spec.SpecRogue>;
		const setting = spec.derivedSettings![0]!;
		setting.apply(player, sim);
		const unsubscribe = setting.subscribe(player, sim)(() => setting.apply(player, sim));
		const threePoints = talentsWithRank(Presets.TALENTS_COMBAT_SS.data.talentsString, 'improvedSliceAndDice', 3);
		const twoPoints = talentsWithRank(threePoints, 'improvedSliceAndDice', 2);

		try {
			player.setTalentsString(threePoints);
			expect(player.getSimpleRotation().useSliceAndDice).toBe(true);

			player.setTalentsString(twoPoints);
			expect(player.getSimpleRotation().useSliceAndDice).toBe(false);

			player.setSimpleRotation({ ...player.getSimpleRotation(), useSliceAndDice: true });
			player.setTalentsString(talentsWithRank(twoPoints, 'malice', 4));
			expect(player.getSimpleRotation().useSliceAndDice).toBe(true);

			player.setSimpleRotation({ ...player.getSimpleRotation(), useSliceAndDice: false });
			player.setTalentsString(threePoints);
			expect(player.getSimpleRotation().useSliceAndDice).toBe(true);
			player.setTalentsString(twoPoints);
			expect(player.getSimpleRotation().useSliceAndDice).toBe(false);
		} finally {
			unsubscribe();
		}
	});

	it.each([
		['useBackstabRank9', backstabTrainer, backstabBook],
		['useEviscerateRank9', eviscerateTrainer, eviscerateBook],
	] as const)('%s moves only its own spell', (field, trainerId, bookId) => {
		const trainer = generate({});
		const book = generate({ [field]: true });
		expect(spellIds(book).map(id => (id === bookId ? trainerId : id))).toEqual(spellIds(trainer));
	});
});
