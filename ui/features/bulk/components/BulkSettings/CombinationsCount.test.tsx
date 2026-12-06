import { cleanup, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { CombinationsCountView, type CombinationsCountViewProps } from './CombinationsCount';

const renderCount = (props: Partial<CombinationsCountViewProps> = {}) =>
	render(<CombinationsCountView pending={false} ready combinations={12} iterations={24000} iterationsLimit={50000} builds={null} {...props} />);

describe('CombinationsCountView', () => {
	it('says why the selection gives no combination, once the count is in', () => {
		renderCount({ combinations: 0, iterations: 0, error: 'no equippable pair of items available for grouped bulk slot 11' });
		expect(screen.getByTestId('bulk-combinations-error').textContent).toBe('no equippable pair of items available for grouped bulk slot 11');
		cleanup();
		renderCount({ pending: true, error: 'stale' });
		expect(screen.queryByTestId('bulk-combinations-error')).toBeNull();
	});
});
