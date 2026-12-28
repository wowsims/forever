// The crit-cap row is the last row of the Physical group for this display-stat list, so it is the last row while the
// stats are in flight and once they settle.
import { PlayerStats } from '@generated/proto/api';
import { AreaType, Class, ConsumesSpec, MobType, PseudoStat, Race, Stat, Target, WeaponSkill } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import { DatabaseFilters, IconData } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateWeaponSkill } from '@i18n/localization';
import { getClassWeaponSkills } from '@sim/player/classes/capabilities';
import { PlayerClasses } from '@sim/player/classes/index';
import { WeaponSkillGroup, weaponSkillsInGroups } from '@sim/player/weapon_skill_groups';
import { Database } from '@sim/proto/database';
import { Stats, UnitStat } from '@sim/proto/stats';
import { createSimStore, type EncounterSlice, patchSlice, PLAYER_FIELDS, type PlayerSlice, seedKeyed, zeroVersions } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { CRIT_CAP_INFO, VERSUS_AREA_TYPES, VERSUS_BONUSES, VERSUS_TARGETS, VERSUS_ZONES } from '@testing/storybook/fixtures/character-stats';
import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { CharacterStats } from './CharacterStats';
import { statDisplayString } from './utils/stat_display';

const KEY = 7;

const DISPLAY_STATS = [
	UnitStat.fromStat(Stat.StatAttackPower),
	UnitStat.fromPseudoStat(PseudoStat.PseudoStatMeleeHitPercent),
	UnitStat.fromPseudoStat(PseudoStat.PseudoStatMeleeCritPercent),
];

// The Spirit row every spec's sheet shows beside its display stats, in the attributes group ahead of them.
const SPIRIT = UnitStat.fromStat(Stat.StatSpirit);
const SHEET_STATS = [SPIRIT, ...DISPLAY_STATS];

interface SheetSetup {
	displayStats: Array<UnitStat>;
	displayWeaponSkillGroups?: Array<WeaponSkillGroup>;
	currentStats: object;
	inFrontOfTarget?: boolean;
	encounter?: Partial<EncounterSlice>;
	/** The chosen consumables, which the database stub serves. */
	consumables?: ReadonlyArray<Consumable>;
	player: Record<string, unknown>;
}

const renderSheet = ({
	displayStats,
	displayWeaponSkillGroups,
	currentStats,
	inFrontOfTarget = false,
	encounter = {},
	consumables = [],
	player,
}: SheetSetup) => {
	const store = createSimStore();
	patchSlice(store, 'encounter', encounter);
	seedKeyed(store, 'players', KEY, {
		name: 'P',
		race: Race.RaceOrc,
		gear: { id: 'gear' },
		bonusStats: new Stats(),
		inFrontOfTarget,
		weaponSkills: [],
		currentStats: PlayerStats.create(currentStats),
		consumables: ConsumesSpec.create({ extraIds: consumables.map(consumable => consumable.id) }),
		v: zeroVersions(PLAYER_FIELDS),
	} as unknown as PlayerSlice);

	const view = renderWithHost(<CharacterStats />, {
		player: {
			sim: { store },
			storeKey: KEY,
			getClass: () => Class.ClassWarrior,
			getRace: () => Race.RaceOrc,
			getCurrentStats: () => currentStats,
			getDebuffStats: () => new Stats(),
			getEquippedItem: () => null,
			isDualWielding: () => false,
			...player,
		},
		sim: {
			store,
			db: {
				getConsumable: (itemId: number) => consumables.find(consumable => consumable.id === itemId),
				getZone: (zoneId: number) => ({ id: zoneId, ...VERSUS_ZONES.zoneOf(zoneId) }),
			},
			getFilters: () => DatabaseFilters.clone(store.getState().sim.filters),
			setFilters: (filters: DatabaseFilters) => patchSlice(store, 'sim', { filters: DatabaseFilters.clone(filters) }),
		},
		individualConfig: { displayStats, displayWeaponSkillGroups },
		getStorageKey: (keyPart: string) => `test${keyPart}`,
	});
	const rows = Array.from(view.container.querySelectorAll('[data-testid="character-stats-table-row"]'));
	return { view, rows };
};

