import type { EncounterPlan } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Notice } from '@ui-kit/Notice';

import { eventName, type PlanEventRef } from '../../model/lanes';
import type { PlanIssue } from '../../model/validate';
import { plannerText } from '../../utils/configs';
import { formatTime } from '../../utils/tips';

export interface PlannerIssuesProps {
	plan: EncounterPlan;
	issues: ReadonlyArray<PlanIssue>;
	/** The duration an issue's span is told in. */
	baseSeconds: number;
	onSelect: (ref: PlanEventRef) => void;
}

export const PlannerIssues = ({ plan, issues, baseSeconds, onSelect }: PlannerIssuesProps) => {
	return (
		<section aria-label={plannerText('issues.title')} className="-m-2 max-h-20 min-w-0 flex-1 overflow-y-auto p-2 max-md:basis-full">
			{issues.length === 0 ? (
				<span className="text-sm text-foreground-disabled">{plannerText('issues.empty')}</span>
			) : (
				<ul className="m-0 flex list-none flex-col gap-1 p-0">
					{issues.map(issue => (
						<li key={`${issue.ref.kind}:${issue.ref.index}:${issue.key}:${issue.span?.start ?? ''}`}>
							<Notice level={issue.severity}>
								<Button variant="link" size="none" className="align-baseline text-[length:inherit]" onClick={() => onSelect(issue.ref)}>
									{eventName(plan, issue.ref)}
								</Button>
								{': '}
								{issue.span
									? i18n.t(issue.key, { from: formatTime(issue.span.start, baseSeconds), to: formatTime(issue.span.end, baseSeconds) })
									: i18n.t(issue.key)}
							</Notice>
						</li>
					))}
				</ul>
			)}
		</section>
	);
};
