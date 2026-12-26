import { RaidSimRequest, RaidSimResult } from '@generated/proto/api';
import { ItemSlot, RangedWeaponType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { buildCastLogs, type CombatLog, parseAll } from '@sim/proto/combat_log';
import { fireEvent, render, screen } from '@testing-library/react';
import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import type { SimResultData } from '../../model/result_data';
import { Movement } from './Movement';

const state = vi.hoisted(() => ({ result: null as SimResultData | null }));
vi.mock('../../hooks/useSimResult', () => ({ useSimResult: () => state.result }));

// One player `p` with a cat and a ranged weapon of the given type, against Onyxia and a whelp of the plan.
const runOf = async (text: string, ranged = RangedWeaponType.RangedWeaponTypeBow): Promise<SimResultData> => {
	const logs = await parseAll(RaidSimResult.create({ logs: text.trim().replace(/^\s+/gm, '') }));
	const of = (pet: boolean) => logs.filter((log: CombatLog) => log.source && !log.source.isTarget && log.source.isPet === pet);
	const targetLogs = (index: number) => logs.filter((log: CombatLog) => log.source?.isTarget && log.source.index === index);
	return {
		result: {
			request: RaidSimRequest.create({
				requestId: 'a',
				raid: {
					parties: [
						{
							players: [
								{
									distanceFromTarget: 12,
									equipment: {
										items: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, (_, slot) => ({
											id: slot === ItemSlot.ItemSlotRanged ? 1 : 0,
										})),
									},
									database: { items: [{ id: 1, rangedWeaponType: ranged }] },
								},
							],
						},
					],
				},
				encounter: { targets: [{ name: 'Onyxia' }] },
			}),
			logs,
			firstIterationDuration: 30,
			getRaidIndexedPlayers: () => [
				{ name: 'p', index: 0, logs: of(false), castLogs: buildCastLogs(of(false)), pets: [{ name: 'Cat', logs: of(true) }] },
			],
			getTargets: () => [
				{ index: 0, name: 'Target 1', targetName: 'Onyxia', planAddName: null, logs: targetLogs(0) },
				{ index: 1, name: 'Target 2', targetName: 'Onyxian Whelp', planAddName: 'Whelps · Onyxian Whelp', logs: targetLogs(1) },
			],
		},
		filter: {},
	} as unknown as SimResultData;
};

const WEAVE = `
	[-10.00] [p (#1)] Walking from 12.00 to 25.00 yards over 2.000s
	[-8.00] [p (#1)] Stopped walking at 25.00 yards
	[0.00] [p (#1)] Walking from 25.00 to 4.00 yards over 3.000s
	[0.00] [p (#1) - Cat] Walking from 12.00 to 4.00 yards over 1.000s
	[1.00] [p (#1) - Cat] Stopped walking at 4.00 yards
	[3.00] [p (#1)] Stopped walking at 4.00 yards
`;

const slider = () => screen.getByRole('slider');
const zone = (container: HTMLElement) => container.querySelector('[data-zone]');

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});
beforeEach(() => {
	state.result = null;
});

