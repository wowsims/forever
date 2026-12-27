import { MovementControls } from '@features/results/components/MovementControls';
import { MovementMap } from '@features/results/components/MovementMap';
import { usePlayback } from '@features/results/hooks/usePlayback';
import type { MovementRun } from '@features/results/model/movement/movement';
import i18n from '@i18n/config';
import { cssVars } from '@ui-kit/utils/css';
import type { KeyboardEvent, PointerEvent } from 'react';
import { createPortal } from 'react-dom';

import type { PlanPreview } from '../../hooks/usePlanPreview';
import { plannerText } from '../EncounterPlanner/utils/configs';

export interface PlannerPreviewProps {
	preview: PlanPreview;
	/** The timeline's ruler and its track, which moves as the timeline scrolls. The marker's handle goes there. */
	ruler: HTMLElement | null;
	rulerTrack: HTMLElement | null;
	/** The timeline's rows, label column included. The marker's line runs through them. */
	rows: HTMLElement | null;
	pixelsPerSecond: () => number;
	/** The wave selected on the timeline, whose adds the map outlines. */
	selectedWave?: number;
}

// Seconds the marker moves per arrow key, and per Page Up and Down.
const STEP = 1;
const LARGE_STEP = 10;

const KEY_STEPS: Partial<Record<string, number>> = { ArrowLeft: -STEP, ArrowRight: STEP, PageDown: -LARGE_STEP, PageUp: LARGE_STEP };

const Fight = ({
	run,
	targetName,
	ruler,
	rulerTrack,
	rows,
	pixelsPerSecond,
	selectedWave,
}: { run: MovementRun; targetName: string } & Omit<PlannerPreviewProps, 'preview'>) => {
	const playback = usePlayback(0, run.end, true);
	const { time, setTime } = playback;
	const at = cssVars({ '--t': String(time) });

	const scrub = (event: PointerEvent) => {
		if (rulerTrack) setTime((event.clientX - rulerTrack.getBoundingClientRect().left) / pixelsPerSecond());
	};
	const step = (event: KeyboardEvent) => {
		const seconds = KEY_STEPS[event.key];
		if (seconds === undefined && event.key !== 'Home' && event.key !== 'End') return;
		event.preventDefault();
		setTime(seconds === undefined ? (event.key === 'Home' ? 0 : run.end) : time + seconds);
	};

	return (
		<>
			<div className="flex flex-1 max-md:flex-col">
				<div className="w-(--label-w) shrink-0 border-surface-border p-2 max-md:w-full max-md:border-b md:border-r">
					<MovementControls run={run} playback={playback} stacked />
				</div>
				<MovementMap run={run} time={time} targetName={targetName} selectedWave={selectedWave} className="min-h-60 min-w-0 flex-1" />
			</div>
			{ruler &&
				createPortal(
					<div
						className="absolute inset-0 cursor-ew-resize touch-none"
						data-testid="encounter-planner-scrub"
						onPointerDown={event => {
							event.currentTarget.setPointerCapture(event.pointerId);
							scrub(event);
						}}
						onPointerMove={event => {
							if (event.currentTarget.hasPointerCapture(event.pointerId)) scrub(event);
						}}
					/>,
					ruler,
				)}
			{rulerTrack &&
				createPortal(
					<div
						role="slider"
						tabIndex={0}
						aria-label={plannerText('preview.time')}
						aria-valuemin={0}
						aria-valuemax={run.end}
						aria-valuenow={time}
						aria-valuetext={i18n.t('results_tab.details.movement.time', { time: time.toFixed(2) })}
						className="pointer-events-none absolute bottom-0 left-timeline-pos z-1 size-4 -translate-x-1/2 rounded-full bg-foreground focus-visible:focus-ring"
						style={at}
						onKeyDown={step}
					/>,
					rulerTrack,
				)}
			{rows &&
				createPortal(
					<div aria-hidden className="pointer-events-none absolute inset-y-0 left-planner-pos z-2 ml-(--label-w) w-px bg-foreground" style={at} />,
					rows,
				)}
		</>
	);
};

/** One fight with the plan on the map of the results' Movement view, with a marker on the timeline that sets its time. */
export const PlannerPreview = ({ preview: { movement, error }, ...timeline }: PlannerPreviewProps) => (
	<section aria-label={plannerText('preview.title')} className="flex shrink-0 grow flex-col border-b border-surface-border">
		{error && (
			<p role="alert" className="border-b border-surface-border p-2">
				{plannerText('preview.error', { error })}
			</p>
		)}
		{movement?.run ? (
			<Fight run={movement.run} targetName={movement.targetName} {...timeline} />
		) : (
			!error && <p className="m-auto p-6 text-center text-base">{plannerText(movement ? 'preview.no_walks' : 'preview.running')}</p>
		)}
	</section>
);
