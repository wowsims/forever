import { makeClassOptionsBooleanIconInput, makeClassOptionsEnumIconInput } from '@features/inputs/input_helpers';
import { withSelection } from '@features/stat-filters/model/stat_filters';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumableType, ConsumesSpec, Encounter, MobType, Profession, Race, Spec, Target, UnitStats } from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import { UIDatabase, UIZone } from '@generated/proto/ui';
import { WarriorStance } from '@generated/proto/warrior';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import character from '../../../../assets/locales/en/character.json';
import english from '../../../../assets/locales/en/translation.json';
import { ArcaneIntellect, HuntersMark, TrueshotAura } from './buffs_debuffs';
import { buffsSummary, cardTitle, characterSummary, consumablesSummary, encounterSummary, optionNames } from './card_summaries';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const FLASK = 13510;
const EXPLOSIVE = 18588;
// An engineer's alone.
const SAPPER_CHARGE = 10646;
const HYJAL = 16597;
const BATTLE_SHOUT = ActionId.fromSpellId(11551);
const BERSERKER = ActionId.fromSpellId(2458);

const SPEC = {
	autoRotation: () => APLRotation.create(),
	epStats: [],
	displayStats: [],
	presets: { epWeights: [] },
	includeBuffDebuffInputs: [],
	excludeBuffDebuffInputs: [] as unknown[],
	playerIconInputs: [
		makeClassOptionsBooleanIconInput<Spec.SpecDpsWarrior>({ fieldName: 'useBattleShout', label: 'Battle Shout', id: BATTLE_SHOUT }),
		makeClassOptionsEnumIconInput<Spec.SpecDpsWarrior, WarriorStance>({
			fieldName: 'defaultStance',
			values: [{ actionId: BERSERKER, value: WarriorStance.WarriorStanceBerserker }],
		}),
		makeClassOptionsBooleanIconInput<Spec.SpecDpsWarrior>({ fieldName: 'hasBattleShoutRank7', label: 'Rank 7', id: ActionId.fromItemId(21298) }),
		makeClassOptionsBooleanIconInput<Spec.SpecDpsWarrior>({ fieldName: 'stanceSnapshot', label: 'Hidden', id: BATTLE_SHOUT, showWhen: () => false }),
	],
};

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
	i18n.addResourceBundle('en', 'character', character, true, true);
	serveDatabase(
		UIDatabase.create({
			zones: [UIZone.create({ id: HYJAL, name: 'Hyjal Summit' })],
			consumables: [
				Consumable.create({ id: FLASK, type: ConsumableType.ConsumableTypeFlask, unitStats: UnitStats.create({ stats: [10] }) }),
				Consumable.create({ id: EXPLOSIVE, type: ConsumableType.ConsumableTypeExplosive, categoryId: 24 }),
				Consumable.create({
					id: SAPPER_CHARGE,
					type: ConsumableType.ConsumableTypeExplosive,
					requiredProfession: Profession.Engineering,
				}),
			],
		}),
	);
});

afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
	i18n.removeResourceBundle('en', 'character');
});

const setup = async ({ planner = false, exclude = [] as unknown[] } = {}) => {
	const { sim, player, host } = await makeIndividualSim({ config: { ...SPEC, excludeBuffDebuffInputs: exclude } });
	return { sim, player, host: { ...host, simDisabled: planner } };
};

describe('consumablesSummary', () => {
	it('counts a consumable the stat filter hides', async () => {
		const { sim, player, host } = await setup();
		sim.setFilters(withSelection(sim.getFilters(), 'consumables', []));
		player.setConsumes(ConsumesSpec.create({ flaskId: FLASK }));

		expect(consumablesSummary(host)).toMatchObject({ lines: ['1 selected'], empty: false, picks: [{ actionId: ActionId.fromItemId(FLASK) }] });
	});

	it('says None selected with nothing picked', async () => {
		const { host } = await setup();

		expect(consumablesSummary(host)).toEqual({ lines: ['None selected'], empty: true, picks: [] });
	});

	it('leaves out a consumable the character cannot use', async () => {
		const { player, host } = await setup();
		player.setProfession1(Profession.Engineering);
		player.setConsumes(ConsumesSpec.create({ flaskId: FLASK, explosiveId: SAPPER_CHARGE }));
		expect(consumablesSummary(host).lines).toEqual(['2 selected']);

		player.setProfession1(Profession.Alchemy);
		expect(consumablesSummary(host).lines).toEqual(['1 selected']);
	});

	it('leaves out what a gear planner does not list', async () => {
		const consumes = ConsumesSpec.create({ flaskId: FLASK, explosiveId: EXPLOSIVE });
		const sim = await setup();
		sim.player.setConsumes(consumes);
		expect(consumablesSummary(sim.host).lines).toEqual(['2 selected']);

		const planner = await setup({ planner: true });
		planner.player.setConsumes(consumes);
		expect(consumablesSummary(planner.host).lines).toEqual(['1 selected']);
	});
});

