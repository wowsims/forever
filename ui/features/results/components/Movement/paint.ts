import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

import { type Field, type LaneSpan, type MovementRun, pathsOf } from '../../model/movement/movement';

export interface Palette {
	target: string;
	player: string;
	pet: string;
	ring: string;
	deadZone: string;
	text: string;
	muted: string;
	background: string;
	cast: string;
	deadZoneAlpha: number;
	tetherAlpha: number;
	petPathAlpha: number;
	walkAlpha: number;
	laneAlpha: number;
	fadedAlpha: number;
	font: string;
	/** The canvas's font size in pixels, which every size below is a multiple of. */
	em: number;
}

// A canvas has no CSS cascade, so each colour is read off the theme where the canvas sits, which keeps
// the spec's own primary colour. The font comes from the canvas's own text utility.
export function readPalette(canvas: HTMLCanvasElement): Palette {
	const style = getComputedStyle(canvas);
	const color = (name: string) => style.getPropertyValue(name).trim();
	const alpha = (name: string) => parseFloat(style.getPropertyValue(name));
	return {
		target: color('--color-danger'),
		player: color('--color-primary'),
		pet: color('--color-info'),
		ring: color('--color-muted'),
		deadZone: color('--color-danger'),
		text: color('--color-foreground'),
		muted: color('--color-muted'),
		background: color('--color-background'),
		cast: color('--color-timeline-cast'),
		deadZoneAlpha: alpha('--movement-dead-zone-opacity'),
		tetherAlpha: alpha('--movement-tether-opacity'),
		petPathAlpha: alpha('--movement-pet-path-opacity'),
		walkAlpha: alpha('--movement-walk-opacity'),
		laneAlpha: alpha('--movement-lane-opacity'),
		fadedAlpha: alpha('--movement-faded-opacity'),
		font: `${style.fontSize} ${style.fontFamily}`,
		em: parseFloat(style.fontSize),
	};
}

export interface FieldScene {
	run: MovementRun;
	field: Field;
	/** The label beside each track's circle, in the same order. */
	unitLabels: ReadonlyArray<string>;
	targetLabel: string;
	/** The target in the middle is walking in or down. */
	targetFaded: boolean;
	meleeLabel: string;
	rangedLabel: string;
	/** The player's casts under way, each filling up under its circle: the share of the cast done, and its label. */
	casting: ReadonlyArray<{ readonly done: number; readonly label: string }>;
	/** The icons of the player's casts that just went off, the latest first, each at the opacity it has faded to. */
	goneOff: ReadonlyArray<{ readonly icon: CanvasImageSource; readonly alpha: number }>;
}

// The rings worth drawing: melee range, and the ranged minimum only for a weapon that cannot fire inside it.
const breakpoints = (run: MovementRun): Array<number> => (run.deadZone ? [MAX_MELEE_RANGE, MIN_RANGED_RANGE] : [MAX_MELEE_RANGE]);

