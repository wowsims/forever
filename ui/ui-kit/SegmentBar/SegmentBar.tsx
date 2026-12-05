import clsx from 'clsx';
import type { ReactNode } from 'react';

export type SegmentTone = 'warning' | 'danger';

export interface SegmentBarSegment {
	/** Percent of the bar's width. */
	left: number;
	width: number;
	tone: SegmentTone;
}

export interface SegmentBarTick {
	/** Percent of the bar's width. */
	left: number;
	label: ReactNode;
}

export interface SegmentBarLegendEntry {
	tone: SegmentTone;
	label: ReactNode;
}

export interface SegmentBarProps {
	label: ReactNode;
	segments: ReadonlyArray<SegmentBarSegment>;
	ticks: ReadonlyArray<SegmentBarTick>;
	legend?: ReadonlyArray<SegmentBarLegendEntry>;
	testId?: string;
}

const TONE_CLASSES: Record<SegmentTone, string> = {
	warning: 'bg-warning/75',
	danger: 'bg-danger/85',
};

// The first tick label starts at its mark and the last ends at it, so neither runs past the bar's ends.
const tickAlign = (index: number, count: number) => index > 0 && (index === count - 1 ? '-translate-x-full' : '-translate-x-1/2');

export const SegmentBar = ({ label, segments, ticks, legend = [], testId = 'segment-bar' }: SegmentBarProps) => (
	<div data-testid={testId} className="text-2xs text-muted">
		<div className="grid grid-cols-label-value items-center gap-x-2 gap-y-1">
			<span>{label}</span>
			<div className="relative h-4 bg-surface">
				{segments.map(({ left, width, tone }, index) => (
					<div key={index} className={clsx('absolute inset-y-0', TONE_CLASSES[tone])} style={{ left: `${left}%`, width: `${width}%` }} />
				))}
			</div>
			<span />
			<div className="relative h-4 tabular-nums">
				{ticks.map((tick, index) => (
					<span key={index} className={clsx('absolute top-0', tickAlign(index, ticks.length))} style={{ left: `${tick.left}%` }}>
						{tick.label}
					</span>
				))}
			</div>
		</div>
		{legend.length > 0 && (
			<div className="mt-1 flex flex-wrap gap-x-4 gap-y-1">
				{legend.map((entry, index) => (
					<span key={index} className="flex items-center gap-1">
						<span className={clsx('inline-block size-2', TONE_CLASSES[entry.tone])} />
						{entry.label}
					</span>
				))}
			</div>
		)}
	</div>
);
