import type { ItemQuality } from '@generated/proto/common';
import { Button } from '@ui-kit/Button';
import { GameIcon } from '@ui-kit/GameIcon';
import { Icon } from '@ui-kit/Icon';
import clsx from 'clsx';
import type { ReactNode } from 'react';

import { QUALITY_TEXT } from '../utils/colors';

/**
 * The game's tooltip colours: white for facts, gold for a spell's text and a set's name, green for what gear adds,
 * grey for what is not active, and light yellow for the set pieces the player wears.
 */
export type GameTooltipTone = 'white' | 'gold' | 'green' | 'grey' | 'yellow';

export interface GameTooltipSegment {
	text: string;
	/** A colour outside the tones, such as a class's. */
	className?: string;
	/** Greys the text out, such as a class the player is not or a versus sentence no target matches. */
	muted?: boolean;
}

export interface GameTooltipLine {
	left?: string;
	/** Right-aligned on the same line, such as a cooldown or a weapon's speed. */
	right?: string;
	tone?: GameTooltipTone;
	/** Starts a new group of lines, set apart by a small gap, or by a blank line as a set and its bonuses are. */
	spaced?: 'gap' | 'line';
	/** Set in from the left, as a set's pieces are under its name. */
	indent?: boolean;
	/** A small icon before the text, such as an enchant's. */
	icon?: string;
	/** After the text, each in its own colour: an item's classes, or a spell's sentences. */
	segments?: ReadonlyArray<GameTooltipSegment>;
	/** Shaded edge to edge, such as the item whose source the tooltip shows among that source's drops. */
	highlight?: boolean;
}

export interface GameTooltipPoints {
	taken: number;
	max: number;
}

export interface GameTooltipProps {
	name: string;
	/** The name's colour for an item; white without one. */
	quality?: ItemQuality;
	/** At the right of the name, such as a spell's "Rank 5". */
	rank?: string;
	/** Under the name, such as a talent's tree or a boss's zone. */
	subline?: string;
	iconUrl?: string;
	points?: GameTooltipPoints;
	/** Under the subline, such as a zone's area types. */
	tags?: ReactNode;
	lines?: ReadonlyArray<GameTooltipLine>;
	/** Under the lines, such as an item's versus chips. */
	footTags?: ReactNode;
	/** What a vendor pays. */
	price?: { label: string; copper: number };
	/** The page of what the tooltip shows, opened in a new tab from the foot. */
	link?: { href: string; label: string };
	/** In the link's place where the pointer cannot reach it, such as how to open the page from the anchor. */
	hint?: string;
	testId?: string;
}

const TONE: Record<GameTooltipTone, string> = {
	white: 'text-white',
	gold: 'text-gold',
	green: 'text-success',
	grey: 'text-quality-junk',
	yellow: 'text-light-yellow',
};

const COINS: ReadonlyArray<[copper: number, className: string]> = [
	[10000, 'bg-gold'],
	[100, 'bg-silver'],
	[1, 'bg-copper'],
];

/** Each coin with any, as the game writes a price: 7 gold 30 silver 36 copper, or 15 silver. */
const Money = ({ copper }: { copper: number }) => (
	<span className="ml-1 inline-flex gap-2">
		{COINS.map(([unit, className], index) => {
			const count = index === 0 ? Math.floor(copper / unit) : Math.floor(copper / unit) % 100;
			return count > 0 ? (
				<span key={unit} className="inline-flex items-center gap-1">
					{count}
					<span className={clsx('size-2 rounded-full', className)} />
				</span>
			) : null;
		})}
	</span>
);

const SPACE = { gap: 'mt-2', line: 'mt-4' };

/** A spell's or an item's tooltip: its name, the game's lines, and the price and the page under them. */
export const GameTooltip = ({ name, quality, rank, subline, iconUrl, points, tags, lines, footTags, price, link, hint, testId }: GameTooltipProps) => (
	<div className="ui-game-tooltip" data-testid={testId}>
		{iconUrl && (
			<GameIcon as="div" className="ui-game-tooltip-icon" testId="game-tooltip-icon" iconUrl={iconUrl}>
				{points && (
					<span className="ui-game-tooltip-points" data-full={points.taken === points.max ? '' : undefined} data-testid="game-tooltip-points">
						{points.taken}/{points.max}
					</span>
				)}
			</GameIcon>
		)}
		<div className="ui-game-tooltip-frame">
			<div className="flex justify-between gap-4">
				<span className={clsx('ui-game-tooltip-name', quality === undefined ? 'text-white' : QUALITY_TEXT[quality])}>{name}</span>
				{rank && <span className={clsx('shrink-0', TONE.grey)}>{rank}</span>}
			</div>
			{subline && (
				<span className={TONE.grey} data-testid="game-tooltip-subline">
					{subline}
				</span>
			)}
			{tags && <div className="mt-1 flex flex-wrap gap-1">{tags}</div>}
			{lines?.map((line, index) => (
				<div
					key={index}
					className={clsx(
						'flex justify-between gap-4 whitespace-pre-line',
						TONE[line.tone ?? 'white'],
						line.spaced && SPACE[line.spaced],
						line.indent && 'pl-2',
						line.highlight && '-mx-2 bg-foreground/10 px-2',
					)}>
					<span>
						{line.icon && (
							<span className="mr-1 inline-block size-4 bg-cover bg-center align-middle" style={{ backgroundImage: `url('${line.icon}')` }} />
						)}
						{line.left}
						{line.segments?.map((segment, at) => (
							<span key={at} className={segment.muted ? TONE.grey : segment.className}>
								{segment.text}
							</span>
						))}
					</span>
					{line.right && <span className="shrink-0">{line.right}</span>}
				</div>
			))}
			{price && (
				<div className="text-white">
					{price.label}
					<Money copper={price.copper} />
				</div>
			)}
			{footTags && <div className="mt-1 flex flex-wrap gap-1">{footTags}</div>}
			{link && (
				<Button variant="unstyled" href={link.href} target="_blank" className="mt-2 flex items-center gap-1 self-end text-muted hover:text-white">
					{link.label}
					<Icon name="arrow-up-right-from-square" />
				</Button>
			)}
			{hint && <div className="mt-2 self-end text-muted">{hint}</div>}
		</div>
	</div>
);
