import { formatToNumber } from '@sim/utils/format';
import { Spinner } from '@ui-kit/Spinner';
import clsx from 'clsx';

// The `dl` a run card's count rows sit in, the label column first.
export const BULK_COUNT_LIST_CLASS = clsx('mb-0 grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-2');

export interface BulkCountRowProps {
	label: string;
	value: number;
	/** A spinner replaces the number while the count is not final. */
	pending: boolean;
	testId: string;
}

// One label and number pair of a run card's count list.
export const BulkCountRow = ({ label, value, pending, testId }: BulkCountRowProps) => (
	<>
		<dt className="font-normal">{label}</dt>
		<dd className="mb-0 text-right font-bold tabular-nums" data-testid={testId}>
			{pending ? <Spinner size="xs" /> : formatToNumber(value)}
		</dd>
	</>
);