const statsWhen = (settled: boolean) => (settled ? { finalStats: new Stats().toProto() } : {});

const renderStats = (settled: boolean, player: Record<string, unknown> = {}) =>
	renderSheet({
		displayStats: DISPLAY_STATS,
		currentStats: statsWhen(settled),
		player: {
			// Melee DPS but not a tank: the crit cap row is shown, the miss/avoidance/crit-immunity trio is not.
			getPlayerSpec: () => ({ isTankSpec: false, isMeleeDpsSpec: true }),
			getMeleeCritCapInfo: () => CRIT_CAP_INFO,
			getOffHandMeleeCritCapInfo: () => undefined,
			getBaseDefense: () => 300,
			...player,
		},
	});

// The tank trio is appended to the Defense group, so that group has to be populated for the rows to exist.
const TANK_DISPLAY_STATS = [...DISPLAY_STATS, UnitStat.fromStat(Stat.StatDefenseRating), UnitStat.fromPseudoStat(PseudoStat.PseudoStatDodgePercent)];

const MISS_INFO = { base: 5, defense: 2, debuffs: 0, total: 7 };
const AVOIDANCE_INFO = { miss: 7, dodge: 18, parry: 14, block: 25, total: 64, shear: 57 };
const CRIT_IMMUNITY_INFO = { total: 5.6, delta: 0, defense: 4.6, talents: 1 };

const renderTankStats = (settled: boolean) =>
	renderSheet({
		displayStats: TANK_DISPLAY_STATS,
		currentStats: statsWhen(settled),
		inFrontOfTarget: true,
		player: {
			getPlayerSpec: () => ({ isTankSpec: true, isMeleeDpsSpec: false }),
			isSpec: () => false,
			getMissChanceInfo: () => MISS_INFO,
			getAvoidanceInfo: () => AVOIDANCE_INFO,
			getCritImmunityInfo: () => CRIT_IMMUNITY_INFO,
			getCritImmunity: () => CRIT_IMMUNITY_INFO.delta,
			getBaseDefense: () => 350,
		},
	});

const critCapRow = (rows: Array<Element>) => {
	const row = rows.at(-1)!;
	expect(row.querySelector('.ui-character-stats-label')!.textContent).toBe(i18n.t('sidebar.character_stats.melee_crit_cap'));
	return row;
};

const groupTriggers = () => screen.queryAllByTestId(/^character-stats-group-[a-z]+-trigger$/);
const groupTrigger = (key: string) => screen.getByTestId(`character-stats-group-${key}-trigger`);
const expandedGroups = () => groupTriggers().filter(trigger => trigger.getAttribute('aria-expanded') === 'true');
const rowLabels = () => screen.queryAllByTestId('character-stats-table-row').map(row => row.firstElementChild!.textContent);

const filterTrigger = () => screen.getByTestId('character-stats-filter-button');
const openFilter = () =>
	act(async () => {
		fireEvent.click(filterTrigger());
	});
const toggleStats = async (...stats: UnitStat[]) => {
	await openFilter();
	screen
		.queryAllByTestId(/^character-stats-filter-group-[a-z]+-trigger$/)
		.filter(trigger => trigger.getAttribute('aria-expanded') !== 'true')
		.forEach(trigger => act(() => fireEvent.click(trigger)));
	for (const stat of stats) {
		act(() => {
			fireEvent.click(document.getElementById(`character-stats-filter-${stat.getKey()}`)!);
		});
	}
};
const showAll = async () => {
	await openFilter();
	act(() => {
		fireEvent.click(screen.getByTestId('character-stats-filter-all'));
	});
};

const STAMINA = UnitStat.fromStat(Stat.StatStamina);
const DEFENSE_RATING = UnitStat.fromStat(Stat.StatDefenseRating);

