interface PositionState {
	rects: { reference: { x: number; y: number }; floating: { width: number; height: number } };
	elements: { reference: { getBoundingClientRect: () => { top: number; right: number; bottom: number; left: number } } };
}

/** Between the tooltip and the edge of the window, in pixels. */
const EDGE = 4;

const clamp = (value: number, size: number, available: number) => Math.max(EDGE, Math.min(value, available - EDGE - size));

/**
 * On the anchor's right, or its left where there is no room, with their tops level. A tooltip that would run past the
 * bottom of the window slides up until it fits. In a window too narrow for either side it goes above the anchor, or below.
 * `gap` is the room between the tooltip and its anchor in pixels, and a negative one overlaps them.
 */
export const besidePlacement = (gap: number) => [
	{
		name: 'beside',
		fn: ({ rects, elements }: PositionState) => {
			const anchor = elements.reference.getBoundingClientRect();
			const { width, height } = rects.floating;
			const { clientWidth, clientHeight } = document.documentElement;
			const right = anchor.right + gap;
			const fitsRight = right + width + EDGE <= clientWidth;
			const left = fitsRight ? right : anchor.left - gap - width;
			const above = anchor.top - gap - height;
			const top = fitsRight || left >= EDGE ? anchor.top : above >= EDGE ? above : anchor.bottom + gap;
			// Back from the window's coordinates to those of the tooltip's offset parent.
			return {
				x: rects.reference.x + clamp(left, width, clientWidth) - anchor.left,
				y: rects.reference.y + clamp(top, height, clientHeight) - anchor.top,
			};
		},
	},
];
