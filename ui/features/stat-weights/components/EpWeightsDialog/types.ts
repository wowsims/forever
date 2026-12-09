import type { NoticeLevel } from '@ui-kit/Notice';

import type { StatsTableColumn } from '../../model/stats_table';

export enum StatsType {
	Ep = 'ep',
	Weight = 'weight',
}

export type EpColumn = StatsTableColumn & {
	id: string;
	notice?: { level: NoticeLevel; text: string };
	copyBlockedReason?: string;
	onCopy: () => void;
};

export interface ComputeEpAction {
	disabled: boolean;
	tooltip: string;
	onClick: () => void;
}
