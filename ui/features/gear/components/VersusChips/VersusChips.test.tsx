import { PlayerStats, VersusEffect, VersusEffectKind } from '@generated/proto/api';
import {
	AreaStats,
	AreaType,
	CreatureFamily,
	MobType,
	MobTypeStats,
	PseudoStat,
	ScalingItemProperties,
	SpellSchool,
	Stat,
	Target,
} from '@generated/proto/common';
import { UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { Stats } from '@sim/proto/stats';
import { createSimStore, patchSlice, PLAYER_FIELDS, type PlayerSlice, seedKeyed, zeroVersions } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { VersusChips } from './VersusChips';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const hasHover = vi.hoisted(() => vi.fn(() => true));
vi.mock('../../../../shared/pointer', async importOriginal => ({ ...(await importOriginal<object>()), hasHover }));

const KEY = 0;

const ITEM = UIItem.create({
	id: 1,
	mobTypes: [MobType.MobTypeUndead],
	creatureFamilies: [CreatureFamily.CreatureFamilyWolf],
	areaTypes: [AreaType.AreaTypeSnowy],
	scalingOptions: {
		0: ScalingItemProperties.create({
			mobTypeStats: [MobTypeStats.create({ mobTypes: [MobType.MobTypeUndead], unitStats: Stats.fromMap({ [Stat.StatAttackPower]: 81 }).toProto() })],
			// Attack power, and crit as Legguards of Bitter Cold states it, on all three channels.
			areaStats: [
				AreaStats.create({
					areaType: AreaType.AreaTypeSnowy,
					unitStats: Stats.fromMap(
						{ [Stat.StatAttackPower]: 28 },
						{ [PseudoStat.PseudoStatMeleeCritPercent]: 1, [PseudoStat.PseudoStatRangedCritPercent]: 1, [PseudoStat.PseudoStatSpellCritPercent]: 1 },
					).toProto(),
				}),
			],
		}),
	},
});

const target = (mobType: MobType, creatureFamily = CreatureFamily.CreatureFamilyUnknown) => Target.create({ mobType, creatureFamily });

const setup = (item: UIItem, targets: Array<Target>, areaTypes: Array<AreaType> = [], versusEffects: Array<VersusEffect> = []) => {
	const store = createSimStore();
	patchSlice(store, 'encounter', { targets, areaTypes });
	seedKeyed(store, 'players', KEY, { currentStats: PlayerStats.create({ versusEffects }), v: zeroVersions(PLAYER_FIELDS) } as unknown as PlayerSlice);
	renderWithHost(<VersusChips item={item} />, { player: { storeKey: KEY, sim: { store } }, sim: { store } });
	return {
		setSeason: (season: AreaType) => act(() => patchSlice(store, 'encounter', { season })),
		setEncounter: (nextTargets: Array<Target>, nextAreaTypes: Array<AreaType>) =>
			act(() => patchSlice(store, 'encounter', { targets: nextTargets, areaTypes: nextAreaTypes })),
	};
};

const chips = () =>
	screen.queryAllByTestId('gear-versus-chip').map(chip => ({
		text: chip.textContent,
		state: chip.dataset.state,
		description: document.getElementById(chip.getAttribute('aria-describedby')!)!.textContent!.replace(/\. Click to .*$/, ''),
	}));

// The test setup loads no locale, so the English strings are added to show the names and reasons the chips read.
describe('VersusChips', () => {
	beforeAll(() => {
		serveDatabase();
		i18n.addResourceBundle('en', 'translation', english, true, true);
	});
	afterAll(() => {
		i18n.removeResourceBundle('en', 'translation');
	});

	it('marks each mob type, family and area the item names as on, partial or off, with its value and why', () => {
		setup(ITEM, [target(MobType.MobTypeUndead), target(MobType.MobTypeMechanical)]);

		expect(chips()).toEqual([
			{ text: 'Undead 1/2', state: 'partial', description: '+81 Attack Power. Active on 1 of 2 targets' },
			{ text: 'Wolf', state: 'off', description: 'Inactive: targets are Undead (Target 1), Mechanical (Target 2)' },
			{ text: 'Snowy', state: 'off', description: '+28 Attack Power. +1% Crit. Inactive: the encounter is not in a Snowy area' },
		]);
	});

	it('follows the encounter as its targets and areas change', () => {
		const { setEncounter } = setup(ITEM, [target(MobType.MobTypeBeast)]);
		expect(chips().map(({ state, description }) => [state, description])).toEqual([
			['off', '+81 Attack Power. Inactive: target is Beast'],
			['off', 'Inactive: target is Beast'],
			['off', '+28 Attack Power. +1% Crit. Inactive: the encounter is not in a Snowy area'],
		]);

		setEncounter([target(MobType.MobTypeUndead), target(MobType.MobTypeUndead)], [AreaType.AreaTypeSnowy]);
		expect(chips().map(({ state, description }) => [state, description])).toEqual([
			['on', '+81 Attack Power. Active on all targets (2)'],
			['off', 'Inactive: targets are Undead (Target 1), Undead (Target 2)'],
			['on', '+28 Attack Power. +1% Crit. Active: the encounter is in a Snowy area'],
		]);

		setEncounter([], []);
		expect(chips()[0].description).toBe('+81 Attack Power. Inactive: the encounter has no targets');
	});

	it("shows the sim's factor for the worn item in the tooltip, and no other item's", async () => {
		const effect = (itemId: number, multiplier: number) =>
			VersusEffect.create({ itemId, creatureFamilies: [CreatureFamily.CreatureFamilyWolf], multiplier, kind: VersusEffectKind.VersusEffectKindDamage });
		setup(ITEM, [target(MobType.MobTypeBeast, CreatureFamily.CreatureFamilyWolf)], [], [effect(1, 1.5), effect(2, 3)]);

		const wolf = screen.getAllByTestId('gear-versus-chip')[1];
		expect(wolf.dataset.state).toBe('on');
		fireEvent.mouseEnter(wolf);
		expect((await screen.findByRole('tooltip')).textContent).toBe('Against Wolf×1.5 damageActive: target is WolfClick to clear Wolf');
	});

	it("shows the worn item's area factor on its area chip, after the area's stats", async () => {
		setup(
			ITEM,
			[],
			[AreaType.AreaTypeSnowy],
			[
				VersusEffect.create({ itemId: 1, areaTypes: [AreaType.AreaTypeSnowy], multiplier: 2, kind: VersusEffectKind.VersusEffectKindHitsNeeded }),
				VersusEffect.create({ itemId: 2, areaTypes: [AreaType.AreaTypeSnowy], multiplier: 3, kind: VersusEffectKind.VersusEffectKindEffect }),
			],
		);

		fireEvent.mouseEnter(screen.getAllByTestId('gear-versus-chip')[2]);
		expect((await screen.findByRole('tooltip')).textContent).toBe(
			'In Snowy+28 Attack Power+1% CritProcs after half the hitsActive: the encounter is in a Snowy areaClick to clear Snowy',
		);
	});

	it('reads the season off the encounter setting and shows the damage the item deals in it', async () => {
		const season = (areaType: AreaType, min: number, max: number, school: SpellSchool) =>
			VersusEffect.create({ itemId: 1, areaTypes: [areaType], kind: VersusEffectKind.VersusEffectKindSchoolDamage, schoolDamage: { min, max, school } });
		const item = UIItem.create({ id: 1, areaTypes: [AreaType.AreaTypeSummer, AreaType.AreaTypeWinter] });
		const { setSeason } = setup(
			item,
			[],
			[],
			[season(AreaType.AreaTypeSummer, 1, 113, SpellSchool.SpellSchoolFire), season(AreaType.AreaTypeWinter, 57, 57, SpellSchool.SpellSchoolShadow)],
		);
		setSeason(AreaType.AreaTypeSummer);

		expect(chips().map(({ state, description }) => [state, description])).toEqual([
			['on', '1–113 Fire damage. Active: Summer is set for the encounter'],
			['off', '57 Shadow damage. Inactive: Winter is not set for the encounter'],
		]);
		fireEvent.mouseEnter(screen.getAllByTestId('gear-versus-chip')[0]);
		expect((await screen.findByRole('tooltip')).textContent).toBe('Summer1–113 Fire damageActive: Summer is set for the encounterClick to clear Summer');
	});

	it('sets what it names for the whole encounter on a click, and clears it on the next', async () => {
		const { sim, host } = await makeIndividualSim();
		sim.encounter.setTargets([target(MobType.MobTypeUndead), target(MobType.MobTypeMechanical)]);
		render(
			<SimHostProvider host={host}>
				<VersusChips item={ITEM} />
			</SimHostProvider>,
		);
		const undead = () => screen.getAllByTestId('gear-versus-chip')[0];
		const pressed = () => [undead().textContent, undead().getAttribute('aria-pressed')];
		expect(pressed()).toEqual(['Undead 1/2', 'mixed']);

		await userEvent.click(undead());
		expect(pressed()).toEqual(['Undead', 'true']);
		expect(sim.encounter.getTargets().map(({ mobType }) => mobType)).toEqual([MobType.MobTypeUndead, MobType.MobTypeUndead]);

		await userEvent.click(undead());
		expect(pressed()).toEqual(['Undead', 'false']);
		expect(sim.encounter.getTargets().map(({ mobType }) => mobType)).toEqual([MobType.MobTypeUnknown, MobType.MobTypeUnknown]);
	});

	it('keeps the tooltip open on a click, with the new state', async () => {
		const { sim, host } = await makeIndividualSim();
		sim.encounter.setTargets([target(MobType.MobTypeMechanical)]);
		render(
			<SimHostProvider host={host}>
				<VersusChips item={ITEM} />
			</SimHostProvider>,
		);
		const undead = screen.getAllByTestId('gear-versus-chip')[0];
		await userEvent.hover(undead);
		await waitFor(() => expect(screen.getByRole('tooltip').className).toContain('__show'));

		await userEvent.click(undead);
		// Longer than a closing tooltip takes to start fading.
		await act(() => new Promise(resolve => setTimeout(resolve, 100)));
		const tooltip = screen.getByRole('tooltip');
		expect(tooltip.textContent).toContain('Click to clear Undead');
		expect(tooltip.className).toContain('__show');
	});

	it('opens the tooltip on the first tap and toggles on the second where nothing hovers', async () => {
		hasHover.mockReturnValue(false);
		const { sim, host } = await makeIndividualSim();
		sim.encounter.setTargets([target(MobType.MobTypeMechanical)]);
		render(
			<SimHostProvider host={host}>
				<VersusChips item={ITEM} />
			</SimHostProvider>,
		);
		const undead = screen.getAllByTestId('gear-versus-chip')[0];

		fireEvent.click(undead);
		await waitFor(() => expect(screen.getByRole('tooltip').textContent).toContain('Click to set every target to Undead'));
		expect(sim.encounter.getTargets()[0].mobType).toBe(MobType.MobTypeMechanical);

		await waitFor(() => {
			fireEvent.click(undead);
			expect(sim.encounter.getTargets()[0].mobType).toBe(MobType.MobTypeUndead);
		});
		hasHover.mockReturnValue(true);
	});

	it('shows nothing for an item that names no kind of target or area', () => {
		setup(UIItem.create({ id: 1 }), [target(MobType.MobTypeUndead)], [AreaType.AreaTypeSnowy]);

		expect(chips()).toEqual([]);
	});
});
