import i18n from '@i18n/config';
import clsx from 'clsx';
import type { ReactNode } from 'react';

export interface BulkResultTieGroupProps {
	/** The result rows that cannot be told apart from the first of them. */
	children: ReactNode;
	/** Among boxed rows that space themselves, as in the Drops Items view: no margin, and the same width as the row boxes. */
	boxed?: boolean;
}

/* From `lg` the box reaches into the page gutter by its own padding (8px), so the rows inside keep the list's content width and line up with the rows outside. Below `lg` the gutter is 8px, too narrow, so the box stays inside and indents its rows. */
export const BulkResultTieGroup = ({ children, boxed = false }: BulkResultTieGroupProps) => (
	<div
		className={clsx(
			'relative flex flex-col px-4 py-2 ring-1 ring-border before:absolute before:inset-y-0 before:left-0 before:border-l-2 before:border-warning',
			!boxed && 'mb-6 lg:-mx-4',
		)}
		data-testid="bulk-results-tie-group">
		<span className="mb-6 text-sm text-muted">{i18n.t('bulk_tab.results.tied_group')}</span>
		{children}
	</div>
);