describe('Movement', () => {
	it('starts at the prepull and reads the player out at the slider time', async () => {
		state.result = await runOf(WEAVE);
		const { container } = render(<Movement active />);

		expect(screen.getByRole('img', { name: "The player, its pets and the targets around the player's target" })).toBeTruthy();
		expect(slider().getAttribute('aria-valuetext')).toBe('-10.00 s');
		expect(screen.getByText('p: 12.00 yd')).toBeTruthy();
		expect(zone(container)?.textContent).toBe('At range');

		fireEvent.change(slider(), { target: { value: '1.5' } });
		expect(slider().getAttribute('aria-valuetext')).toBe('1.50 s');
		expect(screen.getByText('p: 14.50 yd')).toBeTruthy();

		fireEvent.change(slider(), { target: { value: '2.5' } });
		expect(zone(container)?.getAttribute('data-zone')).toBe('dead_zone');

		fireEvent.change(slider(), { target: { value: '30' } });
		expect(screen.getByText('p: 4.00 yd')).toBeTruthy();
		expect(zone(container)?.textContent).toBe('In melee range');
	});

	it('has no dead zone for a weapon that fires from anywhere', async () => {
		state.result = await runOf(WEAVE, RangedWeaponType.RangedWeaponTypeThrown);
		const { container } = render(<Movement active />);
		fireEvent.change(slider(), { target: { value: '2.5' } });
		expect(zone(container)?.getAttribute('data-zone')).toBe('ranged');
	});

	it('holds a run that lands while the tab is closed', async () => {
		state.result = await runOf(WEAVE);
		const { rerender } = render(<Movement active={false} />);
		expect(screen.queryByRole('slider')).toBeNull();
		rerender(<Movement active />);
		expect(screen.getByRole('slider')).toBeTruthy();
	});

	it("names the player's target and says when the player walks in place, with no walk to another distance", async () => {
		state.result = await runOf(`
			[1.00] [p (#1)] [Target 1] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
			[5.00] [Target 1] Downtime starts (debuffs cleared: true).
			[5.00] [Target 2] Encounter plan: spawns from wave Whelps, walking in for 2.000s.
			[6.00] [p (#1)] Walking from 12.00 to 12.00 yards over 2.000s
			[7.00] [Target 2] Encounter plan: in melee reach after walking in.
			[7.50] [p (#1)] [Target 2] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
			[8.00] [p (#1)] Stopped walking at 12.00 yards
		`);
		render(<Movement active />);

		fireEvent.change(slider(), { target: { value: '2' } });
		expect(screen.getByText('Attacking Onyxia')).toBeTruthy();
		expect(screen.queryByText('Moving')).toBeNull();

		fireEvent.change(slider(), { target: { value: '6.5' } });
		expect(screen.getByText('Attacking no target')).toBeTruthy();
		expect(screen.getByText('Moving')).toBeTruthy();
		expect(screen.getByText('p: 12.00 yd')).toBeTruthy();

		fireEvent.change(slider(), { target: { value: '7.6' } });
		expect(screen.getByText('Attacking Whelps · Onyxian Whelp')).toBeTruthy();
	});

	it('reads the distance to an enemy that walks away from a player who stands still, and says that it moves', async () => {
		state.result = await runOf(`
			[0.00] [p (#1)] Stands at (4.00, 0.00)
			[0.00] [Target 1] Stands at (0.00, 0.00)
			[1.00] [p (#1)] [Target 1] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
			[5.00] [Target 1] Walking from 4.00 to 20.00 yards over 2.000s, (0.00, 0.00) to (-16.00, 0.00)
			[7.00] [Target 1] Stands at (-16.00, 0.00)
			[8.00] [p (#1)] [Target 1] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
		`);
		const { container } = render(<Movement active />);
		fireEvent.change(slider(), { target: { value: '4' } });
		expect(screen.getByText('p: 4.00 yd')).toBeTruthy();
		expect(zone(container)?.textContent).toBe('In melee range');
		expect(screen.getByText('Attacking Onyxia')).toBeTruthy();
		fireEvent.change(slider(), { target: { value: '6' } });
		expect(screen.getByText('p: 12.00 yd')).toBeTruthy();
		expect(screen.getByText('Attacking Onyxia, moving')).toBeTruthy();
		fireEvent.change(slider(), { target: { value: '9' } });
		expect(screen.getByText('p: 20.00 yd')).toBeTruthy();
		expect(zone(container)?.textContent).toBe('At range');
		expect(screen.getByText('Attacking Onyxia')).toBeTruthy();
		expect(screen.queryByText('Moving')).toBeNull();
	});

	it('holds the last moment of the fight at its end, where every target has died', async () => {
		state.result = await runOf(`
			[5.00] [Target 2] Encounter plan: spawns from wave Whelps, walking in for 0.000s.
			[25.00] [p (#1)] [Target 2] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
			[28.00] [p (#1)] Walking from 12.00 to 12.00 yards over 2.000s
			[30.00] [Target 1] Died (kill credited: true)
			[30.00] [Target 2] Died (kill credited: true)
		`);
		render(<Movement active />);
		fireEvent.change(slider(), { target: { value: '30' } });
		expect(slider().getAttribute('aria-valuetext')).toBe('30.00 s');
		expect(screen.getByText('Attacking Whelps · Onyxian Whelp')).toBeTruthy();
		expect(screen.getByText('Moving')).toBeTruthy();
	});

	it('shows a fight whose targets come and go even when no unit walked', async () => {
		state.result = await runOf('[5.00] [Target 1] Downtime starts (debuffs cleared: true).');
		render(<Movement active />);
		expect(screen.getByRole('slider')).toBeTruthy();
	});

	it('shows no playback when no unit walked and the one target stayed up', async () => {
		state.result = await runOf('[1.00] [p (#1)] [Target 1] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)');
		render(<Movement active />);
		expect(screen.queryByRole('slider')).toBeNull();
	});
});
