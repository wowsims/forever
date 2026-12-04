import i18n from '@i18n/config';
import clsx from 'clsx';
import { Fragment, type ReactNode } from 'react';

import { BulkResultTieGroup } from '../BulkResults/BulkResultTieGroup';

export interface DropsSlotSectionProps<T> {
	label: string;
	/** Its items with a proven upgrade. */
	upgrades: number;
	/** Its rows, best gain first: each entry one row, or the rows of a tie group. */
	chains: readonly (readonly T[])[];
	renderRow: (row: T) => ReactNode;
}

const t = (key: string, options: { count?: number } = {}) => i18n.t(`bulk_tab.drops.results.${key}`, options);

/**
 * A slot group in the Items view by slot: a box headed by its name and count of upgrades, then its rows. A row alone draws
 * the rule to a row alone after it; the rows inside a tie group draw their own.
 */
export const DropsSlotSection = <T,>({ label, upgrades, chains, renderRow }: DropsSlotSectionProps<T>) => (
	<section className="flex flex-col gap-6 border border-border p-2" data-testid="drops-slot-section">
		<div className="flex items-baseline justify-between gap-4 border-b border-b-border pb-2">
			<h6 className="mb-0" data-testid="drops-slot-section-label">
				{label}
			</h6>
			<span
				className="text-sm text-gray-400 data-upgrade:text-success"
				data-upgrade={upgrades > 0 ? '' : undefined}
				data-testid="drops-slot-section-upgrades">
				{upgrades > 0 ? t('slot_upgrades', { count: upgrades }) : t('no_upgrade')}
			</span>
		</div>
		{chains.map((chain, index) =>
			chain.length > 1 ? (
				<BulkResultTieGroup key={index} boxed>
					{chain.map((row, rowIdx) => (
						<Fragment key={rowIdx}>{renderRow(row)}</Fragment>
					))}
				</BulkResultTieGroup>
			) : (
				<div key={index} className={clsx(chains[index + 1]?.length === 1 && 'border-b border-b-border pb-6')}>
					{renderRow(chain[0])}
				</div>
			),
		)}
	</section>
);
