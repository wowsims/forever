import { Slider } from '@base-ui/react/slider';
import { requestPlayer } from '@features/apl/model/apl_entry';
import { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { MAX_MELEE_RANGE, MIN_RANGE_WEAPON_TYPES, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';
import { formatToNumber } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import { type PointerEvent, useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { type CanvasPaint, useCanvasPainter } from '../../hooks/useCanvasPainter';
import { useHeldSimResult } from '../../hooks/useHeldSimResult';
import {
	boundsOf,
	buildMovementRun,
	castsGoneOff,
	castsUnderWay,
	fieldAt,
	laneSpanAt,
	momentAt,
	type MovementRun,
	playerTargetAt,
	rangeZone,
	targetLaneAt,
	walkingAt,
	yardsAt,
} from '../../model/movement/movement';
import type { SimResultData } from '../../model/result_data';
import { LANE_HEIGHT_EM, paintField, paintStrip, type Palette, readPalette } from './paint';

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`results_tab.details.movement.${key}`, options);

const SPEEDS = ['0.5', '1', '2', '4'] as const;
type Speed = (typeof SPEEDS)[number];

// Seconds per slider step, and per step with Shift or Page Up and Down.
const SLIDER_STEP = 0.1;
const SLIDER_LARGE_STEP = 1;

// Seconds a cast's icon stays beside the player after it went off, fading out, and the most icons shown at once.
const ICON_FADE = 1.5;
const MAX_ICONS = 6;

interface MovementPlaybackProps {
	run: MovementRun;
	targetName: string;
	active: boolean;
}

const MovementPlayback = ({ run, targetName, active }: MovementPlaybackProps) => {
	const [time, setTime] = useState(run.start);
	const [playing, setPlaying] = useState(false);
	const [speed, setSpeed] = useState<Speed>('1');

	// Plays on while the tab is open. A closed tab holds the time where it was.
	useEffect(() => {
		if (!playing || !active) return;
		let last: number | null = null;
		let frame = requestAnimationFrame(function step(now: number) {
			if (last !== null) {
				const elapsed = ((now - last) / 1000) * Number(speed);
				setTime(current => Math.min(run.end, current + elapsed));
			}
			last = now;
			frame = requestAnimationFrame(step);
		});
		return () => cancelAnimationFrame(frame);
	}, [playing, active, speed, run.end]);

	useEffect(() => {
		if (playing && time >= run.end) setPlaying(false);
	}, [playing, time, run.end]);

	const togglePlaying = () => {
		if (playing) {
			setPlaying(false);
			return;
		}
		if (time >= run.end) setTime(run.start);
		setPlaying(true);
	};

	const player = run.tracks[0];
	const moment = momentAt(run, time);
	const moving = walkingAt(run, moment);
	const target = targetLaneAt(run, moment);
	const yards = useMemo(() => yardsAt(run, moment, target), [run, moment, target]);
	const zone = rangeZone(yards[0], run.deadZone);
	const targetFaded = target !== undefined && laneSpanAt(target, moment)?.state !== 'up';
	const bounds = useMemo(() => boundsOf(run), [run]);
	const field = useMemo(() => fieldAt(run, moment, target), [run, moment, target]);
	const playerTarget = playerTargetAt(run, moment);
	const shownName = target?.name ?? targetName;
	const targetLabel = target && walkingAt(target, moment) ? t('unit_moving', { unit: shownName }) : shownName;

	// The theme does not change while the view is up, so both canvases read it once.
	const palette = useRef<Palette | null>(null);

	// Each spell's icon, requested once. One that finishes loading joins the map and paints the field again.
	const requested = useRef(new Set<string>());
	const [icons, setIcons] = useState<ReadonlyMap<string, HTMLImageElement>>(new Map());
	useEffect(() => {
		for (const { actionId } of run.casts) {
			const url = actionId.iconUrl;
			if (!url || requested.current.has(url)) continue;
			requested.current.add(url);
			const image = new Image();
			image.onload = () => setIcons(loaded => new Map(loaded).set(url, image));
			image.src = url;
		}
	}, [run]);

	const casting = useMemo(
		() =>
			castsUnderWay(run, moment).map(cast => ({
				done: (moment - cast.start) / cast.castTime,
				label: t('cast', { name: cast.actionId.name, time: (cast.start + cast.castTime - moment).toFixed(2) }),
			})),
		[run, moment],
	);
	const goneOff = useMemo(
		() =>
			castsGoneOff(run, moment, ICON_FADE)
				.slice(0, MAX_ICONS)
				.flatMap(cast => {
					const icon = icons.get(cast.actionId.iconUrl);
					return icon ? [{ icon, alpha: 1 - (moment - cast.end) / ICON_FADE }] : [];
				}),
		[run, moment, icons],
	);

	const fieldPaint = useCallback<CanvasPaint>(
		(ctx, width, height) =>
			paintField(ctx, width, height, (palette.current ??= readPalette(ctx.canvas)), {
				run,
				field,
				bounds,
				unitLabels: run.tracks.map((track, index) => {
					const unit = t('unit', { name: track.name, yards: yards[index].toFixed(1) });
					return index === 0 && moving ? t('unit_moving', { unit }) : unit;
				}),
				targetLabel: targetLabel,
				targetFaded: targetFaded,
				meleeLabel: t('rings.melee', { yards: formatToNumber(MAX_MELEE_RANGE, { maximumFractionDigits: 1 }) }),
				rangedLabel: t('rings.ranged', { yards: formatToNumber(MIN_RANGED_RANGE, { maximumFractionDigits: 1 }) }),
				casting,
				goneOff,
			}),
		[run, field, bounds, yards, moving, targetFaded, targetLabel, casting, goneOff],
	);
	// The strip changes only with the run. The time is a line drawn over it.
	const stripPaint = useCallback<CanvasPaint>(
		(ctx, width, height) => paintStrip(ctx, width, height, (palette.current ??= readPalette(ctx.canvas)), run),
		[run],
	);
	const fieldRef = useCanvasPainter(fieldPaint);
	const stripRef = useCanvasPainter(stripPaint);

	const scrub = (event: PointerEvent<HTMLCanvasElement>) => {
		const box = event.currentTarget.getBoundingClientRect();
		if (box.width === 0) return;
		const share = Math.min(1, Math.max(0, (event.clientX - box.left) / box.width));
		setTime(run.start + share * (run.end - run.start));
	};

	const timeText = t('time', { time: time.toFixed(2) });

	return (
		<div className="flex flex-col gap-2">
			<p>{t('note')}</p>
			<div className="relative h-128">
				<canvas ref={fieldRef} role="img" aria-label={t('field_label')} className="absolute inset-0 size-full text-xs" />
			</div>
			<div className="flex flex-wrap items-center gap-2">
				<Button variant="outline-primary" size="xs" aria-label={playing ? t('pause') : t('play')} onClick={togglePlaying}>
					<Icon name={playing ? 'pause' : 'play'} fixedWidth />
				</Button>
				<ToggleGroup
					size="xs"
					aria-label={t('speed_label')}
					value={speed}
					onChange={setSpeed}
					options={SPEEDS.map(value => ({ value, label: t('speed', { speed: value }) }))}
				/>
				<p className="ml-2 flex flex-wrap items-center gap-x-4 tabular-nums">
					<span>{timeText}</span>
					<span>{t('unit', { name: player.name, yards: yards[0].toFixed(2) })}</span>
					<span data-zone={zone} className="data-[zone=dead_zone]:text-danger">
						{t(`zones.${zone}`)}
					</span>
					{moving && <span>{t('moving')}</span>}
					<span>{target && target.index === playerTarget ? t('target', { name: targetLabel }) : t('no_target')}</span>
				</p>
			</div>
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
							getAriaValueText={() => timeText}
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
	/** The name drawn under the target in the middle when the run has no target lanes. */
	targetName: string;
	/** The movement tab is open, and playback holds while it is not. */
	active: boolean;
}

export const MovementView = ({ run, targetName, active }: MovementViewProps) =>
	run ? <MovementPlayback run={run} targetName={targetName} active={active} /> : <p className="p-6 text-center text-base">{t('no_walks')}</p>;

const movementOf = ({ result, filter }: SimResultData): { run: MovementRun; targetName: string } | null => {
	const player = result.getRaidIndexedPlayers(filter)[0];
	if (!player) return null;
	const settings = requestPlayer(result, player);
	const rangedId = settings?.equipment?.items[ItemSlot.ItemSlotRanged]?.id;
	const rangedType = rangedId ? settings?.database?.items.find(item => item.id === rangedId)?.rangedWeaponType : undefined;
	const targets = result.getTargets();
	const run = buildMovementRun({
		player,
		playerStartYards: settings?.distanceFromTarget ?? 0,
		logs: result.logs,
		duration: result.firstIterationDuration,
		deadZone: rangedType !== undefined && MIN_RANGE_WEAPON_TYPES.includes(rangedType),
		targets: targets.map(target => {
			const config = result.request.encounter?.targets[target.index];
			return {
				index: target.index,
				name: target.planAddName ?? target.targetName ?? target.name,
				upAtStart: target.planAddName === null && !config?.disabledAtStart,
				logs: target.logs,
			};
		}),
	});
	return run && { run, targetName: targets[0]?.name ?? '' };
};

export interface MovementProps {
	/** The movement tab is open. A run that lands while it is closed waits for it to open. */
	active: boolean;
}

/**
 * Where the player and its pets stand around the player's target over the run the timeline shows, the other targets
 * around it, and each target's lane, with a slider and playback.
 */
export const Movement = ({ active }: MovementProps) => {
	const shown = useHeldSimResult(active);
	const movement = useMemo(() => (shown ? movementOf(shown) : null), [shown]);
	if (!shown) return null;
	// A new run starts its playback over from the prepull. Another filter on the same run keeps the time.
	return <MovementView key={shown.result.request.requestId} run={movement?.run ?? null} targetName={movement?.targetName ?? ''} active={active} />;
};
