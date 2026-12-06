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
	tone?: GameTooltipTone;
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
	/** Starts a new group of lines, set apart by space. */
	spaced?: boolean;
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
	/** The name's colour for an item, whose subline is white as the game writes its slot; white without one. */
	quality?: ItemQuality;
	/** Under the name, in bold, such as a spell's "Rank 5". */
	rank?: string;
	/** Under the name, after the rank, such as an item's slot. */
	subline?: string;
	/** At the right of the subline, such as an item's armor or weapon type. */
	sublineRight?: string;
	iconUrl?: string;
	points?: GameTooltipPoints;
	/** Beside the name, at the top right, such as the switch between the player's values and the base ones. */
	action?: ReactNode;
	/** Under the subline, such as the level the item asks for. */
	note?: string;
	/** Under the note, such as the item's binding and versus chips. */
	tags?: ReactNode;
	lines?: ReadonlyArray<GameTooltipLine>;
	/** In copper. */
	money?: number;
	/** The page of what the tooltip shows, opened in a new tab from the foot. */
	link?: { href: string; label: string };
	testId?: string;
}

const TONE: Record<GameTooltipTone, string> = {
	white: 'text-white',
	gold: 'text-gold',
	green: 'text-success',
	grey: 'text-grey',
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

/** A spell's or an item's tooltip: a header, the game's lines, and a foot with the price and the page. */
export const GameTooltip = ({
	name,
	quality,
	rank,
	subline,
	sublineRight,
	iconUrl,
	points,
	action,
	tags,
	lines,
	note,
	money,
	link,
	testId,
}: GameTooltipProps) => (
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
			<div className="ui-game-tooltip-header">
				<div className="flex items-start justify-between gap-2">
					<span className={clsx('min-w-0 font-semibold', quality === undefined ? 'text-white' : QUALITY_TEXT[quality])}>{name}</span>
					{action}
				</div>
				{(rank || subline || sublineRight) && (
					<span
						className={clsx('ui-game-tooltip-subline flex justify-between gap-4', quality !== undefined && 'text-white')}
						data-testid="game-tooltip-subline">
						<span>
							{rank && <span className="font-semibold text-white">{rank}</span>}
							{rank && subline && ' · '}
							{subline}
						</span>
						{sublineRight && <span className="shrink-0">{sublineRight}</span>}
					</span>
				)}
				{note && (
					<span className="ui-game-tooltip-subline" data-testid="game-tooltip-note">
						{note}
					</span>
				)}
				{tags && <div className="mt-1 flex flex-wrap gap-1">{tags}</div>}
			</div>
			{lines && lines.length > 0 && (
				<div className="ui-game-tooltip-body">
					{lines.map((line, index) => (
						<div
							key={index}
							className={clsx(
								'flex justify-between gap-4 whitespace-pre-line',
								TONE[line.tone ?? 'white'],
								line.spaced && index > 0 && 'mt-2',
								line.indent && 'pl-2',
								line.highlight && '-mx-4 bg-surface-hover px-4',
							)}>
							<span>
								{line.icon && (
									<span
										className="mr-1 inline-block size-4 bg-cover bg-center align-middle"
										style={{ backgroundImage: `url('${line.icon}')` }}
									/>
								)}
								{line.left}
								{line.segments?.map((segment, at) => (
									<span key={at} className={segment.muted ? 'text-grey' : clsx(segment.tone && TONE[segment.tone], segment.className)}>
										{segment.text}
									</span>
								))}
							</span>
							{line.right && <span className="shrink-0">{line.right}</span>}
						</div>
					))}
				</div>
			)}
			{(money || link) && (
				<div className="ui-game-tooltip-foot">
					<span className="text-muted">{money ? <Money copper={money} /> : null}</span>
					{link && (
						<Button variant="unstyled" href={link.href} target="_blank" className="flex items-center gap-1 text-muted hover:text-white">
							{link.label}
							<Icon name="arrow-up-right-from-square" />
						</Button>
					)}
				</div>
			)}
		</div>
	</div>
);
