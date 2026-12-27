import { Input } from '@ui-kit/FormControl';
import type { AxisDragMode } from '@ui-kit/hooks/usePointerAxisDrag';
import { usePointerAxisDrag } from '@ui-kit/hooks/usePointerAxisDrag';
import { Icon } from '@ui-kit/Icon';
import { cssVars } from '@ui-kit/utils/css';
import type { KeyboardEvent as ReactKeyboardEvent, Ref } from 'react';
import { useRef, useState } from 'react';

import type { PlanEventKind } from '../../model/lanes';
import type { TimeWindow } from '../../model/time';
import { fractionToSeconds, keyStep, secondsToFraction, snap } from '../../model/time';
import { plannerText } from '../EncounterPlanner/utils/configs';
import { BAR_CLASSES, barKeyAction, barVars, editWindow, kindVars, LABEL_ROW_CLASSES, LABEL_TEXT_CLASSES, tickVars } from './utils';

export interface PlannerEventBarProps {
	/** Gives the bar its colour. */
	kind: PlanEventKind;
	name: string;
	/** The text on the bar when it is not the name. */
	label?: string;
	/** An enemy move's distance, shown whole or not at all: before the label, or after a name the player typed. */
	detail?: { text: string; first: boolean };
	/** Marks the bar for the lane's context menu, which finds the event it opened on. */
	dataKey?: string;
	/** A stretch with nothing to do, drawn fainter: a boss health segment that holds. */
	flat?: boolean;
	/** The label is a text field. */
	renaming?: boolean;
	/** A point event has `start === end`. Fractions of the fight. */
	window: TimeWindow;
	/** The lane row, counted from 0, when the bar sits in a lane's grid. */
	row: number;
	/** The start edge is fixed, as the boss health curve's implied first point is, so it gets no start handle. */
	startFixed?: boolean;
	/** The end may be dragged past the fight's end, and a move stops only the start there. */
	openEnd?: boolean;
	/** The earliest start an edit gives, as the spawn is for the move of a wave's adds. 0 is the pull. */
	earliest?: number;
	/** The width is only drawn: the bar has no edge handles, and a drag or a key moves it whole. */
	fixedWidth?: boolean;
	/** The seconds an edge drag leaves the bar at least. */
	minSeconds?: number;
	/** A pulse's tick interval in seconds, drawn as faded lines across the bar under its text. */
	tickSeconds?: number;
	/** A boss pulse's cast time in seconds: the lines start at its end. */
	castSeconds?: number;
	/** The jitter around the start and the end, as fractions of the fight. */
	jitter?: { start: number; end: number };
	baseSeconds: number;
	/** The drag and keyboard step. 0 drags freely and steps by 1 s. */
	snapSeconds: number;
	pixelsPerSecond: () => number;
	valueText: (window: TimeWindow) => string;
	/** What the event does, for the hover tooltip that `tooltipId` names. */
	tooltipText?: (window: TimeWindow) => string;
	tooltipId?: string;
	selected?: boolean;
	invalid?: boolean;
	tabIndex: 0 | -1;
	onChange: (window: TimeWindow) => void;
	onSelect: () => void;
	/** Enter, after `onSelect`. A click or a drag only selects. */
	onActivate: () => void;
	onRemove: () => void;
	/** Ctrl+D, or an Alt drag that ended: a copy of the event shifted by the fraction of the fight. */
	onDuplicate: (deltaFraction: number) => void;
	/** Double click on the label, or F2. */
	onRenameStart: () => void;
	/** Enter or blur with the text. Escape with undefined. `refocus` is for a key, which leaves focus on the field about to go. */
	onRename: (name: string | undefined, refocus: boolean) => void;
	/** Bounds an edit the way the commit will, so the bar previews what is stored: the window the edit gives, its mode and the window it started from. */
	adjust?: (next: TimeWindow, mode: AxisDragMode, from: TimeWindow) => TimeWindow;
	/** The window a drag is previewing, or null when it ends. Neighbours that follow it read this. */
	onPreview?: (window: TimeWindow | null) => void;
	onSibling: (direction: -1 | 1) => void;
	onFocus?: () => void;
	ref?: Ref<HTMLDivElement>;
}

const MIN_WIDTH_SECONDS = 1;

const EVENT_BAR_CLASSES = `${BAR_CLASSES} data-invalid:border-dashed data-invalid:not-data-selected:border-danger`;

// The jitter runs on from the bar's end and fades out, so it crosses no name.
const JitterTail = ({ seconds, at }: { seconds: number; at: 'start' | 'end' }) =>
	seconds > 0 ? (
		<span
			aria-hidden="true"
			data-at={at}
			className="pointer-events-none absolute -inset-y-px w-timeline-segment from-(--bar)/50 to-transparent data-[at=end]:left-full data-[at=end]:bg-linear-to-r data-[at=start]:right-full data-[at=start]:bg-linear-to-l"
			style={cssVars({ '--dur': String(seconds) })}
		/>
	) : null;