describe('buffsSummary', () => {
	const pickBuffs = async (planner: boolean) => {
		const result = await setup({ planner });
		// Sunder Armor and Expose Armor share a group, and each counts.
		result.sim.raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true, trueshotAura: true }));
		result.player.getParty()!.setBuffs(PartyBuffs.create({ bloodPact: true }));
		result.sim.raid.setDebuffs(Debuffs.create({ huntersMark: true, sunderArmor: true, exposeArmor: true }));
		return result.host;
	};

	it('counts buffs and debuffs apart, each one of a group that is on', async () => {
		const summary = buffsSummary(await pickBuffs(false));

		expect(summary).toMatchObject({ lines: ['3 buffs · 3 debuffs'], empty: false });
		expect(summary.picks).toHaveLength(6);
	});

	it('leaves the debuffs out on a gear planner', async () => {
		const summary = buffsSummary(await pickBuffs(true));

		expect(summary.lines).toEqual(['3 buffs']);
		expect(summary.picks).toHaveLength(3);
		expect(cardTitle('buffs', true)).toBe('Buffs');
	});

	it('counts one buff and one debuff in the singular', async () => {
		const { sim, host } = await setup();
		sim.raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true }));
		sim.raid.setDebuffs(Debuffs.create({ huntersMark: true }));

		expect(buffsSummary(host).lines).toEqual(['1 buff · 1 debuff']);
	});

	it('leaves out what the spec excludes, alone or as one of several that share a pick', async () => {
		const { sim, host } = await setup({ exclude: [ArcaneIntellect, TrueshotAura, HuntersMark] });
		sim.raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true, trueshotAura: true, prayerOfSpirit: true }));
		sim.raid.setDebuffs(Debuffs.create({ huntersMark: true, sunderArmor: true }));

		expect(buffsSummary(host).lines).toEqual(['1 buff · 1 debuff']);
	});

	it('leaves out a buff the character is not offered', async () => {
		const { player, host } = await setup();
		player.getParty()!.setBuffs(PartyBuffs.create({ bloodPact: true, retributionAura: true }));

		expect(buffsSummary(host).lines).toEqual(['1 buff · 0 debuffs']);
	});

	it('is empty with neither a buff nor a debuff', async () => {
		const { host } = await setup();

		expect(buffsSummary(host)).toEqual({ lines: ['0 buffs · 0 debuffs'], empty: true, picks: [] });
	});
});

describe('encounterSummary', () => {
	const summaryOf = async (encounter: Partial<Encounter>) => {
		const { sim, host } = await setup();
		sim.encounter.fromProto(Encounter.create({ duration: 180, durationVariation: 5, ...encounter }));
		return encounterSummary(host).lines;
	};

	it('writes the fight as minutes and seconds', async () => {
		const target = Target.create({ level: 63, mobType: MobType.MobTypeDragonkin });

		expect(await summaryOf({ zoneId: HYJAL, targets: [target] })).toEqual(['3:00 ±5s · 1 target', 'Hyjal Summit · Dragonkin · level 63']);
	});

	it('leaves out what the encounter does not set', async () => {
		expect(await summaryOf({ targets: [Target.create({ level: 63 })] })).toEqual(['3:00 ±5s · 1 target', 'level 63']);
		expect(await summaryOf({ targets: [Target.create()] })).toEqual(['3:00 ±5s · 1 target']);
	});
});

describe('characterSummary', () => {
	it('names the race and the professions', async () => {
		const { player, host } = await setup();
		player.setRace(Race.RaceOrc);
		player.setProfession1(Profession.Engineering);
		player.setProfession2(Profession.ProfessionUnknown);
		expect(characterSummary(host).lines).toEqual(['Orc · Engineering']);

		player.setProfession2(Profession.Blacksmithing);
		expect(characterSummary(host).lines).toEqual(['Orc · Engineering, Blacksmithing']);

		player.setProfession1(Profession.ProfessionUnknown);
		player.setProfession2(Profession.ProfessionUnknown);
		expect(characterSummary(host).lines).toEqual(['Orc']);
	});

	it('picks the switched-on player options its group shows, a list by its choice', async () => {
		const { player, host } = await setup();
		player.setClassOptions({
			...player.getClassOptions(),
			useBattleShout: true,
			defaultStance: WarriorStance.WarriorStanceBerserker,
			stanceSnapshot: true,
		});

		expect(characterSummary(host).picks).toEqual([{ actionId: BATTLE_SHOUT, name: 'Battle Shout' }, { actionId: BERSERKER }]);
	});
});

describe('optionNames', () => {
	it('names the first four options, by their icon where they carry no label', () => {
		const icon = (name: string) => ({ iconUrl: 'icon.jpg', name });
		const picks = [{ name: 'Battle Shout' }, {}, {}, { name: 'Rank 7' }, { name: 'Fifth' }];

		expect(optionNames(picks, [icon('Spell'), icon('Berserker Stance'), undefined, undefined, undefined])).toBe('Battle Shout · Berserker Stance · Rank 7');
	});
});
