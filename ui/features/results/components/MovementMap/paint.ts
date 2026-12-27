import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

import type { Field, FieldBounds, FieldSpot, MovementRun, TargetLane } from '../../model/movement/movement';

export interface Palette {
	/** An encounter target. */
	target: string;
	/** An add of a wave. */
	wave: string;
	player: string;
	pet: string;
	ring: string;
	grid: string;
	deadZone: string;
	text: string;
	muted: string;
	background: string;
	cast: string;
	gridAlpha: number;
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
		target: color('--movement-target'),
		wave: color('--movement-wave'),
		player: color('--color-primary'),
		pet: color('--color-info'),
		ring: color('--color-muted'),
		grid: color('--color-surface-border'),
		deadZone: color('--color-danger'),
		text: color('--color-foreground'),
		muted: color('--color-muted'),
		background: color('--color-background'),
		cast: color('--color-timeline-cast'),
		gridAlpha: alpha('--movement-grid-opacity'),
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

/** The colour of a target on the map and in the lanes under it: one for a wave's adds, one for the encounter's own targets. */
export const laneColor = (palette: Palette, lane: TargetLane | undefined): string => (lane?.wave ? palette.wave : palette.target);

/** A label outlined in the background colour, so it stays readable over what it covers. */
export function outlinedText(ctx: CanvasRenderingContext2D, { em, background, text }: Palette, label: string, x: number, y: number) {
	ctx.lineWidth = em / 4;
	ctx.strokeStyle = background;
	ctx.strokeText(label, x, y);
	ctx.fillStyle = text;
	ctx.fillText(label, x, y);
}

export interface FieldScene {
	run: MovementRun;
	field: Field;
	bounds: FieldBounds;
	/** The target distances are to. */
	target: TargetLane | undefined;
	/** The wave whose adds get an outline. */
	selectedWave?: number;
	/** The names of the other targets, each under its spot. One the map has no room for is left out. */
	names: ReadonlyArray<{ readonly label: string; readonly spot: FieldSpot }>;
	/** The label beside each track's circle, in the same order. */
	unitLabels: ReadonlyArray<string>;
	targetLabel: string;
	/** The target is down. */
	targetFaded: boolean;
	meleeLabel: string;
	rangedLabel: string;
	gridLabel: string;
	/** The player's casts under way, each filling up under its circle: the share of the cast done, and its label. */
	casting: ReadonlyArray<{ readonly done: number; readonly label: string }>;
	/** The icons of the player's casts that just went off, the latest first, each at the opacity it has faded to. */
	goneOff: ReadonlyArray<{ readonly icon: CanvasImageSource; readonly alpha: number }>;
}

/** The yards between two lines of the map's grid. */
export const GRID_YARDS = 10;

// The rings worth drawing: melee range, and the ranged minimum only for a weapon that cannot fire inside it.
export const breakpoints = (run: MovementRun): Array<number> => (run.deadZone ? [MAX_MELEE_RANGE, MIN_RANGED_RANGE] : [MAX_MELEE_RANGE]);

/** Everyone where the field has them, with the melee breakpoint and any ranged one as rings around the target distances are to. */
export function paintField(ctx: CanvasRenderingContext2D, width: number, height: number, palette: Palette, scene: FieldScene) {
	const { em } = palette;
	const { left, right, top, bottom } = scene.bounds;
	const margin = 3 * em; // For the labels.
	const scale = Math.max(0, Math.min((width - 2 * margin) / (right - left), (height - 2 * margin) / (bottom - top)));
	const onCanvas = ({ x, y }: FieldSpot): [number, number] => [width / 2 + (x - (left + right) / 2) * scale, height / 2 + (y - (top + bottom) / 2) * scale];
	const [cx, cy] = onCanvas(scene.field.rings);
	const [targetX, targetY] = onCanvas(scene.field.target);
	const melee = MAX_MELEE_RANGE * scale;
	const ranged = MIN_RANGED_RANGE * scale;

	const labels = [scene.meleeLabel, scene.rangedLabel];
	const rings = breakpoints(scene.run).map((yards, index): [number, string] => [yards * scale, labels[index]]);

	ctx.font = palette.font;
	const placed: Array<PlacedLabel> = [];

	// From the boss's first place, so the grid stays put whomever the player attacks.
	const [gridX, gridY] = onCanvas({ x: 0, y: 0 });
	const step = GRID_YARDS * scale;
	if (step > em) {
		ctx.save();
		ctx.globalAlpha = palette.gridAlpha;
		ctx.strokeStyle = palette.grid;
		ctx.lineWidth = 1;
		ctx.beginPath();
		for (let at = gridX % step; at < width; at += step) {
			ctx.moveTo(Math.round(at) + 0.5, 0);
			ctx.lineTo(Math.round(at) + 0.5, height);
		}
		for (let at = gridY % step; at < height; at += step) {
			ctx.moveTo(0, Math.round(at) + 0.5);
			ctx.lineTo(width, Math.round(at) + 0.5);
		}
		ctx.stroke();
		ctx.restore();
		ctx.fillStyle = palette.muted;
		ctx.textAlign = 'right';
		ctx.textBaseline = 'bottom';
		ctx.fillText(scene.gridLabel, width - em / 2, height - em / 2);
		placed.push({ right: width - em / 2, top: height - 1.5 * em, width: ctx.measureText(scene.gridLabel).width });
	}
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
		const { width } = ctx.measureText(label);
		ctx.fillText(label, cx + offset, cy + offset);
		placed.push({ right: cx + offset + width, top: cy + offset, width });
	}

