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

	it('stays open while the pointer is on the tooltip and its link, which anchors no tooltip, and closes when it leaves', async () => {
		render(<Linked />);
		fireEvent.mouseOver(screen.getByText('first'));
		const page = await screen.findByRole('link', { name: 'page' });
		const body = screen.getByText(/Tooltip of first/);

		fireEvent.mouseOut(screen.getByText('first'), { relatedTarget: body });
		fireEvent.mouseOver(body, { relatedTarget: screen.getByText('first') });
		await pause(250);
		fireEvent.mouseOut(body, { relatedTarget: page });
		fireEvent.mouseOver(page, { relatedTarget: body });
		await pause(250);
		expect(screen.getByRole('tooltip').textContent).toContain('Tooltip of first');
		expect(screen.getByRole('link', { name: 'page' }).getAttribute('href')).toBe('https://example.com/1');

		fireEvent.mouseOut(page, { relatedTarget: document.body });
		await waitFor(() => expect(screen.queryByRole('tooltip')).toBeNull());
	});

	it('still hides when the pointer leaves an anchor after one closed by Escape with the pointer on its link', async () => {
		render(<Linked />);
		fireEvent.mouseOver(screen.getByText('first'));
		const first = await screen.findByRole('link', { name: 'first', description: /Tooltip of first/ });
		const page = screen.getByRole('link', { name: 'page' });
		fireEvent.mouseOut(first, { relatedTarget: page });
		fireEvent.mouseOver(page);
		fireEvent.keyDown(window, { key: 'Escape' });
		await waitFor(() => expect(screen.queryByRole('tooltip')).toBeNull());

		fireEvent.mouseOver(screen.getByText('second'));
		const second = await screen.findByRole('link', { name: 'second', description: /Tooltip of second/ });
		fireEvent.mouseOut(second, { relatedTarget: document.body });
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
