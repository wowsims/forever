import i18n from '@i18n/config';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { Pill } from '@ui-kit/Pill';
import { useState } from 'react';

import { dropsNodeState, type DropsSourceNode } from '../../model/drops/sources';
import { DropsTickRow } from '../DropsTickRow';

export interface DropsSourcesViewProps {
	tree: readonly DropsSourceNode[];
	/** The ticked leaf keys, which may name nodes the tree does not list. */
	ticked: ReadonlySet<string>;
	onTick: (node: DropsSourceNode, checked: boolean) => void;
	onQuickPick: (pick: 'endgame_dungeons' | 'clear') => void;
}

const t = (key: string) => i18n.t(`bulk_tab.drops.setup.${key}`);

interface SourceRowProps extends Pick<DropsSourcesViewProps, 'ticked' | 'onTick'> {
	node: DropsSourceNode;
}

// Children mount only while the node is open, and a parent's name, badge and chevron are one button that opens it.
const SourceRow = ({ node, ticked, onTick }: SourceRowProps) => {
	const [open, setOpen] = useState(false);
	const state = dropsNodeState(node, ticked);
	const count = (
		<Pill size="xs" count className="shrink-0" testId="drops-source-count">
			{node.itemIds.length}
		</Pill>
	);

	return (
		<div>
			{node.children.length > 0 ? (
				<DropsTickRow
					label={node.label}
					state={state}
					onTick={checked => onTick(node, checked)}
					count={count}
					expanded={open}
					onClick={() => setOpen(wasOpen => !wasOpen)}
				/>
			) : (
				<div className="flex items-center gap-2 py-1 text-sm font-semibold">
					<BooleanPicker
						className="min-w-0 wrap-anywhere"
						label={node.label}
						layout="inline"
						size="xs"
						value={state === 'checked'}
						indeterminate={state === 'mixed'}
						onChange={checked => onTick(node, checked)}
					/>
					{count}
				</div>
			)}
			{open && (
				<div className="grid border-s border-border ps-2 pb-1">
					{node.children.map(child => (
						<SourceRow key={child.key} node={child} ticked={ticked} onTick={onTick} />
					))}
				</div>
			)}
		</div>
	);
};

export const DropsSourcesView = ({ tree, ticked, onTick, onQuickPick }: DropsSourcesViewProps) => (
	<div className="grid content-start gap-4" data-testid="drops-sources">
		<div className="grid gap-2">
			<div className="flex items-center gap-2">
				<h5 className="mr-auto mb-0">{t('sources_title')}</h5>
				<Button variant="link" size="sm" data-testid="drops-sources-clear" onClick={() => onQuickPick('clear')}>
					{i18n.t('common.clear')}
				</Button>
			</div>
			<div className="flex flex-wrap gap-2">
				<Button variant="field" size="sm" onClick={() => onQuickPick('endgame_dungeons')}>
					{t('quick_picks.endgame_dungeons')}
				</Button>
			</div>
		</div>
		<div className="-m-1 grid max-h-[60dvh] overflow-y-auto p-1">
			{tree.map(node => (
				<SourceRow key={node.key} node={node} ticked={ticked} onTick={onTick} />
			))}
		</div>
	</div>
);