describe('CharacterStats stat filter', () => {
	afterEach(() => {
		window.localStorage.clear();
	});

	it('shows Spirit, the spec display stats and the crit cap while the filter is unset', () => {
		renderStats(true);

		expect(rowLabels()).toEqual([...SHEET_STATS.map(stat => stat.getShortName(Class.ClassWarrior)), i18n.t('sidebar.character_stats.melee_crit_cap')]);
	});

	it('shows one Spirit row for a spec whose display stats already hold Spirit', () => {
		renderSheet({
			displayStats: [SPIRIT, ...DISPLAY_STATS],
			currentStats: statsWhen(true),
			player: { getPlayerSpec: () => ({ isTankSpec: false, isMeleeDpsSpec: false }) },
		});

		expect(rowLabels().filter(label => label === SPIRIT.getShortName(Class.ClassWarrior))).toHaveLength(1);
	});

	it('drops the row of a stat hidden in the filter', async () => {
		renderStats(true);

		await toggleStats(DISPLAY_STATS[0]);

		expect(rowLabels()).toEqual([
			SPIRIT.getShortName(Class.ClassWarrior),
			...DISPLAY_STATS.slice(1).map(stat => stat.getShortName(Class.ClassWarrior)),
			i18n.t('sidebar.character_stats.melee_crit_cap'),
		]);
	});

	it('adds the row of an off-spec stat shown in the filter, in its own group', async () => {
		renderStats(true);

		await toggleStats(STAMINA);

		const staminaLabel = STAMINA.getShortName(Class.ClassWarrior);
		const stamina = screen.getAllByTestId('character-stats-table-row').find(row => row.firstElementChild!.textContent === staminaLabel)!;
		expect(screen.getByTestId('character-stats-group-attributes').contains(stamina)).toBe(true);
	});

	it('shows every group once the filter shows every stat', async () => {
		renderStats(true);

		await showAll();

		expect(groupTriggers().map(trigger => trigger.getAttribute('data-testid'))).toEqual(
			['attributes', 'physical', 'spell', 'defense', 'resistance'].map(key => `character-stats-group-${key}-trigger`),
		);
	});
});

describe('CharacterStats groups', () => {
	afterEach(() => {
		window.localStorage.clear();
	});

	it('keeps health and mana above the groups, under no header', async () => {
		renderStats(true);
		await showAll();

		const healthLabel = UnitStat.fromStat(Stat.StatHealth).getShortName(Class.ClassWarrior);
		const health = screen.getAllByTestId('character-stats-table-row').find(row => row.firstElementChild!.textContent === healthLabel)!;
		expect(screen.getByTestId('character-stats-groups').contains(health)).toBe(false);
	});

	it.each([
		['a melee spec', renderStats, 'physical'],
		['a tank', renderTankStats, 'defense'],
	])('opens Attributes and the main group for %s, and leaves the rest closed', async (_spec, render, main) => {
		render(true);
		await showAll();

		expect(expandedGroups()).toEqual([groupTrigger('attributes'), groupTrigger(main)]);
	});

	it('keeps the open groups under the spec storage key, and a remount reads them back', async () => {
		const { view } = renderStats(true);
		await showAll();

		fireEvent.click(groupTrigger('spell'));
		fireEvent.click(groupTrigger('attributes'));
		expect(JSON.parse(window.localStorage.getItem('test__characterStatsGroups')!)).toEqual(['physical', 'spell']);

		view.unmount();
		renderStats(true);
		await showAll();
		expect(expandedGroups()).toEqual([groupTrigger('physical'), groupTrigger('spell')]);
	});
});

