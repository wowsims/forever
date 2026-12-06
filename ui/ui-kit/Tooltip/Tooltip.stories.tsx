import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import { IndexedTooltip } from './IndexedTooltip';
import { LocaleHtml as LocaleHtmlContent } from './LocaleHtml';
import { Tooltip, type TooltipPlace } from './Tooltip';
import { tooltipAnchorProps } from './utils';

const PLACES: Array<TooltipPlace> = ['top', 'right', 'bottom', 'left'];
const PADDINGS = [true, false];

const ANCHOR = 'border border-primary px-4 py-2 text-white';

const meta = {
	title: 'Kit/Tooltip',
	component: Tooltip,
	tags: ['autodocs'],
	args: {
		id: 'tooltip-story',
		content: 'Reforge to hit cap.',
	},
	argTypes: {
		place: { control: 'select', options: PLACES },
		maxWidth: { control: 'text' },
		content: { control: 'text' },
		render: { control: false },
	},
	render: args => (
		<div className="p-24">
			<button type="button" className={ANCHOR} {...tooltipAnchorProps(args.id)}>
				Hover me
			</button>
			<Tooltip {...args} />
		</div>
	),
} satisfies Meta<typeof Tooltip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Places: Story = {
	render: args => (
		<div className="grid grid-cols-4 gap-24 p-24">
			{PADDINGS.flatMap(padded =>
				PLACES.map(place => {
					const id = `tooltip-story-${place}-${padded ? 'padded' : 'unpadded'}`;
					return (
						<div key={id}>
							<button type="button" className={ANCHOR} {...tooltipAnchorProps(id)}>
								{place} {padded ? 'padded' : 'unpadded'}
							</button>
							<Tooltip {...args} id={id} place={place} padded={padded} />
						</div>
					);
				}),
			)}
		</div>
	),
};

export const Clickable: Story = {
	args: {
		clickable: true,
		content: (
			<span>
				Stays open under the pointer, so this{' '}
				<a href="#tooltip-link" className="text-link">
					link
				</a>{' '}
				can be reached.
			</span>
		),
	},
	play: async ({ canvasElement }) => {
		await userEvent.hover(within(canvasElement).getByRole('button', { name: 'Hover me' }));
		const tooltip = await within(canvasElement).findByRole('tooltip');
		await expect(canvasElement.querySelector('[data-testid="storybook-portal"]')?.contains(tooltip)).toBe(true);
		await expect(within(tooltip).getByRole('link', { name: 'link' })).toBeTruthy();
	},
};

export const Padded: Story = {
	args: { padded: true },
};

export const Unpadded: Story = {
	args: { padded: false },
};

export const LocaleHtml: Story = {
	args: {
		content: <LocaleHtmlContent html="Increases <strong>haste</strong> by <em>5%</em> for 10 sec." />,
	},
};

const SPELLS = [
	{ name: 'Fireball', school: 'Fire' },
	{ name: 'Frostbolt', school: 'Frost' },
];

/**
 * `IndexedTooltip`: one tooltip serves every anchor and renders a card for the item the hovered anchor indexes; the last
 * anchor indexes nothing, so its own text shows.
 */
export const Indexed: Story = {
	render: () => (
		<div className="flex gap-4 p-24">
			{SPELLS.map((spell, index) => (
				<button key={spell.name} type="button" className={ANCHOR} data-item-index={index} {...tooltipAnchorProps('tooltip-story-indexed')}>
					{spell.name}
				</button>
			))}
			<button type="button" className={ANCHOR} {...tooltipAnchorProps('tooltip-story-indexed', 'Plain <strong>text</strong>')}>
				Plain
			</button>
			<IndexedTooltip
				id="tooltip-story-indexed"
				items={SPELLS}
				indexAttribute="data-item-index"
				renderItem={spell => (
					<div className="border border-surface-border bg-overlay p-2 text-xs">
						{spell.name}: {spell.school}
					</div>
				)}
			/>
		</div>
	),
	play: async ({ canvasElement }) => {
		await userEvent.hover(within(canvasElement).getByRole('button', { name: 'Frostbolt' }));
		await expect((await within(canvasElement).findByRole('tooltip')).textContent).toBe('Frostbolt: Frost');
	},
};
