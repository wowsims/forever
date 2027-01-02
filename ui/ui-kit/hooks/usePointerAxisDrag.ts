import { usePointerDrag } from './usePointerDrag';

export type AxisDragMode = 'move' | 'start' | 'end';

type UsePointerAxisDragOptions = {
	pixelsPerSecond: () => number;
	onStart?: (mode: AxisDragMode) => void;
	onDelta: (seconds: number, mode: AxisDragMode) => void;
	onEnd: (commit: boolean) => void;
};

const modeOf = (target: EventTarget): AxisDragMode => {
	const handle = (target as Element).closest('[data-handle]')?.getAttribute('data-handle');
	return handle === 'start' || handle === 'end' ? handle : 'move';
};

// Horizontal drag of one element on a seconds axis. The delta is the total distance since the pointer went down, in
// seconds, so the caller applies it to the value it held when onStart fired.
export const usePointerAxisDrag = ({ pixelsPerSecond, onStart, onDelta, onEnd }: UsePointerAxisDragOptions) =>
	usePointerDrag<AxisDragMode>({
		ignore: 'button, a, input, select, textarea',
		press: event => modeOf(event.target),
		passes: dx => Math.abs(dx) >= 4,
		onStart,
		onMove: (dx, _dy, mode) => {
			const pps = pixelsPerSecond();
			if (pps > 0) onDelta(dx / pps, mode);
		},
		onEnd,
	});