describe('CharacterStats weapon skills', () => {
	afterEach(() => {
		window.localStorage.clear();
	});

	const renderWeaponSkills = (playerClass: Class, displayWeaponSkillGroups?: Array<WeaponSkillGroup>) =>
		renderSheet({
			displayStats: DISPLAY_STATS,
			displayWeaponSkillGroups,
			currentStats: statsWhen(true),
			player: {
				getClass: () => playerClass,
				getPlayerSpec: () => ({ isTankSpec: false, isMeleeDpsSpec: true }),
				getMeleeCritCapInfo: () => CRIT_CAP_INFO,
				getOffHandMeleeCritCapInfo: () => undefined,
				getBaseDefense: () => 300,
			},
		});
	const shownSkills = (playerClass: Class) => getClassWeaponSkills(playerClass).filter(skill => screen.queryByText(translateWeaponSkill(skill)));

	it.each([
		['a hunter', Class.ClassHunter, [WeaponSkillGroup.Melee, WeaponSkillGroup.Ranged], WeaponSkill.WeaponSkillThrown],
		['a warrior', Class.ClassWarrior, [WeaponSkillGroup.Melee], WeaponSkill.WeaponSkillBows],
		['a priest', Class.ClassPriest, [WeaponSkillGroup.Wands], WeaponSkill.WeaponSkillStaves],
	])('shows %s only the class weapon skills in the spec weapon skill groups', (_spec, playerClass, groups, keyHidden) => {
		renderWeaponSkills(playerClass, groups);
		fireEvent.click(groupTrigger('weapon-skill'));

		const keySkills = weaponSkillsInGroups(groups);
		expect(shownSkills(playerClass)).toEqual(getClassWeaponSkills(playerClass).filter(skill => keySkills.includes(skill)));
		expect(shownSkills(playerClass)).not.toContain(keyHidden);
	});

	const allClasses = PlayerClasses.naturalOrder.map(({ classID }) => [Class[classID], classID] as const);
	const wandClasses = [Class.ClassMage, Class.ClassPriest, Class.ClassWarlock];
	it.each(allClasses)('lists Wands from a Wands group for %s only if it is a mage, priest or warlock', (_name, playerClass) => {
		renderWeaponSkills(playerClass, [WeaponSkillGroup.Melee, WeaponSkillGroup.Wands]);
		fireEvent.click(groupTrigger('weapon-skill'));

		expect(screen.queryByText(translateWeaponSkill(WeaponSkill.WeaponSkillWands)) !== null).toBe(wandClasses.includes(playerClass));
	});

	it('leaves the weapon skill item out for a spec that names no weapon skills, whatever the stat filter shows', async () => {
		renderWeaponSkills(Class.ClassWarrior);
		expect(screen.queryByTestId('character-stats-group-weapon-skill-trigger')).toBeNull();

		await showAll();
		expect(screen.queryByTestId('character-stats-group-weapon-skill-trigger')).toBeNull();
	});
});

describe('CharacterStats loading state', () => {
	it('shows a skeleton in every row, crit cap included, while the stats are still loading', () => {
		const { view, rows } = renderStats(false);

		expect(rows.length).toBe(SHEET_STATS.length + 1);
		expect(view.container.querySelector('table')!.getAttribute('aria-busy')).toBe('true');
		for (const row of rows) expect(row.querySelector('.ui-character-stats-value > .ui-skeleton')).not.toBeNull();
		expect(view.container.querySelectorAll('[data-testid="stat-value-link"]').length).toBe(0);
		expect(critCapRow(rows).textContent).toBe(i18n.t('sidebar.character_stats.melee_crit_cap'));
	});

	it('replaces every skeleton with its value once the stats arrive', () => {
		const { view, rows } = renderStats(true);

		expect(rows.length).toBe(SHEET_STATS.length + 1);
		expect(view.container.querySelector('table')!.hasAttribute('aria-busy')).toBe(false);
		expect(view.container.querySelectorAll('.ui-skeleton').length).toBe(0);
		expect(view.container.querySelectorAll('[data-testid="stat-value-link"]').length).toBe(rows.length);
		expect(critCapRow(rows).querySelector('[data-testid="stat-value-link"]')!.textContent).toContain(`${Math.abs(CRIT_CAP_INFO.delta).toFixed(2)}%`);
	});

	it('gives the crit cap row a line for each hand once the off hand has another cap', () => {
		const { rows } = renderStats(true, { getOffHandMeleeCritCapInfo: () => ({ ...CRIT_CAP_INFO, delta: 2 }) });

		expect(critCapRow(rows).querySelectorAll('[data-testid="stat-value-link"]').length).toBe(2);
	});

	it('leaves the crit cap row out while the sim sends no melee crit cap', () => {
		const { rows } = renderStats(true, { getMeleeCritCapInfo: () => undefined });

		expect(rows.length).toBe(SHEET_STATS.length);
		const labels = rows.map(row => row.querySelector('.ui-character-stats-label')!.textContent);
		expect(labels).not.toContain(i18n.t('sidebar.character_stats.melee_crit_cap'));
	});
});