/** The target in the middle, the melee breakpoint and any ranged one as rings around it, and everyone else where the field has them. */
export function paintField(ctx: CanvasRenderingContext2D, width: number, height: number, palette: Palette, scene: FieldScene) {
	const { em } = palette;
	const cx = width / 2;
	const cy = height / 2;
	const radius = Math.max(0, Math.min(width, height) / 2 - 3 * em);
	const scale = radius / scene.run.reach;
	const melee = MAX_MELEE_RANGE * scale;
	const ranged = MIN_RANGED_RANGE * scale;

	const labels = [scene.meleeLabel, scene.rangedLabel];
	const rings = breakpoints(scene.run).map((yards, index): [number, string] => [yards * scale, labels[index]]);

	ctx.font = palette.font;
	ctx.lineWidth = em / 10;

	if (scene.run.deadZone) {
		ctx.save();
		ctx.globalAlpha = palette.deadZoneAlpha;
		ctx.fillStyle = palette.deadZone;
		ctx.beginPath();
		ctx.arc(cx, cy, ranged, 0, 2 * Math.PI);
		ctx.arc(cx, cy, melee, 0, 2 * Math.PI, true);
		ctx.fill();
		ctx.restore();
	}

	ctx.save();
	ctx.setLineDash([em / 2, em / 3]);
	ctx.strokeStyle = palette.ring;
	for (const [ring] of rings) {
		ctx.beginPath();
		ctx.arc(cx, cy, ring, 0, 2 * Math.PI);
		ctx.stroke();
	}
	ctx.restore();

	ctx.fillStyle = palette.muted;
	ctx.textAlign = 'left';
	ctx.textBaseline = 'top';
	for (const [ring, label] of rings) {
		const offset = (ring + em / 4) * Math.SQRT1_2;
		ctx.fillText(label, cx + offset, cy + offset);
	}

	ctx.save();
	ctx.fillStyle = palette.target;
	for (const target of scene.field.targets) {
		ctx.globalAlpha = target.state === 'up' ? 1 : palette.fadedAlpha;
		ctx.beginPath();
		ctx.arc(cx + target.x * scale, cy + target.y * scale, 0.35 * em, 0, 2 * Math.PI);
		ctx.fill();
	}
	ctx.globalAlpha = scene.targetFaded ? palette.fadedAlpha : 1;
	ctx.beginPath();
	ctx.arc(cx, cy, 0.8 * em, 0, 2 * Math.PI);
	ctx.fill();
	ctx.restore();
	// Outlined in the background colour, so the label stays readable over the targets around it.
	ctx.save();
	ctx.textAlign = 'center';
	ctx.lineWidth = em / 4;
	ctx.strokeStyle = palette.background;
	ctx.strokeText(scene.targetLabel, cx, cy + 1.2 * em);
	ctx.restore();
	ctx.fillStyle = palette.text;
	ctx.textAlign = 'center';
	ctx.fillText(scene.targetLabel, cx, cy + 1.2 * em);

	const petLabels: Array<PetLabel> = [];
	scene.run.tracks.forEach((track, index) => {
		const unit = scene.field.units[index];
		if (!unit) return;
		const x = cx + unit.x * scale;
		const y = cy + unit.y * scale;
		const dot = (track.isPet ? 0.45 : 0.6) * em;

		ctx.save();
		ctx.globalAlpha = palette.tetherAlpha;
		ctx.strokeStyle = palette.muted;
		ctx.beginPath();
		ctx.moveTo(cx, cy);
		ctx.lineTo(x, y);
		ctx.stroke();
		ctx.restore();

		ctx.fillStyle = track.isPet ? palette.pet : palette.player;
		ctx.beginPath();
		ctx.arc(x, y, dot, 0, 2 * Math.PI);
		ctx.fill();

		ctx.fillStyle = palette.text;
		const beside = dot + em / 3;
		// Enemies a distance away stand to the player's right and the pets often beside it, which would cover a label there.
		const [align, left, top]: [CanvasTextAlign, number, number] = !scene.run.spots
			? ['left', x + beside, y]
			: track.isPet
				? ['right', x - beside, y]
				: ['center', x, y - beside - em / 2];
		ctx.textAlign = align;
		ctx.textBaseline = 'middle';
		const label = scene.unitLabels[index];
		let labelTop = top;
		if (scene.run.spots && track.isPet) {
			const { width } = ctx.measureText(label);
			labelTop = freeLabelTop({ right: left, top, width }, em, petLabels);
			petLabels.push({ right: left, top: labelTop, width });
		}
		ctx.fillText(label, left, labelTop);

		if (index === 0) paintPlayerCasts(ctx, palette, scene, x, y, dot);
	});
}

interface PetLabel {
	readonly right: number;
	readonly top: number;
	readonly width: number;
}

// Pets often stand on one spot, so a label goes down to where it covers none of those before it.
function freeLabelTop({ right, top, width }: PetLabel, em: number, placed: ReadonlyArray<PetLabel>): number {
	const covered = (at: number) => placed.find(other => Math.abs(other.top - at) < em && right > other.right - other.width && other.right > right - width);
	for (let other = covered(top); other; other = covered(top)) top = other.top + 1.2 * em;
	return top;
}