// Enter or leaving the field keeps the text, Escape drops it. Its keys stay off the dialog, which Escape would close.
const RenameInput = ({
	name,
	row,
	start,
	duration,
	onRename,
}: {
	name: string;
	row: number;
	start: number;
	duration: number;
	onRename: PlannerEventBarProps['onRename'];
}) => {
	const done = useRef(false);
	const finish = (value: string | undefined, refocus: boolean) => {
		if (done.current) return;
		done.current = true;
		onRename(value, refocus);
	};
	return (
		<Input
			type="text"
			autoFocus
			defaultValue={name}
			aria-label={plannerText('menu.rename_label')}
			className="absolute top-1 bottom-1 left-planner-pos z-3 col-start-1 row-(--row) w-timeline-segment min-w-32 px-1 text-xs"
			style={barVars(row, start, duration)}
			onFocus={event => event.currentTarget.select()}
			onKeyDown={event => {
				event.stopPropagation();
				if (event.key === 'Enter') finish(event.currentTarget.value, true);
				else if (event.key === 'Escape') finish(undefined, true);
			}}
			onBlur={event => finish(event.currentTarget.value, false)}
		/>
	);
};

export const PlannerEventBar = ({
	kind,
	name,
	label,
	detail,
	dataKey,
	flat = false,
	renaming = false,
	window,
	row,
	startFixed = false,
	openEnd = false,
	earliest = 0,
	fixedWidth = false,
	minSeconds = MIN_WIDTH_SECONDS,
	tickSeconds = 0,
	castSeconds = 0,
	jitter,
	baseSeconds,
	snapSeconds,
	pixelsPerSecond,
	valueText,
	tooltipText,
	tooltipId,
	selected,
	invalid,
	tabIndex,
	onChange,
	onSelect,
	onActivate,
	onRemove,
	onDuplicate,
	onRenameStart,
	onRename,
	adjust,
	onPreview,
	onSibling,
	onFocus,
	ref,
}: PlannerEventBarProps) => {
	const [preview, setPreview] = useState<TimeWindow | null>(null);
	const origin = useRef(window);
	const latest = useRef<TimeWindow | null>(null);
	const minWidth = secondsToFraction(minSeconds, baseSeconds);
	// An Alt drag leaves the event where it is and drags a copy. Escape drops the drag.
	const duplicating = useRef(false);
	const cancelled = useRef(false);

	// The window an edit gives, bounded as the commit will bound it.
	const edit = (from: TimeWindow, mode: AxisDragMode, deltaFraction: number): TimeWindow => {
		if ((startFixed && mode === 'start') || (fixedWidth && mode !== 'move')) return from;
		// A bar with `adjust` stores only an edge, so its body drags that edge and no fight edge stops the whole bar short.
		const next = editWindow(from, adjust && mode === 'move' ? 'end' : mode, deltaFraction, minWidth, openEnd, earliest);
		return adjust ? adjust(next, mode, from) : next;
	};
	const showPreview = (next: TimeWindow | null) => {
		setPreview(next);
		// Neighbours follow the stored event, which a copy being dragged leaves where it is.
		onPreview?.(duplicating.current ? null : next);
	};

	const drag = usePointerAxisDrag({
		pixelsPerSecond,
		onStart: () => {
			origin.current = window;
			cancelled.current = false;
			if (!duplicating.current) onSelect();
		},
		onDelta: (seconds, mode) => {
			if (cancelled.current) return;
			const delta = secondsToFraction(snap(seconds, snapSeconds), baseSeconds);
			// A copy moves whole, whatever the stored event does when its body moves.
			const next = duplicating.current ? editWindow(origin.current, 'move', delta, minWidth, openEnd, earliest) : edit(origin.current, mode, delta);
			latest.current = next;
			showPreview(next);
		},
		onEnd: commit => {
			const next = latest.current;
			latest.current = null;
			showPreview(null);
			const wasDuplicating = duplicating.current;
			duplicating.current = false;
			if (!commit || cancelled.current || !next) return;
			if (wasDuplicating) onDuplicate(next.start - window.start);
			else if (next.start !== window.start || next.end !== window.end) onChange(next);
		},
	});

	const onKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
		if (event.key === 'Escape' && preview) {
			event.stopPropagation();
			cancelled.current = true;
			latest.current = null;
			showPreview(null);
			return;
		}
		if (event.key === 'F2') {
			event.preventDefault();
			event.stopPropagation();
			onRenameStart();
			return;
		}
		const action = barKeyAction(event);
		if (!action) return;
		event.preventDefault();
		event.stopPropagation();
		switch (action.type) {
			case 'edit': {
				const next = edit(window, action.mode, secondsToFraction(keyStep(snapSeconds) * action.steps, baseSeconds));
				if (next.start !== window.start || next.end !== window.end) onChange(next);
				return;
			}
			case 'remove':
				onRemove();
				return;
			case 'activate':
				onSelect();
				onActivate();
				return;
			case 'duplicate':
				onDuplicate(secondsToFraction(keyStep(snapSeconds), baseSeconds));
				return;
			case 'sibling':
				onSibling(action.direction);
		}
	};

	// A copy being dragged shows beside the event, which keeps its own place.
	const copy = preview && duplicating.current ? preview : null;
	const shown = preview && !copy ? preview : window;
	const start = fractionToSeconds(shown.start, baseSeconds);
	const startJitter = fractionToSeconds(jitter?.start ?? 0, baseSeconds);
	const endJitter = fractionToSeconds(jitter?.end ?? 0, baseSeconds);
	const state = { 'data-selected': selected ? '' : undefined, 'data-invalid': invalid ? '' : undefined };
	const valueTextWithState = [valueText(shown), selected && plannerText('state_selected'), invalid && plannerText('state_invalid')]
		.filter(Boolean)
		.join(', ');

	const duration = fractionToSeconds(shown.end - shown.start, baseSeconds);
	const detailText = detail && (
		<span className={detail.first ? 'shrink-0 pl-1' : 'shrink-0 pr-1'} onDoubleClick={onRenameStart}>
			{detail.text}
		</span>
	);

	return (
		<>
			<div
				ref={ref}
				role="slider"
				tabIndex={tabIndex}
				aria-label={name}
				aria-orientation="horizontal"
				aria-valuemin={0}
				aria-valuemax={Math.round(baseSeconds)}
				aria-valuenow={Math.round(start)}
				aria-valuetext={valueTextWithState}
				data-key={dataKey}
				data-flat={flat ? '' : undefined}
				data-tooltip-id={tooltipId}
				data-tip={tooltipText?.(shown)}
				data-dragging={preview ? '' : undefined}
				{...state}
				className={`absolute left-planner-pos z-1 col-start-1 row-(--row) cursor-grab text-xs font-bold text-white outline-none select-none focus-visible:focus-ring data-dragging:z-2 data-dragging:cursor-grabbing data-flat:opacity-(--planner-hold-opacity) data-selected:z-2 ${EVENT_BAR_CLASSES}`}
				style={{ ...barVars(row, start, duration), ...kindVars(kind), ...tickVars(tickSeconds, castSeconds) }}
				onKeyDown={onKeyDown}
				onClick={onSelect}
				onFocus={onFocus}
				{...drag}
				onPointerDown={event => {
					duplicating.current = event.altKey;
					drag.onPointerDown(event);
				}}>
				<JitterTail seconds={startJitter} at="start" />
				<JitterTail seconds={endJitter} at="end" />
				{invalid && <Icon name="triangle-exclamation" className="ml-1 shrink-0" />}
				{!renaming && (
					<span className={`flex-1 ${LABEL_ROW_CLASSES}`}>
						{detail?.first && detailText}
						<span className={`${detail?.first ? 'pr-1' : 'px-1'} ${LABEL_TEXT_CLASSES}`} onDoubleClick={onRenameStart}>
							{detail?.first && ': '}
							{label ?? name}
						</span>
						{!detail?.first && detailText}
					</span>
				)}
				{/* At most a quarter of the bar each, so a short bar keeps a middle that moves it. */}
				{!startFixed && !fixedWidth && (
					<span aria-hidden="true" data-handle="start" className="absolute inset-y-0 left-0 w-1 max-w-1/4 cursor-ew-resize" />
				)}
				{!fixedWidth && <span aria-hidden="true" data-handle="end" className="absolute inset-y-0 right-0 w-1 max-w-1/4 cursor-ew-resize" />}
				{copy && (
					<span
						aria-hidden="true"
						data-copy=""
						className="pointer-events-none absolute top-0 left-timeline-pos h-full w-timeline-segment min-w-2 border border-white bg-(--bar) opacity-70"
						style={cssVars({
							'--t': String(fractionToSeconds(copy.start - window.start, baseSeconds)),
							'--dur': String(fractionToSeconds(copy.end - copy.start, baseSeconds)),
						})}
					/>
				)}
			</div>
			{/* Outside the slider, whose children are presentational: a text box assistive technology can reach. */}
			{renaming && <RenameInput name={name} row={row} start={start} duration={duration} onRename={onRename} />}
		</>
	);
};
