export const hasTouch = () => 'ontouchstart' in window || navigator.maxTouchPoints > 0;

let hoverQuery: MediaQueryList | undefined;

/** Built once: the kit's tooltips ask on every render. Its `matches` follows a mouse being plugged in or out. */
export const hasHover = () => (hoverQuery ??= window.matchMedia('(any-hover: hover)')).matches;

const apple = () => /Mac|iPhone|iPad/.test(navigator.userAgent);

/** The key held with a click to open a link in a new tab, as a tooltip names it: ⌘ on Apple's systems, Ctrl elsewhere. */
export const newTabKey = () => (apple() ? '⌘' : 'Ctrl');

/** Whether a click holds `newTabKey`. The other key does not count: a link clicked with it opens in the same tab. */
export const holdsNewTabKey = (event: MouseEvent) => (apple() ? event.metaKey : event.ctrlKey);
