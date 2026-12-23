import { CRIT_CAP_INFO } from '@testing/storybook/fixtures/character-stats';
import { fireEvent, render, screen } from '@testing-library/react';
import { Table } from '@ui-kit/Table';
import { describe, expect, it } from 'vitest';

import { CritCapRow } from './CritCapRow';

const TABLE = 'sidebar.character_stats.attack_table';
const CAP = 'sidebar.character_stats.crit_cap';

const renderRow = (info = CRIT_CAP_INFO, pending = false) =>
	render(
		<Table>
			<tbody>
				<CritCapRow info={info} text="Under by 8.40%" pending={pending} />
			</tbody>
		</Table>,
	);

const openRows = async (container: HTMLElement) => {
	fireEvent.mouseEnter(container.querySelector('[data-testid="stat-value-link"]')!);
	await screen.findByText(`${TABLE}.description`);
	return screen.getAllByTestId('character-stats-tooltip-row').map(row => [...row.children].map(cell => cell.textContent));
};

const warning = () => screen.queryByRole('button', { name: 'common.list_picker.warnings' });

describe('CritCapRow', () => {
	it('takes the white hit table from 100% down to the cap, then sets the crit against it', async () => {
		const { container } = renderRow();
		expect(container.querySelector('[data-testid="stat-value-link"]')!.textContent).toBe('Under by 8.40% ');

		expect(await openRows(container)).toEqual([
			[`${TABLE}.all_white_hits`, '100.00%'],
			[`${TABLE}.glancing`, '−40.00%'],
			[`${TABLE}.miss`, '−1.20%'],
			[`${TABLE}.dodge_parry`, '−2.50%'],
			[`${TABLE}.suppression`, '+4.80%'],
			[`${TABLE}.cap`, '61.10%'],
			[`${TABLE}.your_crit`, '52.70%'],
			[`${CAP}.under_by`, '8.40%'],
		]);
		expect(screen.queryByText(`${TABLE}.can_raise_by`)).not.toBeNull();
	});

	it('adds the block and proc crit rows when they take a share', async () => {
		const { container } = renderRow({ ...CRIT_CAP_INFO, block: 5, specOffset: 1.5, critCap: 54.6 });
		const rows = await openRows(container);
		expect(rows).toContainEqual([`${TABLE}.block`, '−5.00%']);
		expect(rows).toContainEqual([`${TABLE}.proc_crit`, '−1.50%']);
	});

	it('gives a share of zero no sign, and leaves out raising the cap once hit and expertise are capped', async () => {
		const { container } = renderRow({ ...CRIT_CAP_INFO, remainingHit: 0, remainingExpertise: 0, critCap: 64.8 });
		const rows = await openRows(container);
		expect(rows).toContainEqual([`${TABLE}.miss`, '0.00%']);
		expect(screen.queryByText(`${TABLE}.can_raise_by`)).toBeNull();
	});

	it('takes suppression away once a debuff on the target adds more crit than its level removes', async () => {
		const { container } = renderRow({ ...CRIT_CAP_INFO, suppression: -0.2, critCap: 56.1 });
		expect(await openRows(container)).toContainEqual([`${TABLE}.suppression`, '−0.20%']);
	});

	it('warns only over the cap, and not while the stats load', async () => {
		const over = { ...CRIT_CAP_INFO, delta: 0.8 };
		const { container, unmount } = renderRow(over);
		expect(warning()).not.toBeNull();
		expect((await openRows(container)).at(-1)).toEqual([`${CAP}.over_by`, '0.80%']);
		unmount();

		renderRow(over, true);
		expect(warning()).toBeNull();
		renderRow();
		expect(warning()).toBeNull();
	});
});
