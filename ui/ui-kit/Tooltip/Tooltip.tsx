import { usePortalContainer } from '@ui-kit/hooks/usePortalContainer';
import clsx from 'clsx';
import { forwardRef, type ReactNode, useCallback, useEffect } from 'react';
import { createPortal } from 'react-dom';
import { type ITooltip, Tooltip as ReactTooltip, type TooltipRefProps } from 'react-tooltip';

import { hasHover } from '../../shared/pointer';
import { besidePlacement } from './beside_placement';
import { useFocusByScript } from './useFocusByScript';

export type TooltipPlace = 'top' | 'right' | 'bottom' | 'left';

const DEFAULT_MAX_WIDTH = 'max-w-tooltip max-xl:max-w-tooltip-lg max-md:max-w-tooltip-sm';

export interface TooltipProps {
	/** Anchors opt in with `data-tooltip-id={id}`, and one Tooltip can serve many of them. */
	id: string;
	/** A selector for the anchors in place of `data-tooltip-id`, for a tooltip every element of a kind opens. */
	anchorSelect?: string;
	content?: ReactNode;
	/** Per-anchor content, for one Tooltip serving a whole column: read the row off `activeAnchor`. Returning nothing renders no tooltip at all. */
	render?: ITooltip['render'];
	/** `beside` sets it on the anchor's right, or its left where there is no room, with their tops level. */
	place?: TooltipPlace | 'beside';
	/** Lets the pointer enter the tooltip, for content with links or buttons in it. */
	clickable?: boolean;
	/**
	 * The content brings its own frame and links to the page the anchor shows, as the game tooltips do. The tooltip overlaps
	 * its anchor by its border and stays open while the pointer is on it, so its link can be clicked. It covers what lies
	 * beneath until the pointer leaves it. Without hover, a tap on a link anchor opens the tooltip instead of following the
	 * link, and the link in it can be tapped. Focus opens it only when Tab or another navigation key moved it.
	 */
	carriesLink?: boolean;
	/** A popover: opens on click instead of hover, and closes on a click outside itself or Escape. */
	openOnClick?: boolean;
	/** Keeps a hover tooltip open when its anchor is clicked, for a toggle whose tooltip tells its state. */
	staysOnClick?: boolean;
	/** Unmounts the tooltip. Use it to suppress one while a popover on the same control is open. */
	hidden?: boolean;
	/** Fires after the open and close transitions, not at the request — see `BonusStatsLink`. */
	onOpenChange?: (open: boolean) => void;
	widthClassName?: string;
	maxWidth?: 'default' | 'none' | string;
	align?: 'start' | 'center';
	padded?: boolean;
	className?: string;
	testId?: string;
}

// react-tooltip splits click-close into an anchor half and a global half, and defaults the anchor half off (`closeEvents.click`), so without `HOVER_CLOSE` the bonus-stat icon's tooltip stayed open behind the popover its own button had just opened.
const GLOBAL_CLOSE = { clickOutsideAnchor: true, escape: true };
// `openEvents` is deliberately never passed.
const HOVER_CLOSE = { mouseleave: true, blur: true, click: true };
const TOGGLE_CLOSE = { mouseleave: true, blur: true };
// A tapped button that opens a dialog moves focus into it, which closes its label instead of leaving it over the dialog.
const TAP_CLOSE = { blur: true };
// Between a tooltip beside its anchor and the anchor, in pixels.
const BESIDE_GAP = 4;
const BESIDE = besidePlacement(BESIDE_GAP);
// react-tooltip moves the tooltip to any other anchor the pointer touches, so a tooltip with a link overlaps its anchor by its
// border. The pointer then reaches the link without crossing a gap that another anchor may reach into.
const LINKED_OFFSET = -1;
const BESIDE_LINKED = besidePlacement(LINKED_OFFSET);

