import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { Tooltip } from './Tooltip';

const pointer = vi.hoisted(() => ({ hover: true }));
vi.mock('../../shared/pointer', () => ({ hasHover: () => pointer.hover }));

describe('Tooltip carriesLink', () => {
	afterEach(() => {
		pointer.hover = true;
	});

	// Two link anchors and a tooltip that names its anchor and links to its page, as the game tooltips do.
	const Linked = ({ carriesLink = true }: { carriesLink?: boolean }) => (
		<>
			<a href="https://example.com/1">first</a>
			<a href="https://example.com/2">second</a>
			<Tooltip
				id="linked"
				anchorSelect='a[href^="https://example.com/"]'
				carriesLink={carriesLink}
				render={({ activeAnchor }) => (
					<span>
						Tooltip of {activeAnchor?.textContent}
						<a href={activeAnchor?.getAttribute('href') ?? ''}>page</a>
					</span>
				)}
			/>
		</>
	);
	const pause = (ms: number) => act(() => new Promise(resolve => setTimeout(resolve, ms)));

	it('closes when the pointer leaves the anchor, onto the tooltip too', async () => {
		render(<Linked />);
		fireEvent.mouseOver(screen.getByText('first'));
		const tooltip = await screen.findByRole('tooltip');

		fireEvent.mouseOut(screen.getByText('first'), { relatedTarget: tooltip });
		fireEvent.mouseOver(tooltip);
		await waitFor(() => expect(screen.queryByRole('tooltip')).toBeNull());
	});

	it('opens on the focus Tab brings, not on one a dialog hands over', async () => {
		render(<Linked />);
		act(() => screen.getByText('first').focus());
		await pause(100);
		expect(screen.queryByRole('tooltip')).toBeNull();

		await userEvent.tab();
		expect(document.activeElement).toBe(screen.getByText('second'));
		expect(await screen.findByText(/Tooltip of second/)).toBeTruthy();
	});

	it('opens on no focus a click hands over after an earlier Tab', async () => {
		render(<Linked />);
		await userEvent.tab();
		fireEvent.pointerDown(document.body);
		act(() => screen.getByText('second').focus());
		await pause(100);
		expect(screen.queryByText(/Tooltip of second/)).toBeNull();
	});

	it('opens on the focus an arrow key moves, as in a menu', async () => {
		render(<Linked />);
		fireEvent.keyDown(document.body, { key: 'ArrowDown' });
		act(() => screen.getByText('first').focus());
		expect(await screen.findByText(/Tooltip of first/)).toBeTruthy();
	});

	it('switches to the next anchor the pointer moves onto', async () => {
		render(<Linked />);
		fireEvent.mouseOver(screen.getByText('first'));
		await screen.findByText(/Tooltip of first/);

		fireEvent.mouseOut(screen.getByText('first'), { relatedTarget: screen.getByText('second') });
		fireEvent.mouseOver(screen.getByText('second'), { relatedTarget: screen.getByText('first') });
		expect(await screen.findByText(/Tooltip of second/)).toBeTruthy();
	});

	it('without hover, opens on a tap of a link anchor instead of following it, and follows its own link', async () => {
		pointer.hover = false;
		render(<Linked />);
		// A tap focuses the link just before its click.
		act(() => screen.getByText('first').focus());
		expect(fireEvent.click(screen.getByText('first'))).toBe(false);
		const page = await screen.findByRole('link', { name: 'page' });
		expect(fireEvent.click(page)).toBe(true);
	});

	it('leaves a tapped link anchor to follow its link on a tooltip that carries none', () => {
		pointer.hover = false;
		render(<Linked carriesLink={false} />);
		expect(fireEvent.click(screen.getByText('first'))).toBe(true);
	});

	it('leaves a clicked link anchor to follow its link where there is hover', () => {
		render(<Linked />);
		expect(fireEvent.click(screen.getByText('first'))).toBe(true);
	});
});

describe('Tooltip render', () => {
	// A row a virtual list recycles: the same element, with another item's link and name put in place.
	const Recycled = ({ href, name }: { href: string; name: string }) => (
		<>
			<a href={href}>{name}</a>
			<Tooltip
				id="recycled"
				anchorSelect='a[href^="https://example.com/"]'
				render={({ activeAnchor }) => <span>Tooltip of {activeAnchor?.getAttribute('href')}</span>}
			/>
		</>
	);

	it('shows what the anchor names now when its element is reused for another', async () => {
		const { rerender } = render(<Recycled href="https://example.com/1" name="first" />);
		fireEvent.mouseOver(screen.getByText('first'));
		expect(await screen.findByText('Tooltip of https://example.com/1')).toBeTruthy();
		fireEvent.mouseOut(screen.getByText('first'));
		await waitFor(() => expect(screen.queryByRole('tooltip')).toBeNull());

		rerender(<Recycled href="https://example.com/2" name="second" />);
		fireEvent.mouseOver(screen.getByText('second'));
		expect(await screen.findByText('Tooltip of https://example.com/2')).toBeTruthy();
	});

	it('follows the anchor while it is open', async () => {
		const { rerender } = render(<Recycled href="https://example.com/1" name="first" />);
		fireEvent.mouseOver(screen.getByText('first'));
		expect(await screen.findByText('Tooltip of https://example.com/1')).toBeTruthy();

		rerender(<Recycled href="https://example.com/2" name="second" />);
		expect(await screen.findByText('Tooltip of https://example.com/2')).toBeTruthy();
	});
});
