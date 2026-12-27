import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { ButtonGroup } from '@ui-kit/ButtonGroup';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { Icon, type IconName } from '@ui-kit/Icon';
import { Menu } from '@ui-kit/Menu';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { useId } from 'react';

import type { PlanEventKind } from '../../model/lanes';
import { addLabelKey, LANE_EVENT_KINDS, PLAN_LANES } from '../../model/lanes';
import { plannerText } from '../EncounterPlanner/utils/configs';
import { formatSeconds } from '../EncounterPlanner/utils/tips';
import { PlannerAddItem } from '../PlannerAddItem';

export interface PlannerToolbarProps {
	snapSeconds: number;
	onSnapChange: (seconds: number) => void;
	onZoomIn: () => void;
	onZoomOut: () => void;
	onFit: () => void;
	/** The kinds of the targets' rows go to the first target, the others to their lane. */
	onAdd: (kind: PlanEventKind, targetIndex?: number) => void;
	onAddTarget: () => void;
	/** Whether the preview shows. */
	previewing?: boolean;
	/** Shows the Preview button, which opens and closes the preview. */
	onPreviewChange?: (previewing: boolean) => void;
}

const SNAP_STEPS: ReadonlyArray<number> = [0, 0.5, 1, 5, 10];

export const PlannerToolbar = ({
	snapSeconds,
	onSnapChange,
	onZoomIn,
	onZoomOut,
	onFit,
	onAdd,
	onAddTarget,
	previewing = false,
	onPreviewChange,
}: PlannerToolbarProps) => {
	const tooltipId = useId();
	const zoomButtons: Array<{ key: string; icon: IconName; run: () => void }> = [
		{ key: 'zoom_out', icon: 'magnifying-glass-minus', run: onZoomOut },
		{ key: 'zoom_in', icon: 'magnifying-glass-plus', run: onZoomIn },
		{ key: 'fit', icon: 'expand', run: onFit },
	];

	return (
		<div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-surface-border bg-surface/60 p-2">
			<Menu
				surface="menu"
				align="start"
				trigger={
					<>
						{plannerText('toolbar.add_event')}
						<Icon name="plus" />
					</>
				}
				triggerRender={<Button variant="primary" size="sm" />}>
				{PLAN_LANES.flatMap(lane =>
					LANE_EVENT_KINDS[lane].map(kind => (
						<PlannerAddItem
							key={`${lane}:${kind}`}
							kind={kind}
							label={i18n.t(addLabelKey(lane, kind))}
							onClick={() => onAdd(kind, lane === 'boss' ? 0 : undefined)}
						/>
					)),
				)}
				<PlannerAddItem kind="target" label={i18n.t('settings_tab.encounter.target')} onClick={onAddTarget} />
			</Menu>
			{onPreviewChange && (
				<Button
					variant={previewing ? 'primary' : 'outline-primary'}
					size="sm"
					aria-pressed={previewing}
					onClick={() => onPreviewChange(!previewing)}
					{...tooltipAnchorProps(tooltipId, plannerText('preview.tooltip'))}>
					{plannerText('preview.title')}
				</Button>
			)}
			<div className="ml-auto flex items-center gap-2">
				<ChoiceField
					id="encounter-planner-snap"
					label={plannerText('toolbar.snap')}
					layout="inline"
					size="sm"
					options={SNAP_STEPS.map(step => ({ value: step, label: step > 0 ? formatSeconds(step) : plannerText('toolbar.snap_off') }))}
					value={snapSeconds}
					onChange={onSnapChange}
				/>
				<ButtonGroup size="sm">
					{zoomButtons.map(button => {
						const label = plannerText(`toolbar.${button.key}`);
						return (
							<Button
								key={button.key}
								variant="outline-primary"
								aria-label={label}
								onClick={button.run}
								{...tooltipAnchorProps(tooltipId, label)}>
								<Icon name={button.icon} fixedWidth />
							</Button>
						);
					})}
				</ButtonGroup>
			</div>
			{/* Above, since the preview opens with its Play button right under the Preview button. */}
			<Tooltip id={tooltipId} place="top" />
		</div>
	);
};