/** Content is `children`, which react-tooltip does not render until the tooltip first opens — so a picker built inside one costs nothing until it is shown. */
export const Tooltip = forwardRef<TooltipRefProps, TooltipProps>(
	(
		{
			id,
			anchorSelect,
			content,
			render,
			place = 'top',
			clickable,
			carriesLink,
			openOnClick,
			staysOnClick,
			hidden,
			onOpenChange,
			widthClassName,
			maxWidth = 'default',
			align,
			padded,
			className,
			testId,
		},
		ref,
	) => {
		const maxWidthClassName = maxWidth === 'default' ? DEFAULT_MAX_WIDTH : maxWidth === 'none' ? 'max-w-none' : maxWidth;
		const portalContainer = usePortalContainer();
		// Without hover, react-tooltip opens a hover tooltip on `touchstart`, so a swipe that starts on an anchor opens it and no
		// `mouseleave` ever closes it. There a tap opens it and a tap anywhere else closes it.
		const touch = !hasHover();
		const tapsLink = carriesLink && touch;
		// The tooltip's own link matches the anchors it opens on, but is none of them.
		const inTooltip = useCallback((element: Element | null) => !!element && !!document.getElementById(id)?.contains(element), [id]);
		useEffect(() => {
			if (!tapsLink) return;
			const selector = anchorSelect ?? `[data-tooltip-id="${id}"]`;
			const tapLink = (event: MouseEvent) => {
				const anchor = event.target instanceof Element ? event.target.closest(selector) : null;
				if (anchor instanceof HTMLAnchorElement && anchor.href && !inTooltip(anchor)) event.preventDefault();
			};
			document.addEventListener('click', tapLink, true);
			return () => document.removeEventListener('click', tapLink, true);
		}, [tapsLink, anchorSelect, id, inTooltip]);
		const focusByScript = useFocusByScript(!!carriesLink && !touch);
		const ignoresAnchor = useCallback((anchor: Element | null) => focusByScript() || inTooltip(anchor), [focusByScript, inTooltip]);
		const tooltip = (
			<ReactTooltip
				ref={ref}
				id={id}
				anchorSelect={anchorSelect}
				render={render}
				place={place === 'beside' ? 'right' : place}
				offset={carriesLink ? LINKED_OFFSET : undefined}
				middlewares={place === 'beside' ? (carriesLink ? BESIDE_LINKED : BESIDE) : undefined}
				clickable={clickable || carriesLink}
				disableTooltip={carriesLink ? ignoresAnchor : undefined}
				openOnClick={openOnClick || touch}
				closeEvents={openOnClick ? undefined : touch ? TAP_CLOSE : staysOnClick ? TOGGLE_CLOSE : HOVER_CLOSE}
				globalCloseEvents={GLOBAL_CLOSE}
				hidden={hidden}
				afterShow={onOpenChange && (() => onOpenChange(true))}
				afterHide={
					carriesLink || onOpenChange
						? () => {
								// react-tooltip clears its "pointer on the tooltip" flag only on a mouseout from the tooltip. A tooltip closed
								// with the pointer on its link, by Escape, never gets one, and until it does no tooltip hides on leaving its anchor.
								if (carriesLink) document.getElementById(id)?.dispatchEvent(new MouseEvent('mouseout'));
								onOpenChange?.(false);
							}
						: undefined
				}
				delayHide={0}
				delayShow={0}
				className={clsx(
					'sim-tooltip',
					'ui-tooltip',
					maxWidthClassName,
					widthClassName,
					align === 'start' && 'text-left',
					(padded === false || carriesLink) && 'sim-tooltip--unpadded',
					carriesLink && 'border-0 bg-transparent',
					testId,
					className,
				)}
				noArrow
				disableStyleInjection="core">
				{content}
			</ReactTooltip>
		);
		return portalContainer ? createPortal(tooltip, portalContainer) : tooltip;
	},
);
Tooltip.displayName = 'Tooltip';