	const paintTarget = (lane: TargetLane | undefined, spot: FieldSpot, radius: number, faded: boolean) => {
		ctx.save();
		ctx.globalAlpha = faded ? palette.fadedAlpha : 1;
		ctx.fillStyle = laneColor(palette, lane);
		ctx.beginPath();
		ctx.arc(...onCanvas(spot), radius, 0, 2 * Math.PI);
		ctx.fill();
		if (lane?.wave && lane.wave.index === scene.selectedWave) {
			ctx.strokeStyle = palette.text;
			ctx.beginPath();
			ctx.arc(...onCanvas(spot), radius + em / 4, 0, 2 * Math.PI);
			ctx.stroke();
		}
		ctx.restore();
	};
	for (const other of scene.field.others) {
		const lane = scene.run.lanes[other.lane];
		paintTarget(lane, other, (lane.wave ? 0.4 : 0.7) * em, other.state !== 'up');
	}
	paintTarget(scene.target, scene.field.target, (scene.target?.wave ? 0.55 : 0.7) * em, scene.targetFaded);
	// Below the melee ring and outlined in the background colour, so it covers none of the targets beside this one and stays
	// readable over the ring labels.
	const nameTop = cy + melee + 0.8 * em;
	const paintName = (label: string, x: number, top: number) => {
		ctx.save();
		ctx.textAlign = 'center';
		ctx.textBaseline = 'top';
		outlinedText(ctx, palette, label, x, top);
		ctx.restore();
		const { width } = ctx.measureText(label);
		placed.push({ right: x + width / 2, top, width });
	};
	paintName(scene.targetLabel, cx, nameTop);
	for (const { label, spot } of scene.names) {
		const [spotX, y] = onCanvas(spot);
		const { width: labelWidth } = ctx.measureText(label);
		const x = Math.max(labelWidth / 2, Math.min(spotX, width - labelWidth / 2));
		// One inside the melee ring goes under the name of the rings' target, clear of the circles in there.
		const under = Math.hypot(spotX - cx, y - cy) < melee ? nameTop : y + em;
		const top = freeLabelTop({ right: x + labelWidth / 2, top: under, width: labelWidth }, em, placed);
		if (top + em <= height) paintName(label, x, top);
	}

	const petLabels: Array<PlacedLabel> = [];
	scene.run.tracks.forEach((track, index) => {
		const unit = scene.field.units[index];
		if (!unit) return;
		const [x, y] = onCanvas(unit);
		const dot = (track.isPet ? 0.45 : 0.6) * em;

		ctx.save();
		ctx.globalAlpha = palette.tetherAlpha;
		ctx.strokeStyle = palette.muted;
		ctx.beginPath();
		ctx.moveTo(targetX, targetY);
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

interface PlacedLabel {
	readonly right: number;
	readonly top: number;
	readonly width: number;
}

// Pets often stand on one spot, and waves too, so a label goes down to where it covers none of those before it.
function freeLabelTop({ right, top, width }: PlacedLabel, em: number, placed: ReadonlyArray<PlacedLabel>): number {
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
		outlinedText(ctx, palette, label, x, top + trackHeight + em / 6);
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
