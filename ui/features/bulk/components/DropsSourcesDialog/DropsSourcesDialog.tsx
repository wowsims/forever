import { Checkbox } from '@base-ui/react/checkbox';
import { Tabs } from '@base-ui/react/tabs';
import i18n from '@i18n/config';
import { Box } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Dialog } from '@ui-kit/Dialog';
import { DisclosureChevron, Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';
import { TabNav } from '@ui-kit/TabNav';
import { type RefObject, useEffect, useId, useRef, useState } from 'react';

import { type DropsNodeState, dropsNodeState, dropsNodeTicks, type DropsSourceNode } from '../../model/drops/sources';

export interface DropsSourcesDialogViewProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	tree: readonly DropsSourceNode[];
	ticked: ReadonlySet<string>;
	onTick: (node: DropsSourceNode, checked: boolean) => void;
	/** The key of a category or of a node under one. The dialog opens on its tab, with its tile open, in view and focused. */
	target?: string | null;
	/** Where focus goes at the close. An empty one leaves it to the dialog. */
	finalFocus?: RefObject<HTMLElement | null>;
}

const t = (key: string, values: Record<string, unknown> = {}) => i18n.t(`bulk_tab.drops.setup.${key}`, values);

const tabId = (category: DropsSourceNode) => `drops-sources-${category.key}`;

// Only a zone can be partly ticked.
const tileMeta = (node: DropsSourceNode, state: DropsNodeState, ticked: ReadonlySet<string>) => {
	if (state === 'mixed') {
		const ticks = dropsNodeTicks(node, ticked);
		return [
			t('items_of', { ticked: ticks.items, total: node.itemIds.length }),
			t('sources_of', { ticked: ticks.leaves, total: node.leafKeys.length }),
		].join(' · ');
	}
	const zone = node.children.length > 0;
	return [t('item_count', { count: node.itemIds.length }), ...(zone ? [t('source_count', { count: node.leafKeys.length })] : [])].join(' · ');
};

interface SourceTileProps {
	node: DropsSourceNode;
	ticked: ReadonlySet<string>;
	onTick: DropsSourcesDialogViewProps['onTick'];
	/** Only the target's tile has one: it takes the box the dialog focuses. */
	focusRef: RefObject<HTMLElement | null> | null;
}

const SourceTile = ({ node, ticked, onTick, focusRef }: SourceTileProps) => {
	const zone = node.children.length > 0;
	const targeted = focusRef !== null;
	const [open, setOpen] = useState(false);
	const [wasTargeted, setWasTargeted] = useState(false);
	const frame = useRef<HTMLDivElement>(null);
	const metaId = useId();
	const state = dropsNodeState(node, ticked);
	// A tile can stay mounted from an earlier opening, so its sources fold out whenever it becomes the target.
	if (targeted !== wasTargeted) {
		setWasTargeted(targeted);
		if (targeted && zone) setOpen(true);
	}

	useEffect(() => {
		if (targeted) frame.current?.scrollIntoView({ block: 'nearest' });
	}, [targeted]);

	return (
		<Box
			ref={frame}
			border="surface-border"
			data-state={state}
			className="grid content-start gap-2 bg-surface data-[state=checked]:border-primary data-[state=checked]:bg-primary-dampened data-[state=mixed]:border-dashed data-[state=mixed]:border-primary"
			testId="drops-source-tile">
			<div className="flex items-start gap-2">
				<Checkbox.Root
					ref={focusRef}
					checked={state === 'checked'}
					indeterminate={state === 'mixed'}
					onCheckedChange={checked => onTick(node, checked)}
					aria-label={node.label}
					aria-describedby={metaId}
					className="flex min-w-0 grow cursor-pointer items-start gap-2 text-left outline-none select-none focus-visible:focus-ring">
					<span className="grid min-w-0 grow gap-1">
						<span className="truncate font-semibold">{node.label}</span>
						<span id={metaId} className="text-xs text-gray-400">
							{tileMeta(node, state, ticked)}
						</span>
					</span>
					<Checkbox.Indicator className="shrink-0 text-primary">
						<Icon name={state === 'mixed' ? 'minus' : 'check'} />
					</Checkbox.Indicator>
				</Checkbox.Root>
				{zone && (
					<Button
						iconOnly
						aria-label={t('show_sources', { name: node.label })}
						aria-expanded={open}
						className="shrink-0 text-gray-400"
						onClick={() => setOpen(wasOpen => !wasOpen)}>
						<DisclosureChevron open={open} className="size-4" />
					</Button>
				)}
			</div>
			{open && (
				<div className="-mx-2 -mb-2 flex flex-wrap gap-2 bg-background p-2">
					{node.children.map(source => {
						const pressed = ticked.has(source.key);
						return (
							<Button
								key={source.key}
								variant={pressed ? 'field' : 'outline-field'}
								size="sm"
								aria-pressed={pressed}
								className="max-w-full min-w-0"
								onClick={() => onTick(source, !pressed)}>
								<Icon name={pressed ? 'check' : 'plus'} fixedWidth className={pressed ? 'shrink-0 text-primary' : 'shrink-0 text-gray-400'} />
								<span className="truncate">{source.label}</span>
								<span className="shrink-0 text-gray-400 tabular-nums">{source.itemIds.length}</span>
							</Button>
						);
					})}
				</div>
			)}
		</Box>
	);
};

// Only the open tab mounts its tiles, since Quests and Vendors hold many zones.
export const DropsSourcesDialogView = ({ open, onOpenChange, tree, ticked, onTick, target = null, finalFocus }: DropsSourcesDialogViewProps) => {
	const [tab, setTab] = useState<string | null>(null);
	const [shownTarget, setShownTarget] = useState<string | null>(null);
	const targetBox = useRef<HTMLElement>(null);
	// A new target moves to its category's tab once, so a tab picked after it stays.
	if (target !== shownTarget) {
		setShownTarget(target);
		const category = tree.find(node => node.key === target || node.children.some(child => child.key === target));
		if (category) setTab(tabId(category));
	}
	const active = tree.find(category => tabId(category) === tab) ?? tree[0];

	return (
		<Dialog
			open={open}
			onOpenChange={onOpenChange}
			initialFocus={targetBox}
			finalFocus={finalFocus}
			size="xl"
			title={t('sources_title')}
			testId="drops-sources-dialog">
			{active === undefined ? (
				<p className="mb-0 text-gray-400">{t('sources_none')}</p>
			) : (
				<Tabs.Root className="contents" value={tabId(active)} onValueChange={next => setTab(String(next))}>
					<TabNav
						tabs={tree.map(category => {
							const reached = category.children.filter(child => dropsNodeState(child, ticked) !== 'unchecked').length;
							return {
								id: tabId(category),
								label: (
									<span className="flex items-center gap-2">
										{category.label}
										<Pill size="xs" tone={reached > 0 ? 'primary' : 'neutral'} className="tabular-nums">
											{reached} / {category.children.length}
										</Pill>
									</span>
								),
							};
						})}
					/>
					{tree.map(category => (
						<Tabs.Panel
							key={category.key}
							value={tabId(category)}
							id={tabId(category)}
							className="grid grid-cols-1 content-start items-start gap-2 pt-4 sm:grid-cols-2 lg:grid-cols-3">
							{category.children.map(child => (
								<SourceTile key={child.key} node={child} ticked={ticked} onTick={onTick} focusRef={child.key === target ? targetBox : null} />
							))}
						</Tabs.Panel>
					))}
				</Tabs.Root>
			)}
		</Dialog>
	);
};
