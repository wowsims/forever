import type { Stat } from '@generated/proto/common';
import type { PillTone } from '@ui-kit/Pill';

import type { StatsTableColumn } from '../../model/stats_table';

export enum StatsType {
	Ep = 'ep',
	Weight = 'weight',
}

/** The reference stat a group of EP columns divides by, and the stats it can be picked from. */
export interface EpReferencePick {
	stat: Stat;
	/** Names the group's shown EP columns. */
	heading: string;
	choices: Array<{ stat: Stat; name: string }>;
	onPick: (stat: Stat) => void;
}

/** The tag on a reference stat's row, which opens its group's pick. */
export interface EpReferenceTag {
	text: string;
	pick: EpReferencePick;
}

/** An EP column's pick, with the reference its values divide by. */
export interface EpColumnReference {
	label: string;
	pick: EpReferencePick;
}

export type EpColumn = StatsTableColumn & {
	id: string;
	notice?: { tone: PillTone; label: string; tooltip?: string };
	reference?: EpColumnReference;
	copyBlockedReason?: string;
	onCopy: () => void;
};

/**
 * Why a value cell is empty: an unticked stat (`not_weighed`), a ticked stat the last run has no value for
 * (`next_run`), or no run yet or a stat no run weighs (`not_applicable`).
 */
export type MissingValue = 'not_applicable' | 'not_weighed' | 'next_run';

export interface ApplyEpAction {
	label: string;
	disabled: boolean;
	/** The reason it is disabled, else the widest ± it writes. */
	note?: string;
	onClick: () => void;
}