describe('CharacterStats tank rows', () => {
	const labels = [
		i18n.t('sidebar.character_stats.tank_caps.miss_label'),
		i18n.t('sidebar.character_stats.tank_caps.avoidance_label'),
		i18n.t('sidebar.character_stats.tank_caps.crit_immunity_label'),
	];

	const tankRows = (rows: Array<Element>) => rows.filter(row => labels.includes(row.querySelector('.ui-character-stats-label')!.textContent ?? ''));

	it('skeletons miss, avoidance and crit immunity while the stats are still loading', () => {
		const { rows } = renderTankStats(false);
		const trio = tankRows(rows);

		expect(trio.length).toBe(3);
		for (const row of trio) {
			expect(row.querySelector('.ui-character-stats-value > .ui-skeleton')).not.toBeNull();
			expect(row.querySelector('[data-testid="stat-value-link"]')).toBeNull();
		}
	});

	it('replaces those three skeletons with their values once the stats arrive', () => {
		const { rows } = renderTankStats(true);
		const trio = tankRows(rows);

		expect(trio.length).toBe(3);
		for (const row of trio) {
			expect(row.querySelector('.ui-skeleton')).toBeNull();
			expect(row.querySelector('[data-testid="stat-value-link"]')).not.toBeNull();
		}
		expect(trio[0].querySelector('[data-testid="stat-value-link"]')!.textContent).toContain('7.00%');
		expect(trio[1].querySelector('[data-testid="stat-value-link"]')!.textContent).toContain('64.00%');
	});

	it('drops the three with the Defense group once the filter hides every defense stat', async () => {
		renderTankStats(true);
		await toggleStats(DEFENSE_RATING, UnitStat.fromPseudoStat(PseudoStat.PseudoStatDodgePercent));

		expect(screen.queryByTestId('character-stats-group-defense')).toBeNull();
		expect(rowLabels().filter(label => labels.includes(label ?? ''))).toEqual([]);
	});
});

const MELEE_HIT_DISPLAY_STATS = [UnitStat.fromPseudoStat(PseudoStat.PseudoStatMeleeHitPercent), UnitStat.fromPseudoStat(PseudoStat.PseudoStatMeleeCritPercent)];

const MELEE_HIT_STATS = new Stats().withPseudoStat(PseudoStat.PseudoStatMeleeHitPercent, 3).withPseudoStat(PseudoStat.PseudoStatOffHandHitPercent, 2);

// i18next is stubbed empty under vitest, so `statDisplayString` is used to compute these rather than hardcoding its output.
const MAIN_HAND_VALUE = statDisplayString({} as never, MELEE_HIT_STATS, UnitStat.fromPseudoStat(PseudoStat.PseudoStatMeleeHitPercent), true);
const OFF_HAND_VALUE = statDisplayString({} as never, MELEE_HIT_STATS, UnitStat.fromPseudoStat(PseudoStat.PseudoStatOffHandHitPercent), true);

const EVEN_HANDS_STATS = MELEE_HIT_STATS.withPseudoStat(PseudoStat.PseudoStatOffHandHitPercent, 3);

const renderMeleeHitRow = (dualWielding: boolean, stats = MELEE_HIT_STATS) => {
	const { rows } = renderSheet({
		displayStats: MELEE_HIT_DISPLAY_STATS,
		currentStats: { finalStats: stats.toProto() },
		player: {
			getPlayerSpec: () => ({ isTankSpec: false, isMeleeDpsSpec: false }),
			isDualWielding: () => dualWielding,
		},
	});
	const meleeHitLabel = MELEE_HIT_DISPLAY_STATS[0].getShortName(Class.ClassWarrior);
	return { meleeHitRow: rows.find(row => row.firstElementChild!.textContent === meleeHitLabel)! };
};

const MAIN_HAND_LABEL = i18n.t('slots.main_hand', { ns: 'character' });
const OFF_HAND_LABEL = i18n.t('slots.off_hand', { ns: 'character' });

