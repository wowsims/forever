import i18n from '@i18n/config';
import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';
import { formatToNumber } from '@sim/utils/format';
import clsx from 'clsx';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { type CanvasPaint, useCanvasPainter } from '../../hooks/useCanvasPainter';
import {
	boundsOf,
	castsGoneOff,
	castsUnderWay,
	fieldAt,
	laneSpanAt,
	momentAt,
	type MovementRun,
	namesOn,
	targetLaneAt,
	walkingAt,
	yardsAt,
} from '../../model/movement/movement';
import { GRID_YARDS, paintField, type Palette, readPalette } from './paint';

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`results_tab.details.movement.${key}`, options);

// Seconds a cast's icon stays beside the player after it went off, fading out, and the most icons shown at once.
const ICON_FADE = 1.5;
const MAX_ICONS = 6;

export interface MovementMapProps {
	run: MovementRun;
	/** Seconds from the pull, the prepull before 0. */
	time: number;
	/** The name drawn under the rings when the run has no target lanes. */
	targetName: string;
	/** The wave of the plan whose adds get an outline. */
	selectedWave?: number;
	/** Gives the map its height. */
	className?: string;
}

/** Where the player, its pets and the targets stand at one time of a run, with the player's casts beside it. */
export const MovementMap = ({ run, time, targetName, selectedWave, className }: MovementMapProps) => {
	const moment = momentAt(run, time);
	const moving = walkingAt(run, moment);
	const target = targetLaneAt(run, moment);
	const yards = useMemo(() => yardsAt(run, moment, target), [run, moment, target]);
	const targetFaded = target !== undefined && laneSpanAt(target, moment)?.state !== 'up';
	const bounds = useMemo(() => boundsOf(run), [run]);
	const field = useMemo(() => fieldAt(run, moment, target), [run, moment, target]);
	const names = useMemo(
		() =>
			namesOn(run, field, target).map(({ name, count, spot }) => ({
				label: count > 1 ? t('several', { name, number: count }) : name,
				spot,
			})),
		[run, field, target],
	);
	const shownName = target?.name ?? targetName;
	const targetLabel = target && walkingAt(target, moment) ? t('unit_moving', { unit: shownName }) : shownName;

	// The theme does not change while the view is up, so the canvas reads it once.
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

	const paint = useCallback<CanvasPaint>(
		(ctx, width, height) =>
			paintField(ctx, width, height, (palette.current ??= readPalette(ctx.canvas)), {
				run,
				field,
				bounds,
				target,
				selectedWave,
				names,
				unitLabels: run.tracks.map((track, index) => {
					const unit = t('unit', { name: track.name, yards: yards[index].toFixed(1) });
					return index === 0 && moving ? t('unit_moving', { unit }) : unit;
				}),
				targetLabel,
				targetFaded,
				meleeLabel: t('rings.melee', { yards: formatToNumber(MAX_MELEE_RANGE, { maximumFractionDigits: 1 }) }),
				rangedLabel: t('rings.ranged', { yards: formatToNumber(MIN_RANGED_RANGE, { maximumFractionDigits: 1 }) }),
				gridLabel: t('rings.grid', { yards: GRID_YARDS }),
				casting,
				goneOff,
			}),
		[run, field, bounds, target, selectedWave, names, yards, moving, targetFaded, targetLabel, casting, goneOff],
	);
	const ref = useCanvasPainter(paint);

	return (
		<div className={clsx('relative', className)}>
			<canvas ref={ref} role="img" aria-label={t('field_label')} className="absolute inset-0 size-full text-xs" />
		</div>
	);
};
