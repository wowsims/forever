import clsx from 'clsx';
import type { Key, ReactNode } from 'react';

export interface StatTile {
	value: ReactNode;
	label: ReactNode;
	key?: Key;
}

export interface StatTilesProps {
	/** One column each, up to six, and more wrap onto a second row. */
	items: ReadonlyArray<StatTile>;
	testId?: string;
}

const COLUMN_CLASSES = ['grid-cols-1', 'grid-cols-2', 'grid-cols-3', 'grid-cols-4', 'grid-cols-5', 'grid-cols-6'];

export const StatTiles = ({ items, testId = 'stat-tiles' }: StatTilesProps) => (
	<div data-testid={testId} className={clsx('grid text-center', COLUMN_CLASSES[Math.min(items.length, COLUMN_CLASSES.length) - 1])}>
		{items.map(({ value, label, key }, index) => (
			<div key={key ?? index} className="flex flex-col p-1 not-first:border-l not-first:border-border-muted">
				<span className="text-base font-semibold tabular-nums">{value}</span>
				<span className="text-2xs tracking-wide text-muted uppercase">{label}</span>
			</div>
		))}
	</div>
);
