import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

import { type MovementRun, pathsOf, type TimeSpan } from '../../model/movement/movement';
import { breakpoints, laneColor, outlinedText, type Palette } from '../MovementMap/paint';

/** The height of a target's lane under the distances, in the canvas's font size. */
export const LANE_HEIGHT_EM = 1.25;

/**
 * Each track's distance over the whole run, with any dead zone banded, the pull marked and the player's walks
 * shaded, then a lane for each target under it.
 */
export function paintStrip(ctx: CanvasRenderingContext2D, width: number, height: number, palette: Palette, run: MovementRun) {
	const { em } = palette;
	const inset = em / 4;
	const laneHeight = LANE_HEIGHT_EM * em;
	const distanceHeight = height - run.lanes.length * laneHeight;
	const x = (t: number) => ((t - run.start) / (run.end - run.start)) * width;
	const y = (yards: number) => inset + (1 - yards / run.reach) * (distanceHeight - 2 * inset);
	ctx.lineWidth = em / 10;

	ctx.save();
	ctx.globalAlpha = palette.walkAlpha;
	ctx.fillStyle = palette.player;
	for (const walk of run.walks) fillSpan(ctx, x, walk, 0, distanceHeight);
	ctx.restore();

	if (run.deadZone) {
		ctx.save();
		ctx.globalAlpha = palette.deadZoneAlpha;
		ctx.fillStyle = palette.deadZone;
		ctx.fillRect(0, y(MIN_RANGED_RANGE), width, y(MAX_MELEE_RANGE) - y(MIN_RANGED_RANGE));
		ctx.restore();
	}

	ctx.save();
	ctx.setLineDash([em / 2, em / 3]);
	ctx.strokeStyle = palette.ring;
	for (const yards of breakpoints(run)) {
		ctx.beginPath();
		ctx.moveTo(0, y(yards));
		ctx.lineTo(width, y(yards));
		ctx.stroke();
	}
	if (run.start < 0) {
		ctx.beginPath();
		ctx.moveTo(x(0), 0);
		ctx.lineTo(x(0), distanceHeight);
		ctx.stroke();
	}
	ctx.restore();

	// The pets first, so the player's line stays on top.
	const paths = pathsOf(run);
	[...run.tracks].reverse().forEach(track => {
		ctx.save();
		ctx.strokeStyle = track.isPet ? palette.pet : palette.player;
		if (track.isPet) ctx.globalAlpha = palette.petPathAlpha;
		ctx.lineWidth = (track.isPet ? 1 : 1.5) * (em / 10);
		ctx.beginPath();
		for (const points of paths[run.tracks.indexOf(track)]) {
			points.forEach((point, index) => {
				if (index === 0) ctx.moveTo(x(point.time), y(point.yards));
				else ctx.lineTo(x(point.time), y(point.yards));
			});
		}
		ctx.stroke();
		ctx.restore();
	});

	paintLanes(ctx, palette, run, distanceHeight, laneHeight, x);
}

// Each target's lane: solid while up, brighter while it walks, faded while down and empty out of the fight. Along its foot
// a bar in the player's colour where the player attacks the target, with a tick where it switches to it.
function paintLanes(ctx: CanvasRenderingContext2D, palette: Palette, run: MovementRun, top: number, laneHeight: number, x: (time: number) => number) {
	const { em } = palette;
	const bar = laneHeight - em / 3;
	const mark = em / 4;
	ctx.save();
	run.lanes.forEach((lane, index) => {
		const laneTop = top + index * laneHeight + em / 12;
		const color = laneColor(palette, lane);
		for (const span of lane.spans) {
			ctx.save();
			ctx.fillStyle = span.state === 'down' ? palette.muted : color;
			ctx.globalAlpha = span.state === 'up' ? palette.laneAlpha : palette.fadedAlpha * palette.laneAlpha;
			fillSpan(ctx, x, span, laneTop, bar);
			ctx.restore();
		}
		// Drawn over the lane once more, so a walk stands out in full colour.
		ctx.fillStyle = color;
		for (const walk of lane.walks) fillSpan(ctx, x, walk, laneTop, bar);

		ctx.fillStyle = palette.player;
		for (const stretch of run.playerTargets) {
			if (stretch.index !== lane.index) continue;
			fillSpan(ctx, x, stretch, laneTop + bar - mark, mark);
			ctx.fillRect(x(stretch.start), laneTop, em / 6, bar);
		}

		ctx.textAlign = 'left';
		ctx.textBaseline = 'middle';
		outlinedText(ctx, palette, lane.name, em / 3, laneTop + bar / 2);
	});
	ctx.restore();
}

// At least a pixel wide, so a short span still shows.
function fillSpan(ctx: CanvasRenderingContext2D, x: (time: number) => number, { start, end }: TimeSpan, top: number, height: number) {
	ctx.fillRect(x(start), top, Math.max(x(end) - x(start), 1), height);
}
