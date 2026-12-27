import type { MouseEvent as ReactMouseEvent, PointerEvent as ReactPointerEvent } from 'react';
import { useRef } from 'react';

type UsePointerDragOptions<S> = {
	/** What a press on leaves to the element itself. */
	ignore: string;
	/** What the drag needs from the press, read when the pointer goes down. */
	press: (event: ReactPointerEvent<HTMLElement>) => S;
	/** Whether the pointer has moved far enough to drag. */
	passes: (dx: number, dy: number) => boolean;
	onStart?: (start: S) => void;
	onMove: (dx: number, dy: number, start: S, event: ReactPointerEvent<HTMLElement>) => void;
	/** Once for a drag that started, with whether it ended by the pointer going up. */
	onEnd: (commit: boolean) => void;
};

// A mouse or pen drag with the pointer captured. Touch keeps its native panning.
export const usePointerDrag = <S>({ ignore, press, passes, onStart, onMove, onEnd }: UsePointerDragOptions<S>) => {
	const drag = useRef<{ pointerId: number; x: number; y: number; started: boolean; start: S } | null>(null);
	const dragged = useRef(false);

	const onPointerDown = (event: ReactPointerEvent<HTMLElement>) => {
		if (drag.current || event.button !== 0 || event.pointerType === 'touch') return;
		if ((event.target as Element).closest(ignore)) return;
		drag.current = { pointerId: event.pointerId, x: event.clientX, y: event.clientY, started: false, start: press(event) };
		dragged.current = false;
		try {
			event.currentTarget.setPointerCapture(event.pointerId);
		} catch {
			drag.current = null;
		}
	};

	const onPointerMove = (event: ReactPointerEvent<HTMLElement>) => {
		const current = drag.current;
		if (event.pointerId !== current?.pointerId) return;
		const dx = event.clientX - current.x;
		const dy = event.clientY - current.y;
		if (!current.started) {
			if (!passes(dx, dy)) return;
			current.started = true;
			dragged.current = true;
			onStart?.(current.start);
		}
		onMove(dx, dy, current.start, event);
	};

	const finish = (event: ReactPointerEvent<HTMLElement>) => {
		const current = drag.current;
		if (event.pointerId !== current?.pointerId) return;
		if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
		drag.current = null;
		const cancelled = event.type === 'pointercancel' || event.type === 'lostpointercapture';
		if (cancelled) dragged.current = false;
		if (current.started) onEnd(!cancelled);
	};

	// Suppresses the click a drag would otherwise deliver to whatever it ended on.
	const onClickCapture = (event: ReactMouseEvent<HTMLElement>) => {
		if (!dragged.current) return;
		dragged.current = false;
		event.preventDefault();
		event.stopPropagation();
	};

	return { onPointerDown, onPointerMove, onPointerUp: finish, onPointerCancel: finish, onLostPointerCapture: finish, onClickCapture };
};
