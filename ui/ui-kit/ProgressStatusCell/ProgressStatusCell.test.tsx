import i18n from '@i18n/config';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ProgressStatusCell, type ProgressStatusCellProps } from './ProgressStatusCell';

const mount = (props: Pick<ProgressStatusCellProps, 'state' | 'progress'> & Partial<ProgressStatusCellProps>) =>
	render(
		<table>
			<tbody>
				<tr>
					<ProgressStatusCell label="Hit progress" doneTestId="done" spinnerTestId="spinner" lineTestId="line" {...props} />
				</tr>
			</tbody>
		</table>,
	);

const line = () => screen.getByTestId('line').querySelector('[role="progressbar"]')!;

describe('ProgressStatusCell', () => {
	it.each([
		['done', 'done', i18n.t('common.progress.done')],
		['running', 'spinner', i18n.t('common.progress.running')],
	] as const)('marks a %s row and names the mark', (state, testId, name) => {
		mount({ state, progress: 0.5 });
		expect(screen.getByTestId(testId)).toBeTruthy();
		expect(screen.getByRole('img', { name })).toBeTruthy();
	});

	it('reads out a pending row in place of a mark', () => {
		mount({ state: 'pending', progress: 0, pendingLabel: 'Pending' });
		expect(screen.queryByRole('img')).toBeNull();
		expect(screen.getByText('Pending')).toBeTruthy();
	});

	it('shows the progress it is given as a named line, whatever the state', () => {
		mount({ state: 'done', progress: 0.25 });
		expect(line().getAttribute('aria-valuenow')).toBe('0.25');
		expect(line().getAttribute('aria-label')).toBe('Hit progress');
	});
});