describe('CharacterStats combined melee hand rows', () => {
	it.each([
		['single wielding', false, MELEE_HIT_STATS, [MAIN_HAND_VALUE]],
		['dual wielding with even hands', true, EVEN_HANDS_STATS, [MAIN_HAND_VALUE]],
		[
			'dual wielding with uneven hands',
			true,
			MELEE_HIT_STATS,
			[`${i18n.t('sidebar.character_stats.hands.main')} ${MAIN_HAND_VALUE}`, `${i18n.t('sidebar.character_stats.hands.off')} ${OFF_HAND_VALUE}`],
		],
	])('shows one value while %s, and each hand prefixed MH and OH only when they differ', (_case, dualWielding, stats, lines) => {
		const { meleeHitRow } = renderMeleeHitRow(dualWielding, stats);
		const links = meleeHitRow.querySelectorAll('[data-testid="stat-value-link"]');

		expect([...links].map(link => link.parentElement!.textContent)).toEqual(lines);
	});

	it.each([
		['main', 0, MAIN_HAND_LABEL, MAIN_HAND_VALUE],
		['off', 1, OFF_HAND_LABEL, OFF_HAND_VALUE],
	])("opens the %s hand's own breakdown, headed by its hand, when its half is hovered", async (_hand, index, label, value) => {
		const { meleeHitRow } = renderMeleeHitRow(true);
		const links = meleeHitRow.querySelectorAll('[data-testid="stat-value-link"]');

		fireEvent.mouseEnter(links[index]);
		expect((await screen.findByTestId('character-stats-tooltip-hand')).textContent).toBe(label);
		expect((await screen.findAllByText(value)).length).toBeGreaterThan(1);
	});
});

const renderVersus = (currentStats: object, encounter: Partial<EncounterSlice> = {}, consumables: ReadonlyArray<Consumable> = []) =>
	renderSheet({
		displayStats: DISPLAY_STATS,
		currentStats,
		encounter,
		consumables,
		player: { getPlayerSpec: () => ({ isTankSpec: false, isMeleeDpsSpec: false }) },
	}).view;

const openVersusGroups = async (view: ReturnType<typeof renderVersus>) => {
	await act(async () => {
		fireEvent.click(view.getByTestId('character-stats-group-versus-trigger'));
	});
	return versusGroups(view);
};

const versusGroups = (view: ReturnType<typeof renderVersus>) =>
	Array.from(view.container.querySelectorAll<HTMLTableSectionElement>('[data-testid="character-stats-versus-group"]')).map(group => {
		const [heading, ...lines] = Array.from(group.querySelectorAll('tr'));
		const chip = heading.querySelector('[data-testid="character-stats-versus-state"]')!.textContent;
		return {
			label: heading.textContent!.replace(chip, ''),
			chip,
			state: group.getAttribute('data-state'),
			lines: lines.map(line => {
				const label = line.querySelector('.ui-character-stats-label')!;
				const value = line.querySelector('.ui-character-stats-value')!;
				return [label.textContent, ...Array.from(value.children).map(entry => entry.textContent)];
			}),
		};
	});

const openInactive = (view: ReturnType<typeof renderVersus>, name: string) => {
	const toggle = view.getByRole('button', { name });
	expect(toggle.getAttribute('aria-expanded')).toBe('false');
	fireEvent.click(toggle);
	expect(toggle.getAttribute('aria-expanded')).toBe('true');
};

// The test setup loads no locale, so an interpolated heading or factor reads as its bare key. The English
// strings are what show which target a heading names and which factor a line carries.
const SOURCE_NAMES: Record<number, string> = {
	20557: 'Beast Slaying',
	22322: 'The Jaw Breaker',
	19153: 'Humanoid Slaying',
	13957: 'Gargoyle Slashers',
	1293674: 'Enraging Light',
	1324298: "Krol'dok Resolve",
	274274: 'Flask of Natural Aggression',
};

