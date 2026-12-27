import { Slider } from '@base-ui/react/slider';
import i18n from '@i18n/config';
import { clamp } from '@sim/utils/math';
import { type PointerEvent, useCallback, useMemo, useRef } from 'react';

import { type CanvasPaint, useCanvasPainter } from '../../hooks/useCanvasPainter';
import { useHeldSimResult } from '../../hooks/useHeldSimResult';
import { usePlayback } from '../../hooks/usePlayback';
import { movementOf } from '../../model/movement/from_result';
import type { MovementRun } from '../../model/movement/movement';
import { MovementControls } from '../MovementControls';
import { MovementMap } from '../MovementMap';
import { type Palette, readPalette } from '../MovementMap/paint';
import { LANE_HEIGHT_EM, paintStrip } from './paint';

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`results_tab.details.movement.${key}`, options);

// Seconds per slider step, and per step with Shift or Page Up and Down.
const SLIDER_STEP = 0.1;
const SLIDER_LARGE_STEP = 1;

interface MovementPlaybackProps {
	run: MovementRun;
	targetName: string;
	active: boolean;
}

const MovementPlayback = ({ run, targetName, active }: MovementPlaybackProps) => {
	const playback = usePlayback(run.start, run.end, active);
	const { time, setTime } = playback;

	// The strip changes only with the run. The time is a line drawn over it.
	const palette = useRef<Palette | null>(null);
	const stripPaint = useCallback<CanvasPaint>(
		(ctx, width, height) => paintStrip(ctx, width, height, (palette.current ??= readPalette(ctx.canvas)), run),
		[run],
	);
	const stripRef = useCanvasPainter(stripPaint);

	const scrub = (event: PointerEvent<HTMLCanvasElement>) => {
		const box = event.currentTarget.getBoundingClientRect();
		if (box.width === 0) return;
		const share = clamp((event.clientX - box.left) / box.width, 0, 1);
		setTime(run.start + share * (run.end - run.start));
	};

	return (
		<div className="flex flex-col gap-2">
			<p>{t('note')}</p>
			<MovementMap run={run} time={time} targetName={targetName} className="h-128" />
			<MovementControls run={run} playback={playback} />
			<Slider.Root
				value={time}
				min={run.start}
				max={run.end}
				step={SLIDER_STEP}
				largeStep={SLIDER_LARGE_STEP}
				onValueChange={value => setTime(value)}
				className="w-full">
				<Slider.Control className="flex h-6 w-full touch-none items-center select-none">
					<Slider.Track className="h-1 w-full rounded-full bg-surface-border">
						<Slider.Indicator className="rounded-full bg-primary" />
						<Slider.Thumb
							getAriaLabel={() => t('time_label')}
							getAriaValueText={() => t('time', { time: time.toFixed(2) })}
							className="size-4 rounded-full bg-foreground has-focus-visible:focus-ring"
						/>
					</Slider.Track>
				</Slider.Control>
			</Slider.Root>
			<div className="relative text-xs" style={{ height: `calc(4rem + ${run.lanes.length * LANE_HEIGHT_EM}em)` }}>
				<canvas
					ref={stripRef}
					aria-hidden
					className="absolute inset-0 size-full cursor-pointer touch-none text-xs"
					onPointerDown={event => {
						event.currentTarget.setPointerCapture(event.pointerId);
						scrub(event);
					}}
					onPointerMove={event => {
						if (event.currentTarget.hasPointerCapture(event.pointerId)) scrub(event);
					}}
				/>
				<div
					aria-hidden
					className="pointer-events-none absolute inset-y-0 w-px bg-foreground"
					style={{ left: `${((time - run.start) / (run.end - run.start)) * 100}%` }}
				/>
			</div>
		</div>
	);
};

export interface MovementViewProps {
	/** The run's movement, or null when no unit walked in it and its one target stayed up. */
	run: MovementRun | null;
	/** The name drawn under the rings when the run has no target lanes. */
	targetName: string;
	/** The movement tab is open, and playback holds while it is not. */
	active: boolean;
}

export const MovementView = ({ run, targetName, active }: MovementViewProps) =>
	run ? <MovementPlayback run={run} targetName={targetName} active={active} /> : <p className="p-6 text-center text-base">{t('no_walks')}</p>;

export interface MovementProps {
	/** The movement tab is open. A run that lands while it is closed waits for it to open. */
	active: boolean;
}

/**
 * Where the player, its pets and the targets stand over the run the timeline shows, and each target's lane, with a slider and
 * playback.
 */
export const Movement = ({ active }: MovementProps) => {
	const shown = useHeldSimResult(active);
	const movement = useMemo(() => (shown ? movementOf(shown) : null), [shown]);
	if (!shown) return null;
	// A new run starts its playback over from the prepull. Another filter on the same run keeps the time.
	return <MovementView key={shown.result.request.requestId} run={movement?.run ?? null} targetName={movement?.targetName ?? ''} active={active} />;
};
