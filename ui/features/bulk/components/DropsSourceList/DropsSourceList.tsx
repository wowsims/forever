import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Popover } from '@ui-kit/Popover';
import { useEffect, useState } from 'react';

export interface DropsSourceListProps {
	/** Empty renders nothing. */
	sources: readonly string[];
}

// A popover, because a react-tooltip in hover mode opens on touchstart and closes on the click that follows, so a tap
// shows nothing. The trigger opens as the gear picker's other sources do, and the list holds every source.
const MoreSources = ({ sources }: DropsSourceListProps) => {
	const [open, setOpen] = useState(false);
	// A dialog takes Escape first when focus is elsewhere in it and the list is open under the pointer.
	useEffect(() => {
		if (!open) return;
		const closeList = (event: KeyboardEvent) => {
			if (event.key !== 'Escape') return;
			event.stopPropagation();
			setOpen(false);
		};
		window.addEventListener('keydown', closeList, true);
		return () => window.removeEventListener('keydown', closeList, true);
	}, [open]);
	const more = sources.length - 1;
	return (
		<Popover
			open={open}
			onOpenChange={setOpen}
			align="start"
			trigger={`+${more}`}
			triggerRender={<Button variant="outline-secondary" size="none" className="shrink-0 px-1 text-xs" />}
			triggerTestId="drops-source-more"
			triggerProps={{
				'aria-label': i18n.t('gear_tab.gear_picker.more_sources', { count: more }),
				openOnHover: true,
				delay: 0,
				// Tab's release lands here when Tab brought the focus. A focus handler would also fire on a tap, whose click then
				// closes what it opened, and when Escape hands the focus back.
				onKeyUp: event => {
					if (event.key === 'Tab') setOpen(true);
				},
				// The pointer already holds the list open. Base UI would close it under the pointer, or within 500 ms of the
				// hover keep it open after the pointer leaves.
				onClick: event => {
					if (open && (event.nativeEvent as PointerEvent).pointerType === 'mouse') event.preventBaseUIHandler();
				},
			}}>
			<ul className="m-0 flex list-none flex-col gap-1 p-0 text-sm" data-testid="drops-source-list">
				{sources.map((source, index) => (
					<li key={index}>{source}</li>
				))}
			</ul>
		</Popover>
	);
};

/** An item's first source, and a `+N` that lists every source in a popover when it has more. */
export const DropsSourceList = ({ sources }: DropsSourceListProps) => {
	const [first] = sources;
	if (first === undefined) return null;
	return (
		<span className="inline-flex min-w-0 items-center gap-1">
			<span className="min-w-0 truncate">{first}</span>
			{sources.length > 1 && <MoreSources sources={sources} />}
		</span>
	);
};