// Under the player's circle each cast under way fills up a track with its label below, and to the circle's left the
// icons of the casts that just went off, the latest nearest.
function paintPlayerCasts(ctx: CanvasRenderingContext2D, palette: Palette, scene: FieldScene, x: number, y: number, dot: number) {
	const { em } = palette;
	const trackWidth = 6 * em;
	const trackHeight = 0.4 * em;
	const left = x - trackWidth / 2;
	let top = y + dot + em / 3;
	ctx.save();
	ctx.textAlign = 'center';
	ctx.textBaseline = 'top';
	for (const { done, label } of scene.casting) {
		// A solid track and a label outlined in the background colour keep the cast readable over the rings and tether.
		ctx.fillStyle = palette.background;
		ctx.fillRect(left, top, trackWidth, trackHeight);
		ctx.fillStyle = palette.cast;
		ctx.fillRect(left, top, trackWidth * done, trackHeight);
		ctx.lineWidth = em / 10;
		ctx.strokeStyle = palette.muted;
		ctx.strokeRect(left, top, trackWidth, trackHeight);
		ctx.lineWidth = em / 4;
		ctx.strokeStyle = palette.background;
		ctx.strokeText(label, x, top + trackHeight + em / 6);
		ctx.fillStyle = palette.text;
		ctx.fillText(label, x, top + trackHeight + em / 6);
		top += trackHeight + 1.5 * em;
	}
	ctx.restore();

	const size = 1.6 * em;
	const gap = em / 4;
	scene.goneOff.forEach(({ icon, alpha }, index) => {
		ctx.save();
		ctx.globalAlpha = alpha;
		ctx.drawImage(icon, x - dot - em / 2 - (index + 1) * size - index * gap, y - size / 2, size, size);
		ctx.restore();
	});
}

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
	for (const walk of run.walks) ctx.fillRect(x(walk.start), 0, Math.max(x(walk.end) - x(walk.start), 1), distanceHeight);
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

// Each target's lane: solid while up, brighter while it walks, hatched while walking in, faded while down and empty out
// of the fight. Along its foot a bar in the player's colour where the player attacks the target, with a tick where it
// switches to it.
function paintLanes(ctx: CanvasRenderingContext2D, palette: Palette, run: MovementRun, top: number, laneHeight: number, x: (time: number) => number) {
	const { em } = palette;
	const bar = laneHeight - em / 3;
	const mark = em / 4;
	ctx.save();
	run.lanes.forEach((lane, index) => {
		const laneTop = top + index * laneHeight + em / 12;
		for (const span of lane.spans) paintLaneSpan(ctx, palette, span, x(span.start), laneTop, Math.max(x(span.end) - x(span.start), 1), bar);
		// Drawn over the lane once more, so a walk stands out in full colour.
		ctx.fillStyle = palette.target;
		for (const walk of lane.walks) ctx.fillRect(x(walk.start), laneTop, Math.max(x(walk.end) - x(walk.start), 1), bar);

		ctx.fillStyle = palette.player;
		for (const stretch of run.playerTargets) {
			if (stretch.index !== lane.index) continue;
			ctx.fillRect(x(stretch.start), laneTop + bar - mark, Math.max(x(stretch.end) - x(stretch.start), 1), mark);
			ctx.fillRect(x(stretch.start), laneTop, em / 6, bar);
		}

		ctx.textAlign = 'left';
		ctx.textBaseline = 'middle';
		ctx.lineWidth = em / 4;
		ctx.strokeStyle = palette.background;
		ctx.strokeText(lane.name, em / 3, laneTop + bar / 2);
		ctx.fillStyle = palette.text;
		ctx.fillText(lane.name, em / 3, laneTop + bar / 2);
	});
	ctx.restore();
}

function paintLaneSpan(ctx: CanvasRenderingContext2D, palette: Palette, span: LaneSpan, left: number, top: number, width: number, height: number) {
	ctx.save();
	ctx.fillStyle = span.state === 'down' ? palette.muted : palette.target;
	ctx.globalAlpha = span.state === 'up' ? palette.laneAlpha : palette.fadedAlpha * palette.laneAlpha;
	ctx.fillRect(left, top, width, height);
	if (span.state === 'walking_in') {
		ctx.beginPath();
		ctx.rect(left, top, width, height);
		ctx.clip();
		ctx.globalAlpha = palette.laneAlpha;
		ctx.strokeStyle = palette.target;
		ctx.lineWidth = palette.em / 8;
		ctx.beginPath();
		for (let at = left - height; at < left + width; at += palette.em / 2) {
			ctx.moveTo(at, top + height);
			ctx.lineTo(at + height, top);
		}
		ctx.stroke();
	}
	ctx.restore();
}
