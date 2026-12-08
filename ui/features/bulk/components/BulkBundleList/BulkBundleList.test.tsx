import i18n from '@i18n/config';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { BulkBundleList } from './BulkBundleList';

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

describe('BulkBundleList', () => {
	it('shows a problem under its row, unticked and untickable, and offers Fix only when fixable', async () => {
		const onEdit = vi.fn();
		const onCheckedChange = vi.fn();
		render(
			<BulkBundleList
				current={{ label: 'Current bundle', checked: true, onCheckedChange: vi.fn() }}
				rows={[
					{ key: '1', label: 'Orc Arms', checked: true, problem: { text: 'Missing: Talents "Arms 31/20"', tone: 'danger', fixable: true } },
					{
						key: '2',
						label: 'Arms Sweeping',
						checked: true,
						problem: { text: 'Not available right now: Gear set "Pre-BiS (Prot)"', tone: 'muted' },
					},
				]}
				onCheckedChange={onCheckedChange}
				onEdit={onEdit}
				onDelete={vi.fn()}
				onMove={vi.fn()}
				testIds={{ list: 'bulk-bundles', row: 'bulk-bundle', current: 'bulk-bundle-current' }}
			/>,
		);

		const box = screen.getByRole('checkbox', { name: 'Orc Arms' });
		expect(box.getAttribute('aria-disabled')).toBe('true');
		expect(box.getAttribute('aria-checked')).toBe('false');
		const description = box
			.getAttribute('aria-describedby')!
			.split(' ')
			.map(id => document.getElementById(id)!.textContent)
			.join(' ');
		expect(description).toContain('Missing: Talents "Arms 31/20"');

		await userEvent.click(box);
		expect(onCheckedChange).not.toHaveBeenCalled();

		await userEvent.click(screen.getByRole('button', { name: 'Fix Orc Arms' }));
		expect(onEdit).toHaveBeenCalledTimes(1);
		expect(onEdit).toHaveBeenCalledWith('1');
		expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit Orc Arms' }));
		expect(screen.queryByRole('button', { name: 'Fix Arms Sweeping' })).toBeNull();
	});
});
