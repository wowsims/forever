import { useCallback, useEffect, useRef } from 'react';

/**
 * Whether the current event is a focus Tab did not bring, such as a dialog taking focus as it opens or handing it back as
 * it closes. A tooltip opened by one would show with the pointer elsewhere and stay until the focus moves.
 */
export const useFocusByScript = (enabled: boolean): (() => boolean) => {
	const byScript = useRef(false);
	useEffect(() => {
		if (!enabled) return;
		let tabbing = false;
		const onKeyDown = (event: KeyboardEvent) => {
			tabbing = event.key === 'Tab';
		};
		const onPointerDown = () => {
			tabbing = false;
		};
		const onFocusIn = () => {
			byScript.current = !tabbing;
			setTimeout(() => {
				byScript.current = false;
			});
		};
		document.addEventListener('keydown', onKeyDown, true);
		document.addEventListener('pointerdown', onPointerDown, true);
		document.addEventListener('focusin', onFocusIn, true);
		return () => {
			document.removeEventListener('keydown', onKeyDown, true);
			document.removeEventListener('pointerdown', onPointerDown, true);
			document.removeEventListener('focusin', onFocusIn, true);
		};
	}, [enabled]);
	return useCallback(() => byScript.current, []);
};
