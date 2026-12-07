import type { UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { formatToNumber } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { useId } from 'react';

import type { DropsCombinedView } from '../../model/drops/results';
import type { DropsSourceLabel } from '../../model/drops/sources';
import { formatBulkDps, formatBulkPct } from '../../model/results/format';
import { DropsItemIcon } from '../DropsItemIcon';

export interface DropsBossCardViewProps {
	/** Null hides it. */
	rank: number | null;
	label: DropsSourceLabel;
	/** Every item the source dropped, best first, then the worn ones. */
	strip: ReadonlyArray<{
		itemId: number;
		/** Undefined when the database does not hold the item. */
		item: UIItem | undefined;
		name: string;
		gainPct: number | null /* null: worn */;
		upgrade: boolean;
		/** Equips the item's best row. It is absent on a worn item. */
		onEquip?: () => void;
	}>;
	/** Null on a card with no upgrade. */
	best: { dps: number; pct: number } | null;
	/** The source's upgrades simmed together as one set, or absent when the run simmed none for it. */
	combined?: DropsCombinedView | null;
	selected: boolean;
	onSelect: () => void;
}

const t = (key: string, options: { count?: number; name?: string; items?: string; included?: number; total?: number } = {}) =>
	i18n.t(`bulk_tab.drops.results.${key}`, options);

// "N of M are upgrades": N counts the strip's upgrades, M its items, worn ones included.
// The card selects through a button laid under its content, so each icon's [+] equip button can sit on top of it. The [+]
// always shows, as a touch screen has no hover. Under the pointer or the keyboard focus it widens to a bar that reads "Equip".
export const DropsBossCardView = ({ rank, label, strip, best, combined, selected, onSelect }: DropsBossCardViewProps) => {
	const tooltipId = useId();
	const combinedTooltipId = useId();
	const upgrades = strip.filter(entry => entry.upgrade).length;
	return (
		<div
			className={clsx(
				'relative flex flex-col gap-2 border border-border p-2 text-left text-foreground',
				'hover:border-primary has-focus-visible:border-primary data-selected:border-primary data-[upgrade=none]:opacity-60',
			)}
			data-testid="drops-boss-card"
			data-upgrade={best === null ? 'none' : undefined}
			data-selected={selected ? '' : undefined}>
			<Button
				variant="unstyled"
				className="absolute inset-0 focus-visible:focus-ring"
				aria-pressed={selected}
				aria-label={label.label}
				data-testid="drops-boss-select"
				onClick={onSelect}
			/>
			<span className="flex items-baseline gap-2">
				{rank !== null && (
					<span className="text-sm text-gray-400" data-testid="drops-boss-rank">
						{rank}
					</span>
				)}
				<span className="min-w-0 truncate font-bold" data-testid="drops-boss-label">
					{label.label}
				</span>
			</span>
			<span className="truncate text-xs text-gray-400">{label.detail}</span>
			<span className="flex flex-wrap gap-2" data-testid="drops-boss-strip">
				{strip.map(entry => (
					<span
						key={entry.itemId}
						className="group/tile pointer-events-none relative flex min-w-14 flex-col items-center gap-1 text-xs"
						data-testid="drops-boss-strip-item"
						data-worn={entry.gainPct === null ? '' : undefined}
						data-upgrade={entry.upgrade ? '' : undefined}>
						<DropsItemIcon
							id={entry.itemId}
							item={entry.item}
							name={entry.name}
							size="md"
							className={clsx('pointer-events-auto', entry.gainPct === null && 'opacity-50', entry.upgrade && 'ring-1 ring-success')}
							testId="drops-boss-strip-icon">
							{entry.onEquip && (
								<Button
									variant="unstyled"
									className={clsx(
										'group/equip pointer-events-auto absolute right-0 bottom-0 flex h-6 min-w-6 items-center justify-center bg-black/75 text-2xs text-white',
										'group-hover/tile:left-0 hover:text-primary focus-visible:left-0 focus-visible:focus-ring',
									)}
									aria-label={t('equip_item', { name: entry.name })}
									{...tooltipAnchorProps(tooltipId, t('equip_item', { name: entry.name }))}
									data-testid="drops-boss-equip"
									onClick={entry.onEquip}>
									<Icon name="plus" className="group-hover/tile:hidden group-focus-visible/equip:hidden" />
									<span className="hidden group-hover/tile:inline group-focus-visible/equip:inline" aria-hidden>
										{i18n.t('bulk_tab.results.equip_button')}
									</span>
								</Button>
							)}
						</DropsItemIcon>
						<span className={clsx('whitespace-nowrap tabular-nums', entry.upgrade ? 'text-success' : 'text-gray-400')}>
							{entry.gainPct === null ? i18n.t('bulk_tab.drops.worn') : formatBulkPct(entry.gainPct)}
						</span>
					</span>
				))}
			</span>
			<span className="mt-auto flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 text-sm">
				{best ? (
					<span>
						{t('best')} <span className="font-bold text-success">{formatBulkPct(best.pct)}</span>{' '}
						<span className="text-xs text-gray-400">{formatBulkDps(best.dps)}</span>
					</span>
				) : (
					<span className="text-gray-400">{t('no_upgrade')}</span>
				)}
				<span className="text-xs text-gray-400" data-testid="drops-boss-upgrades">
					{t('card_upgrades', { count: upgrades, total: strip.length })}
				</span>
			</span>
			{combined && (
				<span className="flex flex-wrap items-center gap-x-2 text-sm" data-testid="drops-boss-combined">
					<span>
						{t('combined_gain')}{' '}
						<span className={clsx('font-bold', combined.proven ? 'text-success' : 'text-gray-400')}>{formatBulkPct(combined.pct)}</span>{' '}
						{combined.marginPct > 0 && (
							<>
								<span className="text-xs text-gray-400" data-testid="drops-boss-combined-margin">
									±{formatToNumber(combined.marginPct, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
								</span>{' '}
							</>
						)}
						<span className="text-xs text-gray-400">{formatBulkDps(combined.dps)}</span>
					</span>
					{combined.leftOut.length > 0 && (
						<span className="text-xs text-gray-400" data-testid="drops-boss-combined-partial">
							{t('combined_partial', { included: combined.items.length, total: combined.items.length + combined.leftOut.length })}
						</span>
					)}
					{/* Positioned, so it sits over the card's select button. */}
					<Button
						variant="unstyled"
						className="relative flex items-center text-gray-400 hover:text-primary focus-visible:focus-ring"
						aria-label={t('combined_help')}
						data-testid="drops-boss-combined-help"
						{...tooltipAnchorProps(combinedTooltipId)}>
						<Icon name="circle-info" />
					</Button>
					<Tooltip
						id={combinedTooltipId}
						content={
							<span className="grid max-w-xs gap-1" data-testid="drops-boss-combined-tooltip">
								<span>{t('combined_tooltip')}</span>
								{!combined.proven && <span>{t('combined_unproven')}</span>}
								<span>{t('combined_items', { items: combined.items.join(', ') })}</span>
								{combined.leftOut.length > 0 && <span>{t('combined_left_out', { items: combined.leftOut.join(', ') })}</span>}
							</span>
						}
					/>
				</span>
			)}
			<Tooltip id={tooltipId} />
		</div>
	);
};
