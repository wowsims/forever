import { PlayerStats } from '@generated/proto/api';
import { AreaStats, AreaType, Stat } from '@generated/proto/common';
import { translateAreaType } from '@i18n/localization';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { Stats } from '@sim/proto/stats';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Accordion } from '@ui-kit/Accordion';
import { beforeAll, expect, it, vi } from 'vitest';

import { VersusBonuses } from './VersusBonuses';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

it('toggles the condition of a group from its state pill, which stays in view and keeps the focus', async () => {
	const { sim, player, host } = await makeIndividualSim();
	sim.encounter.setTimeOfDay(AreaType.AreaTypeNight);
	act(() =>
		player.setCurrentStats(
			PlayerStats.create({
				areaStats: [AreaStats.create({ areaType: AreaType.AreaTypeNight, unitStats: Stats.fromMap({ [Stat.StatStamina]: 7 }).toProto() })],
			}),
		),
	);
	render(
		<SimHostProvider host={host}>
			<Accordion value={['versus']} onValueChange={() => {}}>
				<VersusBonuses />
			</Accordion>
		</SimHostProvider>,
	);
	const pill = screen.getByRole('button', { name: new RegExp(`^${translateAreaType(AreaType.AreaTypeNight)}`) });
	expect(pill.getAttribute('aria-pressed')).toBe('true');

	pill.focus();
	await userEvent.keyboard('{Enter}');
	expect(sim.encounter.getTimeOfDay()).toBe(AreaType.AreaTypeUnknown);
	expect(document.activeElement).toBe(pill);
	expect(pill.getAttribute('aria-pressed')).toBe('false');

	await userEvent.keyboard('{Enter}');
	expect(sim.encounter.getTimeOfDay()).toBe(AreaType.AreaTypeNight);
	expect(document.activeElement).toBe(pill);
});

it('moves a clicked group between the halves once the pointer leaves the table', async () => {
	const { sim, player, host } = await makeIndividualSim();
	sim.encounter.setTimeOfDay(AreaType.AreaTypeNight);
	act(() =>
		player.setCurrentStats(
			PlayerStats.create({
				areaStats: [AreaStats.create({ areaType: AreaType.AreaTypeNight, unitStats: Stats.fromMap({ [Stat.StatStamina]: 7 }).toProto() })],
			}),
		),
	);
	render(
		<SimHostProvider host={host}>
			<Accordion value={['versus']} onValueChange={() => {}}>
				<VersusBonuses />
			</Accordion>
		</SimHostProvider>,
	);
	const pill = screen.getByTestId('character-stats-versus-state');
	const inactiveHeader = () => screen.queryByRole('button', { expanded: true, name: /inactive/ });

	await userEvent.click(pill);
	expect(pill.getAttribute('aria-pressed')).toBe('false');
	expect(inactiveHeader()).toBeNull();

	await userEvent.unhover(screen.getByRole('table'));
	expect(inactiveHeader()).not.toBeNull();
	expect(pill.isConnected).toBe(true);
});