describe('CharacterStats bonuses against a kind of target', () => {
	beforeAll(() => {
		i18n.addResourceBundle('en', 'translation', english, true, true);
	});
	afterAll(() => {
		i18n.removeResourceBundle('en', 'translation');
	});
	beforeEach(() => {
		vi.spyOn(Database, 'getItemIconData').mockImplementation(itemId =>
			Promise.resolve(IconData.create({ id: itemId, name: SOURCE_NAMES[itemId], icon: `item_${itemId}` })),
		);
		vi.spyOn(Database, 'getSpellIconData').mockImplementation(spellId =>
			Promise.resolve(IconData.create({ id: spellId, name: SOURCE_NAMES[spellId], icon: `spell_${spellId}` })),
		);
	});
	afterEach(() => {
		window.localStorage.clear();
	});

	const hit = Number(UnitStat.fromStat(Stat.StatHitRating).convertRatingToPercent(10)!.toFixed(2));
	const serpentbane = ['Serpentbane Crown', '×2 damage'];
	const beastSlaying = ['Beast Slaying', '×1.05 damage'];
	const crit = ["Blackhand's Breadth", '×2 crit chance'];
	const noTarget = { chip: 'No target', state: 'off' };
	const humanoid = {
		label: 'Humanoid',
		chip: 'All targets',
		state: 'on',
		lines: [
			['The Jaw Breaker', '+6 Attack Power', '+6 Ranged Attack Power'],
			['Humanoid Slaying', '×1.03 damage', '×1.03 crit damage'],
		],
	};
	const forestStats = [
		['Attack Power', '+28'],
		['Hit', `+${hit}%`],
	];
	const areaGroup = {
		label: 'Forest and Grassland',
		chip: 'In area',
		state: 'on',
		lines: [...forestStats, ['Golden Banana', '×2 effect', '×2 duration']],
	};
	const citiesGroup = {
		label: 'Strongholds and Cities',
		chip: 'Not in area',
		state: 'off',
		lines: [
			['Darkmoon Card: Heroism', '×2 proc chance'],
			["Krol'dok Resolve", 'heals 44 (flat)'],
		],
	};
	const inactiveGroups = [
		{ label: 'Beast', ...noTarget, lines: [beastSlaying, serpentbane] },
		{ label: 'Dragonkin', ...noTarget, lines: [['Draconic Infused Emblem', '+35 Spell Damage while active']] },
		{
			label: 'Undead',
			...noTarget,
			lines: [
				['Gargoyle Slashers', '+18 Attack Power', '+18 Ranged Attack Power'],
				['Enraging Light', '×3 damage'],
			],
		},
		{ label: 'Earth Elemental', ...noTarget, lines: [['Fist of Stone', '×3 restored']] },
		{ label: 'Swine', ...noTarget, lines: [['Swine Fists', 'Procs only against these']] },
		{ label: 'Troll', ...noTarget, lines: [["The Chief's Enforcer", '×2 damage', '×2 duration']] },
		{ label: 'Orc', ...noTarget, lines: [crit] },
		{ label: 'Ogre', ...noTarget, lines: [crit] },
		{ label: 'Dwarf', ...noTarget, lines: [['Hand of Justice', '×3 proc chance']] },
		{ label: 'Dinosaur', ...noTarget, lines: [["Bolt's Charged Eyeball", '×3 damage']] },
		{ label: 'Serpentine', ...noTarget, lines: [serpentbane] },
		{ label: 'Snowy', chip: 'Not in area', state: 'off', lines: [['Everlook Delivery Bot', 'Procs after half the hits']] },
		citiesGroup,
	];

	it('lists each mob type, creature family and area the sim reports a bonus against, the active ones first and the rest behind one toggle, one line per source with what it gives, then one per source of a factor with each kind it has', async () => {
		const view = renderVersus(
			{ finalStats: new Stats().toProto(), ...VERSUS_BONUSES },
			{ targets: [Target.create({ mobType: MobType.MobTypeHumanoid })], areaTypes: [AreaType.AreaTypeForestGrassland] },
		);

		await openVersusGroups(view);
		await waitFor(() => expect(versusGroups(view)).toEqual([humanoid, areaGroup]));
		openInactive(view, '13 inactive bonuses');
		await waitFor(() => expect(versusGroups(view)).toEqual([humanoid, areaGroup, ...inactiveGroups]));
	});

	it('marks each group on, partial or off by how many targets of the encounter it matches, once in its heading', async () => {
		const view = renderVersus({ finalStats: new Stats().toProto(), ...VERSUS_BONUSES }, { targets: VERSUS_TARGETS, areaTypes: [AreaType.AreaTypeSwamp] });

		await openVersusGroups(view);
		openInactive(view, '11 inactive bonuses');
		const byLabel = (label: string) => versusGroups(view).find(group => group.label === label);

		await waitFor(() =>
			expect(byLabel('Beast')).toMatchObject({
				chip: '1/2 targets',
				state: 'partial',
				lines: [beastSlaying, serpentbane],
			}),
		);
		expect(byLabel('Serpentine')).toMatchObject({ chip: '1/2 targets', state: 'partial', lines: [serpentbane] });
		expect(byLabel('Undead')).toMatchObject(noTarget);
		expect(byLabel('Forest and Grassland')).toMatchObject({ chip: 'Not in area', state: 'off' });
		await waitFor(() => expect(byLabel('Strongholds and Cities')).toMatchObject(citiesGroup));
	});

	it("shows a source line with its item's or spell's icon, a set bonus's factor by its spell, and an area's stat line with none", async () => {
		const view = renderVersus({ finalStats: new Stats().toProto(), ...VERSUS_BONUSES }, { targets: VERSUS_TARGETS, areaTypes: VERSUS_AREA_TYPES });
		await openVersusGroups(view);
		openInactive(view, '10 inactive bonuses');

		const iconOf = (label: string) => {
			const rows = view.container.querySelectorAll('[data-testid="character-stats-versus-group"] tr');
			const line = Array.from(rows).find(row => row.querySelector('.ui-character-stats-label')?.textContent === label)!;
			return line.querySelector<HTMLElement>('[data-testid="character-stats-versus-source-icon"]')?.style.backgroundImage ?? null;
		};
		await waitFor(() => {
			expect(iconOf('Beast Slaying')).toContain('spell_20557');
			expect(iconOf('The Jaw Breaker')).toContain('item_22322');
			expect(iconOf('Serpentbane Crown')).toContain('item_274609');
			expect(iconOf('Enraging Light')).toContain('spell_1293674');
			expect(iconOf("Krol'dok Resolve")).toContain('spell_1324298');
		});
		expect(iconOf('Attack Power')).toBeNull();
	});

	it('shows only the toggle while no group is active, in the singular for one', async () => {
		const view = renderVersus(
			{ finalStats: new Stats().toProto(), areaStats: VERSUS_BONUSES.areaStats },
			{ targets: VERSUS_TARGETS, areaTypes: [AreaType.AreaTypeSwamp] },
		);

		expect(await openVersusGroups(view)).toEqual([]);
		openInactive(view, '1 inactive bonus');
		expect(versusGroups(view)).toEqual([{ ...areaGroup, chip: 'Not in area', state: 'off', lines: forestStats }]);
	});

	it("lists a chosen consumable's zone stats under each zone it names, on in the encounter's zone and off in the others", async () => {
		const view = renderVersus({ finalStats: new Stats().toProto() }, { zoneId: 16597 }, VERSUS_ZONES.consumables);

		await openVersusGroups(view);
		openInactive(view, '2 inactive bonuses');
		const flask = [['Flask of Natural Aggression', '+2% Crit']];
		await waitFor(() =>
			expect(versusGroups(view)).toEqual([
				{ label: 'Hyjal Summit', chip: 'Active', state: 'on', lines: flask },
				{ label: 'Mount Hyjal', chip: 'Not set', state: 'off', lines: flask },
				{ label: 'The Barrow Deeps', chip: 'Not set', state: 'off', lines: flask },
			]),
		);
	});

	it('lists no group for an area inside a named zone, and marks that zone on while the encounter is in the area', async () => {
		const view = renderVersus({ finalStats: new Stats().toProto() }, { zoneId: 17185 }, VERSUS_ZONES.consumables);

		await openVersusGroups(view);
		await waitFor(() => expect(versusGroups(view).map(({ label, state }) => [label, state])).toEqual([['The Barrow Deeps', 'on']]));
		openInactive(view, '2 inactive bonuses');
		expect(versusGroups(view).map(({ label }) => label)).toEqual(['The Barrow Deeps', 'Mount Hyjal', 'Hyjal Summit']);
	});

	it('leaves the group out while the sim reports no bonus against any kind of target', () => {
		const view = renderVersus({ finalStats: new Stats().toProto() });

		expect(view.queryByTestId('character-stats-group-versus')).toBeNull();
	});
});
