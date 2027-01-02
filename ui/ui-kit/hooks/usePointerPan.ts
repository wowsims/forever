import { useState } from 'react';

import { usePointerDrag } from './usePointerDrag';

type UsePointerPanOptions = {
	/** The element that scrolls vertically, read when the pointer goes down. `null` is the page. */
	verticalScroller: () => HTMLElement | null;
};

// Grab-to-pan: the element the handlers sit on scrolls horizontally, and `verticalScroller` vertically. Anything
// interactive keeps the pointer for itself.
export const usePointerPan = ({ verticalScroller }: UsePointerPanOptions) => {
	const [panning, setPanning] = useState(false);
	const handlers = usePointerDrag({
		ignore: 'button, a, input, select, textarea, [role="slider"]',
		press: ({ currentTarget }) => {
			const vertical = verticalScroller();
			return { vertical, scrollLeft: currentTarget.scrollLeft, scrollTop: vertical ? vertical.scrollTop : window.scrollY };
		},
		passes: (dx, dy) => Math.abs(dx) >= 4 || Math.abs(dy) >= 4,
		onStart: () => setPanning(true),
		onMove: (dx, dy, { vertical, scrollLeft, scrollTop }, { currentTarget }) => {
			currentTarget.scrollLeft = scrollLeft - dx;
			if (vertical) vertical.scrollTop = scrollTop - dy;
			else window.scrollBy(0, scrollTop - dy - window.scrollY);
		},
		onEnd: () => setPanning(false),
	});
	return { panning, handlers };
};
