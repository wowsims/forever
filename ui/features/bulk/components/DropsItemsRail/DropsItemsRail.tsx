import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import clsx from 'clsx';
import { Fragment, type ReactNode, useEffect, useRef } from 'react';

import { dropsPickableIds, dropsTickCount } from '../../model/drops/items';
import type { DropsGrouping, DropsRailGroup, DropsRailParent } from '../../model/drops/rail';
import type { DropsItemRowProps } from '../DropsItemRow';
import { DropsTickRow } from '../DropsTickRow';

export interface DropsItemsRailProps {
	grouping: DropsGrouping;
	/** All first, then one group per slot or source. */
	groups: readonly DropsRailGroup[];
	/** By source, the tree nodes that hold sources, each with its sources. */
	parents: readonly DropsRailParent[];
	picked: DropsRailGroup;
	/** The parents open to their sources from md up. */
	opened: ReadonlySet<string>;
	onPick: (key: string) => void;
	onToggleParent: (key: string) => void;
	/** Called with a row's non-worn ids, the hidden ones included, from its box. */
	onIncludedChange: DropsItemRowProps['onIncludedChange'];
	medium: boolean;
}

const t = (key: string, values: Record<string, unknown> = {}) => i18n.t(`bulk_tab.drops.setup.${key}`, values);

const RAIL_NAV = clsx(
	'shrink-0 border-border max-md:-mx-(--modal-padding) max-md:flex max-md:scrollbar-none max-md:overflow-x-auto max-md:border-b max-md:px-(--modal-padding) md:w-72 md:overflow-y-auto md:border-e',
);
const RAIL_ENTRY = clsx(
	'flex shrink-0 cursor-pointer items-center border-b-2 border-transparent p-2 leading-normal text-link transition-colors duration-150 ease-in-out select-none hover:text-link-hover focus-visible:focus-ring-inset data-active:border-primary data-active:text-white',
);

interface RailNavProps {
	label: string;
	children: ReactNode;
}

// The rail scrolls, sideways below md, so the entry the dialog opens on can sit outside it. The rail mounts with the
// dialog's popup, later than the dialog itself, so the scroll is its own.
const RailNav = ({ label, children }: RailNavProps) => {
	const ref = useRef<HTMLElement>(null);
	useEffect(() => {
		ref.current?.querySelector('[data-active]')?.scrollIntoView({ block: 'nearest' });
	}, []);
	return (
		<nav ref={ref} aria-label={label} className={RAIL_NAV} data-testid="drops-items-rail">
			{children}
		</nav>
	);
};

interface RailEntryProps {
	group: DropsRailGroup;
	title?: string;
	active: boolean;
	onClick: () => void;
	/** The smaller entry of the row of the picked parent's sources. */
	compact?: boolean;
}

// A tab of the rail below md, its counts raised beside the name.
const RailEntry = ({ group, title = group.title, active, onClick, compact }: RailEntryProps) => {
	const { ticked, total } = dropsTickCount(group.items);
	return (
		<Button
			variant="unstyled"
			aria-current={active ? 'true' : undefined}
			data-active={active ? '' : undefined}
			className={clsx(RAIL_ENTRY, compact ? 'text-xs font-normal' : 'text-sm font-bold')}
			onClick={onClick}>
			<span className="min-w-0 grow truncate">{title}</span>
			<span className="-mt-px shrink-0 self-start ps-px text-xs leading-none font-normal tabular-nums">
				{ticked}/{total}
			</span>
		</Button>
	);
};

// From md up every row has a box that ticks its non-worn items, the ones the filters hide included, and by source a
// parent's row only opens it. Below md the rail is a row of chips with no boxes, by source one per parent, and a second
// row under it holds the picked parent's sources.
export const DropsItemsRail = ({ grouping, groups, parents, picked, opened, onPick, onToggleParent, onIncludedChange, medium }: DropsItemsRailProps) => {
	const [all] = groups;
	const pickedParent = grouping === 'source' ? parents.find(parent => parent.group.key === (picked.parent ?? picked.key)) : undefined;

	const tickRow = (group: DropsRailGroup, onClick: () => void, expanded?: boolean) => (
		<DropsTickRow
			key={group.key}
			label={group.title}
			{...dropsTickCount(group.items)}
			onTick={checked => onIncludedChange(dropsPickableIds(group.items), checked)}
			expanded={expanded}
			active={group.key === picked.key}
			onClick={onClick}
		/>
	);
	const pickRow = (group: DropsRailGroup) => tickRow(group, () => onPick(group.key));
	const parentRows = (parent: DropsRailParent) => {
		const expanded = opened.has(parent.group.key);
		return (
			<Fragment key={parent.group.key}>
				{tickRow(parent.group, () => onToggleParent(parent.group.key), expanded)}
				{expanded && <div className="ms-2 grid border-s border-border pb-1">{parent.leaves.map(pickRow)}</div>}
			</Fragment>
		);
	};
	const rows = grouping === 'slot' ? groups.map(pickRow) : [pickRow(all), ...parents.map(parentRows)];

	const entry = (group: DropsRailGroup, extra?: Partial<RailEntryProps>) => (
		<RailEntry key={group.key} group={group} active={group.key === picked.key} onClick={() => onPick(group.key)} {...extra} />
	);
	const chips = (grouping === 'slot' ? groups : [all, ...parents.map(parent => parent.group)]).map(group => entry(group));

	return (
		<>
			<RailNav label={t(grouping === 'slot' ? 'by_slot' : 'by_source')}>{medium ? rows : chips}</RailNav>
			{!medium && pickedParent && (
				<nav aria-label={pickedParent.group.title} className={clsx(RAIL_NAV, 'max-md:-mt-2')} data-testid="drops-items-subrail">
					{entry(pickedParent.group, { title: t('all_of', { name: pickedParent.group.title }), compact: true })}
					{pickedParent.leaves.map(leaf => entry(leaf, { compact: true }))}
				</nav>
			)}
		</>
	);
};
