import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

import type { Field, FieldBounds, FieldSpot, MovementRun } from '../../model/movement/movement';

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
	bounds: FieldBounds;
	/** The label beside each track's circle, in the same order. */
	unitLabels: ReadonlyArray<string>;
	targetLabel: string;
	/** The target is down. */
	targetFaded: boolean;
	meleeLabel: string;
	rangedLabel: string;
	/** The player's casts under way, each filling up under its circle: the share of the cast done, and its label. */
	casting: ReadonlyArray<{ readonly done: number; readonly label: string }>;
	/** The icons of the player's casts that just went off, the latest first, each at the opacity it has faded to. */
	goneOff: ReadonlyArray<{ readonly icon: CanvasImageSource; readonly alpha: number }>;
}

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
	for (const other of scene.field.others) {
		ctx.globalAlpha = other.state === 'up' ? 1 : palette.fadedAlpha;
		ctx.beginPath();
		ctx.arc(...onCanvas(other), 0.35 * em, 0, 2 * Math.PI);
		ctx.fill();
	}
	ctx.globalAlpha = scene.targetFaded ? palette.fadedAlpha : 1;
	ctx.beginPath();
	ctx.arc(targetX, targetY, 0.7 * em, 0, 2 * Math.PI);
	ctx.fill();
	ctx.restore();
	// Below the melee ring and outlined in the background colour, so it covers none of the targets beside this one and stays
	// readable over the ring labels.
	const nameTop = cy + melee + 0.8 * em;
	ctx.save();
	ctx.textAlign = 'center';
	ctx.lineWidth = em / 4;
	ctx.strokeStyle = palette.background;
	ctx.strokeText(scene.targetLabel, cx, nameTop);
	ctx.restore();
	ctx.fillStyle = palette.text;
	ctx.textAlign = 'center';
	ctx.fillText(scene.targetLabel, cx, nameTop);

	const petLabels: Array<PetLabel> = [];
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
